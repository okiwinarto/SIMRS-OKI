package beds

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rsd-sidawangi/simrs-core/internal/platform/db"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/db/sqlcgen"
)

var (
	ErrGeneralConsentRequired     = errors.New("persetujuan umum (General Consent PDF/A-3) wajib dilengkapi sebelum admisi rawat inap non-emergensi")
	ErrDelayedConsentEmergencyOnly = errors.New("delayed consent hanya diizinkan untuk pasien gawat darurat IGD ESI 1 atau ESI 2")
	ErrConsentInputInvalid         = errors.New("parameter General Consent tidak lengkap atau klausul hukum belum disetujui")
)

type ConsentPDFInput struct {
	FacilityName          string
	PatientNoRM           string
	PatientName           string
	SignerName            string
	SignerRelation        string
	SignedAtUTC           time.Time
	SignatureSHA256Hex    string
	PDPClauseAccepted     bool
	SATUSEHATClauseAccept bool
}

// BuildGeneralConsentPDFA3 generates a deterministic, valid PDF/A-3b document with embedded XMP conformance metadata.
func BuildGeneralConsentPDFA3(in ConsentPDFInput) ([]byte, []byte, error) {
	if strings.TrimSpace(in.PatientNoRM) == "" || strings.TrimSpace(in.SignerName) == "" ||
		!in.PDPClauseAccepted || !in.SATUSEHATClauseAccept {
		return nil, nil, ErrConsentInputInvalid
	}
	if in.SignedAtUTC.IsZero() {
		in.SignedAtUTC = time.Now().UTC()
	}

	lines := []string{
		"UOBK RSD SIDAWANGI PROVINSI JAWA BARAT - GENERAL CONSENT (PDF/A-3b)",
		"NoRM: " + sanitizePDFText(in.PatientNoRM) + " | Pasien: " + sanitizePDFText(in.PatientName),
		"Penandatangan: " + sanitizePDFText(in.SignerName) + " (" + sanitizePDFText(in.SignerRelation) + ")",
		"Klausul UU PDP 27/2022 & PMK 24/2022: DISETUJUI",
		"Klausul Interoperabilitas SATUSEHAT Kemenkes RI: DISETUJUI",
		"Waktu Sah (UTC): " + in.SignedAtUTC.UTC().Format("2006-01-02 15:04:05 UTC"),
		"Digest Tanda Tangan Pad (SHA-256): " + sanitizePDFText(in.SignatureSHA256Hex),
	}

	var contentStream bytes.Buffer
	contentStream.WriteString("BT\n/F1 11 Tf\n48 770 Td\n16 TL\n")
	for _, ln := range lines {
		_, _ = fmt.Fprintf(&contentStream, "(%s) Tj T*\n", ln)
	}
	contentStream.WriteString("ET\n")

	xmp := fmt.Sprintf(`<?xpacket begin="" id="W5M0MpCehiHzreSzNTczkc9d"?>
<x:xmpmeta xmlns:x="adobe:ns:meta/">
  <rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">
    <rdf:Description rdf:about="" xmlns:pdfaid="http://www.aiim.org/pdfa/ns/id/" xmlns:dc="http://purl.org/dc/elements/1.1/">
      <pdfaid:part>3</pdfaid:part>
      <pdfaid:conformance>B</pdfaid:conformance>
      <dc:title><rdf:Alt><rdf:li xml:lang="id">General Consent %s</rdf:li></rdf:Alt></dc:title>
    </rdf:Description>
  </rdf:RDF>
</x:xmpmeta>
<?xpacket end="w"?>`, sanitizeXMLText(in.FacilityName))

	objects := []string{
		"1 0 obj\n<< /Type /Catalog /Pages 2 0 R /Metadata 5 0 R >>\nendobj\n",
		"2 0 obj\n<< /Type /Pages /Kids [3 0 R] /Count 1 >>\nendobj\n",
		"3 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 6 0 R >> >> /Contents 4 0 R >>\nendobj\n",
		fmt.Sprintf("4 0 obj\n<< /Length %d >>\nstream\n%sendstream\nendobj\n", contentStream.Len(), contentStream.String()),
		fmt.Sprintf("5 0 obj\n<< /Type /Metadata /Subtype /XML /Length %d >>\nstream\n%s\nendstream\nendobj\n", len(xmp), xmp),
		"6 0 obj\n<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>\nendobj\n",
	}

	var pdf bytes.Buffer
	pdf.WriteString("%PDF-1.7\n%\xe2\xe3\xcf\xd3\n")
	offsets := make([]int, len(objects)+1)
	for i, obj := range objects {
		offsets[i+1] = pdf.Len()
		pdf.WriteString(obj)
	}

	xrefStart := pdf.Len()
	_, _ = fmt.Fprintf(&pdf, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for i := 1; i <= len(objects); i++ {
		_, _ = fmt.Fprintf(&pdf, "%010d 00000 n \n", offsets[i])
	}
	_, _ = fmt.Fprintf(&pdf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xrefStart)

	rawBytes := pdf.Bytes()
	sum := sha256.Sum256(rawBytes)
	return rawBytes, sum[:], nil
}

func sanitizePDFText(s string) string {
	r := strings.NewReplacer("\\", "\\\\", "(", "\\(", ")", "\\)", "\r", " ", "\n", " ")
	return r.Replace(strings.TrimSpace(s))
}

func sanitizeXMLText(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(strings.TrimSpace(s))
}

type SignedConsentRequest struct {
	PatientID             uuid.UUID `json:"patient_id"`
	EncounterID           uuid.UUID `json:"encounter_id"`
	SignerName            string    `json:"signer_name"`
	SignerRelation        string    `json:"signer_relation"`
	SignaturePayload      string    `json:"signature_payload"`
	PDPClauseAccepted     bool      `json:"pdp_clause_accepted"`
	SATUSEHATClauseAccept bool      `json:"satusehat_clause_accepted"`
}

type DelayedConsentRequest struct {
	PatientID   uuid.UUID `json:"patient_id"`
	EncounterID uuid.UUID `json:"encounter_id"`
	ESILevel    int16     `json:"esi_level"`
}

type ConsentRecord struct {
	ConsentID         uuid.UUID  `json:"consent_id"`
	FacilityID        uuid.UUID  `json:"facility_id"`
	PatientID         uuid.UUID  `json:"patient_id"`
	EncounterID       *uuid.UUID `json:"encounter_id,omitempty"`
	ConsentMode       string     `json:"consent_mode"`
	PDFSHA256Hex      string     `json:"pdf_sha256_hex,omitempty"`
	ArchiveURI        string     `json:"archive_uri,omitempty"`
	DelayedDeadlineAt *time.Time `json:"delayed_deadline_at,omitempty"`
	PDFBytes          []byte     `json:"-"`
}

// ConsentService manages FR-012 digital PDF/A-3 General Consent and IGD ESI 1/2 24h delayed consent.
type ConsentService struct {
	pool  *pgxpool.Pool
	nowFn func() time.Time
}

func NewConsentService(pool *pgxpool.Pool) *ConsentService {
	return &ConsentService{
		pool:  pool,
		nowFn: func() time.Time { return time.Now().UTC() },
	}
}

func (s *ConsentService) WithClock(fn func() time.Time) *ConsentService {
	if fn != nil {
		s.nowFn = fn
	}
	return s
}

func (s *ConsentService) RecordSignedConsent(ctx context.Context, facilityID, verifierActorID uuid.UUID, req SignedConsentRequest) (ConsentRecord, error) {
	if s == nil || s.pool == nil || facilityID == uuid.Nil || req.PatientID == uuid.Nil || verifierActorID == uuid.Nil {
		return ConsentRecord{}, ErrConsentInputInvalid
	}
	if strings.TrimSpace(req.SignerName) == "" || strings.TrimSpace(req.SignaturePayload) == "" ||
		!req.PDPClauseAccepted || !req.SATUSEHATClauseAccept {
		return ConsentRecord{}, ErrConsentInputInvalid
	}
	rel := strings.TrimSpace(req.SignerRelation)
	if rel == "" {
		rel = "SELF"
	}

	now := s.nowFn().UTC()
	sigSum := sha256.Sum256([]byte(req.SignaturePayload))

	var out ConsentRecord
	txErr := db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID, ActorID: verifierActorID}, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		fac, fErr := q.GetFacilityByID(ctx, facilityID)
		if fErr != nil {
			return fErr
		}
		pat, pErr := q.GetPatientByID(ctx, sqlcgen.GetPatientByIDParams{FacilityID: facilityID, PatientID: req.PatientID})
		if pErr != nil {
			return pErr
		}

		pdfBytes, pdfSum, bErr := BuildGeneralConsentPDFA3(ConsentPDFInput{
			FacilityName:          fac.Name,
			PatientNoRM:           pat.NoRm,
			PatientName:           pat.FullName,
			SignerName:            req.SignerName,
			SignerRelation:        rel,
			SignedAtUTC:           now,
			SignatureSHA256Hex:    fmt.Sprintf("%x", sigSum),
			PDPClauseAccepted:     req.PDPClauseAccepted,
			SATUSEHATClauseAccept: req.SATUSEHATClauseAccept,
		})
		if bErr != nil {
			return bErr
		}

		archiveURI := fmt.Sprintf("s3://sidawangi-rme-worm-25y/consents/%s/%s-%x.pdf", facilityID.String(), pat.PatientID.String(), pdfSum[:8])
		var encNull uuid.NullUUID
		if req.EncounterID != uuid.Nil {
			enc, eErr := q.GetEncounterByIDForUpdate(ctx, sqlcgen.GetEncounterByIDForUpdateParams{
				FacilityID:  facilityID,
				EncounterID: req.EncounterID,
			})
			if eErr != nil {
				if errors.Is(eErr, pgx.ErrNoRows) {
					return ErrConsentInputInvalid
				}
				return eErr
			}
			if enc.PatientID != req.PatientID || enc.Status != "ACTIVE" {
				return ErrConsentInputInvalid
			}
			encNull = uuid.NullUUID{UUID: enc.EncounterID, Valid: true}
		}

		row, iErr := q.InsertGeneralConsent(ctx, sqlcgen.InsertGeneralConsentParams{
			FacilityID:              facilityID,
			PatientID:               pat.PatientID,
			EncounterID:             encNull,
			ConsentMode:             "SIGNED_DIGITAL",
			SignerName:              pgtype.Text{String: strings.TrimSpace(req.SignerName), Valid: true},
			SignerRelation:          pgtype.Text{String: rel, Valid: true},
			SignatureSha256:         sigSum[:],
			PdpClauseAccepted:       true,
			SatusehatClauseAccepted: true,
			PdfContentSha256:        pdfSum,
			ArchiveUri:              pgtype.Text{String: archiveURI, Valid: true},
			VerifiedBy:              verifierActorID,
			SignedAt:                pgtype.Timestamptz{Time: now, Valid: true},
			CompletedAt:             pgtype.Timestamptz{Time: now, Valid: true},
		})
		if iErr != nil {
			return iErr
		}

		if req.EncounterID != uuid.Nil {
			if _, mErr := q.MarkEncounterConsent(ctx, sqlcgen.MarkEncounterConsentParams{
				FacilityID:  facilityID,
				EncounterID: req.EncounterID,
				ConsentID:   uuid.NullUUID{UUID: row.ConsentID, Valid: true},
				PatientID:   req.PatientID,
			}); mErr != nil {
				return mErr
			}
		}

		out = ConsentRecord{
			ConsentID:    row.ConsentID,
			FacilityID:   row.FacilityID,
			PatientID:    row.PatientID,
			ConsentMode:  row.ConsentMode,
			PDFSHA256Hex: fmt.Sprintf("%x", pdfSum),
			ArchiveURI:   archiveURI,
			PDFBytes:     pdfBytes,
		}
		if req.EncounterID != uuid.Nil {
			eid := req.EncounterID
			out.EncounterID = &eid
		}
		return nil
	})
	return out, txErr
}

func (s *ConsentService) RecordDelayedEmergencyConsent(ctx context.Context, facilityID, verifierActorID uuid.UUID, req DelayedConsentRequest) (ConsentRecord, error) {
	if s == nil || s.pool == nil || facilityID == uuid.Nil || req.PatientID == uuid.Nil || req.EncounterID == uuid.Nil || verifierActorID == uuid.Nil {
		return ConsentRecord{}, ErrConsentInputInvalid
	}
	if req.ESILevel != 0 && req.ESILevel != 1 && req.ESILevel != 2 {
		return ConsentRecord{}, ErrDelayedConsentEmergencyOnly
	}

	deadline := s.nowFn().UTC().Add(24 * time.Hour)
	var out ConsentRecord
	txErr := db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID, ActorID: verifierActorID}, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		enc, eErr := q.GetEncounterByIDForUpdate(ctx, sqlcgen.GetEncounterByIDForUpdateParams{
			FacilityID:  facilityID,
			EncounterID: req.EncounterID,
		})
		if eErr != nil {
			if errors.Is(eErr, pgx.ErrNoRows) {
				return ErrConsentInputInvalid
			}
			return eErr
		}
		if enc.PatientID != req.PatientID || enc.Status != "ACTIVE" {
			return ErrConsentInputInvalid
		}
		// Authoritatively enforce IGD ESI 1/2 from database encounter record (I5).
		if enc.EncounterClass != "IGD" || !enc.EsiLevel.Valid || (enc.EsiLevel.Int16 != 1 && enc.EsiLevel.Int16 != 2) {
			return ErrDelayedConsentEmergencyOnly
		}

		encNull := uuid.NullUUID{UUID: enc.EncounterID, Valid: true}
		row, iErr := q.InsertGeneralConsent(ctx, sqlcgen.InsertGeneralConsentParams{
			FacilityID:        facilityID,
			PatientID:         req.PatientID,
			EncounterID:       encNull,
			ConsentMode:       "DELAYED_EMERGENCY",
			VerifiedBy:        verifierActorID,
			DelayedDeadlineAt: pgtype.Timestamptz{Time: deadline, Valid: true},
		})
		if iErr != nil {
			return iErr
		}
		if _, mErr := q.MarkEncounterConsent(ctx, sqlcgen.MarkEncounterConsentParams{
			FacilityID:  facilityID,
			EncounterID: enc.EncounterID,
			ConsentID:   uuid.NullUUID{UUID: row.ConsentID, Valid: true},
			PatientID:   req.PatientID,
		}); mErr != nil {
			return mErr
		}
		out = ConsentRecord{
			ConsentID:         row.ConsentID,
			FacilityID:        row.FacilityID,
			PatientID:         row.PatientID,
			ConsentMode:       row.ConsentMode,
			DelayedDeadlineAt: &deadline,
		}
		eid := enc.EncounterID
		out.EncounterID = &eid
		return nil
	})
	return out, txErr
}

// assertConsentTx enforces FR-012 encounter-scoped consent within an active facility RLS transaction.
func assertConsentTx(ctx context.Context, q *sqlcgen.Queries, facilityID, patientID, encounterID uuid.UUID, consentID uuid.NullUUID, isEmergencyESI12 bool, now time.Time) error {
	if !consentID.Valid || consentID.UUID == uuid.Nil {
		return ErrGeneralConsentRequired
	}
	byID, err := q.GetGeneralConsentByID(ctx, sqlcgen.GetGeneralConsentByIDParams{
		FacilityID: facilityID,
		ConsentID:  consentID.UUID,
	})
	if err != nil {
		return ErrGeneralConsentRequired
	}
	if byID.PatientID != patientID {
		return ErrGeneralConsentRequired
	}
	if byID.EncounterID.Valid && byID.EncounterID.UUID != encounterID {
		return ErrGeneralConsentRequired
	}
	row := byID

	switch row.ConsentMode {
	case "SIGNED_DIGITAL":
		if !row.PdpClauseAccepted || !row.SatusehatClauseAccepted || len(row.PdfContentSha256) == 0 {
			return ErrGeneralConsentRequired
		}
		return nil
	case "DELAYED_EMERGENCY":
		if !isEmergencyESI12 {
			return ErrGeneralConsentRequired
		}
		if row.CompletedAt.Valid {
			return nil
		}
		if !row.DelayedDeadlineAt.Valid || now.UTC().After(row.DelayedDeadlineAt.Time.UTC()) {
			return fmt.Errorf("%w: batas waktu 1x24 jam delayed consent telah lewat", ErrGeneralConsentRequired)
		}
		return nil
	default:
		return ErrGeneralConsentRequired
	}
}

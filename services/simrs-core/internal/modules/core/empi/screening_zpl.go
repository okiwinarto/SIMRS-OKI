package empi

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// WaitingZone identifies front-door waiting room segregation (FR-006).
type WaitingZone string

const (
	ZoneGeneral              WaitingZone = "GENERAL"
	ZonePagodaAirborne       WaitingZone = "PAGODA_AIRBORNE_ZONE"
	ZonePediatricElderlySafe WaitingZone = "PEDIATRIC_ELDERLY_SAFE"
)

// CoughScreeningInput captures the mandatory 3-point Triage-at-Front-Door airborne questionnaire.
type CoughScreeningInput struct {
	CoughGe2WeeksOrHemoptysis         bool `json:"cough_ge_2weeks_or_hemoptysis"`
	FeverNightSweatsWeightLoss        bool `json:"fever_night_sweats_weight_loss"`
	TBContactOrOATOrTBROHistory       bool `json:"tb_contact_or_oat_or_tbro_history"`
	IsPediatricOrImmunocompromisedNon bool `json:"is_pediatric_or_immunocompromised_non_tb"`
	IsElderlyNonTB                    bool `json:"is_elderly_non_tb"`
}

// CoughScreeningResult encodes airborne routing, mask instruction, and warning badge flags.
type CoughScreeningResult struct {
	AirbornePrecaution bool        `json:"airborne_precaution"`
	WaitingZone        WaitingZone `json:"waiting_zone"`
	PrintMaskNotice    bool        `json:"print_mask_notice"`
	ShowWarningBadge   bool        `json:"show_warning_badge"`
	Instruction        string      `json:"instruction"`
}

// EvaluateFrontDoorScreening implements FR-006 Triage-at-Front-Door segregation.
func EvaluateFrontDoorScreening(in CoughScreeningInput) CoughScreeningResult {
	if in.CoughGe2WeeksOrHemoptysis || in.FeverNightSweatsWeightLoss || in.TBContactOrOATOrTBROHistory {
		return CoughScreeningResult{
			AirbornePrecaution: true,
			WaitingZone:        ZonePagodaAirborne,
			PrintMaskNotice:    true,
			ShowWarningBadge:   true,
			Instruction:        "Suspek Airborne/TB: Wajib kenakan masker bedah & arahkan ke Zona Tunggu Berventilasi Khusus / Loket Klinik Pagoda.",
		}
	}
	if in.IsPediatricOrImmunocompromisedNon || in.IsElderlyNonTB {
		return CoughScreeningResult{
			AirbornePrecaution: false,
			WaitingZone:        ZonePediatricElderlySafe,
			PrintMaskNotice:    false,
			ShowWarningBadge:   false,
			Instruction:        "Zona Tunggu Terlindungi Anak/Lansia/Imunokompromais (terpisah mutlak dari jalur airborne).",
		}
	}
	return CoughScreeningResult{
		AirbornePrecaution: false,
		WaitingZone:        ZoneGeneral,
		PrintMaskNotice:    false,
		ShowWarningBadge:   false,
		Instruction:        "Zona Tunggu Poliklinik Umum.",
	}
}

// WristbandInput supplies SKP 1 & SKP 6 patient identifiers and color risk tags (FR-007).
type WristbandInput struct {
	PatientID          uuid.UUID `json:"patient_id"`
	NoRM               string    `json:"no_rm"`
	FullName           string    `json:"full_name"`
	BirthDate          time.Time `json:"birth_date"`
	Sex                string    `json:"sex"`
	IsNewborn          bool      `json:"is_newborn"`
	MotherName         string    `json:"mother_name,omitempty"`
	MotherPatientID    uuid.UUID `json:"mother_patient_id,omitempty"`
	ConfirmedAllergies []string  `json:"confirmed_allergies,omitempty"`
	FallRiskHigh       bool      `json:"fall_risk_high"`
	IsDNR              bool      `json:"is_dnr"`
	TBROActive         bool      `json:"tb_ro_active"`
	AirbornePrecaution bool      `json:"airborne_precaution"`
}

// WristbandOutput carries generated ZPL II printer payload and structured color badges.
type WristbandOutput struct {
	ZPL        string   `json:"zpl"`
	DisplayRM  string   `json:"display_rm"`
	RiskColors []string `json:"risk_colors"`
}

func sanitizeZPLText(s string) string {
	return strings.NewReplacer("^", " ", "~", " ", "\r", " ", "\n", " ").Replace(strings.TrimSpace(s))
}

// GenerateWristbandZPL produces SKP 1 & SKP 6 compliant ZPL II barcode/QR wristbands without room/bed IDs (FR-007).
func GenerateWristbandZPL(in WristbandInput) (WristbandOutput, error) {
	normRM := NormalizeNoRM(in.NoRM)
	if !ValidateNoRM(normRM) || in.PatientID == uuid.Nil || in.BirthDate.IsZero() {
		return WristbandOutput{}, errors.New("data pasien wajib untuk cetak gelang SKP 1 tidak lengkap atau NoRM tidak valid")
	}

	displayName := sanitizeZPLText(in.FullName)
	if in.IsNewborn && strings.TrimSpace(in.MotherName) != "" {
		displayName = "By. Ny. " + sanitizeZPLText(in.MotherName)
	}
	if displayName == "" {
		return WristbandOutput{}, errors.New("nama pasien wajib diisi pada gelang identitas")
	}

	dobStr := in.BirthDate.UTC().Format("02-01-2006")
	displayRM := DisplayNoRM(normRM)

	riskColors := make([]string, 0, 4)
	if len(in.ConfirmedAllergies) > 0 {
		riskColors = append(riskColors, "MERAH:ALERGI")
	}
	if in.FallRiskHigh {
		riskColors = append(riskColors, "KUNING:RISIKO_JATUH")
	}
	if in.IsDNR {
		riskColors = append(riskColors, "UNGU:DNR")
	}
	if in.TBROActive || in.AirbornePrecaution {
		riskColors = append(riskColors, "STRIP_KUNING_MERAH:AIRBORNE_TB")
	}

	qrParts := []string{
		"ID=" + in.PatientID.String(),
		"RM=" + normRM,
		"DOB=" + in.BirthDate.UTC().Format("2006-01-02"),
	}
	if in.IsNewborn && in.MotherPatientID != uuid.Nil {
		qrParts = append(qrParts, "MOTHER_UUID="+in.MotherPatientID.String())
	}
	qrPayload := strings.Join(qrParts, "|")

	var b strings.Builder
	b.WriteString("^XA\n")
	b.WriteString("^CI28\n")
	b.WriteString("^PW400\n")
	_, _ = fmt.Fprintf(&b, "^FO20,25^A0N,30,30^FD%s^FS\n", displayName)
	_, _ = fmt.Fprintf(&b, "^FO20,62^A0N,24,24^FDDOB: %s | JK: %s^FS\n", dobStr, sanitizeZPLText(in.Sex))
	_, _ = fmt.Fprintf(&b, "^FO20,94^A0N,28,28^FDNoRM: %s^FS\n", displayRM)
	if in.IsNewborn && in.MotherPatientID != uuid.Nil {
		_, _ = fmt.Fprintf(&b, "^FO20,126^A0N,20,20^FDMOTHER_UUID: %s^FS\n", in.MotherPatientID.String())
	}
	if len(riskColors) > 0 {
		_, _ = fmt.Fprintf(&b, "^FO20,152^A0N,22,22^FDRISIKO: %s^FS\n", sanitizeZPLText(strings.Join(riskColors, " | ")))
	}
	_, _ = fmt.Fprintf(&b, "^FO260,180^BQN,2,4^FDQA,%s^FS\n", sanitizeZPLText(qrPayload))
	_, _ = fmt.Fprintf(&b, "^FO20,220^BY2^BCN,60,Y,N,N^FD%s^FS\n", normRM)
	b.WriteString("^XZ\n")

	return WristbandOutput{
		ZPL:        b.String(),
		DisplayRM:  displayRM,
		RiskColors: riskColors,
	}, nil
}

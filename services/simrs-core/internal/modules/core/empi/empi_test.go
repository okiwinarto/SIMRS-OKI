package empi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/empi"
)

func TestDammCheckDigitCatchesAllSingleDigitAndTranspositionErrors(t *testing.T) {
	t.Parallel()

	rm, err := empi.FormatNoRM(100001)
	require.NoError(t, err)
	require.Len(t, rm, 8)
	require.True(t, empi.ValidateNoRM(rm))
	require.True(t, empi.ValidateNoRM(empi.DisplayNoRM(rm)))

	// All 72 single-digit mutations must be rejected
	for pos := 0; pos < len(rm); pos++ {
		for rep := byte('0'); rep <= '9'; rep++ {
			if rm[pos] == rep {
				continue
			}
			b := []byte(rm)
			b[pos] = rep
			require.Falsef(t, empi.ValidateNoRM(string(b)), "single-digit mutation at pos %d -> %c passed unexpectedly", pos, rep)
		}
	}

	// All adjacent transpositions of distinct digits must be rejected
	for pos := 0; pos < len(rm)-1; pos++ {
		if rm[pos] == rm[pos+1] {
			continue
		}
		b := []byte(rm)
		b[pos], b[pos+1] = b[pos+1], b[pos]
		require.Falsef(t, empi.ValidateNoRM(string(b)), "adjacent transposition at pos %d passed unexpectedly", pos)
	}
}

func TestNIKCipherAES256GCMAndBlindIndex(t *testing.T) {
	t.Parallel()

	_, err := empi.NewNIKCipher([]byte("short-key"), make([]byte, 32))
	require.ErrorIs(t, err, empi.ErrInvalidEMPIKeys)
	_, err = empi.NewNIKCipher(make([]byte, 32), []byte("short-pepper"))
	require.ErrorIs(t, err, empi.ErrInvalidEMPIKeys)

	aesKey := []byte("0123456789abcdef0123456789abcdef")
	pepper := []byte("fedcba9876543210fedcba9876543210")
	c, err := empi.NewNIKCipher(aesKey, pepper)
	require.NoError(t, err)

	const rawNIK = "3209-1234-5678-9012"
	c1, b1, err := c.EncryptAndIndex(rawNIK)
	require.NoError(t, err)
	c2, b2, err := c.EncryptAndIndex("3209123456789012")
	require.NoError(t, err)

	// Random GCM nonce makes ciphertexts unique while HMAC blind index stays deterministic
	require.NotEqual(t, c1, c2)
	require.Equal(t, b1, b2)

	plain, err := c.DecryptNIK(c1)
	require.NoError(t, err)
	require.Equal(t, "3209123456789012", plain)

	// Invalid NIK rejected without echoing digits in error
	_, _, errBad := c.EncryptAndIndex("32091234ABC")
	require.ErrorIs(t, errBad, empi.ErrInvalidNIK)
	require.NotContains(t, errBad.Error(), "32091234")
}

func TestProbabilisticMatcherThresholdsAndIndonesianSoundex(t *testing.T) {
	t.Parallel()

	require.Equal(t, empi.IndonesianSoundex("Soeharto"), empi.IndonesianSoundex("Suharto"))
	require.Equal(t, empi.IndonesianSoundex("Djoko Widodo"), empi.IndonesianSoundex("Joko Widodo"))

	dob := time.Date(1985, 5, 14, 0, 0, 0, 0, time.UTC)
	existing := empi.CandidateProfile{
		PatientID:  uuid.Must(uuid.NewV7()),
		NoRM:       "01000010",
		FullName:   "Siti Aminah",
		BirthDate:  dob,
		Sex:        "P",
		MotherName: "Rukiyah",
		PhoneLast4: "4421",
	}

	// Exact + close variant -> >=85 HIGH_MATCH_SIDE_BY_SIDE
	scoreHigh, outHigh := empi.ScoreProbabilistic(empi.CandidateProfile{
		FullName:   "Ny. Siti Aminah",
		BirthDate:  dob,
		Sex:        "P",
		MotherName: "Rukiah",
		PhoneLast4: "4421",
	}, existing)
	require.GreaterOrEqual(t, scoreHigh, 85.0)
	require.Equal(t, empi.OutcomeHighMatchSideBySide, outHigh)

	// Similar name + DOB + sex without mother/phone -> 65..84 STEWARD_REVIEW_QUEUE
	scoreMid, outMid := empi.ScoreProbabilistic(empi.CandidateProfile{
		FullName:  "Siti Aminah",
		BirthDate: dob,
		Sex:       "P",
	}, existing)
	require.GreaterOrEqual(t, scoreMid, 65.0)
	require.Less(t, scoreMid, 85.0)
	require.Equal(t, empi.OutcomeStewardReviewQueue, outMid)

	// Completely distinct -> <65 NO_MATCH
	scoreLow, outLow := empi.ScoreProbabilistic(empi.CandidateProfile{
		FullName:  "Budi Hartono",
		BirthDate: time.Date(1972, 11, 2, 0, 0, 0, 0, time.UTC),
		Sex:       "L",
	}, existing)
	require.Less(t, scoreLow, 65.0)
	require.Equal(t, empi.OutcomeNoMatch, outLow)
}

func TestFrontDoorScreeningAndWristbandZPL(t *testing.T) {
	t.Parallel()

	airRes := empi.EvaluateFrontDoorScreening(empi.CoughScreeningInput{
		CoughGe2WeeksOrHemoptysis: true,
	})
	require.True(t, airRes.AirbornePrecaution)
	require.Equal(t, empi.ZonePagodaAirborne, airRes.WaitingZone)
	require.True(t, airRes.PrintMaskNotice)

	pedRes := empi.EvaluateFrontDoorScreening(empi.CoughScreeningInput{
		IsPediatricOrImmunocompromisedNon: true,
	})
	require.False(t, pedRes.AirbornePrecaution)
	require.Equal(t, empi.ZonePediatricElderlySafe, pedRes.WaitingZone)

	rm, err := empi.FormatNoRM(100099)
	require.NoError(t, err)
	motherID := uuid.Must(uuid.NewV7())
	zpl, err := empi.GenerateWristbandZPL(empi.WristbandInput{
		PatientID:          uuid.Must(uuid.NewV7()),
		NoRM:               rm,
		FullName:           "Ignorable^Injection",
		BirthDate:          time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC),
		Sex:                "L",
		IsNewborn:          true,
		MotherName:         "Siti^Aminah",
		MotherPatientID:    motherID,
		ConfirmedAllergies: []string{"PENISILIN"},
		FallRiskHigh:       true,
		IsDNR:              true,
		TBROActive:         true,
	})
	require.NoError(t, err)
	require.Contains(t, zpl.ZPL, "By. Ny. Siti Aminah")
	require.Contains(t, zpl.ZPL, motherID.String())
	require.Contains(t, zpl.RiskColors, "MERAH:ALERGI")
	require.Contains(t, zpl.RiskColors, "KUNING:RISIKO_JATUH")
	require.Contains(t, zpl.RiskColors, "UNGU:DNR")
	require.Contains(t, zpl.RiskColors, "STRIP_KUNING_MERAH:AIRBORNE_TB")
	// ZPL injection neutralized and never prints room/bed numbers
	require.NotContains(t, strings.ToLower(zpl.ZPL), "kamar")
	require.NotContains(t, strings.ToLower(zpl.ZPL), "bed")
}

func TestTypesenseClientEnforcesFacilityFilterAndZeroNIK(t *testing.T) {
	t.Parallel()

	fac1 := uuid.Must(uuid.NewV7())
	fac2 := uuid.Must(uuid.NewV7())

	var capturedFilter string
	var capturedDoc map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "test-key", r.Header.Get("X-TYPESENSE-API-KEY"))
		switch {
		case r.Method == http.MethodPost && strings.Contains(r.URL.Path, "/documents"):
			require.NoError(t, json.NewDecoder(r.Body).Decode(&capturedDoc))
			_, hasNIK := capturedDoc["nik"]
			_, hasCipher := capturedDoc["nik_ciphertext"]
			_, hasBlind := capturedDoc["nik_blind_idx"]
			require.False(t, hasNIK)
			require.False(t, hasCipher)
			require.False(t, hasBlind)
			w.WriteHeader(http.StatusCreated)
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/documents/search"):
			capturedFilter = r.URL.Query().Get("filter_by")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"hits": []map[string]any{
					{"document": empi.TypesensePatientDoc{ID: uuid.Must(uuid.NewV7()).String(), FacilityID: fac1.String(), FullName: "Pasien F1"}},
					{"document": empi.TypesensePatientDoc{ID: uuid.Must(uuid.NewV7()).String(), FacilityID: fac2.String(), FullName: "Pasien Bocor F2"}},
				},
			})
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer srv.Close()

	cli, err := empi.NewTypesenseClient(srv.URL, "test-key")
	require.NoError(t, err)

	require.NoError(t, cli.UpsertPatient(context.Background(), empi.TypesensePatientDoc{
		ID:         uuid.Must(uuid.NewV7()).String(),
		FacilityID: fac1.String(),
		NoRM:       "01000010",
		FullName:   "Pasien F1",
		BirthDate:  "1990-01-01",
		Sex:        "L",
	}))

	hits, err := cli.SearchPatients(context.Background(), fac1, "Pasien")
	require.NoError(t, err)
	require.Contains(t, capturedFilter, "facility_id:="+fac1.String())
	require.Len(t, hits, 1)
	require.Equal(t, "Pasien F1", hits[0].FullName)
}

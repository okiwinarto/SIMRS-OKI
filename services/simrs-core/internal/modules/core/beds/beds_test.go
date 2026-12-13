package beds_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/beds"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/db/sqlcgen"
)

func TestEvaluateKRIS12AndWardDashboard(t *testing.T) {
	t.Parallel()

	facID := uuid.Must(uuid.NewV7())
	r1 := sqlcgen.CoreBedRoom{
		RoomID:                     uuid.Must(uuid.NewV7()),
		FacilityID:                 facID,
		WardCode:                   "MAWAR",
		RoomCode:                   "R-01",
		MaxBeds:                    4,
		CohortPolicy:               "GENERAL",
		KrisBuildingPorosity:       true,
		KrisVentilation6ach:        true,
		KrisLightingOk:             true,
		KrisBedAdjustable:          true,
		KrisBedsideCabinet:         true,
		KrisTemp2026c:              true,
		KrisSeparationGenderAgeInf: true,
		KrisMax4Beds:               true,
		KrisCurtainPartition:       true,
		KrisEnsuiteBathroom:        true,
		KrisAccessibleBathroom:     true,
		KrisO2Outlet:               true,
	}
	r2 := r1
	r2.RoomID = uuid.Must(uuid.NewV7())
	r2.RoomCode = "R-02"
	r2.KrisO2Outlet = false // Broken O2 drops compliance immediately

	rExempt := r1
	rExempt.RoomID = uuid.Must(uuid.NewV7())
	rExempt.WardCode = "PAGODA"
	rExempt.RoomCode = "ISO-01"
	rExempt.MaxBeds = 1
	rExempt.IsKrisExempt = true
	rExempt.KrisExemptReason = pgtype.Text{String: "NEG_PRESSURE_ISOLATION", Valid: true}
	rExempt.IsNegPressureIso = true

	dash := beds.BuildKRISDashboard(facID, []sqlcgen.CoreBedRoom{r1, r2, rExempt})
	require.Equal(t, 2, dash.TotalStandardRooms)
	require.Equal(t, 1, dash.CompliantStandardRooms)
	require.Equal(t, 1, dash.TotalExemptRooms)
	require.Equal(t, 50.0, dash.OverallStandardReadiness)
	require.Equal(t, []string{"o2_outlet"}, dash.Rooms[1].NonCompliantCriteria)
}

func TestBuildGeneralConsentPDFA3ContainsValidPDFAAndXMP(t *testing.T) {
	t.Parallel()

	raw, sum, err := beds.BuildGeneralConsentPDFA3(beds.ConsentPDFInput{
		FacilityName:          "UOBK RSD Sidawangi",
		PatientNoRM:           "01-00-00-10",
		PatientName:           "Ny. Siti Aminah",
		SignerName:            "Siti Aminah",
		SignerRelation:        "SELF",
		SignedAtUTC:           time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC),
		SignatureSHA256Hex:    "abcdef0123456789",
		PDPClauseAccepted:     true,
		SATUSEHATClauseAccept: true,
	})
	require.NoError(t, err)
	require.Len(t, sum, 32)
	text := string(raw)
	require.Contains(t, text, "%PDF-1.7")
	require.Contains(t, text, "<pdfaid:part>3</pdfaid:part>")
	require.Contains(t, text, "<pdfaid:conformance>B</pdfaid:conformance>")
	require.Contains(t, text, "%%EOF")

	// Missing PDP acceptance must fail closed
	_, _, errNoPDP := beds.BuildGeneralConsentPDFA3(beds.ConsentPDFInput{
		FacilityName:          "UOBK RSD Sidawangi",
		PatientNoRM:           "01-00-00-10",
		PatientName:           "Ny. Siti",
		SignerName:            "Siti",
		PDPClauseAccepted:     false,
		SATUSEHATClauseAccept: true,
	})
	require.ErrorIs(t, errNoPDP, beds.ErrConsentInputInvalid)
}

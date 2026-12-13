package beds

import (
	"context"
	"encoding/json"
	"math"

	"github.com/google/uuid"

	"github.com/rsd-sidawangi/simrs-core/internal/platform/db/sqlcgen"
)

// KRISAssessment evaluates Perpres 59/2024 Ps. 46A 12 KRIS criteria and exemption flags (FR-008).
type KRISAssessment struct {
	RoomID                uuid.UUID `json:"room_id"`
	WardCode              string    `json:"ward_code"`
	RoomCode              string    `json:"room_code"`
	MaxBeds               int32     `json:"max_beds"`
	CompliantCount        int       `json:"compliant_count"`
	TotalCriteria         int       `json:"total_criteria"`
	FullyCompliant        bool      `json:"fully_compliant"`
	NonCompliantCriteria  []string  `json:"non_compliant_criteria"`
	IsKRISExempt          bool      `json:"is_kris_exempt"`
	KRISExemptReason      string    `json:"kris_exempt_reason,omitempty"`
	IsNegPressureIso      bool      `json:"is_neg_pressure_iso"`
	NegPressurePa         *float64  `json:"neg_pressure_pa,omitempty"`
	CohortPolicy          string    `json:"cohort_policy"`
	ActiveSexLock         string    `json:"active_sex_lock,omitempty"`
	ActiveAgeGroupLock    string    `json:"active_age_group_lock,omitempty"`
}

// WardKRISSummary separates standard 12-criteria KRIS readiness from exempt special units for Aplicares.
type WardKRISSummary struct {
	WardCode            string  `json:"ward_code"`
	StandardRooms       int     `json:"standard_rooms"`
	CompliantRooms      int     `json:"compliant_rooms"`
	ExemptRooms         int     `json:"exempt_rooms"`
	StandardBedsTotal   int32   `json:"standard_beds_total"`
	ExemptBedsTotal     int32   `json:"exempt_beds_total"`
	ReadinessPercentage float64 `json:"readiness_percentage"`
}

type KRISDashboard struct {
	FacilityID                uuid.UUID         `json:"facility_id"`
	TotalStandardRooms        int               `json:"total_standard_rooms"`
	CompliantStandardRooms    int               `json:"compliant_standard_rooms"`
	TotalExemptRooms          int               `json:"total_exempt_rooms"`
	OverallStandardReadiness  float64           `json:"overall_standard_readiness_pct"`
	Wards                     []WardKRISSummary `json:"wards"`
	Rooms                     []KRISAssessment  `json:"rooms"`
}

func EvaluateKRIS12(room sqlcgen.CoreBedRoom) KRISAssessment {
	checks := []struct {
		name string
		ok   bool
	}{
		{"building_porosity", room.KrisBuildingPorosity},
		{"ventilation_6ach", room.KrisVentilation6ach},
		{"lighting_ok", room.KrisLightingOk},
		{"bed_adjustable", room.KrisBedAdjustable},
		{"bedside_cabinet", room.KrisBedsideCabinet},
		{"temp_20_26c", room.KrisTemp2026c},
		{"separation_gender_age_inf", room.KrisSeparationGenderAgeInf},
		{"max_4_beds", room.KrisMax4Beds && (room.IsKrisExempt || room.MaxBeds <= 4)},
		{"curtain_partition", room.KrisCurtainPartition},
		{"ensuite_bathroom", room.KrisEnsuiteBathroom},
		{"accessible_bathroom", room.KrisAccessibleBathroom},
		{"o2_outlet", room.KrisO2Outlet},
	}

	compliant := 0
	var missing []string
	for _, c := range checks {
		if c.ok {
			compliant++
		} else {
			missing = append(missing, c.name)
		}
	}
	if missing == nil {
		missing = []string{}
	}

	var paPtr *float64
	if room.NegPressurePa.Valid {
		v := room.NegPressurePa.Float64
		paPtr = &v
	}

	return KRISAssessment{
		RoomID:               room.RoomID,
		WardCode:             room.WardCode,
		RoomCode:             room.RoomCode,
		MaxBeds:              room.MaxBeds,
		CompliantCount:       compliant,
		TotalCriteria:        12,
		FullyCompliant:       compliant == 12 && !room.IsKrisExempt,
		NonCompliantCriteria: missing,
		IsKRISExempt:         room.IsKrisExempt,
		KRISExemptReason:     room.KrisExemptReason.String,
		IsNegPressureIso:     room.IsNegPressureIso,
		NegPressurePa:        paPtr,
		CohortPolicy:         room.CohortPolicy,
		ActiveSexLock:        room.ActiveSexLock.String,
		ActiveAgeGroupLock:   room.ActiveAgeGroupLock.String,
	}
}

func BuildKRISDashboard(facilityID uuid.UUID, rooms []sqlcgen.CoreBedRoom) KRISDashboard {
	wardMap := make(map[string]*WardKRISSummary)
	wardOrder := make([]string, 0)
	assessments := make([]KRISAssessment, 0, len(rooms))

	totalStd := 0
	compStd := 0
	totalExempt := 0

	for _, rm := range rooms {
		a := EvaluateKRIS12(rm)
		assessments = append(assessments, a)

		ws, exists := wardMap[rm.WardCode]
		if !exists {
			ws = &WardKRISSummary{WardCode: rm.WardCode}
			wardMap[rm.WardCode] = ws
			wardOrder = append(wardOrder, rm.WardCode)
		}
		if rm.IsKrisExempt {
			ws.ExemptRooms++
			ws.ExemptBedsTotal += rm.MaxBeds
			totalExempt++
		} else {
			ws.StandardRooms++
			ws.StandardBedsTotal += rm.MaxBeds
			totalStd++
			if a.FullyCompliant {
				ws.CompliantRooms++
				compStd++
			}
		}
	}

	wards := make([]WardKRISSummary, 0, len(wardOrder))
	for _, wCode := range wardOrder {
		ws := wardMap[wCode]
		if ws.StandardRooms > 0 {
			ws.ReadinessPercentage = math.Round(float64(ws.CompliantRooms)*10000.0/float64(ws.StandardRooms)) / 100.0
		}
		wards = append(wards, *ws)
	}

	overall := 0.0
	if totalStd > 0 {
		overall = math.Round(float64(compStd)*10000.0/float64(totalStd)) / 100.0
	}

	return KRISDashboard{
		FacilityID:               facilityID,
		TotalStandardRooms:       totalStd,
		CompliantStandardRooms:   compStd,
		TotalExemptRooms:         totalExempt,
		OverallStandardReadiness: overall,
		Wards:                    wards,
		Rooms:                    assessments,
	}
}

func insertAplicaresSyncOutbox(ctx context.Context, q *sqlcgen.Queries, facilityID, bedID, roomID uuid.UUID, wardCode, bedCode, status string, isKRISExempt, isNegIso bool) (uuid.UUID, error) {
	raw, err := json.Marshal(map[string]any{
		"bed_id":              bedID.String(),
		"room_id":             roomID.String(),
		"ward_code":           wardCode,
		"bed_code":            bedCode,
		"status":              status,
		"is_kris_exempt":      isKRISExempt,
		"is_neg_pressure_iso": isNegIso,
		"coalesce_window_sec": 30,
	})
	if err != nil {
		return uuid.Nil, err
	}
	row, err := q.InsertOutboxEvent(ctx, sqlcgen.InsertOutboxEventParams{
		FacilityID:    facilityID,
		AggregateType: "bed_aplicares",
		AggregateID:   bedID,
		EventType:     "interop.outbox.bpjs_aplicares.v1",
		PayloadJsonb:  raw,
	})
	if err != nil {
		return uuid.Nil, err
	}
	return row.EventID, nil
}

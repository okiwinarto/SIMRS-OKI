export type MatchOutcome =
  | 'HARD_STOP_DETERMINISTIC'
  | 'HIGH_MATCH_SIDE_BY_SIDE'
  | 'STEWARD_REVIEW_QUEUE'
  | 'NO_MATCH';

export type WaitingZone =
  | 'GENERAL'
  | 'PAGODA_AIRBORNE_ZONE'
  | 'PEDIATRIC_ELDERLY_SAFE';

export interface CoughScreeningInput {
  cough_ge_2weeks_or_hemoptysis: boolean;
  fever_night_sweats_weight_loss: boolean;
  tb_contact_or_oat_or_tbro_history: boolean;
  is_pediatric_or_immunocompromised_non_tb: boolean;
  is_elderly_non_tb: boolean;
}

export interface CoughScreeningResult {
  airborne_precaution: boolean;
  waiting_zone: WaitingZone;
  print_mask_notice: boolean;
  show_warning_badge: boolean;
  instruction: string;
}

export interface MatchRequest {
  nik?: string;
  ihs_number?: string;
  bpjs_card_no?: string;
  no_rm?: string;
  full_name?: string;
  birth_date?: string;
  sex?: string;
  mother_name?: string;
  phone_last4?: string;
  search_text?: string;
}

export interface CandidateProfile {
  patient_id: string;
  no_rm: string;
  full_name: string;
  birth_date: string;
  sex: string;
  mother_name?: string;
  phone_last4?: string;
  matched_rule?: string;
  score: number;
  outcome: MatchOutcome;
}

export interface MatchResponse {
  outcome: MatchOutcome;
  candidates: CandidateProfile[];
}

export interface RegisterPatientRequest {
  nik?: string;
  ihs_number?: string;
  bpjs_card_no?: string;
  full_name: string;
  birth_date: string;
  sex: 'L' | 'P' | 'U';
  is_newborn?: boolean;
  mother_name?: string;
  mother_patient_id?: string;
  phone_last4?: string;
  passport_or_kitas?: string;
  dinsos_letter_ref?: string;
  airborne_precaution?: boolean;
  tb_ro_active?: boolean;
  tb_bta_positif?: boolean;
  confirmed_allergies?: string[];
  fall_risk_high?: boolean;
  is_dnr?: boolean;
  cough_screening: CoughScreeningInput;
  confirm_distinct_override?: boolean;
}

export interface QuickMrXRequest {
  estimated_sex: 'L' | 'P' | 'U';
  distinguishing_marks: string;
  temp_photo_ref?: string;
  approximate_birth_year?: number;
}

export interface PatientRecord {
  patient_id: string;
  facility_id: string;
  no_rm: string;
  display_no_rm: string;
  ihs_number?: string;
  bpjs_card_no?: string;
  full_name: string;
  birth_date: string;
  sex: string;
  merged_into_id?: string;
  is_mr_x: boolean;
  is_unknown_identity: boolean;
  mother_name?: string;
  mother_patient_id?: string;
  airborne_precaution: boolean;
  tb_ro_active: boolean;
  tb_bta_positif: boolean;
  confirmed_allergies: string[];
  fall_risk_high: boolean;
  is_dnr: boolean;
  review_queue_id?: string;
  screening?: CoughScreeningResult;
}

export interface WristbandOutput {
  zpl: string;
  display_rm: string;
  risk_colors: string[];
}

export type AntrolChannel =
  | 'LOKET'
  | 'APM_KIOSK'
  | 'MOBILE_JKN'
  | 'PORTAL_WEB'
  | 'WHATSAPP'
  | 'SAPAWARGA';

export type BiometricMethod =
  | 'FRISTA'
  | 'FINGERPRINT'
  | 'EKTP'
  | 'BIOMETRIC_EXCEPTION';

export interface BookSlotRequest {
  slot_id: string;
  patient_id: string;
  encounter_class: 'RJ' | 'IGD' | 'RI' | 'ICU' | 'IBS' | 'VK' | 'HOME_CARE';
  unit_id: string;
  dpjp_id: string;
  channel: AntrolChannel;
  has_prescription: boolean;
  biometric_method: BiometricMethod;
  biometric_exception_reason?: string;
  biometric_supervisor_id?: string;
  cough_screening: CoughScreeningInput;
  initial_task_id?: number;
  correlation_id?: string;
}

export interface BookingResult {
  booking_id: string;
  encounter_id: string;
  slot_id: string;
  patient_id: string;
  kode_booking: string;
  channel: AntrolChannel;
  queue_number: number;
  waiting_zone: WaitingZone;
  airborne_precaution: boolean;
  has_prescription: boolean;
  last_task_id: number;
  last_task_at: string;
  status: string;
  outbox_event_id: string;
  screening: CoughScreeningResult;
}

export interface TaskProgressResult {
  booking_id: string;
  kode_booking: string;
  task_id: number;
  occurred_at: string;
  status: string;
  outbox_event_id: string;
}

export interface KRISAssessment {
  room_id: string;
  ward_code: string;
  room_code: string;
  max_beds: number;
  compliant_count: number;
  total_criteria: number;
  fully_compliant: boolean;
  non_compliant_criteria: string[];
  is_kris_exempt: boolean;
  kris_exempt_reason?: string;
  is_neg_pressure_iso: boolean;
  neg_pressure_pa?: number;
  cohort_policy: string;
  active_sex_lock?: string;
  active_age_group_lock?: string;
}

export interface WardKRISSummary {
  ward_code: string;
  standard_rooms: number;
  compliant_rooms: number;
  exempt_rooms: number;
  standard_beds_total: number;
  exempt_beds_total: number;
  readiness_percentage: number;
}

export interface KRISDashboard {
  facility_id: string;
  total_standard_rooms: number;
  compliant_standard_rooms: number;
  total_exempt_rooms: number;
  overall_standard_readiness_pct: number;
  wards: WardKRISSummary[];
  rooms: KRISAssessment[];
}

export type BedStatus =
  | 'AVAILABLE'
  | 'RESERVED'
  | 'OCCUPIED'
  | 'DISCHARGE_LOUNGE'
  | 'CLEANING'
  | 'DECONTAMINATING_UVC'
  | 'OUT_OF_SERVICE_HVAC';

export interface BedInventoryItem {
  bed_id: string;
  room_id: string;
  ward_code: string;
  room_code: string;
  bed_code: string;
  status: BedStatus;
  cohort_policy: 'GENERAL' | 'TB_RO_COHORT' | 'TB_SENSITIVE_COHORT' | 'ISOLATION_SINGLE';
  is_neg_pressure_iso: boolean;
  neg_pressure_pa?: number;
  active_sex_lock?: 'L' | 'P' | 'U';
  active_age_group_lock?: 'DEWASA' | 'ANAK' | 'NEONATUS';
  decontamination_until?: string;
  ipsrs_ticket_outbox_id?: string;
}

export interface SurgeApprovalRequest {
  room_id: string;
  patient_id: string;
  diagnosis_cohort: string;
  reason: string;
}

export interface SurgeApprovalRecord {
  approval_id: string;
  facility_id: string;
  room_id: string;
  patient_id: string;
  diagnosis_cohort: string;
  requested_by: string;
  ppi_approver_id?: string;
  kabid_yanmed_approver_id?: string;
  expires_at: string;
  consumed_at?: string;
}

export interface AllocateBedRequest {
  patient_id: string;
  encounter_id: string;
  bed_id: string;
  consent_id?: string;
  surge_approval_id?: string;
}

export interface AllocationResult {
  bed_id: string;
  room_id: string;
  encounter_id: string;
  patient_id: string;
  ward_code: string;
  bed_code: string;
  status: string;
  aplicares_outbox_id: string;
}

export interface ReleaseBedResult {
  bed_id: string;
  status: BedStatus;
  decontamination_until?: string;
  aplicares_outbox_id: string;
}

export interface HVACFailureResult {
  room_id: string;
  pressure_pa: number;
  out_of_service_beds: string[];
  relocation_required_bed_ids: string[];
  ipsrs_ticket_outbox_id?: string;
  aplicares_outbox_ids: string[];
}

export type ConsentMode = 'SIGNED_DIGITAL' | 'DELAYED_EMERGENCY';

export interface RecordConsentRequest {
  consent_mode: ConsentMode;
  encounter_id: string;
  esi_level?: number;
  signer_name?: string;
  signer_relation?: string;
  signature_payload?: string;
  pdp_clause_accepted?: boolean;
  satusehat_clause_accepted?: boolean;
}

export interface ConsentRecord {
  consent_id: string;
  facility_id: string;
  patient_id: string;
  encounter_id?: string;
  consent_mode: ConsentMode;
  pdf_sha256_hex?: string;
  archive_uri?: string;
  delayed_deadline_at?: string;
}

export interface ProblemViolation {
  field?: string;
  code?: string;
  message: string;
}

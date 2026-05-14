package patient

// PatientProfileResponse — returned for GET /patient/profile
type PatientProfileResponse struct {
	NhiID                 string   `json:"nhi_id"`
	FullName              string   `json:"full_name"`
	DateOfBirth           string   `json:"date_of_birth"`
	Gender                string   `json:"gender"`
	Phone                 string   `json:"phone"`
	Email                 *string  `json:"email,omitempty"`
	BloodType             *string  `json:"blood_type,omitempty"`
	HeightCm              *float64 `json:"height_cm,omitempty"`
	WeightKg              *float64 `json:"weight_kg,omitempty"`
	Address               *string  `json:"address,omitempty"`
	Division              *string  `json:"division,omitempty"`
	District              *string  `json:"district,omitempty"`
	Upazila               *string  `json:"upazila,omitempty"`
	EmergencyContactName  *string  `json:"emergency_contact_name,omitempty"`
	EmergencyContactPhone *string  `json:"emergency_contact_phone,omitempty"`
	InsuranceID           *string  `json:"insurance_id,omitempty"`
	Occupation            *string  `json:"occupation,omitempty"`
	ProfilePhotoURL       *string  `json:"profile_photo_url,omitempty"`
	CreatedAt             string   `json:"created_at"`
}

// UpdateProfileRequest — payload for PUT /patient/profile
// All fields are optional; only non-nil fields are applied.
type UpdateProfileRequest struct {
	Email                 *string  `json:"email"`
	BloodType             *string  `json:"blood_type"`
	HeightCm              *float64 `json:"height_cm"`
	WeightKg              *float64 `json:"weight_kg"`
	Address               *string  `json:"address"`
	Division              *string  `json:"division"`
	District              *string  `json:"district"`
	Upazila               *string  `json:"upazila"`
	EmergencyContactName  *string  `json:"emergency_contact_name"`
	EmergencyContactPhone *string  `json:"emergency_contact_phone"`
	InsuranceID           *string  `json:"insurance_id"`
	Occupation            *string  `json:"occupation"`
}

// MedicalHistoryItem — single record in paginated history
type MedicalHistoryItem struct {
	HistoryID        string  `json:"history_id"`
	VisitDate        string  `json:"visit_date"`
	VisitType        string  `json:"visit_type"`
	ChiefComplaint   *string `json:"chief_complaint,omitempty"`
	DiagnosisICD10   *string `json:"diagnosis_icd10,omitempty"`
	DiagnosisDesc    *string `json:"diagnosis_desc,omitempty"`
	TreatmentPlan    *string `json:"treatment_plan,omitempty"`
	SurgeryPerformed bool    `json:"surgery_performed"`
	SurgeryDetails   *string `json:"surgery_details,omitempty"`
	DischargeSummary *string `json:"discharge_summary,omitempty"`
	FollowUpDate     *string `json:"follow_up_date,omitempty"`
	CreatedAt        string  `json:"created_at"`
}

// PaginatedHistoryResponse — returned for GET /patient/medical-history
type PaginatedHistoryResponse struct {
	Data       []MedicalHistoryItem `json:"data"`
	Page       int                  `json:"page"`
	Limit      int                  `json:"limit"`
	TotalCount int                  `json:"total_count"`
	TotalPages int                  `json:"total_pages"`
}

// PhysicianSearchResult — one physician in search results
type PhysicianSearchResult struct {
	PhysicianID       string   `json:"physician_id"`
	NhiID             string   `json:"nhi_id"`
	FullName          string   `json:"full_name"`
	Specialization    string   `json:"specialization"`
	SubSpecialization *string  `json:"sub_specialization,omitempty"`
	Qualifications    *string  `json:"qualifications,omitempty"`
	YearsExperience   int      `json:"years_experience"`
	ConsultationFee   *float64 `json:"consultation_fee,omitempty"`
	IsAvailable       bool     `json:"is_available"`
	HospitalName      *string  `json:"hospital_name,omitempty"`
	Division          *string  `json:"division,omitempty"`
	LanguagesSpoken   *string  `json:"languages_spoken,omitempty"`
}

// PhysicianSearchResponse — paginated physician search results
type PhysicianSearchResponse struct {
	Data       []PhysicianSearchResult `json:"data"`
	Page       int                     `json:"page"`
	Limit      int                     `json:"limit"`
	TotalCount int                     `json:"total_count"`
	TotalPages int                     `json:"total_pages"`
}

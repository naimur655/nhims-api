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

package auth

// RegisterRequest — patient self registration
type RegisterRequest struct {
	FullName        string  `json:"full_name"         validate:"required,min=2,max=200"`
	DateOfBirth     string  `json:"date_of_birth"     validate:"required"`           // YYYY-MM-DD
	Gender          string  `json:"gender"            validate:"required,oneof=male female other"`
	Phone           string  `json:"phone"             validate:"required,min=11,max=15"`
	Email           *string `json:"email"`
	Password        string  `json:"password"          validate:"required,min=8"`

	// Exactly one required for patient
	NidNumber       *string `json:"nid_number"`        // 10 or 17 digits
	BirthCertNumber *string `json:"birth_cert_number"` // 17 digits
	PassportNumber  *string `json:"passport_number"`   // A/B + 7 digits
}

// LoginRequest — all roles
type LoginRequest struct {
	Phone    string `json:"phone"    validate:"required"`
	Password string `json:"password" validate:"required"`
	Role     string `json:"role"     validate:"required"`
}

// LoginResponse — returned after successful login
type LoginResponse struct {
	Token    string `json:"token"`
	UserID   string `json:"user_id"`
	NhiID    string `json:"nhi_id"`
	FullName string `json:"full_name"`
	Role     string `json:"role"`
}

// RegisterResponse — returned after patient registration
type RegisterResponse struct {
	UserID   string `json:"user_id"`
	NhiID    string `json:"nhi_id"`
	FullName string `json:"full_name"`
	IdType   string `json:"id_type"`
	Message  string `json:"message"`
}

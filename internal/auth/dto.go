package auth

// RegisterRequest — patient self registration
type RegisterRequest struct {
	FullName        string  `json:"full_name"         validate:"required,min=2,max=200"`
	DateOfBirth     string  `json:"date_of_birth"     validate:"required"`
	Gender          string  `json:"gender"            validate:"required,oneof=male female other"`
	Phone           string  `json:"phone"             validate:"required,min=11,max=15"`
	Email           *string `json:"email"`
	Password        string  `json:"password"          validate:"required,min=8"`
	NidNumber       *string `json:"nid_number"`
	BirthCertNumber *string `json:"birth_cert_number"`
	PassportNumber  *string `json:"passport_number"`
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

// OTPSendRequest — send OTP to phone
type OTPSendRequest struct {
	Phone string `json:"phone" validate:"required"`
}

// OTPVerifyRequest — verify OTP
type OTPVerifyRequest struct {
	Phone string `json:"phone" validate:"required"`
	OTP   string `json:"otp"   validate:"required,len=6"`
}

// OTPVerifyResponse — returned after successful OTP verification
type OTPVerifyResponse struct {
	ResetToken string `json:"reset_token"`
	Message    string `json:"message"`
}

// PasswordResetRequest — reset password using reset token (unauthenticated flow)
type PasswordResetRequest struct {
	ResetToken  string `json:"reset_token"  validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=8"`
}

// NHIRetrieveRequest — retrieve NHI-ID using reset token
type NHIRetrieveRequest struct {
	ResetToken string `json:"reset_token" validate:"required"`
}

// NHIRetrieveResponse — returned after successful NHI-ID retrieval
type NHIRetrieveResponse struct {
	NhiID    string `json:"nhi_id"`
	FullName string `json:"full_name"`
	Message  string `json:"message"`
}

// PasswordChangeRequest — change password for an authenticated user
type PasswordChangeRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password"     validate:"required,min=8"`
}

// MFASetupResponse — returned after MFA setup
type MFASetupResponse struct {
	Secret  string `json:"secret"`
	QRCode  string `json:"qr_code_url"`
	Message string `json:"message"`
}

// MFAVerifyRequest — verify TOTP code to enable MFA
type MFAVerifyRequest struct {
	Code string `json:"code" validate:"required,len=6"`
}

// MFALoginRequest — login with MFA code
type MFALoginRequest struct {
	Phone    string `json:"phone"    validate:"required"`
	Password string `json:"password" validate:"required"`
	Role     string `json:"role"     validate:"required"`
	MFACode  string `json:"mfa_code"`
}

// ProfileResponse — returned for GET /auth/me
type ProfileResponse struct {
	UserID      string  `json:"user_id"`
	NhiID       string  `json:"nhi_id"`
	FullName    string  `json:"full_name"`
	DateOfBirth string  `json:"date_of_birth"`
	Gender      string  `json:"gender"`
	Phone       string  `json:"phone"`
	Email       *string `json:"email,omitempty"`
	Role        string  `json:"role"`
	Status      string  `json:"status"`
	MfaEnabled  bool    `json:"mfa_enabled"`
	IdType      *string `json:"id_type,omitempty"`
	CreatedAt   string  `json:"created_at"`
}

// RefreshResponse — returned after token refresh
type RefreshResponse struct {
	Token   string `json:"token"`
	Message string `json:"message"`
}

// AccountStatusResponse — returns the account status info
type AccountStatusResponse struct {
	NhiID     string `json:"nhi_id"`
	FullName  string `json:"full_name"`
	Role      string `json:"role"`
	Status    string `json:"status"`
	UpdatedAt string `json:"updated_at"`
}

// AccountStatusUpdateRequest — payload to update account status
type AccountStatusUpdateRequest struct {
	NhiID  string `json:"nhi_id" validate:"required"`
	Status string `json:"status" validate:"required,oneof=active suspended inactive"`
}

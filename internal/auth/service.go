package auth

import (
	"errors"
	"fmt"
	"math/rand"
	jwtpkg "nhims/pkg/jwt"
	"regexp"
	"strings"
	"time"

	"nhims/internal/models"
	"nhims/pkg/password"

	"github.com/google/uuid"
	mssql "github.com/microsoft/go-mssqldb"
	"github.com/pquerna/otp/totp"
	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func (s *Service) RegisterPatient(req RegisterRequest) (*RegisterResponse, error) {

	// 1. Detect identity type
	idCount := 0
	idType := ""
	if req.NidNumber != nil && *req.NidNumber != "" {
		idCount++
		idType = "nid"
	}
	if req.BirthCertNumber != nil && *req.BirthCertNumber != "" {
		idCount++
		idType = "birth_certificate"
	}
	if req.PassportNumber != nil && *req.PassportNumber != "" {
		idCount++
		idType = "passport"
	}

	if idCount == 0 {
		return nil, errors.New("identity document required")
	}
	if idCount > 1 {
		return nil, errors.New("provide only one identity document")
	}

	// 2. Validate format
	if err := validateIdentityDoc(idType, req); err != nil {
		return nil, err
	}

	// 3. Duplicate checks
	var count int64
	s.db.Model(&models.User{}).Where("phone = ?", req.Phone).Count(&count)
	if count > 0 {
		return nil, errors.New("phone number already registered")
	}
	if err := s.checkDuplicateID(idType, req); err != nil {
		return nil, err
	}

	//4. Parse DOB
	dob, err := time.Parse("2006-01-02", req.DateOfBirth)
	if err != nil {
		return nil, errors.New("invalid date_of_birth — use YYYY-MM-DD")
	}

	//  5. Hash password
	hashedPwd, err := password.Hash(req.Password)
	if err != nil {
		return nil, errors.New("failed to process password")
	}

	//  6. Generate NHI-ID
	nhiID := generateNHIID()

	//  7. Nullable fields
	var nidNum, bcNum, ppNum, emailStr *string
	if req.NidNumber != nil && *req.NidNumber != "" {
		nidNum = req.NidNumber
	}
	if req.BirthCertNumber != nil && *req.BirthCertNumber != "" {
		bcNum = req.BirthCertNumber
	}
	if req.PassportNumber != nil && *req.PassportNumber != "" {
		ppNum = req.PassportNumber
	}
	if req.Email != nil && *req.Email != "" {
		emailStr = req.Email
	}

	// 8. INSERT
	sqlDB, _ := s.db.DB()
	_, err = sqlDB.Exec(`
		INSERT INTO users (
			nhi_id, full_name, date_of_birth, gender,
			phone, email, password_hash,
			role, status, mfa_enabled,
			nid_number, birth_cert_number, passport_number, id_type,
			created_at, updated_at
		)
		VALUES (
			@p1, @p2, @p3, @p4,
			@p5, @p6, @p7,
			'patient', 'active', 0,
			@p8, @p9, @p10, @p11,
			GETDATE(), GETDATE()
		)`,
		nhiID, req.FullName, dob, req.Gender,
		req.Phone, emailStr, hashedPwd,
		nidNum, bcNum, ppNum, idType,
	)
	if err != nil {
		return nil, fmt.Errorf("registration failed: %v", err)
	}

	// 9. Fetch user_id using mssql.UniqueIdentifier — correct type for UNIQUEIDENTIFIER
	var uid mssql.UniqueIdentifier
	err = sqlDB.QueryRow(
		"SELECT user_id FROM users WHERE nhi_id = @p1", nhiID,
	).Scan(&uid)

	userID := nhiID // fallback
	if err == nil {
		userID = uid.String()
	}

	return &RegisterResponse{
		UserID:   userID,
		NhiID:    nhiID,
		FullName: req.FullName,
		IdType:   idType,
		Message:  "registration successful — welcome to NHIMS",
	}, nil
}

// Login — all roles
func (s *Service) Login(req LoginRequest) (*models.User, error) {
	var user models.User
	err := s.db.Where("phone = ? AND role = ? AND status = 'active'", req.Phone, req.Role).
		First(&user).Error
	if err != nil {
		return nil, errors.New("invalid credentials or account not active")
	}
	if !password.Check(req.Password, user.PasswordHash) {
		return nil, errors.New("invalid credentials")
	}
	return &user, nil
}

// Helpers

func validateIdentityDoc(idType string, req RegisterRequest) error {
	switch idType {
	case "nid":
		nid := strings.TrimSpace(*req.NidNumber)
		matched, _ := regexp.MatchString(`^\d{10}$|^\d{17}$`, nid)
		if !matched {
			return errors.New("invalid NID — must be 10 or 17 digits")
		}
	case "birth_certificate":
		bc := strings.TrimSpace(*req.BirthCertNumber)
		matched, _ := regexp.MatchString(`^\d{17}$`, bc)
		if !matched {
			return errors.New("invalid birth certificate — must be 17 digits")
		}
	case "passport":
		pp := strings.TrimSpace(*req.PassportNumber)
		matched, _ := regexp.MatchString(`^[ABab]\d{7}$`, pp)
		if !matched {
			return errors.New("invalid passport — must start with A or B followed by 7 digits")
		}
	}
	return nil
}

func (s *Service) checkDuplicateID(idType string, req RegisterRequest) error {
	var count int64
	switch idType {
	case "nid":
		s.db.Model(&models.User{}).Where("nid_number = ?", *req.NidNumber).Count(&count)
		if count > 0 {
			return errors.New("NID already registered")
		}
	case "birth_certificate":
		s.db.Model(&models.User{}).Where("birth_cert_number = ?", *req.BirthCertNumber).Count(&count)
		if count > 0 {
			return errors.New("birth certificate number already registered")
		}
	case "passport":
		s.db.Model(&models.User{}).Where("passport_number = ?", *req.PassportNumber).Count(&count)
		if count > 0 {
			return errors.New("passport number already registered")
		}
	}
	return nil
}

func generateNHIID() string {
	const letters = "ABCDEFGHJKLMNPQRSTUVWXYZ0123456789"
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	b := make([]byte, 10)
	for i := range b {
		b[i] = letters[r.Intn(len(letters))]
	}
	return fmt.Sprintf("NHI-BD-%s", string(b))
}

// PhoneExists checks if a phone number is registered
func (s *Service) PhoneExists(phone string) bool {
	var count int64
	s.db.Model(&models.User{}).Where("phone = ?", phone).Count(&count)
	return count > 0
}

// ResetPassword updates the password for the user with the given phone
func (s *Service) ResetPassword(phone, newPassword string) error {
	hashed, err := password.Hash(newPassword)
	if err != nil {
		return errors.New("failed to process password")
	}
	result := s.db.Model(&models.User{}).
		Where("phone = ?", phone).
		Update("password_hash", hashed)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("user not found")
	}
	return nil
}

func (s *Service) ChangePassword(nhiID, currentPassword, newPassword string) error {
	var user models.User

	// Look up by nhi_id — no UUID byte-order issue
	sqlDB, _ := s.db.DB()
	row := sqlDB.QueryRow("SELECT user_id, nhi_id, full_name, password_hash, role, status FROM users WHERE nhi_id = @p1", nhiID)

	var userIDBytes mssql.UniqueIdentifier
	err := row.Scan(&userIDBytes, &user.NhiID, &user.FullName, &user.PasswordHash, &user.Role, &user.Status)
	if err != nil {
		return errors.New("user not found")
	}

	if !password.Check(currentPassword, user.PasswordHash) {
		return errors.New("current password is incorrect")
	}
	if currentPassword == newPassword {
		return errors.New("new password must differ from current password")
	}

	hashed, err := password.Hash(newPassword)
	if err != nil {
		return errors.New("failed to process password")
	}

	_, err = sqlDB.Exec(
		"UPDATE users SET password_hash = @p1, updated_at = GETDATE() WHERE nhi_id = @p2",
		hashed, nhiID,
	)
	return err
}

// GetNHIByPhone returns NHI-ID and full name for a given phone
func (s *Service) GetNHIByPhone(phone string) (string, string, error) {
	var user models.User
	err := s.db.Where("phone = ?", phone).First(&user).Error
	if err != nil {
		return "", "", errors.New("user not found")
	}
	return user.NhiID, user.FullName, nil
}

// SetupMFA — generates TOTP secret for a user
func (s *Service) SetupMFA(nhiID string) (*MFASetupResponse, error) {
	// Check user exists
	var user models.User
	sqlDB, _ := s.db.DB()
	row := sqlDB.QueryRow("SELECT nhi_id, full_name, mfa_enabled FROM users WHERE nhi_id = @p1", nhiID)
	err := row.Scan(&user.NhiID, &user.FullName, &user.MfaEnabled)
	if err != nil {
		return nil, errors.New("user not found")
	}

	if user.MfaEnabled {
		return nil, errors.New("MFA is already enabled for this account")
	}

	// Generate TOTP secret
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "NHIMS",
		AccountName: user.NhiID,
	})
	if err != nil {
		return nil, errors.New("failed to generate MFA secret")
	}

	// Save secret to DB (not enabled yet — enabled after verification)
	_, err = sqlDB.Exec(
		"UPDATE users SET mfa_secret = @p1, updated_at = GETDATE() WHERE nhi_id = @p2",
		key.Secret(), nhiID,
	)
	if err != nil {
		return nil, errors.New("failed to save MFA secret")
	}

	return &MFASetupResponse{
		Secret:  key.Secret(),
		QRCode:  key.URL(),
		Message: "scan QR code with authenticator app then verify with POST /auth/mfa/verify",
	}, nil
}

// VerifyAndEnableMFA — verifies TOTP code and enables MFA
func (s *Service) VerifyAndEnableMFA(nhiID, code string) error {
	sqlDB, _ := s.db.DB()

	var secret string
	var mfaEnabled bool
	row := sqlDB.QueryRow(
		"SELECT mfa_secret, mfa_enabled FROM users WHERE nhi_id = @p1", nhiID,
	)
	if err := row.Scan(&secret, &mfaEnabled); err != nil {
		return errors.New("user not found")
	}

	if mfaEnabled {
		return errors.New("MFA already enabled")
	}
	if secret == "" {
		return errors.New("MFA not set up — call POST /auth/mfa/setup first")
	}

	// Validate TOTP code
	if !totp.Validate(code, secret) {
		return errors.New("invalid MFA code")
	}

	// Enable MFA
	_, err := sqlDB.Exec(
		"UPDATE users SET mfa_enabled = 1, updated_at = GETDATE() WHERE nhi_id = @p1", nhiID,
	)
	return err
}

// DisableMFA — disables MFA for a user
func (s *Service) DisableMFA(nhiID, code string) error {
	sqlDB, _ := s.db.DB()

	var secret string
	var mfaEnabled bool
	row := sqlDB.QueryRow(
		"SELECT mfa_secret, mfa_enabled FROM users WHERE nhi_id = @p1", nhiID,
	)
	if err := row.Scan(&secret, &mfaEnabled); err != nil {
		return errors.New("user not found")
	}

	if !mfaEnabled {
		return errors.New("MFA is not enabled")
	}

	// Validate TOTP code before disabling
	if !totp.Validate(code, secret) {
		return errors.New("invalid MFA code")
	}

	_, err := sqlDB.Exec(
		"UPDATE users SET mfa_enabled = 0, mfa_secret = NULL, updated_at = GETDATE() WHERE nhi_id = @p1", nhiID,
	)
	return err
}

// ValidateMFACode — used during login if MFA is enabled
func (s *Service) ValidateMFACode(nhiID, code string) error {
	sqlDB, _ := s.db.DB()

	var secret string
	row := sqlDB.QueryRow(
		"SELECT mfa_secret FROM users WHERE nhi_id = @p1 AND mfa_enabled = 1", nhiID,
	)
	if err := row.Scan(&secret); err != nil {
		return errors.New("MFA not enabled for this account")
	}

	if !totp.Validate(code, secret) {
		return errors.New("invalid MFA code")
	}
	return nil
}

// GetProfile — returns profile for any role using nhi_id
func (s *Service) GetProfile(nhiID string) (*ProfileResponse, error) {
	sqlDB, _ := s.db.DB()

	var u models.User
	row := sqlDB.QueryRow(`
		SELECT 
			nhi_id, full_name, date_of_birth, gender,
			phone, email, role, status,
			mfa_enabled, id_type, created_at
		FROM users 
		WHERE nhi_id = @p1 AND status = 'active'
	`, nhiID)

	err := row.Scan(
		&u.NhiID, &u.FullName, &u.DateOfBirth, &u.Gender,
		&u.Phone, &u.Email, &u.Role, &u.Status,
		&u.MfaEnabled, &u.IdType, &u.CreatedAt,
	)
	if err != nil {
		return nil, errors.New("user not found")
	}

	return &ProfileResponse{
		NhiID:       u.NhiID,
		FullName:    u.FullName,
		DateOfBirth: u.DateOfBirth.Format("2006-01-02"),
		Gender:      u.Gender,
		Phone:       u.Phone,
		Email:       u.Email,
		Role:        u.Role,
		Status:      u.Status,
		MfaEnabled:  u.MfaEnabled,
		IdType:      u.IdType,
		CreatedAt:   u.CreatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

// RefreshToken — generates a new JWT token for the user
func (s *Service) RefreshToken(nhiID, role string) (string, error) {
	sqlDB, _ := s.db.DB()

	// Verify user still active
	var status string
	var uid mssql.UniqueIdentifier
	row := sqlDB.QueryRow(`
		SELECT user_id, status FROM users 
		WHERE nhi_id = @p1
	`, nhiID)
	if err := row.Scan(&uid, &status); err != nil {
		return "", errors.New("user not found")
	}
	if status != "active" {
		return "", errors.New("account is not active")
	}

	// Generate new token.
	// Copy bytes directly from mssql.UniqueIdentifier into uuid.UUID — this
	// preserves the MSSQL mixed-endian byte order, which is exactly what GORM
	// produces when it scans user.UserID. Using uid.String()+uuid.Parse() would
	// swap bytes to RFC 4122 order and produce a different UUID string, breaking
	// the Redis session key match between login and refresh.
	var uuidVal uuid.UUID
	copy(uuidVal[:], uid[:])
	token, err := jwtpkg.Generate(uuidVal, nhiID, role)
	if err != nil {
		return "", errors.New("failed to generate token")
	}
	return token, nil
}

// GetAccountStatus — returns the caller's own account status.
func (s *Service) GetAccountStatus(nhiID string) (*AccountStatusResponse, error) {
	sqlDB, _ := s.db.DB()

	var res AccountStatusResponse
	row := sqlDB.QueryRow(`
		SELECT nhi_id, full_name, role, status, updated_at
		FROM users
		WHERE nhi_id = @p1
	`, nhiID)
	var updatedAt time.Time
	if err := row.Scan(&res.NhiID, &res.FullName, &res.Role, &res.Status, &updatedAt); err != nil {
		return nil, errors.New("user not found")
	}
	res.UpdatedAt = updatedAt.Format("2006-01-02 15:04:05")
	return &res, nil
}

// UpdateAccountStatus — ministry/admin sets any user's status.
// requesterNhiID is the caller (used for self-update guard).
func (s *Service) UpdateAccountStatus(req AccountStatusUpdateRequest, requesterNhiID string) error {
	if req.NhiID == requesterNhiID {
		return errors.New("cannot change your own account status")
	}

	sqlDB, _ := s.db.DB()

	// Verify target user exists
	var count int64
	s.db.Model(&models.User{}).Where("nhi_id = ?", req.NhiID).Count(&count)
	if count == 0 {
		return errors.New("target user not found")
	}

	_, err := sqlDB.Exec(`
		UPDATE users
		SET status = @p1, updated_at = GETDATE()
		WHERE nhi_id = @p2
	`, req.Status, req.NhiID)
	return err
}

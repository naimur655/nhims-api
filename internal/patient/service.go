package patient

import (
	"errors"
	"time"

	"nhims/internal/models"

	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// GetProfile returns the combined user + patient_profile for a given nhi_id.
func (s *Service) GetProfile(nhiID string) (*PatientProfileResponse, error) {
	sqlDB, _ := s.db.DB()

	// Pull core user fields
	var u models.User
	row := sqlDB.QueryRow(`
		SELECT nhi_id, full_name, date_of_birth, gender, phone, email, created_at
		FROM users
		WHERE nhi_id = @p1 AND role = 'patient' AND status = 'active'
	`, nhiID)
	var createdAt time.Time
	if err := row.Scan(
		&u.NhiID, &u.FullName, &u.DateOfBirth, &u.Gender,
		&u.Phone, &u.Email, &createdAt,
	); err != nil {
		return nil, errors.New("patient not found")
	}

	res := &PatientProfileResponse{
		NhiID:       u.NhiID,
		FullName:    u.FullName,
		DateOfBirth: u.DateOfBirth.Format("2006-01-02"),
		Gender:      u.Gender,
		Phone:       u.Phone,
		Email:       u.Email,
		CreatedAt:   createdAt.Format("2006-01-02 15:04:05"),
	}

	// Pull extended patient_profile (may not exist yet — that's OK)
	var p models.PatientProfile
	pRow := sqlDB.QueryRow(`
		SELECT
			blood_type, height_cm, weight_kg, address,
			division, district, upazila,
			emergency_contact_name, emergency_contact_phone,
			insurance_id, occupation
		FROM patient_profiles
		WHERE user_id = (SELECT user_id FROM users WHERE nhi_id = @p1)
	`, nhiID)
	err := pRow.Scan(
		&p.BloodType, &p.HeightCm, &p.WeightKg, &p.Address,
		&p.Division, &p.District, &p.Upazila,
		&p.EmergencyContactName, &p.EmergencyContactPhone,
		&p.InsuranceID, &p.Occupation,
	)
	if err == nil {
		// Profile row exists — populate extended fields
		res.BloodType = p.BloodType
		res.HeightCm = p.HeightCm
		res.WeightKg = p.WeightKg
		res.Address = p.Address
		res.Division = p.Division
		res.District = p.District
		res.Upazila = p.Upazila
		res.EmergencyContactName = p.EmergencyContactName
		res.EmergencyContactPhone = p.EmergencyContactPhone
		res.InsuranceID = p.InsuranceID
		res.Occupation = p.Occupation
	}
	// If no profile row yet, extended fields are just nil — that's fine.

	return res, nil
}

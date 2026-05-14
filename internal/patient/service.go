package patient

import (
	"errors"
	"fmt"
	"math"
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

// UpdateProfile upserts patient_profiles and optionally updates email on users.
func (s *Service) UpdateProfile(nhiID string, req UpdateProfileRequest) error {
	sqlDB, _ := s.db.DB()

	// 1. Optionally update email on users table
	if req.Email != nil {
		_, err := sqlDB.Exec(
			"UPDATE users SET email = @p1, updated_at = GETDATE() WHERE nhi_id = @p2",
			*req.Email, nhiID,
		)
		if err != nil {
			return err
		}
	}

	// 2. Check if a patient_profile row already exists
	var count int
	row := sqlDB.QueryRow(
		"SELECT COUNT(1) FROM patient_profiles WHERE user_id = (SELECT user_id FROM users WHERE nhi_id = @p1)",
		nhiID,
	)
	if err := row.Scan(&count); err != nil {
		return err
	}

	if count == 0 {
		// INSERT — create a new profile row
		_, err := sqlDB.Exec(`
			INSERT INTO patient_profiles (
				user_id,
				blood_type, height_cm, weight_kg, address,
				division, district, upazila,
				emergency_contact_name, emergency_contact_phone,
				insurance_id, occupation,
				created_at, updated_at
			) VALUES (
				(SELECT user_id FROM users WHERE nhi_id = @p1),
				@p2, @p3, @p4, @p5,
				@p6, @p7, @p8,
				@p9, @p10,
				@p11, @p12,
				GETDATE(), GETDATE()
			)`,
			nhiID,
			req.BloodType, req.HeightCm, req.WeightKg, req.Address,
			req.Division, req.District, req.Upazila,
			req.EmergencyContactName, req.EmergencyContactPhone,
			req.InsuranceID, req.Occupation,
		)
		return err
	}

	// UPDATE — only touch non-nil fields
	_, err := sqlDB.Exec(`
		UPDATE patient_profiles SET
			blood_type                = COALESCE(@p2, blood_type),
			height_cm                 = COALESCE(@p3, height_cm),
			weight_kg                 = COALESCE(@p4, weight_kg),
			address                   = COALESCE(@p5, address),
			division                  = COALESCE(@p6, division),
			district                  = COALESCE(@p7, district),
			upazila                   = COALESCE(@p8, upazila),
			emergency_contact_name    = COALESCE(@p9,  emergency_contact_name),
			emergency_contact_phone   = COALESCE(@p10, emergency_contact_phone),
			insurance_id              = COALESCE(@p11, insurance_id),
			occupation                = COALESCE(@p12, occupation),
			updated_at                = GETDATE()
		WHERE user_id = (SELECT user_id FROM users WHERE nhi_id = @p1)`,
		nhiID,
		req.BloodType, req.HeightCm, req.WeightKg, req.Address,
		req.Division, req.District, req.Upazila,
		req.EmergencyContactName, req.EmergencyContactPhone,
		req.InsuranceID, req.Occupation,
	)
	return err
}

// GetMedicalHistory returns paginated medical history for a patient.
func (s *Service) GetMedicalHistory(nhiID string, page, limit int) (*PaginatedHistoryResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	sqlDB, _ := s.db.DB()

	// Get total count
	var total int
	countRow := sqlDB.QueryRow(`
		SELECT COUNT(1) FROM medical_history
		WHERE patient_id = (SELECT user_id FROM users WHERE nhi_id = @p1)
	`, nhiID)
	if err := countRow.Scan(&total); err != nil {
		return nil, err
	}

	// Fetch page
	rows, err := sqlDB.Query(fmt.Sprintf(`
		SELECT
			history_id, visit_date, visit_type,
			chief_complaint, diagnosis_icd10, diagnosis_desc,
			treatment_plan, surgery_performed, surgery_details,
			discharge_summary, follow_up_date, created_at
		FROM medical_history
		WHERE patient_id = (SELECT user_id FROM users WHERE nhi_id = @p1)
		ORDER BY visit_date DESC
		OFFSET %d ROWS FETCH NEXT %d ROWS ONLY
	`, offset, limit), nhiID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []MedicalHistoryItem
	for rows.Next() {
		var h models.MedicalHistory
		var visitDate, createdAt time.Time
		var followUp *time.Time

		if err := rows.Scan(
			&h.HistoryID, &visitDate, &h.VisitType,
			&h.ChiefComplaint, &h.DiagnosisICD10, &h.DiagnosisDesc,
			&h.TreatmentPlan, &h.SurgeryPerformed, &h.SurgeryDetails,
			&h.DischargeSummary, &followUp, &createdAt,
		); err != nil {
			return nil, err
		}

		item := MedicalHistoryItem{
			HistoryID:        h.HistoryID.String(),
			VisitDate:        visitDate.Format("2006-01-02"),
			VisitType:        h.VisitType,
			ChiefComplaint:   h.ChiefComplaint,
			DiagnosisICD10:   h.DiagnosisICD10,
			DiagnosisDesc:    h.DiagnosisDesc,
			TreatmentPlan:    h.TreatmentPlan,
			SurgeryPerformed: h.SurgeryPerformed,
			SurgeryDetails:   h.SurgeryDetails,
			DischargeSummary: h.DischargeSummary,
			CreatedAt:        createdAt.Format("2006-01-02 15:04:05"),
		}
		if followUp != nil {
			s := followUp.Format("2006-01-02")
			item.FollowUpDate = &s
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	if len(items) == 0 {
		items = []MedicalHistoryItem{}
	}

	return &PaginatedHistoryResponse{
		Data:       items,
		Page:       page,
		Limit:      limit,
		TotalCount: total,
		TotalPages: totalPages,
	}, nil
}

// SearchPhysicians searches physician_profiles filtered by specialization and/or division.
func (s *Service) SearchPhysicians(specialization, division string, page, limit int) (*PhysicianSearchResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	sqlDB, _ := s.db.DB()

	// Build dynamic WHERE clause
	where := "WHERE pp.is_available = 1"
	args := []interface{}{}
	paramIdx := 1

	if specialization != "" {
		where += fmt.Sprintf(" AND pp.specialization LIKE @p%d", paramIdx)
		args = append(args, "%"+specialization+"%")
		paramIdx++
	}
	if division != "" {
		where += fmt.Sprintf(" AND h.division LIKE @p%d", paramIdx)
		args = append(args, "%"+division+"%")
		paramIdx++
	}

	// Total count
	countSQL := fmt.Sprintf(`
		SELECT COUNT(1)
		FROM physician_profiles pp
		LEFT JOIN hospitals h ON h.hospital_id = pp.hospital_affiliation
		%s
	`, where)
	var total int
	if err := sqlDB.QueryRow(countSQL, args...).Scan(&total); err != nil {
		return nil, err
	}

	// Fetch page
	querySQL := fmt.Sprintf(`
		SELECT
			pp.physician_id, u.nhi_id, u.full_name,
			pp.specialization, pp.sub_specialization, pp.qualifications,
			pp.years_experience, pp.consultation_fee, pp.is_available,
			h.name AS hospital_name, h.division,
			pp.languages_spoken
		FROM physician_profiles pp
		JOIN users u ON u.user_id = pp.user_id
		LEFT JOIN hospitals h ON h.hospital_id = pp.hospital_affiliation
		%s
		ORDER BY pp.years_experience DESC
		OFFSET %d ROWS FETCH NEXT %d ROWS ONLY
	`, where, offset, limit)

	rows, err := sqlDB.Query(querySQL, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []PhysicianSearchResult
	for rows.Next() {
		var r PhysicianSearchResult
		var physicianIDBytes [16]byte
		var isAvailable bool

		if err := rows.Scan(
			&physicianIDBytes, &r.NhiID, &r.FullName,
			&r.Specialization, &r.SubSpecialization, &r.Qualifications,
			&r.YearsExperience, &r.ConsultationFee, &isAvailable,
			&r.HospitalName, &r.Division,
			&r.LanguagesSpoken,
		); err != nil {
			return nil, err
		}
		r.IsAvailable = isAvailable
		r.PhysicianID = fmt.Sprintf("%x-%x-%x-%x-%x",
			physicianIDBytes[0:4], physicianIDBytes[4:6],
			physicianIDBytes[6:8], physicianIDBytes[8:10],
			physicianIDBytes[10:16])
		items = append(items, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	if len(items) == 0 {
		items = []PhysicianSearchResult{}
	}

	return &PhysicianSearchResponse{
		Data:       items,
		Page:       page,
		Limit:      limit,
		TotalCount: total,
		TotalPages: totalPages,
	}, nil
}

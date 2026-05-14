package models

import (
	"time"

	"github.com/google/uuid"
)

// PhysicianProfile maps to the physician_profiles table.
type PhysicianProfile struct {
	PhysicianID         uuid.UUID  `gorm:"type:uniqueidentifier;column:physician_id;primaryKey" json:"physician_id"`
	UserID              uuid.UUID  `gorm:"type:uniqueidentifier;column:user_id;not null" json:"user_id"`
	BmdcRegNo           string     `gorm:"column:bmdc_reg_no;size:50;not null" json:"bmdc_reg_no"`
	Specialization      string     `gorm:"column:specialization;size:400;not null" json:"specialization"`
	SubSpecialization   *string    `gorm:"column:sub_specialization;size:400" json:"sub_specialization,omitempty"`
	Qualifications      *string    `gorm:"column:qualifications" json:"qualifications,omitempty"`
	YearsExperience     int16      `gorm:"column:years_experience;not null" json:"years_experience"`
	ConsultationFee     *float64   `gorm:"column:consultation_fee" json:"consultation_fee,omitempty"`
	HospitalAffiliation *uuid.UUID `gorm:"type:uniqueidentifier;column:hospital_affiliation" json:"hospital_affiliation,omitempty"`
	IsAvailable         bool       `gorm:"column:is_available;not null" json:"is_available"`
	Bio                 *string    `gorm:"column:bio" json:"bio,omitempty"`
	LanguagesSpoken     *string    `gorm:"column:languages_spoken" json:"languages_spoken,omitempty"`
	CreatedAt           time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt           time.Time  `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (PhysicianProfile) TableName() string {
	return "physician_profiles"
}

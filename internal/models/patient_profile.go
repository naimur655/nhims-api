package models

import (
	"time"

	"github.com/google/uuid"
)

// PatientProfile holds extended health information for a patient user.
// It has a 1-to-1 relationship with users (user_id FK).
// Column names match the existing patient_profiles table in SQL Server.
type PatientProfile struct {
	ProfileID            uuid.UUID  `gorm:"type:uniqueidentifier;column:profile_id;primaryKey" json:"profile_id"`
	UserID               uuid.UUID  `gorm:"type:uniqueidentifier;column:user_id;not null;uniqueIndex" json:"user_id"`
	BloodType            *string    `gorm:"column:blood_type;size:10" json:"blood_type,omitempty"`
	HeightCm             *float64   `gorm:"column:height_cm" json:"height_cm,omitempty"`
	WeightKg             *float64   `gorm:"column:weight_kg" json:"weight_kg,omitempty"`
	Address              *string    `gorm:"column:address" json:"address,omitempty"`
	Division             *string    `gorm:"column:division;size:200" json:"division,omitempty"`
	District             *string    `gorm:"column:district;size:200" json:"district,omitempty"`
	Upazila              *string    `gorm:"column:upazila;size:200" json:"upazila,omitempty"`
	EmergencyContactName *string    `gorm:"column:emergency_contact_name;size:400" json:"emergency_contact_name,omitempty"`
	EmergencyContactPhone *string   `gorm:"column:emergency_contact_phone;size:20" json:"emergency_contact_phone,omitempty"`
	InsuranceID          *string    `gorm:"column:insurance_id;size:100" json:"insurance_id,omitempty"`
	Occupation           *string    `gorm:"column:occupation;size:400" json:"occupation,omitempty"`
	CreatedAt            time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt            time.Time  `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`

	// Association
	User User `gorm:"foreignKey:UserID;references:UserID" json:"-"`
}

func (PatientProfile) TableName() string {
	return "patient_profiles"
}

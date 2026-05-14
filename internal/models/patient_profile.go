package models

import (
	"time"

	"github.com/google/uuid"
)

// PatientProfile holds extended health information for a patient user.
// It has a 1-to-1 relationship with users (user_id FK).
type PatientProfile struct {
	ProfileID       uuid.UUID  `gorm:"type:uniqueidentifier;column:profile_id;primaryKey;default:newid()" json:"profile_id"`
	UserID          uuid.UUID  `gorm:"type:uniqueidentifier;column:user_id;not null;uniqueIndex" json:"user_id"`
	NhiID           string     `gorm:"column:nhi_id;not null" json:"nhi_id"`
	BloodGroup      *string    `gorm:"column:blood_group;size:5" json:"blood_group,omitempty"`
	Height          *float64   `gorm:"column:height" json:"height,omitempty"`          // cm
	Weight          *float64   `gorm:"column:weight" json:"weight,omitempty"`          // kg
	Occupation      *string    `gorm:"column:occupation;size:100" json:"occupation,omitempty"`
	MaritalStatus   *string    `gorm:"column:marital_status;size:20" json:"marital_status,omitempty"`
	EmergencyName   *string    `gorm:"column:emergency_contact_name;size:200" json:"emergency_contact_name,omitempty"`
	EmergencyPhone  *string    `gorm:"column:emergency_contact_phone;size:20" json:"emergency_contact_phone,omitempty"`
	EmergencyRel    *string    `gorm:"column:emergency_contact_relation;size:50" json:"emergency_contact_relation,omitempty"`
	Division        *string    `gorm:"column:division;size:50" json:"division,omitempty"`
	District        *string    `gorm:"column:district;size:50" json:"district,omitempty"`
	Upazila         *string    `gorm:"column:upazila;size:50" json:"upazila,omitempty"`
	AddressLine     *string    `gorm:"column:address_line;size:500" json:"address_line,omitempty"`
	ProfilePhotoURL *string    `gorm:"column:profile_photo_url;size:500" json:"profile_photo_url,omitempty"`
	CreatedAt       time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`

	// Associations
	User User `gorm:"foreignKey:UserID;references:UserID" json:"-"`
}

func (PatientProfile) TableName() string {
	return "patient_profiles"
}

package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	UserID          uuid.UUID `gorm:"type:uniqueidentifier;column:user_id;primaryKey" json:"user_id"`
	NhiID           string    `gorm:"column:nhi_id" json:"nhi_id"`
	FullName        string    `gorm:"column:full_name" json:"full_name"`
	DateOfBirth     time.Time `gorm:"column:date_of_birth" json:"date_of_birth"`
	Gender          string    `gorm:"column:gender" json:"gender"`
	Phone           string    `gorm:"column:phone" json:"phone"`
	Email           *string   `gorm:"column:email" json:"email,omitempty"`
	PasswordHash    string    `gorm:"column:password_hash" json:"-"`
	Role            string    `gorm:"column:role" json:"role"`
	Status          string    `gorm:"column:status" json:"status"`
	MfaEnabled      bool      `gorm:"column:mfa_enabled" json:"mfa_enabled"`
	MfaSecret       *string   `gorm:"column:mfa_secret" json:"-"`
	NidNumber       *string   `gorm:"column:nid_number" json:"nid_number,omitempty"`
	BirthCertNumber *string   `gorm:"column:birth_cert_number" json:"birth_cert_number,omitempty"`
	PassportNumber  *string   `gorm:"column:passport_number" json:"passport_number,omitempty"`
	IdType          *string   `gorm:"column:id_type" json:"id_type,omitempty"`
	CreatedAt       time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt       time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (User) TableName() string {
	return "users"
}

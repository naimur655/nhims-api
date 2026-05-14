package models

import (
	"time"

	"github.com/google/uuid"
)

// MedicalHistory maps to the medical_history table.
// patient_id is the FK to users.user_id.
type MedicalHistory struct {
	HistoryID        uuid.UUID  `gorm:"type:uniqueidentifier;column:history_id;primaryKey" json:"history_id"`
	PatientID        uuid.UUID  `gorm:"type:uniqueidentifier;column:patient_id;not null" json:"patient_id"`
	PhysicianID      *uuid.UUID `gorm:"type:uniqueidentifier;column:physician_id" json:"physician_id,omitempty"`
	HospitalID       *uuid.UUID `gorm:"type:uniqueidentifier;column:hospital_id" json:"hospital_id,omitempty"`
	AppointmentID    *uuid.UUID `gorm:"type:uniqueidentifier;column:appointment_id" json:"appointment_id,omitempty"`
	VisitDate        time.Time  `gorm:"column:visit_date" json:"visit_date"`
	VisitType        string     `gorm:"column:visit_type;size:20" json:"visit_type"`
	ChiefComplaint   *string    `gorm:"column:chief_complaint" json:"chief_complaint,omitempty"`
	DiagnosisICD10   *string    `gorm:"column:diagnosis_icd10;size:20" json:"diagnosis_icd10,omitempty"`
	DiagnosisDesc    *string    `gorm:"column:diagnosis_desc" json:"diagnosis_desc,omitempty"`
	TreatmentPlan    *string    `gorm:"column:treatment_plan" json:"treatment_plan,omitempty"`
	SurgeryPerformed bool       `gorm:"column:surgery_performed" json:"surgery_performed"`
	SurgeryDetails   *string    `gorm:"column:surgery_details" json:"surgery_details,omitempty"`
	DischargeSummary *string    `gorm:"column:discharge_summary" json:"discharge_summary,omitempty"`
	FollowUpDate     *time.Time `gorm:"column:follow_up_date" json:"follow_up_date,omitempty"`
	CreatedAt        time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (MedicalHistory) TableName() string {
	return "medical_history"
}

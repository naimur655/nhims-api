package models

import "time"

type AuditLog struct {
	LogID         string    `gorm:"column:log_id;primaryKey"  json:"log_id"`
	UserID        *string   `gorm:"column:user_id"            json:"user_id,omitempty"`
	Action        string    `gorm:"column:action"             json:"action"`
	TableAffected *string   `gorm:"column:table_affected"     json:"table_affected,omitempty"`
	RecordID      *string   `gorm:"column:record_id"          json:"record_id,omitempty"`
	OldValue      *string   `gorm:"column:old_value"          json:"old_value,omitempty"`
	NewValue      *string   `gorm:"column:new_value"          json:"new_value,omitempty"`
	IPAddress     *string   `gorm:"column:ip_address"         json:"ip_address,omitempty"`
	UserAgent     *string   `gorm:"column:user_agent"         json:"user_agent,omitempty"`
	Ts            time.Time `gorm:"column:ts"                 json:"ts"`
}

func (AuditLog) TableName() string { return "audit_logs" }

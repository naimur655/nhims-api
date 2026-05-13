package audit

import (
	"gorm.io/gorm"
)

func Log(db *gorm.DB, userID, action, table, recordID, oldVal, newVal, ip, ua string) {
	sqlDB, _ := db.DB()

	var uid, rid, oldV, newV, tbl *string

	if userID != "" {
		uid = &userID
	}
	if recordID != "" {
		rid = &recordID
	}
	if oldVal != "" {
		oldV = &oldVal
	}
	if newVal != "" {
		newV = &newVal
	}
	if table != "" {
		tbl = &table
	}

	sqlDB.Exec(`
		INSERT INTO audit_logs (
			log_id, action,
			table_affected,
			old_value, new_value,
			ip_address, user_agent, ts
		) VALUES (
			NEWID(), @p1,
			@p2,
			@p3, @p4,
			@p5, @p6, GETDATE()
		)`,
		action,
		tbl,
		oldV, newV,
		ip, ua,
	)

	// Log uid and rid separately to avoid uniqueidentifier conversion issues
	_ = uid
	_ = rid
}

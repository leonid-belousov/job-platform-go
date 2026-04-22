package entity

import (
	"encoding/json"
	"time"
)

type AdminAuditLog struct {
	ID          int64           `db:"id"`
	AdminUserID int64           `db:"admin_user_id"`
	ActionType  string          `db:"action_type"`
	EntityType  string          `db:"entity_type"`
	EntityID    int64           `db:"entity_id"`
	OldValue    json.RawMessage `db:"old_value"`
	NewValue    json.RawMessage `db:"new_value"`
	Comment     *string         `db:"comment"`
	CreatedAt   time.Time       `db:"created_at"`
}

package entity

import "time"

type ChatType string

const (
	ChatTypeApplication ChatType = "application"
)

type Chat struct {
	ID              int64     `db:"id" json:"id"`
	ApplicationID   int64     `db:"application_id" json:"application_id"`
	ChatType        ChatType  `db:"chat_type" json:"chat_type"`
	CreatedByUserID int64     `db:"created_by_user_id" json:"created_by_user_id"`
	CreatedAt       time.Time `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time `db:"updated_at" json:"updated_at"`
}

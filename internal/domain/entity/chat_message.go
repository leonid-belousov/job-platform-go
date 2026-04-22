package entity

import "time"

type ChatMessageType string

const (
	ChatMessageTypeText ChatMessageType = "text"
)

type ChatMessage struct {
	ID           int64           `db:"id" json:"id"`
	ChatID       int64           `db:"chat_id" json:"chat_id"`
	SenderUserID int64           `db:"sender_user_id" json:"sender_user_id"`
	MessageType  ChatMessageType `db:"message_type" json:"message_type"`
	MessageText  string          `db:"message_text" json:"message_text"`
	IsEdited     bool            `db:"is_edited" json:"is_edited"`
	CreatedAt    time.Time       `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time       `db:"updated_at" json:"updated_at"`
	DeletedAt    *time.Time      `db:"deleted_at" json:"deleted_at,omitempty"`
}

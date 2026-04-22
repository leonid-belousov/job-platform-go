package dto

import "time"

type CreateChatRequest struct {
	ApplicationID int64 `json:"application_id" validate:"required"`
}

type ChatListItemResponse struct {
	ChatID          int64      `json:"chat_id"`
	ApplicationID   int64      `json:"application_id"`
	LastMessageID   *int64     `json:"last_message_id,omitempty"`
	LastMessageText *string    `json:"last_message_text,omitempty"`
	LastMessageAt   *time.Time `json:"last_message_at,omitempty"`
	UnreadCount     int64      `json:"unread_count"`
}

type GetChatMessagesRequest struct {
	Limit  int `form:"limit"`
	Offset int `form:"offset"`
}

type SendChatMessageRequest struct {
	ChatID      int64  `json:"chat_id"`
	MessageText string `json:"message_text"`
}

type MarkChatReadRequest struct {
	LastReadMessageID int64 `json:"last_read_message_id"`
}

type ChatMessageResponse struct {
	ID           int64      `json:"id"`
	ChatID       int64      `json:"chat_id"`
	SenderUserID int64      `json:"sender_user_id"`
	MessageType  string     `json:"message_type"`
	MessageText  string     `json:"message_text"`
	IsEdited     bool       `json:"is_edited"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at,omitempty"`
}

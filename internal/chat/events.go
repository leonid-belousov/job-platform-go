package chat

import "encoding/json"

type IncomingEvent struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

type OutgoingEvent struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

type SendMessagePayload struct {
	ChatID      int64  `json:"chat_id"`
	MessageText string `json:"message_text"`
}

type ReadPayload struct {
	ChatID            int64 `json:"chat_id"`
	LastReadMessageID int64 `json:"last_read_message_id"`
}

type ReadBroadcast struct {
	ChatID            int64 `json:"chat_id"`
	UserID            int64 `json:"user_id"`
	LastReadMessageID int64 `json:"last_read_message_id"`
}

type TypingPayload struct {
	ChatID int64 `json:"chat_id"`
}

type TypingBroadcast struct {
	ChatID int64  `json:"chat_id"`
	UserID int64  `json:"user_id"`
	Status string `json:"status"`
}

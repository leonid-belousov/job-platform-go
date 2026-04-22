package entity

import "time"

type ChatParticipantRole string

const (
	ChatParticipantRoleCandidate ChatParticipantRole = "candidate"
	ChatParticipantRoleEmployer  ChatParticipantRole = "employer"
	ChatParticipantRoleRecruiter ChatParticipantRole = "recruiter"
)

type ChatParticipant struct {
	ID                int64               `db:"id" json:"id"`
	ChatID            int64               `db:"chat_id" json:"chat_id"`
	UserID            int64               `db:"user_id" json:"user_id"`
	ParticipantRole   ChatParticipantRole `db:"participant_role" json:"participant_role"`
	LastReadMessageID *int64              `db:"last_read_message_id" json:"last_read_message_id,omitempty"`
	JoinedAt          time.Time           `db:"joined_at" json:"joined_at"`
	CreatedAt         time.Time           `db:"created_at" json:"created_at"`
}

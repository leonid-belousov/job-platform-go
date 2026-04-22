package postgres

import (
	"context"
	"database/sql"
	"errors"
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"

	"github.com/jmoiron/sqlx"
)

type ChatRepository struct {
	BaseRepository
}

func NewChatRepository(db *sqlx.DB) *ChatRepository {
	return &ChatRepository{
		BaseRepository: NewBaseRepository(db),
	}
}

func (r *ChatRepository) CreateChat(ctx context.Context, chat *entity.Chat) error {
	const query = `
		INSERT INTO chat (
			application_id, chat_type, created_by_user_id, created_at, updated_at
		)
		VALUES (
			:application_id, :chat_type, :created_by_user_id, NOW(), NOW()
		)
		RETURNING id, created_at, updated_at
	`

	rows, err := r.DB().NamedQueryContext(ctx, query, chat)
	if err != nil {
		return err
	}
	defer rows.Close()

	if rows.Next() {
		if err := rows.Scan(&chat.ID, &chat.CreatedAt, &chat.UpdatedAt); err != nil {
			return err
		}
	}

	return nil
}

func (r *ChatRepository) GetChatByApplicationID(ctx context.Context, applicationID int64) (*entity.Chat, error) {
	const query = `
		SELECT id, application_id, chat_type, created_by_user_id, created_at, updated_at
		FROM chat
		WHERE application_id = $1
	`

	var model entity.Chat
	if err := r.DB().GetContext(ctx, &model, query, applicationID); err != nil {
		return nil, err
	}

	return &model, nil
}

func (r *ChatRepository) GetChatByID(ctx context.Context, chatID int64) (*entity.Chat, error) {
	const query = `
		SELECT id, application_id, chat_type, created_by_user_id, created_at, updated_at
		FROM chat
		WHERE id = $1
	`

	var model entity.Chat
	if err := r.DB().GetContext(ctx, &model, query, chatID); err != nil {
		return nil, err
	}

	return &model, nil
}

func (r *ChatRepository) AddParticipant(ctx context.Context, participant *entity.ChatParticipant) error {
	const query = `
		INSERT INTO chat_participants (
			chat_id, user_id, participant_role, last_read_message_id, joined_at, created_at
		)
		VALUES (
			:chat_id, :user_id, :participant_role, :last_read_message_id, NOW(), NOW()
		)
		RETURNING id, joined_at, created_at
	`

	rows, err := r.DB().NamedQueryContext(ctx, query, participant)
	if err != nil {
		return err
	}
	defer rows.Close()

	if rows.Next() {
		if err := rows.Scan(&participant.ID, &participant.JoinedAt, &participant.CreatedAt); err != nil {
			return err
		}
	}

	return nil
}

func (r *ChatRepository) GetParticipantsByChatID(ctx context.Context, chatID int64) ([]entity.ChatParticipant, error) {
	const query = `
		SELECT id, chat_id, user_id, participant_role, last_read_message_id, joined_at, created_at
		FROM chat_participants
		WHERE chat_id = $1
		ORDER BY id ASC
	`

	var items []entity.ChatParticipant
	if err := r.DB().SelectContext(ctx, &items, query, chatID); err != nil {
		return nil, err
	}

	return items, nil
}

func (r *ChatRepository) IsParticipant(ctx context.Context, chatID, userID int64) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM chat_participants
			WHERE chat_id = $1 AND user_id = $2
		)
	`

	var exists bool
	if err := r.DB().GetContext(ctx, &exists, query, chatID, userID); err != nil {
		return false, err
	}

	return exists, nil
}

func (r *ChatRepository) GetUserChats(ctx context.Context, userID int64) ([]dto.ChatListItemResponse, error) {
	const query = `
		SELECT
			c.id AS chat_id,
			c.application_id,
			lm.id AS last_message_id,
			lm.message_text AS last_message_text,
			lm.created_at AS last_message_at,
			COALESCE((
				SELECT COUNT(*)
				FROM chat_messages m
				WHERE m.chat_id = c.id
				  AND (
					cp.last_read_message_id IS NULL
					OR m.id > cp.last_read_message_id
				  )
				  AND m.sender_user_id <> cp.user_id
				  AND m.deleted_at IS NULL
			), 0) AS unread_count
		FROM chat_participants cp
		INNER JOIN chats c ON c.id = cp.chat_id
		LEFT JOIN LATERAL (
			SELECT id, message_text, created_at
			FROM chat_messages
			WHERE chat_id = c.id
			  AND deleted_at IS NULL
			ORDER BY created_at DESC, id DESC
			LIMIT 1
		) lm ON TRUE
		WHERE cp.user_id = $1
		ORDER BY COALESCE(lm.created_at, c.updated_at, c.created_at) DESC, c.id DESC
	`

	var items []dto.ChatListItemResponse
	if err := r.DB().SelectContext(ctx, &items, query, userID); err != nil {
		return nil, err
	}

	return items, nil
}

func (r *ChatRepository) CreateMessage(ctx context.Context, message *entity.ChatMessage) error {
	const query = `
		INSERT INTO chat_messages (
			chat_id, sender_user_id, message_type, message_text, is_edited, created_at, updated_at, deleted_at
		)
		VALUES (
			:chat_id, :sender_user_id, :message_type, :message_text, :is_edited, NOW(), NOW(), :deleted_at
		)
		RETURNING id, created_at, updated_at
	`

	rows, err := r.DB().NamedQueryContext(ctx, query, message)
	if err != nil {
		return err
	}
	defer rows.Close()

	if rows.Next() {
		if err := rows.Scan(&message.ID, &message.CreatedAt, &message.UpdatedAt); err != nil {
			return err
		}
	}

	return nil
}

func (r *ChatRepository) GetMessagesByChatID(ctx context.Context, chatID int64, limit, offset int) ([]entity.ChatMessage, error) {
	const query = `
		SELECT
			id, chat_id, sender_user_id, message_type, message_text,
			is_edited, created_at, updated_at, deleted_at
		FROM chat_messages
		WHERE chat_id = $1
		  AND deleted_at IS NULL
		ORDER BY created_at ASC, id ASC
		LIMIT $2 OFFSET $3
	`

	var items []entity.ChatMessage
	if err := r.DB().SelectContext(ctx, &items, query, chatID, limit, offset); err != nil {
		return nil, err
	}

	return items, nil
}

func (r *ChatRepository) UpdateParticipantLastReadMessage(ctx context.Context, chatID, userID, lastReadMessageID int64) error {
	const query = `
		UPDATE chat_participants
		SET last_read_message_id = $3
		WHERE chat_id = $1
		  AND user_id = $2
	`

	_, err := r.DB().ExecContext(ctx, query, chatID, userID, lastReadMessageID)
	return err
}

func (r *ChatRepository) GetApplicationCandidateAndEmployer(ctx context.Context, applicationID int64) (candidateUserID int64, employerUserID int64, err error) {
	const query = `
		SELECT
			a.candidate_user_id,
			v.created_by_user_id
		FROM applications a
		INNER JOIN vacancies v ON v.id = a.vacancy_id
		WHERE a.id = $1
	`

	if err := r.DB().QueryRowContext(ctx, query, applicationID).Scan(&candidateUserID, &employerUserID); err != nil {
		return 0, 0, err
	}

	return candidateUserID, employerUserID, nil
}

func (r *ChatRepository) TouchChat(ctx context.Context, chatID int64) error {
	const query = `
		UPDATE chats
		SET updated_at = NOW()
		WHERE id = $1
	`

	_, err := r.DB().ExecContext(ctx, query, chatID)
	return err
}

func (r *ChatRepository) GetMessageByID(ctx context.Context, messageID int64) (*entity.ChatMessage, error) {
	const query = `
		SELECT
			id, chat_id, sender_user_id, message_type, message_text,
			is_edited, created_at, updated_at, deleted_at
		FROM chat_messages
		WHERE id = $1
		  AND deleted_at IS NULL
	`

	var item entity.ChatMessage
	if err := r.DB().GetContext(ctx, &item, query, messageID); err != nil {
		return nil, err
	}

	return &item, nil
}

var _ interface {
	CreateChat(context.Context, *entity.Chat) error
	GetChatByApplicationID(context.Context, int64) (*entity.Chat, error)
	GetChatByID(context.Context, int64) (*entity.Chat, error)
	AddParticipant(context.Context, *entity.ChatParticipant) error
	GetParticipantsByChatID(context.Context, int64) ([]entity.ChatParticipant, error)
	IsParticipant(context.Context, int64, int64) (bool, error)
	GetUserChats(context.Context, int64) ([]dto.ChatListItemResponse, error)
	CreateMessage(context.Context, *entity.ChatMessage) error
	GetMessagesByChatID(context.Context, int64, int, int) ([]entity.ChatMessage, error)
	UpdateParticipantLastReadMessage(context.Context, int64, int64, int64) error
	GetApplicationCandidateAndEmployer(context.Context, int64) (int64, int64, error)
	TouchChat(ctx context.Context, chatID int64) error
	GetMessageByID(ctx context.Context, messageID int64) (*entity.ChatMessage, error)
} = (*ChatRepository)(nil)

var (
	_ = sql.ErrNoRows
	_ = errors.New
)

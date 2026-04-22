package service

import (
	"context"
	"database/sql"
	"errors"
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"
	"job_platform_back/internal/repository"
	"strings"
)

type ChatService struct {
	repo repository.ChatRepository
}

func NewChatService(repo repository.ChatRepository) *ChatService {
	return &ChatService{repo: repo}
}

func (s *ChatService) CreateChat(ctx context.Context, currentUserID int64, req dto.CreateChatRequest) (*entity.Chat, error) {
	existing, err := s.repo.GetChatByApplicationID(ctx, req.ApplicationID)
	if err == nil && existing != nil {
		return existing, nil
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	candidateUserID, employerUserID, err := s.repo.GetApplicationCandidateAndEmployer(ctx, req.ApplicationID)
	if err != nil {
		return nil, ErrNotFound
	}

	if currentUserID != candidateUserID && currentUserID != employerUserID {
		return nil, ErrForbidden
	}

	chat := &entity.Chat{
		ApplicationID:   req.ApplicationID,
		ChatType:        entity.ChatTypeApplication,
		CreatedByUserID: currentUserID,
	}

	if err := s.repo.CreateChat(ctx, chat); err != nil {
		return nil, err
	}

	if err := s.repo.AddParticipant(ctx, &entity.ChatParticipant{
		ChatID:          chat.ID,
		UserID:          candidateUserID,
		ParticipantRole: entity.ChatParticipantRoleCandidate,
	}); err != nil {
		return nil, err
	}

	if err := s.repo.AddParticipant(ctx, &entity.ChatParticipant{
		ChatID:          chat.ID,
		UserID:          employerUserID,
		ParticipantRole: entity.ChatParticipantRoleEmployer,
	}); err != nil {
		return nil, err
	}

	return chat, nil
}

func (s *ChatService) GetUserChats(ctx context.Context, currentUserID int64) ([]dto.ChatListItemResponse, error) {
	return s.repo.GetUserChats(ctx, currentUserID)
}

func (s *ChatService) GetMessages(ctx context.Context, currentUserID, chatID int64, limit, offset int) ([]entity.ChatMessage, error) {
	if err := s.CheckAccess(ctx, currentUserID, chatID); err != nil {
		return nil, err
	}

	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	if offset < 0 {
		offset = 0
	}

	return s.repo.GetMessagesByChatID(ctx, chatID, limit, offset)
}

func (s *ChatService) SendMessage(ctx context.Context, currentUserID int64, req dto.SendChatMessageRequest) (*entity.ChatMessage, error) {
	if err := s.CheckAccess(ctx, currentUserID, req.ChatID); err != nil {
		return nil, err
	}

	text := strings.TrimSpace(req.MessageText)
	if text == "" {
		return nil, errors.New("message text cannot be empty")
	}

	message := &entity.ChatMessage{
		ChatID:       req.ChatID,
		SenderUserID: currentUserID,
		MessageType:  entity.ChatMessageTypeText,
		MessageText:  text,
		IsEdited:     false,
	}

	if err := s.repo.CreateMessage(ctx, message); err != nil {
		return nil, err
	}

	if err := s.repo.TouchChat(ctx, req.ChatID); err != nil {
		return nil, err
	}

	if err := s.repo.UpdateParticipantLastReadMessage(ctx, req.ChatID, currentUserID, message.ID); err != nil {
		return nil, err
	}

	return message, nil
}

func (s *ChatService) MarkRead(ctx context.Context, currentUserID, chatID, lastReadMessageID int64) error {
	if err := s.CheckAccess(ctx, currentUserID, chatID); err != nil {
		return err
	}

	message, err := s.repo.GetMessageByID(ctx, lastReadMessageID)
	if err != nil {
		return ErrNotFound
	}

	if message.ChatID != chatID {
		return ErrForbidden
	}

	return s.repo.UpdateParticipantLastReadMessage(ctx, chatID, currentUserID, lastReadMessageID)
}

func (s *ChatService) CheckAccess(ctx context.Context, currentUserID, chatID int64) error {
	ok, err := s.repo.IsParticipant(ctx, chatID, currentUserID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrForbidden
	}

	return nil
}

func (s *ChatService) GetParticipants(ctx context.Context, currentUserID, chatID int64) ([]entity.ChatParticipant, error) {
	if err := s.CheckAccess(ctx, currentUserID, chatID); err != nil {
		return nil, err
	}

	return s.repo.GetParticipantsByChatID(ctx, chatID)
}

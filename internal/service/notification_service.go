package service

import (
	"context"
	"job_platform_back/internal/common/pagination"
	"job_platform_back/internal/domain/entity"
	"job_platform_back/internal/repository"
	"time"
)

type NotificationListFilter struct {
	IsRead   string
	Page     string
	PageSize string
}

type NotificationService struct {
	repo repository.NotificationRepository
}

func NewNotificationService(repo repository.NotificationRepository) *NotificationService {
	return &NotificationService{repo: repo}
}

func (s *NotificationService) GetMyList(ctx context.Context, userID int64, filter NotificationListFilter) ([]entity.Notification, pagination.PageMeta, error) {
	isRead := parseBoolPtr(filter.IsRead)
	page := pagination.ParsePage(filter.Page, 1)
	pageSize := pagination.ParsePage(filter.PageSize, 20)

	items, total, err := s.repo.ListByUser(ctx, userID, isRead, page, pageSize)
	if err != nil {
		return nil, pagination.PageMeta{}, err
	}

	return items, pagination.BuildPageMeta(filter.Page, filter.PageSize, total), nil
}

func (s *NotificationService) GetByID(ctx context.Context, userID int64, role string, id int64) (*entity.Notification, error) {
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrNotFound
	}

	if role != "admin" && model.UserID != userID {
		return nil, ErrForbidden
	}

	return model, nil
}

func (s *NotificationService) MarkRead(ctx context.Context, userID int64, id int64) (*entity.Notification, error) {
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrNotFound
	}

	if model.UserID != userID {
		return nil, ErrForbidden
	}

	now := time.Now()
	model.IsRead = true
	model.ReadAt = &now

	if err := s.repo.Update(ctx, model); err != nil {
		return nil, err
	}

	return model, nil
}

func (s *NotificationService) MarkAllRead(ctx context.Context, userID int64) (int64, error) {
	return s.repo.MarkAllRead(ctx, userID)
}

func (s *NotificationService) CreateSystemNotification(ctx context.Context, model *entity.Notification) error {
	return s.repo.Create(ctx, model)
}

func parseBoolPtr(v string) *bool {
	if v == "" {
		return nil
	}
	if v == "true" {
		b := true
		return &b
	}
	if v == "false" {
		b := false
		return &b
	}
	return nil
}

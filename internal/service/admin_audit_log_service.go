package service

import (
	"context"
	"job_platform_back/internal/common/pagination"
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"
	"job_platform_back/internal/repository"
)

type AdminAuditLogService struct {
	repo repository.AdminAuditLogRepository
}

func NewAdminAuditLogService(repo repository.AdminAuditLogRepository) *AdminAuditLogService {
	return &AdminAuditLogService{repo: repo}
}

func (s *AdminAuditLogService) Create(ctx context.Context, model *entity.AdminAuditLog) error {
	return s.repo.Create(ctx, model)
}

func (s *AdminAuditLogService) List(ctx context.Context, filter dto.AdminAuditLogFilter) ([]entity.AdminAuditLog, pagination.PageMeta, error) {
	items, total, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, pagination.PageMeta{}, err
	}

	return items, pagination.BuildPageMeta(filter.Page, filter.PageSize, total), nil
}

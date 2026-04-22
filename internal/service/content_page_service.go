package service

import (
	"context"
	"job_platform_back/internal/common/pagination"
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"
	"job_platform_back/internal/mapper"
	"job_platform_back/internal/repository"
	"time"
)

type ContentPageService struct {
	repo repository.ContentPageRepository
}

func NewContentPageService(repo repository.ContentPageRepository) *ContentPageService {
	return &ContentPageService{repo: repo}
}

func (s *ContentPageService) Create(ctx context.Context, req dto.CreateContentPageRequest) (*entity.ContentPage, error) {
	model := mapper.NewContentPageFromCreateRequest(req)
	if err := s.repo.Create(ctx, model); err != nil {
		return nil, err
	}
	return model, nil
}

func (s *ContentPageService) GetBySlug(ctx context.Context, slug, lang string) (*entity.ContentPage, error) {
	if lang == "" {
		lang = "ru"
	}

	model, err := s.repo.GetBySlug(ctx, slug, lang)
	if err != nil {
		return nil, ErrNotFound
	}
	return model, nil
}

func (s *ContentPageService) GetByID(ctx context.Context, id int64) (*entity.ContentPage, error) {
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrNotFound
	}
	return model, nil
}

func (s *ContentPageService) Update(ctx context.Context, id int64, req dto.UpdateContentPageRequest) (*entity.ContentPage, error) {
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrNotFound
	}

	mapper.ApplyUpdateContentPageRequest(model, req)

	if err := s.repo.Update(ctx, model); err != nil {
		return nil, err
	}

	return model, nil
}

func (s *ContentPageService) Publish(ctx context.Context, id int64) (*entity.ContentPage, error) {
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrNotFound
	}

	now := time.Now()
	model.Status = entity.ContentPageStatusPublished
	model.PublishedAt = &now

	if err := s.repo.Update(ctx, model); err != nil {
		return nil, err
	}

	return model, nil
}

func (s *ContentPageService) List(ctx context.Context, filter dto.ContentPageListFilter) ([]entity.ContentPage, pagination.PageMeta, error) {
	items, total, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, pagination.PageMeta{}, err
	}

	return items, pagination.BuildPageMeta(filter.Page, filter.PageSize, total), nil
}

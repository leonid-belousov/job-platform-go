package service

import (
	"context"
	"job_platform_back/internal/common/pagination"
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"
	"job_platform_back/internal/mapper"
	"job_platform_back/internal/repository"
)

type CandidateProfileService struct {
	repo repository.CandidateProfileRepository
}

func NewCandidateProfileService(repo repository.CandidateProfileRepository) *CandidateProfileService {
	return &CandidateProfileService{repo: repo}
}

func (s *CandidateProfileService) Create(ctx context.Context, userID int64, req dto.CreateCandidateProfileRequest) (*entity.CandidateProfile, error) {
	existing, _ := s.repo.GetByUserID(ctx, userID)
	if existing != nil {
		return nil, ErrAlreadyExists
	}

	model := mapper.NewCandidateProfileFromCreateRequest(userID, req)
	if err := s.repo.Create(ctx, model); err != nil {
		return nil, err
	}

	return model, nil
}

func (s *CandidateProfileService) GetMe(ctx context.Context, userID int64) (*entity.CandidateProfile, error) {
	model, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, ErrNotFound
	}
	return model, nil
}

func (s *CandidateProfileService) UpdateMe(ctx context.Context, userID int64, req dto.UpdateCandidateProfileRequest) (*entity.CandidateProfile, error) {
	model, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, ErrNotFound
	}

	mapper.ApplyUpdateCandidateProfileRequest(model, req)

	if err := s.repo.Update(ctx, model); err != nil {
		return nil, err
	}

	return model, nil
}

func (s *CandidateProfileService) GetByUserID(ctx context.Context, userID int64) (*entity.CandidateProfile, error) {
	model, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, ErrNotFound
	}

	if !model.IsProfilePublic {
		return nil, ErrForbidden
	}

	return model, nil
}

func (s *CandidateProfileService) Search(ctx context.Context, filter dto.CandidateProfileSearchFilter) ([]entity.CandidateProfile, pagination.PageMeta, error) {
	items, total, err := s.repo.Search(ctx, filter)
	if err != nil {
		return nil, pagination.PageMeta{}, err
	}

	return items, pagination.BuildPageMeta(filter.Page, filter.PageSize, total), nil
}

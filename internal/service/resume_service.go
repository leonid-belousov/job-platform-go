package service

import (
	"context"
	"job_platform_back/internal/common/pagination"
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"
	"job_platform_back/internal/mapper"
	"job_platform_back/internal/repository"
)

type ResumeService struct {
	repo                 repository.ResumeRepository
	candidateProfileRepo repository.CandidateProfileRepository
}

func NewResumeService(
	repo repository.ResumeRepository,
	candidateProfileRepo repository.CandidateProfileRepository,
) *ResumeService {
	return &ResumeService{
		repo:                 repo,
		candidateProfileRepo: candidateProfileRepo,
	}
}

func (s *ResumeService) Create(ctx context.Context, userID int64, req dto.CreateResumeRequest) (*entity.Resume, error) {
	profile, err := s.candidateProfileRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, ErrNotFound
	}

	model := mapper.NewResumeFromCreateRequest(profile.ID, req)
	if err := s.repo.Create(ctx, model); err != nil {
		return nil, err
	}

	return model, nil
}

func (s *ResumeService) GetMyList(ctx context.Context, userID int64, filter dto.ResumeListFilter) ([]entity.Resume, pagination.PageMeta, error) {
	profile, err := s.candidateProfileRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, pagination.PageMeta{}, ErrNotFound
	}

	items, total, err := s.repo.GetByCandidateProfileID(ctx, profile.ID, filter)
	if err != nil {
		return nil, pagination.PageMeta{}, err
	}

	return items, pagination.BuildPageMeta(filter.Page, filter.PageSize, total), nil
}

func (s *ResumeService) GetByID(ctx context.Context, userID int64, role string, id int64) (*entity.Resume, error) {
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrNotFound
	}

	switch role {
	case "candidate":
		profile, err := s.candidateProfileRepo.GetByUserID(ctx, userID)
		if err != nil {
			return nil, ErrForbidden
		}
		if model.CandidateProfileID != profile.ID {
			return nil, ErrForbidden
		}
		return model, nil

	case "employer", "recruiter", "admin":
		if role != "admin" && !model.IsPublic {
			return nil, ErrForbidden
		}
		return model, nil

	default:
		return nil, ErrForbidden
	}
}

func (s *ResumeService) Update(ctx context.Context, userID int64, id int64, req dto.UpdateResumeRequest) (*entity.Resume, error) {
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrNotFound
	}

	profile, err := s.candidateProfileRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, ErrForbidden
	}

	if model.CandidateProfileID != profile.ID {
		return nil, ErrForbidden
	}

	mapper.ApplyUpdateResumeRequest(model, req)

	if err := s.repo.Update(ctx, model); err != nil {
		return nil, err
	}

	return model, nil
}

func (s *ResumeService) Archive(ctx context.Context, userID int64, id int64) (*entity.Resume, error) {
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrNotFound
	}

	profile, err := s.candidateProfileRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, ErrForbidden
	}

	if model.CandidateProfileID != profile.ID {
		return nil, ErrForbidden
	}

	model.Status = entity.ResumeStatusArchived
	if err := s.repo.Update(ctx, model); err != nil {
		return nil, err
	}

	return model, nil
}

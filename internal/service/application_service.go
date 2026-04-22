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

type ApplicationService struct {
	repo        repository.ApplicationRepository
	vacancyRepo repository.VacancyRepository
	resumeRepo  repository.ResumeRepository
}

func NewApplicationService(
	repo repository.ApplicationRepository,
	vacancyRepo repository.VacancyRepository,
	resumeRepo repository.ResumeRepository,
) *ApplicationService {
	return &ApplicationService{
		repo:        repo,
		vacancyRepo: vacancyRepo,
		resumeRepo:  resumeRepo,
	}
}

func (s *ApplicationService) Create(ctx context.Context, candidateUserID int64, req dto.CreateApplicationRequest) (*entity.Application, error) {
	vacancy, err := s.vacancyRepo.GetByID(ctx, req.VacancyID)
	if err != nil {
		return nil, ErrNotFound
	}

	if vacancy.Status != entity.VacancyStatusPublished {
		return nil, ErrValidation
	}

	if req.ResumeID != nil {
		_, err := s.resumeRepo.GetByID(ctx, *req.ResumeID)
		if err != nil {
			return nil, ErrNotFound
		}
	}

	model := mapper.NewApplicationFromCreateRequest(candidateUserID, req)
	if err := s.repo.Create(ctx, model); err != nil {
		return nil, err
	}

	return model, nil
}

func (s *ApplicationService) GetMyList(ctx context.Context, candidateUserID int64, filter dto.ApplicationListFilter) ([]entity.Application, pagination.PageMeta, error) {
	items, total, err := s.repo.ListByCandidate(ctx, candidateUserID, filter)
	if err != nil {
		return nil, pagination.PageMeta{}, err
	}

	return items, pagination.BuildPageMeta(filter.Page, filter.PageSize, total), nil
}

func (s *ApplicationService) GetByID(ctx context.Context, userID int64, role string, id int64) (*entity.Application, error) {
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrNotFound
	}

	switch role {
	case "candidate":
		if model.CandidateUserID != userID {
			return nil, ErrForbidden
		}
		return model, nil

	case "employer", "recruiter":
		vacancy, err := s.vacancyRepo.GetByID(ctx, model.VacancyID)
		if err != nil {
			return nil, ErrNotFound
		}
		if vacancy.CreatedByUserID != userID {
			return nil, ErrForbidden
		}
		return model, nil

	case "admin":
		return model, nil

	default:
		return nil, ErrForbidden
	}
}

func (s *ApplicationService) GetByVacancy(ctx context.Context, userID int64, role string, vacancyID int64, filter dto.ApplicationListFilter) ([]entity.Application, pagination.PageMeta, error) {
	vacancy, err := s.vacancyRepo.GetByID(ctx, vacancyID)
	if err != nil {
		return nil, pagination.PageMeta{}, ErrNotFound
	}

	if role != "admin" && vacancy.CreatedByUserID != userID {
		return nil, pagination.PageMeta{}, ErrForbidden
	}

	items, total, err := s.repo.ListByVacancy(ctx, vacancyID, filter)
	if err != nil {
		return nil, pagination.PageMeta{}, err
	}

	return items, pagination.BuildPageMeta(filter.Page, filter.PageSize, total), nil
}

func (s *ApplicationService) UpdateStatus(ctx context.Context, userID int64, role string, id int64, req dto.UpdateApplicationStatusRequest) (*entity.Application, error) {
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrNotFound
	}

	if role != "admin" {
		vacancy, err := s.vacancyRepo.GetByID(ctx, model.VacancyID)
		if err != nil {
			return nil, ErrNotFound
		}
		if vacancy.CreatedByUserID != userID {
			return nil, ErrForbidden
		}
	}

	mapper.ApplyUpdateApplicationStatusRequest(model, req)
	model.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, model); err != nil {
		return nil, err
	}

	return model, nil
}

func (s *ApplicationService) Cancel(ctx context.Context, userID int64, id int64) (*entity.Application, error) {
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrNotFound
	}

	if model.CandidateUserID != userID {
		return nil, ErrForbidden
	}

	model.Status = entity.ApplicationStatusRejected
	model.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, model); err != nil {
		return nil, err
	}

	return model, nil
}

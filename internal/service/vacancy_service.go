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

type VacancyService struct {
	repo        repository.VacancyRepository
	companyRepo repository.CompanyRepository
}

func NewVacancyService(
	repo repository.VacancyRepository,
	companyRepo repository.CompanyRepository,
) *VacancyService {
	return &VacancyService{
		repo:        repo,
		companyRepo: companyRepo,
	}
}

func (s *VacancyService) Create(ctx context.Context, createdByUserID int64, req dto.CreateVacancyRequest) (*entity.Vacancy, error) {
	_, err := s.companyRepo.GetByID(ctx, req.CompanyID)
	if err != nil {
		return nil, ErrNotFound
	}

	model := mapper.NewVacancyFromCreateRequest(createdByUserID, req)
	if err := s.repo.Create(ctx, model); err != nil {
		return nil, err
	}

	return model, nil
}

func (s *VacancyService) GetByID(ctx context.Context, id int64) (*entity.Vacancy, error) {
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrNotFound
	}

	if model.Status != entity.VacancyStatusPublished {
		return nil, ErrNotFound
	}

	return model, nil
}

func (s *VacancyService) GetManageByID(ctx context.Context, userID int64, role string, id int64) (*entity.Vacancy, error) {
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrNotFound
	}

	if role == "admin" {
		return model, nil
	}

	if model.CreatedByUserID != userID {
		return nil, ErrForbidden
	}

	return model, nil
}

func (s *VacancyService) Update(ctx context.Context, userID int64, role string, id int64, req dto.UpdateVacancyRequest) (*entity.Vacancy, error) {
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrNotFound
	}

	if role != "admin" && model.CreatedByUserID != userID {
		return nil, ErrForbidden
	}

	mapper.ApplyUpdateVacancyRequest(model, req)

	if err := s.repo.Update(ctx, model); err != nil {
		return nil, err
	}

	return model, nil
}

func (s *VacancyService) SendToModeration(ctx context.Context, userID int64, id int64) (*entity.Vacancy, error) {
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrNotFound
	}

	if model.CreatedByUserID != userID {
		return nil, ErrForbidden
	}

	model.Status = entity.VacancyStatusModeration
	if err := s.repo.Update(ctx, model); err != nil {
		return nil, err
	}

	return model, nil
}

func (s *VacancyService) Publish(ctx context.Context, id int64) (*entity.Vacancy, error) {
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrNotFound
	}

	now := time.Now()
	model.Status = entity.VacancyStatusPublished
	model.PublishedAt = &now
	model.ArchivedAt = nil

	if err := s.repo.Update(ctx, model); err != nil {
		return nil, err
	}

	return model, nil
}

func (s *VacancyService) Archive(ctx context.Context, userID int64, role string, id int64) (*entity.Vacancy, error) {
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrNotFound
	}

	if role != "admin" && model.CreatedByUserID != userID {
		return nil, ErrForbidden
	}

	now := time.Now()
	model.Status = entity.VacancyStatusArchived
	model.ArchivedAt = &now

	if err := s.repo.Update(ctx, model); err != nil {
		return nil, err
	}

	return model, nil
}

func (s *VacancyService) GetMyList(ctx context.Context, userID int64, role string, filter dto.VacancyOwnerListFilter) ([]entity.Vacancy, pagination.PageMeta, error) {
	if role != "employer" && role != "recruiter" && role != "admin" {
		return nil, pagination.PageMeta{}, ErrForbidden
	}

	items, total, err := s.repo.ListByOwner(ctx, userID, filter)
	if err != nil {
		return nil, pagination.PageMeta{}, err
	}

	return items, pagination.BuildPageMeta(filter.Page, filter.PageSize, total), nil
}

func (s *VacancyService) List(ctx context.Context, filter dto.VacancyListFilter) ([]entity.Vacancy, pagination.PageMeta, error) {
	items, total, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, pagination.PageMeta{}, err
	}

	return items, pagination.BuildPageMeta(filter.Page, filter.PageSize, total), nil
}

func (s *VacancyService) AdminModerationList(ctx context.Context, filter dto.AdminModerationVacancyFilter) ([]entity.Vacancy, pagination.PageMeta, error) {
	items, total, err := s.repo.ListForModeration(ctx, filter)
	if err != nil {
		return nil, pagination.PageMeta{}, err
	}

	return items, pagination.BuildPageMeta(filter.Page, filter.PageSize, total), nil
}

func (s *VacancyService) AdminApprove(ctx context.Context, id int64) (*entity.Vacancy, error) {
	return s.Publish(ctx, id)
}

func (s *VacancyService) AdminReject(ctx context.Context, id int64, req dto.AdminRejectVacancyRequest) (*entity.Vacancy, error) {
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrNotFound
	}

	model.Status = entity.VacancyStatusRejected
	if err := s.repo.Update(ctx, model); err != nil {
		return nil, err
	}

	_ = req // reason можно потом сохранять в moderation/audit log
	return model, nil
}

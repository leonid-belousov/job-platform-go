package service

import (
	"context"
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"
	"job_platform_back/internal/mapper"
	"job_platform_back/internal/repository"
)

type EmployerProfileService struct {
	repo        repository.EmployerProfileRepository
	companyRepo repository.CompanyRepository
}

func NewEmployerProfileService(
	repo repository.EmployerProfileRepository,
	companyRepo repository.CompanyRepository,
) *EmployerProfileService {
	return &EmployerProfileService{
		repo:        repo,
		companyRepo: companyRepo,
	}
}

func (s *EmployerProfileService) Create(ctx context.Context, userID int64, req dto.CreateEmployerProfileRequest) (*entity.EmployerProfile, *entity.Company, error) {
	existing, _ := s.repo.GetByUserID(ctx, userID)
	if existing != nil {
		return nil, nil, ErrAlreadyExists
	}

	company, err := s.companyRepo.GetByID(ctx, req.CompanyID)
	if err != nil {
		return nil, nil, ErrNotFound
	}

	model := mapper.NewEmployerProfileFromCreateRequest(userID, req)
	if err := s.repo.Create(ctx, model); err != nil {
		return nil, nil, err
	}

	return model, company, nil
}

func (s *EmployerProfileService) GetMe(ctx context.Context, userID int64) (*entity.EmployerProfile, *entity.Company, error) {
	model, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, nil, ErrNotFound
	}

	company, err := s.companyRepo.GetByID(ctx, model.CompanyID)
	if err != nil {
		return nil, nil, ErrNotFound
	}

	return model, company, nil
}

func (s *EmployerProfileService) UpdateMe(ctx context.Context, userID int64, req dto.UpdateEmployerProfileRequest) (*entity.EmployerProfile, *entity.Company, error) {
	model, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, nil, ErrNotFound
	}

	mapper.ApplyUpdateEmployerProfileRequest(model, req)

	if err := s.repo.Update(ctx, model); err != nil {
		return nil, nil, err
	}

	company, err := s.companyRepo.GetByID(ctx, model.CompanyID)
	if err != nil {
		return nil, nil, ErrNotFound
	}

	return model, company, nil
}

package service

import (
	"context"
	"job_platform_back/internal/common/pagination"
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"
	"job_platform_back/internal/mapper"
	"job_platform_back/internal/repository"
)

type CompanyService struct {
	repo repository.CompanyRepository
}

func NewCompanyService(repo repository.CompanyRepository) *CompanyService {
	return &CompanyService{repo: repo}
}

func (s *CompanyService) Create(ctx context.Context, req dto.CreateCompanyRequest) (*entity.Company, error) {
	existing, _ := s.repo.GetBySlug(ctx, req.Slug)
	if existing != nil {
		return nil, ErrAlreadyExists
	}

	model := mapper.NewCompanyFromCreateRequest(req)
	if err := s.repo.Create(ctx, model); err != nil {
		return nil, err
	}

	return model, nil
}

func (s *CompanyService) GetByID(ctx context.Context, id int64) (*entity.Company, error) {
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrNotFound
	}
	return model, nil
}

func (s *CompanyService) GetBySlug(ctx context.Context, slug string) (*entity.Company, error) {
	model, err := s.repo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, ErrNotFound
	}
	return model, nil
}

func (s *CompanyService) Update(ctx context.Context, id int64, req dto.UpdateCompanyRequest) (*entity.Company, error) {
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrNotFound
	}

	mapper.ApplyUpdateCompanyRequest(model, req)

	if err := s.repo.Update(ctx, model); err != nil {
		return nil, err
	}

	return model, nil
}

func (s *CompanyService) List(ctx context.Context, filter dto.CompanyListFilter) ([]entity.Company, pagination.PageMeta, error) {
	items, total, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, pagination.PageMeta{}, err
	}

	return items, pagination.BuildPageMeta(filter.Page, filter.PageSize, total), nil
}

func (s *CompanyService) Verify(ctx context.Context, id int64) (*entity.Company, error) {
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrNotFound
	}

	model.VerificationStatus = "verified"
	if err := s.repo.Update(ctx, model); err != nil {
		return nil, err
	}

	return model, nil
}

func (s *CompanyService) RejectVerification(ctx context.Context, id int64) (*entity.Company, error) {
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrNotFound
	}

	model.VerificationStatus = "rejected"
	if err := s.repo.Update(ctx, model); err != nil {
		return nil, err
	}

	return model, nil
}

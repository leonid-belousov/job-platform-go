package service

import (
	"context"
	"errors"
	"job_platform_back/internal/common/pagination"
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"
	"job_platform_back/internal/mapper"
	"job_platform_back/internal/repository"
)

type UserService struct {
	repo   repository.UserRepository
	hasher PasswordHasher
}

func NewUserService(repo repository.UserRepository, hasher PasswordHasher) *UserService {
	return &UserService{
		repo:   repo,
		hasher: hasher,
	}
}

func (s *UserService) Register(ctx context.Context, req dto.CreateUserRequest) (*entity.User, error) {
	existing, _ := s.repo.GetByEmail(ctx, req.Email)
	if existing != nil {
		return nil, ErrAlreadyExists
	}

	hash, err := s.hasher.Hash(req.Password)
	if err != nil {
		return nil, err
	}

	user := mapper.NewUserFromCreateRequest(req, hash)
	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) GetMe(ctx context.Context, userID int64) (*entity.User, error) {
	user, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return nil, ErrNotFound
	}
	return user, nil
}

func (s *UserService) UpdateMe(ctx context.Context, userID int64, req dto.UpdateUserRequest) (*entity.User, error) {
	user, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return nil, ErrNotFound
	}

	mapper.ApplyUpdateUserRequest(user, req)

	if err := s.repo.Update(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) AdminList(ctx context.Context, filter dto.AdminUserListFilter) ([]entity.User, pagination.PageMeta, error) {
	items, total, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, pagination.PageMeta{}, err
	}

	return items, pagination.BuildPageMeta(filter.Page, filter.PageSize, total), nil
}

func (s *UserService) AdminBlock(ctx context.Context, id int64) (*entity.User, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrNotFound
	}

	user.Status = entity.UserStatusBlocked
	if err := s.repo.Update(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) AdminUnblock(ctx context.Context, id int64) (*entity.User, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrNotFound
	}

	if user.Status == entity.UserStatusDeleted {
		return nil, errors.New("deleted user cannot be unblocked")
	}

	user.Status = entity.UserStatusActive
	if err := s.repo.Update(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

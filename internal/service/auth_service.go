package service

import (
	"context"
	"job_platform_back/internal/domain/entity"
	"job_platform_back/internal/repository"
)

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash, password string) bool
}

type AuthService struct {
	users  repository.UserRepository
	hasher PasswordHasher
}

func NewAuthService(users repository.UserRepository, hasher PasswordHasher) *AuthService {
	return &AuthService{
		users:  users,
		hasher: hasher,
	}
}

func (s *AuthService) Authenticate(ctx context.Context, email, password string) (*entity.User, error) {
	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if !s.hasher.Compare(user.PasswordHash, password) {
		return nil, ErrInvalidCredentials
	}

	if user.Status == entity.UserStatusBlocked || user.Status == entity.UserStatusDeleted {
		return nil, ErrUnauthorized
	}

	return user, nil
}

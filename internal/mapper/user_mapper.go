package mapper

import (
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"
	"time"
)

func NewUserFromCreateRequest(req dto.CreateUserRequest, passwordHash string) *entity.User {
	return &entity.User{
		Email:           req.Email,
		Phone:           req.Phone,
		PasswordHash:    passwordHash,
		Role:            entity.UserRole(req.Role),
		Status:          entity.UserStatusActive,
		IsEmailVerified: false,
		IsPhoneVerified: false,
	}
}

func ApplyUpdateUserRequest(u *entity.User, req dto.UpdateUserRequest) {
	if req.Phone != nil {
		u.Phone = req.Phone
	}
	if req.Status != nil {
		u.Status = entity.UserStatus(*req.Status)
	}
	if req.IsEmailVerified != nil {
		u.IsEmailVerified = *req.IsEmailVerified
	}
	if req.IsPhoneVerified != nil {
		u.IsPhoneVerified = *req.IsPhoneVerified
	}
}

func ToUserResponse(u entity.User) dto.UserResponse {
	var lastLoginAt *string
	if u.LastLoginAt != nil {
		s := u.LastLoginAt.Format(time.RFC3339)
		lastLoginAt = &s
	}

	return dto.UserResponse{
		ID:              u.ID,
		Email:           u.Email,
		Phone:           u.Phone,
		Role:            string(u.Role),
		Status:          string(u.Status),
		IsEmailVerified: u.IsEmailVerified,
		IsPhoneVerified: u.IsPhoneVerified,
		LastLoginAt:     lastLoginAt,
		CreatedAt:       u.CreatedAt.Format(time.RFC3339),
		UpdatedAt:       u.UpdatedAt.Format(time.RFC3339),
	}
}

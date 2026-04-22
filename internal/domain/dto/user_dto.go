package dto

type CreateUserRequest struct {
	Email    string  `json:"email" validate:"required,email"`
	Phone    *string `json:"phone,omitempty"`
	Password string  `json:"password" validate:"required,min=8"`
	Role     string  `json:"role" validate:"required,oneof=candidate employer recruiter admin"`
}

type UpdateUserRequest struct {
	Phone           *string `json:"phone,omitempty"`
	Status          *string `json:"status,omitempty"`
	IsEmailVerified *bool   `json:"isEmailVerified,omitempty"`
	IsPhoneVerified *bool   `json:"isPhoneVerified,omitempty"`
}

type UserResponse struct {
	ID              int64   `json:"id"`
	Email           string  `json:"email"`
	Phone           *string `json:"phone,omitempty"`
	Role            string  `json:"role"`
	Status          string  `json:"status"`
	IsEmailVerified bool    `json:"isEmailVerified"`
	IsPhoneVerified bool    `json:"isPhoneVerified"`
	LastLoginAt     *string `json:"lastLoginAt,omitempty"`
	CreatedAt       string  `json:"createdAt"`
	UpdatedAt       string  `json:"updatedAt"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type LoginResponse struct {
	AccessToken  string       `json:"accessToken"`
	RefreshToken string       `json:"refreshToken"`
	User         UserResponse `json:"user"`
}

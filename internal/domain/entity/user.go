package entity

import "time"

type User struct {
	ID              int64      `db:"id"`
	Email           string     `db:"email"`
	Phone           *string    `db:"phone"`
	PasswordHash    string     `db:"password_hash"`
	Role            UserRole   `db:"role"`
	Status          UserStatus `db:"status"`
	IsEmailVerified bool       `db:"is_email_verified"`
	IsPhoneVerified bool       `db:"is_phone_verified"`
	LastLoginAt     *time.Time `db:"last_login_at"`
	CreatedAt       time.Time  `db:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at"`
	DeletedAt       *time.Time `db:"deleted_at"`
}

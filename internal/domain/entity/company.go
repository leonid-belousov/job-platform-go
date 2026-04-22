package entity

import "time"

type Company struct {
	ID                 int64     `db:"id"`
	Name               string    `db:"name"`
	Slug               string    `db:"slug"`
	Description        *string   `db:"description"`
	WebsiteURL         *string   `db:"website_url"`
	LogoURL            *string   `db:"logo_url"`
	Country            *string   `db:"country"`
	City               *string   `db:"city"`
	Address            *string   `db:"address"`
	VerificationStatus string    `db:"verification_status"`
	CreatedAt          time.Time `db:"created_at"`
	UpdatedAt          time.Time `db:"updated_at"`
}

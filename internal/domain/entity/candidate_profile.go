package entity

import "time"

type CandidateProfile struct {
	ID              int64      `db:"id"`
	UserID          int64      `db:"user_id"`
	FirstName       string     `db:"first_name"`
	LastName        string     `db:"last_name"`
	MiddleName      *string    `db:"middle_name"`
	BirthDate       *time.Time `db:"birth_date"`
	Gender          *string    `db:"gender"`
	City            *string    `db:"city"`
	Country         *string    `db:"country"`
	DesiredPosition *string    `db:"desired_position"`
	ExperienceYears int        `db:"experience_years"`
	ExpectedSalary  *float64   `db:"expected_salary"`
	SalaryCurrency  *string    `db:"salary_currency"`
	About           *string    `db:"about"`
	IsProfilePublic bool       `db:"is_profile_public"`
	IsSearchActive  bool       `db:"is_search_active"`
	PhotoURL        *string    `db:"photo_url"`
	CreatedAt       time.Time  `db:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at"`
}

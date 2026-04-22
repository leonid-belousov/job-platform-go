package entity

import "time"

type Vacancy struct {
	ID               int64         `db:"id"`
	CompanyID        int64         `db:"company_id"`
	CreatedByUserID  int64         `db:"created_by_user_id"`
	Title            string        `db:"title"`
	Description      string        `db:"description"`
	Requirements     *string       `db:"requirements"`
	Responsibilities *string       `db:"responsibilities"`
	EmploymentType   string        `db:"employment_type"`
	WorkFormat       string        `db:"work_format"`
	ExperienceLevel  string        `db:"experience_level"`
	City             *string       `db:"city"`
	Country          *string       `db:"country"`
	SalaryFrom       *float64      `db:"salary_from"`
	SalaryTo         *float64      `db:"salary_to"`
	SalaryCurrency   *string       `db:"salary_currency"`
	Status           VacancyStatus `db:"status"`
	PublishedAt      *time.Time    `db:"published_at"`
	ArchivedAt       *time.Time    `db:"archived_at"`
	CreatedAt        time.Time     `db:"created_at"`
	UpdatedAt        time.Time     `db:"updated_at"`
}

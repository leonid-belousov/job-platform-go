package entity

import "time"

type EmployerProfile struct {
	ID        int64     `db:"id"`
	UserID    int64     `db:"user_id"`
	CompanyID int64     `db:"company_id"`
	FirstName string    `db:"first_name"`
	LastName  string    `db:"last_name"`
	JobTitle  *string   `db:"job_title"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

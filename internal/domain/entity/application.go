package entity

import "time"

type Application struct {
	ID              int64             `db:"id"`
	VacancyID       int64             `db:"vacancy_id"`
	CandidateUserID int64             `db:"candidate_user_id"`
	ResumeID        *int64            `db:"resume_id"`
	CoverLetter     *string           `db:"cover_letter"`
	Status          ApplicationStatus `db:"status"`
	AppliedAt       time.Time         `db:"applied_at"`
	UpdatedAt       time.Time         `db:"updated_at"`
}

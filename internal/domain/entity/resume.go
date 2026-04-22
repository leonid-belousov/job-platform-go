package entity

import "time"

type Resume struct {
	ID                 int64        `db:"id"`
	CandidateProfileID int64        `db:"candidate_profile_id"`
	Title              string       `db:"title"`
	Summary            *string      `db:"summary"`
	FileURL            *string      `db:"file_url"`
	IsPrimary          bool         `db:"is_primary"`
	IsPublic           bool         `db:"is_public"`
	Status             ResumeStatus `db:"status"`
	CreatedAt          time.Time    `db:"created_at"`
	UpdatedAt          time.Time    `db:"updated_at"`
}

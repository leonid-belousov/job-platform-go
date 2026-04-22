package entity

import "time"

type UserRole string

const (
	UserRoleCandidate UserRole = "candidate"
	UserRoleAdmin     UserRole = "admin"
	UserRoleEmployer  UserRole = "employer"
	UserRoleRecruiter UserRole = "recruiter"
)

type UserStatus string

const (
	UserStatusActive              UserStatus = "active"
	UserStatusBlocked             UserStatus = "blocked"
	UserStatusPendingVerification UserStatus = "pending_verification"
	UserStatusDeleted             UserStatus = "deleted"
)

type VacancyStatus string

const (
	VacancyStatusDraft      VacancyStatus = "draft"
	VacancyStatusModeration VacancyStatus = "moderation"
	VacancyStatusPublished  VacancyStatus = "published"
	VacancyStatusArchived   VacancyStatus = "archived"
	VacancyStatusRejected   VacancyStatus = "rejected"
)

type ApplicationStatus string

const (
	ApplicationStatusSent      ApplicationStatus = "sent"
	ApplicationStatusViewed    ApplicationStatus = "viewed"
	ApplicationStatusInReview  ApplicationStatus = "in_review"
	ApplicationStatusInterview ApplicationStatus = "interview"
	ApplicationStatusRejected  ApplicationStatus = "rejected"
	ApplicationStatusHired     ApplicationStatus = "hired"
)

type ResumeStatus string

const (
	ResumeStatusDraft     ResumeStatus = "draft"
	ResumeStatusPublished ResumeStatus = "published"
	ResumeStatusArchived  ResumeStatus = "archived"
)

type ContentPageStatus string

const (
	ContentPageStatusDraft     ContentPageStatus = "draft"
	ContentPageStatusPublished ContentPageStatus = "published"
	ContentPageStatusArchived  ContentPageStatus = "archived"
)

type Timestamps struct {
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

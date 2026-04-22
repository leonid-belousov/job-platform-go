package dto

type CreateApplicationRequest struct {
	VacancyID   int64   `json:"vacancyId" validate:"required"`
	ResumeID    *int64  `json:"resumeId,omitempty"`
	CoverLetter *string `json:"coverLetter,omitempty"`
}

type UpdateApplicationStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=sent viewed in_review interview rejected hired"`
}

type ApplicationResponse struct {
	ID              int64   `json:"id"`
	VacancyID       int64   `json:"vacancyId"`
	CandidateUserID int64   `json:"candidateUserId"`
	ResumeID        *int64  `json:"resumeId,omitempty"`
	CoverLetter     *string `json:"coverLetter,omitempty"`
	Status          string  `json:"status"`
	AppliedAt       string  `json:"appliedAt"`
	UpdatedAt       string  `json:"updatedAt"`
}

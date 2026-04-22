package dto

type CreateResumeRequest struct {
	Title     string  `json:"title" validate:"required"`
	Summary   *string `json:"summary,omitempty"`
	FileURL   *string `json:"fileUrl,omitempty"`
	IsPrimary bool    `json:"isPrimary"`
	IsPublic  bool    `json:"isPublic"`
}

type UpdateResumeRequest struct {
	Title     *string `json:"title,omitempty"`
	Summary   *string `json:"summary,omitempty"`
	FileURL   *string `json:"fileUrl,omitempty"`
	IsPrimary *bool   `json:"isPrimary,omitempty"`
	IsPublic  *bool   `json:"isPublic,omitempty"`
	Status    *string `json:"status,omitempty"`
}

type ResumeResponse struct {
	ID                 int64   `json:"id"`
	CandidateProfileID int64   `json:"candidateProfileId"`
	Title              string  `json:"title"`
	Summary            *string `json:"summary,omitempty"`
	FileURL            *string `json:"fileUrl,omitempty"`
	IsPrimary          bool    `json:"isPrimary"`
	IsPublic           bool    `json:"isPublic"`
	Status             string  `json:"status"`
	CreatedAt          string  `json:"createdAt"`
	UpdatedAt          string  `json:"updatedAt"`
}

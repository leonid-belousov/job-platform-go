package mapper

import (
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"
	"time"
)

func NewResumeFromCreateRequest(candidateProfileID int64, req dto.CreateResumeRequest) *entity.Resume {
	return &entity.Resume{
		CandidateProfileID: candidateProfileID,
		Title:              req.Title,
		Summary:            req.Summary,
		FileURL:            req.FileURL,
		IsPrimary:          req.IsPrimary,
		IsPublic:           req.IsPublic,
		Status:             entity.ResumeStatusDraft,
	}
}

func ApplyUpdateResumeRequest(m *entity.Resume, req dto.UpdateResumeRequest) {
	if req.Title != nil {
		m.Title = *req.Title
	}
	if req.Summary != nil {
		m.Summary = req.Summary
	}
	if req.FileURL != nil {
		m.FileURL = req.FileURL
	}
	if req.IsPrimary != nil {
		m.IsPrimary = *req.IsPrimary
	}
	if req.IsPublic != nil {
		m.IsPublic = *req.IsPublic
	}
	if req.Status != nil {
		m.Status = entity.ResumeStatus(*req.Status)
	}
}

func ToResumeResponse(m entity.Resume) dto.ResumeResponse {
	return dto.ResumeResponse{
		ID:                 m.ID,
		CandidateProfileID: m.CandidateProfileID,
		Title:              m.Title,
		Summary:            m.Summary,
		FileURL:            m.FileURL,
		IsPrimary:          m.IsPrimary,
		IsPublic:           m.IsPublic,
		Status:             string(m.Status),
		CreatedAt:          m.CreatedAt.Format(time.RFC3339),
		UpdatedAt:          m.UpdatedAt.Format(time.RFC3339),
	}
}

package mapper

import (
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"
	"time"
)

func NewApplicationFromCreateRequest(candidateUserID int64, req dto.CreateApplicationRequest) *entity.Application {
	now := time.Now()

	return &entity.Application{
		VacancyID:       req.VacancyID,
		CandidateUserID: candidateUserID,
		ResumeID:        req.ResumeID,
		CoverLetter:     req.CoverLetter,
		Status:          entity.ApplicationStatusSent,
		AppliedAt:       now,
		UpdatedAt:       now,
	}
}

func ApplyUpdateApplicationStatusRequest(m *entity.Application, req dto.UpdateApplicationStatusRequest) {
	m.Status = entity.ApplicationStatus(req.Status)
}

func ToApplicationResponse(m entity.Application) dto.ApplicationResponse {
	return dto.ApplicationResponse{
		ID:              m.ID,
		VacancyID:       m.VacancyID,
		CandidateUserID: m.CandidateUserID,
		ResumeID:        m.ResumeID,
		CoverLetter:     m.CoverLetter,
		Status:          string(m.Status),
		AppliedAt:       m.AppliedAt.Format(time.RFC3339),
		UpdatedAt:       m.UpdatedAt.Format(time.RFC3339),
	}
}

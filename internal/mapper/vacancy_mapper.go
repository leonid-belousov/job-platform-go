package mapper

import (
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"
	"time"
)

func formatTimePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format(time.RFC3339)
	return &s
}

func NewVacancyFromCreateRequest(createdByUserID int64, req dto.CreateVacancyRequest) *entity.Vacancy {
	return &entity.Vacancy{
		CompanyID:        req.CompanyID,
		CreatedByUserID:  createdByUserID,
		Title:            req.Title,
		Description:      req.Description,
		Requirements:     req.Requirements,
		Responsibilities: req.Responsibilities,
		EmploymentType:   req.EmploymentType,
		WorkFormat:       req.WorkFormat,
		ExperienceLevel:  req.ExperienceLevel,
		City:             req.City,
		Country:          req.Country,
		SalaryFrom:       req.SalaryFrom,
		SalaryTo:         req.SalaryTo,
		SalaryCurrency:   req.SalaryCurrency,
		Status:           entity.VacancyStatusDraft,
	}
}

func ApplyUpdateVacancyRequest(m *entity.Vacancy, req dto.UpdateVacancyRequest) {
	if req.Title != nil {
		m.Title = *req.Title
	}
	if req.Description != nil {
		m.Description = *req.Description
	}
	if req.Requirements != nil {
		m.Requirements = req.Requirements
	}
	if req.Responsibilities != nil {
		m.Responsibilities = req.Responsibilities
	}
	if req.EmploymentType != nil {
		m.EmploymentType = *req.EmploymentType
	}
	if req.WorkFormat != nil {
		m.WorkFormat = *req.WorkFormat
	}
	if req.ExperienceLevel != nil {
		m.ExperienceLevel = *req.ExperienceLevel
	}
	if req.City != nil {
		m.City = req.City
	}
	if req.Country != nil {
		m.Country = req.Country
	}
	if req.SalaryFrom != nil {
		m.SalaryFrom = req.SalaryFrom
	}
	if req.SalaryTo != nil {
		m.SalaryTo = req.SalaryTo
	}
	if req.SalaryCurrency != nil {
		m.SalaryCurrency = req.SalaryCurrency
	}
	if req.Status != nil {
		m.Status = entity.VacancyStatus(*req.Status)
	}
}

func ToVacancyResponse(m entity.Vacancy) dto.VacancyResponse {
	return dto.VacancyResponse{
		ID:               m.ID,
		CompanyID:        m.CompanyID,
		CreatedByUserID:  m.CreatedByUserID,
		Title:            m.Title,
		Description:      m.Description,
		Requirements:     m.Requirements,
		Responsibilities: m.Responsibilities,
		EmploymentType:   m.EmploymentType,
		WorkFormat:       m.WorkFormat,
		ExperienceLevel:  m.ExperienceLevel,
		City:             m.City,
		Country:          m.Country,
		SalaryFrom:       m.SalaryFrom,
		SalaryTo:         m.SalaryTo,
		SalaryCurrency:   m.SalaryCurrency,
		Status:           string(m.Status),
		PublishedAt:      formatTimePtr(m.PublishedAt),
		ArchivedAt:       formatTimePtr(m.ArchivedAt),
		CreatedAt:        m.CreatedAt.Format(time.RFC3339),
		UpdatedAt:        m.UpdatedAt.Format(time.RFC3339),
	}
}

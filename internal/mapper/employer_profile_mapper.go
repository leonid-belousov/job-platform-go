package mapper

import (
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"
	"time"
)

func NewEmployerProfileFromCreateRequest(userID int64, req dto.CreateEmployerProfileRequest) *entity.EmployerProfile {
	return &entity.EmployerProfile{
		UserID:    userID,
		CompanyID: req.CompanyID,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		JobTitle:  req.JobTitle,
	}
}

func ApplyUpdateEmployerProfileRequest(m *entity.EmployerProfile, req dto.UpdateEmployerProfileRequest) {
	if req.FirstName != nil {
		m.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		m.LastName = *req.LastName
	}
	if req.JobTitle != nil {
		m.JobTitle = req.JobTitle
	}
}

func ToEmployerProfileResponse(m entity.EmployerProfile, company *dto.CompanyResponse) dto.EmployerProfileResponse {
	return dto.EmployerProfileResponse{
		ID:        m.ID,
		UserID:    m.UserID,
		CompanyID: m.CompanyID,
		FirstName: m.FirstName,
		LastName:  m.LastName,
		JobTitle:  m.JobTitle,
		CreatedAt: m.CreatedAt.Format(time.RFC3339),
		UpdatedAt: m.UpdatedAt.Format(time.RFC3339),
		Company:   company,
	}
}

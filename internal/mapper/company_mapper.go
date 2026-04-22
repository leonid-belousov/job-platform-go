package mapper

import (
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"
	"time"
)

func NewCompanyFromCreateRequest(req dto.CreateCompanyRequest) *entity.Company {
	return &entity.Company{
		Name:               req.Name,
		Slug:               req.Slug,
		Description:        req.Description,
		WebsiteURL:         req.WebsiteURL,
		LogoURL:            req.LogoURL,
		Country:            req.Country,
		City:               req.City,
		Address:            req.Address,
		VerificationStatus: "pending",
	}
}

func ApplyUpdateCompanyRequest(m *entity.Company, req dto.UpdateCompanyRequest) {
	if req.Name != nil {
		m.Name = *req.Name
	}
	if req.Description != nil {
		m.Description = req.Description
	}
	if req.WebsiteURL != nil {
		m.WebsiteURL = req.WebsiteURL
	}
	if req.LogoURL != nil {
		m.LogoURL = req.LogoURL
	}
	if req.Country != nil {
		m.Country = req.Country
	}
	if req.City != nil {
		m.City = req.City
	}
	if req.Address != nil {
		m.Address = req.Address
	}
	if req.VerificationStatus != nil {
		m.VerificationStatus = *req.VerificationStatus
	}
}

func ToCompanyResponse(m entity.Company) dto.CompanyResponse {
	return dto.CompanyResponse{
		ID:                 m.ID,
		Name:               m.Name,
		Slug:               m.Slug,
		Description:        m.Description,
		WebsiteURL:         m.WebsiteURL,
		LogoURL:            m.LogoURL,
		Country:            m.Country,
		City:               m.City,
		Address:            m.Address,
		VerificationStatus: m.VerificationStatus,
		CreatedAt:          m.CreatedAt.Format(time.RFC3339),
		UpdatedAt:          m.UpdatedAt.Format(time.RFC3339),
	}
}

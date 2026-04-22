package mapper

import (
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"
	"time"
)

func parseDatePtr(v *string) *time.Time {
	if v == nil || *v == "" {
		return nil
	}

	t, err := time.Parse("2006-01-02", *v)
	if err != nil {
		return nil
	}
	return &t
}

func formatDatePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format("2006-01-02")
	return &s
}

func NewCandidateProfileFromCreateRequest(userID int64, req dto.CreateCandidateProfileRequest) *entity.CandidateProfile {
	return &entity.CandidateProfile{
		UserID:          userID,
		FirstName:       req.FirstName,
		LastName:        req.LastName,
		MiddleName:      req.MiddleName,
		BirthDate:       parseDatePtr(req.BirthDate),
		Gender:          req.Gender,
		City:            req.City,
		Country:         req.Country,
		DesiredPosition: req.DesiredPosition,
		ExperienceYears: req.ExperienceYears,
		ExpectedSalary:  req.ExpectedSalary,
		SalaryCurrency:  req.SalaryCurrency,
		About:           req.About,
		IsProfilePublic: req.IsProfilePublic,
		IsSearchActive:  req.IsSearchActive,
		PhotoURL:        req.PhotoURL,
	}
}

func ApplyUpdateCandidateProfileRequest(m *entity.CandidateProfile, req dto.UpdateCandidateProfileRequest) {
	if req.FirstName != nil {
		m.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		m.LastName = *req.LastName
	}
	if req.MiddleName != nil {
		m.MiddleName = req.MiddleName
	}
	if req.BirthDate != nil {
		m.BirthDate = parseDatePtr(req.BirthDate)
	}
	if req.Gender != nil {
		m.Gender = req.Gender
	}
	if req.City != nil {
		m.City = req.City
	}
	if req.Country != nil {
		m.Country = req.Country
	}
	if req.DesiredPosition != nil {
		m.DesiredPosition = req.DesiredPosition
	}
	if req.ExperienceYears != nil {
		m.ExperienceYears = *req.ExperienceYears
	}
	if req.ExpectedSalary != nil {
		m.ExpectedSalary = req.ExpectedSalary
	}
	if req.SalaryCurrency != nil {
		m.SalaryCurrency = req.SalaryCurrency
	}
	if req.About != nil {
		m.About = req.About
	}
	if req.IsProfilePublic != nil {
		m.IsProfilePublic = *req.IsProfilePublic
	}
	if req.IsSearchActive != nil {
		m.IsSearchActive = *req.IsSearchActive
	}
	if req.PhotoURL != nil {
		m.PhotoURL = req.PhotoURL
	}
}

func ToCandidateProfileResponse(m entity.CandidateProfile) dto.CandidateProfileResponse {
	return dto.CandidateProfileResponse{
		ID:              m.ID,
		UserID:          m.UserID,
		FirstName:       m.FirstName,
		LastName:        m.LastName,
		MiddleName:      m.MiddleName,
		BirthDate:       formatDatePtr(m.BirthDate),
		Gender:          m.Gender,
		City:            m.City,
		Country:         m.Country,
		DesiredPosition: m.DesiredPosition,
		ExperienceYears: m.ExperienceYears,
		ExpectedSalary:  m.ExpectedSalary,
		SalaryCurrency:  m.SalaryCurrency,
		About:           m.About,
		IsProfilePublic: m.IsProfilePublic,
		IsSearchActive:  m.IsSearchActive,
		PhotoURL:        m.PhotoURL,
		CreatedAt:       m.CreatedAt.Format(time.RFC3339),
		UpdatedAt:       m.UpdatedAt.Format(time.RFC3339),
	}
}

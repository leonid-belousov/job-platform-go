package dto

type CreateCandidateProfileRequest struct {
	FirstName       string   `json:"firstName" validate:"required"`
	LastName        string   `json:"lastName" validate:"required"`
	MiddleName      *string  `json:"middleName,omitempty"`
	BirthDate       *string  `json:"birthDate,omitempty"`
	Gender          *string  `json:"gender,omitempty"`
	City            *string  `json:"city,omitempty"`
	Country         *string  `json:"country,omitempty"`
	DesiredPosition *string  `json:"desiredPosition,omitempty"`
	ExperienceYears int      `json:"experienceYears"`
	ExpectedSalary  *float64 `json:"expectedSalary,omitempty"`
	SalaryCurrency  *string  `json:"salaryCurrency,omitempty"`
	About           *string  `json:"about,omitempty"`
	IsProfilePublic bool     `json:"isProfilePublic"`
	IsSearchActive  bool     `json:"isSearchActive"`
	PhotoURL        *string  `json:"photoUrl,omitempty"`
}

type UpdateCandidateProfileRequest struct {
	FirstName       *string  `json:"firstName,omitempty"`
	LastName        *string  `json:"lastName,omitempty"`
	MiddleName      *string  `json:"middleName,omitempty"`
	BirthDate       *string  `json:"birthDate,omitempty"`
	Gender          *string  `json:"gender,omitempty"`
	City            *string  `json:"city,omitempty"`
	Country         *string  `json:"country,omitempty"`
	DesiredPosition *string  `json:"desiredPosition,omitempty"`
	ExperienceYears *int     `json:"experienceYears,omitempty"`
	ExpectedSalary  *float64 `json:"expectedSalary,omitempty"`
	SalaryCurrency  *string  `json:"salaryCurrency,omitempty"`
	About           *string  `json:"about,omitempty"`
	IsProfilePublic *bool    `json:"isProfilePublic,omitempty"`
	IsSearchActive  *bool    `json:"isSearchActive,omitempty"`
	PhotoURL        *string  `json:"photoUrl,omitempty"`
}

type CandidateProfileResponse struct {
	ID              int64    `json:"id"`
	UserID          int64    `json:"userId"`
	FirstName       string   `json:"firstName"`
	LastName        string   `json:"lastName"`
	MiddleName      *string  `json:"middleName,omitempty"`
	BirthDate       *string  `json:"birthDate,omitempty"`
	Gender          *string  `json:"gender,omitempty"`
	City            *string  `json:"city,omitempty"`
	Country         *string  `json:"country,omitempty"`
	DesiredPosition *string  `json:"desiredPosition,omitempty"`
	ExperienceYears int      `json:"experienceYears"`
	ExpectedSalary  *float64 `json:"expectedSalary,omitempty"`
	SalaryCurrency  *string  `json:"salaryCurrency,omitempty"`
	About           *string  `json:"about,omitempty"`
	IsProfilePublic bool     `json:"isProfilePublic"`
	IsSearchActive  bool     `json:"isSearchActive"`
	PhotoURL        *string  `json:"photoUrl,omitempty"`
	CreatedAt       string   `json:"createdAt"`
	UpdatedAt       string   `json:"updatedAt"`
}

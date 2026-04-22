package dto

type CreateVacancyRequest struct {
	CompanyID        int64    `json:"companyId" validate:"required"`
	Title            string   `json:"title" validate:"required"`
	Description      string   `json:"description" validate:"required"`
	Requirements     *string  `json:"requirements,omitempty"`
	Responsibilities *string  `json:"responsibilities,omitempty"`
	EmploymentType   string   `json:"employmentType" validate:"required"`
	WorkFormat       string   `json:"workFormat" validate:"required"`
	ExperienceLevel  string   `json:"experienceLevel" validate:"required"`
	City             *string  `json:"city,omitempty"`
	Country          *string  `json:"country,omitempty"`
	SalaryFrom       *float64 `json:"salaryFrom,omitempty"`
	SalaryTo         *float64 `json:"salaryTo,omitempty"`
	SalaryCurrency   *string  `json:"salaryCurrency,omitempty"`
}

type UpdateVacancyRequest struct {
	Title            *string  `json:"title,omitempty"`
	Description      *string  `json:"description,omitempty"`
	Requirements     *string  `json:"requirements,omitempty"`
	Responsibilities *string  `json:"responsibilities,omitempty"`
	EmploymentType   *string  `json:"employmentType,omitempty"`
	WorkFormat       *string  `json:"workFormat,omitempty"`
	ExperienceLevel  *string  `json:"experienceLevel,omitempty"`
	City             *string  `json:"city,omitempty"`
	Country          *string  `json:"country,omitempty"`
	SalaryFrom       *float64 `json:"salaryFrom,omitempty"`
	SalaryTo         *float64 `json:"salaryTo,omitempty"`
	SalaryCurrency   *string  `json:"salaryCurrency,omitempty"`
	Status           *string  `json:"status,omitempty"`
}

type VacancyResponse struct {
	ID               int64    `json:"id"`
	CompanyID        int64    `json:"companyId"`
	CreatedByUserID  int64    `json:"createdByUserId"`
	Title            string   `json:"title"`
	Description      string   `json:"description"`
	Requirements     *string  `json:"requirements,omitempty"`
	Responsibilities *string  `json:"responsibilities,omitempty"`
	EmploymentType   string   `json:"employmentType"`
	WorkFormat       string   `json:"workFormat"`
	ExperienceLevel  string   `json:"experienceLevel"`
	City             *string  `json:"city,omitempty"`
	Country          *string  `json:"country,omitempty"`
	SalaryFrom       *float64 `json:"salaryFrom,omitempty"`
	SalaryTo         *float64 `json:"salaryTo,omitempty"`
	SalaryCurrency   *string  `json:"salaryCurrency,omitempty"`
	Status           string   `json:"status"`
	PublishedAt      *string  `json:"publishedAt,omitempty"`
	ArchivedAt       *string  `json:"archivedAt,omitempty"`
	CreatedAt        string   `json:"createdAt"`
	UpdatedAt        string   `json:"updatedAt"`
}

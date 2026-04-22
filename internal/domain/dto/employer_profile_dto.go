package dto

type CreateEmployerProfileRequest struct {
	CompanyID int64   `json:"companyId" validate:"required"`
	FirstName string  `json:"firstName" validate:"required"`
	LastName  string  `json:"lastName" validate:"required"`
	JobTitle  *string `json:"jobTitle,omitempty"`
}

type UpdateEmployerProfileRequest struct {
	FirstName *string `json:"firstName,omitempty"`
	LastName  *string `json:"lastName,omitempty"`
	JobTitle  *string `json:"jobTitle,omitempty"`
}

type EmployerProfileResponse struct {
	ID        int64            `json:"id"`
	UserID    int64            `json:"userId"`
	CompanyID int64            `json:"companyId"`
	FirstName string           `json:"firstName"`
	LastName  string           `json:"lastName"`
	JobTitle  *string          `json:"jobTitle,omitempty"`
	CreatedAt string           `json:"createdAt"`
	UpdatedAt string           `json:"updatedAt"`
	Company   *CompanyResponse `json:"company,omitempty"`
}

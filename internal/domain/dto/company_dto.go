package dto

type CreateCompanyRequest struct {
	Name        string  `json:"name" validate:"required"`
	Slug        string  `json:"slug" validate:"required"`
	Description *string `json:"description,omitempty"`
	WebsiteURL  *string `json:"websiteUrl,omitempty"`
	LogoURL     *string `json:"logoUrl,omitempty"`
	Country     *string `json:"country,omitempty"`
	City        *string `json:"city,omitempty"`
	Address     *string `json:"address,omitempty"`
}

type UpdateCompanyRequest struct {
	Name               *string `json:"name,omitempty"`
	Description        *string `json:"description,omitempty"`
	WebsiteURL         *string `json:"websiteUrl,omitempty"`
	LogoURL            *string `json:"logoUrl,omitempty"`
	Country            *string `json:"country,omitempty"`
	City               *string `json:"city,omitempty"`
	Address            *string `json:"address,omitempty"`
	VerificationStatus *string `json:"verificationStatus,omitempty"`
}

type CompanyResponse struct {
	ID                 int64   `json:"id"`
	Name               string  `json:"name"`
	Slug               string  `json:"slug"`
	Description        *string `json:"description,omitempty"`
	WebsiteURL         *string `json:"websiteUrl,omitempty"`
	LogoURL            *string `json:"logoUrl,omitempty"`
	Country            *string `json:"country,omitempty"`
	City               *string `json:"city,omitempty"`
	Address            *string `json:"address,omitempty"`
	VerificationStatus string  `json:"verificationStatus"`
	CreatedAt          string  `json:"createdAt"`
	UpdatedAt          string  `json:"updatedAt"`
}

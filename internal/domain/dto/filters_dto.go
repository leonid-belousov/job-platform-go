package dto

type CandidateProfileSearchFilter struct {
	Query           string `form:"q"`
	City            string `form:"city"`
	DesiredPosition string `form:"desiredPosition"`
	ExperienceFrom  string `form:"experienceFrom"`
	SalaryFrom      string `form:"salaryFrom"`
	SalaryTo        string `form:"salaryTo"`
	Page            string `form:"page"`
	PageSize        string `form:"pageSize"`
}

type CompanyListFilter struct {
	Query              string `form:"q"`
	City               string `form:"city"`
	VerificationStatus string `form:"verificationStatus"`
	Page               string `form:"page"`
	PageSize           string `form:"pageSize"`
}

type ResumeListFilter struct {
	Status   string `form:"status"`
	Page     string `form:"page"`
	PageSize string `form:"pageSize"`
}

type VacancyListFilter struct {
	Query           string `form:"q"`
	City            string `form:"city"`
	Country         string `form:"country"`
	EmploymentType  string `form:"employmentType"`
	WorkFormat      string `form:"workFormat"`
	ExperienceLevel string `form:"experienceLevel"`
	SalaryFrom      string `form:"salaryFrom"`
	SalaryTo        string `form:"salaryTo"`
	Page            string `form:"page"`
	PageSize        string `form:"pageSize"`
	SortBy          string `form:"sortBy"`
	SortOrder       string `form:"sortOrder"`
}

type VacancyOwnerListFilter struct {
	Status   string `form:"status"`
	Page     string `form:"page"`
	PageSize string `form:"pageSize"`
}

type ApplicationListFilter struct {
	Status   string `form:"status"`
	Page     string `form:"page"`
	PageSize string `form:"pageSize"`
}

type ContentPageListFilter struct {
	Status   string `form:"status"`
	Lang     string `form:"lang"`
	Page     string `form:"page"`
	PageSize string `form:"pageSize"`
}

type AdminUserListFilter struct {
	Role     string `form:"role"`
	Status   string `form:"status"`
	Query    string `form:"q"`
	Page     string `form:"page"`
	PageSize string `form:"pageSize"`
}

type AdminModerationVacancyFilter struct {
	Page     string `form:"page"`
	PageSize string `form:"pageSize"`
}

type AdminRejectVacancyRequest struct {
	Reason string `json:"reason"`
}

type AdminAuditLogFilter struct {
	AdminUserID string `form:"adminUserId"`
	EntityType  string `form:"entityType"`
	EntityID    string `form:"entityId"`
	ActionType  string `form:"actionType"`
	Page        string `form:"page"`
	PageSize    string `form:"pageSize"`
}

package dto

type ErrorResponse struct {
	Code    string      `json:"code" example:"validation_error"`
	Message string      `json:"message" example:"validation failed"`
	Details interface{} `json:"details,omitempty"`
}

type PageMeta struct {
	Page     int   `json:"page" example:"1"`
	PageSize int   `json:"pageSize" example:"20"`
	Total    int64 `json:"total" example:"150"`
}

type EmptyEnvelope struct {
	Data  interface{}    `json:"data"`
	Meta  interface{}    `json:"meta"`
	Error *ErrorResponse `json:"error,omitempty"`
}

type ErrorEnvelope struct {
	Data  interface{}   `json:"data" `
	Meta  interface{}   `json:"meta" `
	Error ErrorResponse `json:"error"`
}

type UserEnvelope struct {
	Data  UserResponse   `json:"data"`
	Meta  interface{}    `json:"meta" `
	Error *ErrorResponse `json:"error,omitempty"`
}

type UserListEnvelope struct {
	Data  []UserResponse `json:"data"`
	Meta  PageMeta       `json:"meta"`
	Error *ErrorResponse `json:"error,omitempty"`
}

type CandidateProfileEnvelope struct {
	Data  CandidateProfileResponse `json:"data"`
	Meta  interface{}              `json:"meta" `
	Error *ErrorResponse           `json:"error,omitempty"`
}

type CandidateProfileListEnvelope struct {
	Data  []CandidateProfileResponse `json:"data"`
	Meta  PageMeta                   `json:"meta"`
	Error *ErrorResponse             `json:"error,omitempty"`
}

type CompanyEnvelope struct {
	Data  CompanyResponse `json:"data"`
	Meta  interface{}     `json:"meta" `
	Error *ErrorResponse  `json:"error,omitempty"`
}

type CompanyListEnvelope struct {
	Data  []CompanyResponse `json:"data"`
	Meta  PageMeta          `json:"meta"`
	Error *ErrorResponse    `json:"error,omitempty"`
}

type EmployerProfileEnvelope struct {
	Data  EmployerProfileResponse `json:"data"`
	Meta  interface{}             `json:"meta" `
	Error *ErrorResponse          `json:"error,omitempty"`
}

type ResumeEnvelope struct {
	Data  ResumeResponse `json:"data"`
	Meta  interface{}    `json:"meta" `
	Error *ErrorResponse `json:"error,omitempty"`
}

type ResumeListEnvelope struct {
	Data  []ResumeResponse `json:"data"`
	Meta  PageMeta         `json:"meta"`
	Error *ErrorResponse   `json:"error,omitempty"`
}

type VacancyEnvelope struct {
	Data  VacancyResponse `json:"data"`
	Meta  interface{}     `json:"meta" `
	Error *ErrorResponse  `json:"error,omitempty"`
}

type VacancyListEnvelope struct {
	Data  []VacancyResponse `json:"data"`
	Meta  PageMeta          `json:"meta"`
	Error *ErrorResponse    `json:"error,omitempty"`
}

type ApplicationEnvelope struct {
	Data  ApplicationResponse `json:"data"`
	Meta  interface{}         `json:"meta" `
	Error *ErrorResponse      `json:"error,omitempty"`
}

type ApplicationListEnvelope struct {
	Data  []ApplicationResponse `json:"data"`
	Meta  PageMeta              `json:"meta"`
	Error *ErrorResponse        `json:"error,omitempty"`
}

type NotificationEnvelope struct {
	Data  NotificationResponse `json:"data"`
	Meta  interface{}          `json:"meta" `
	Error *ErrorResponse       `json:"error,omitempty"`
}

type NotificationListEnvelope struct {
	Data  []NotificationResponse `json:"data"`
	Meta  PageMeta               `json:"meta"`
	Error *ErrorResponse         `json:"error,omitempty"`
}

type ContentPageEnvelope struct {
	Data  ContentPageResponse `json:"data"`
	Meta  interface{}         `json:"meta" `
	Error *ErrorResponse      `json:"error,omitempty"`
}

type ContentPageListEnvelope struct {
	Data  []ContentPageResponse `json:"data"`
	Meta  PageMeta              `json:"meta"`
	Error *ErrorResponse        `json:"error,omitempty"`
}

type CounterData struct {
	UpdatedCount int64 `json:"updatedCount" example:"12"`
}

type CounterEnvelope struct {
	Data  CounterData    `json:"data"`
	Meta  interface{}    `json:"meta" `
	Error *ErrorResponse `json:"error,omitempty"`
}

type AuthTokenData struct {
	AccessToken  string `json:"accessToken" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	RefreshToken string `json:"refreshToken,omitempty" example:"refresh-token"`
	ExpiresAt    int64  `json:"expiresAt" example:"1712345678"`
	TokenType    string `json:"tokenType" example:"Bearer"`
}

type AuthTokenEnvelope struct {
	Data  AuthTokenData  `json:"data"`
	Meta  interface{}    `json:"meta" `
	Error *ErrorResponse `json:"error,omitempty"`
}

type AdminAuditLogResponse struct {
	ID          int64  `json:"id" example:"1"`
	AdminUserID int64  `json:"adminUserId" example:"10"`
	EntityType  string `json:"entityType" example:"vacancy"`
	EntityID    int64  `json:"entityId" example:"55"`
	ActionType  string `json:"actionType" example:"approve"`
	Details     string `json:"details" example:"Vacancy approved by admin"`
	CreatedAt   string `json:"createdAt" example:"2026-04-21T18:00:00Z"`
}

type AdminAuditLogListEnvelope struct {
	Data  []AdminAuditLogResponse `json:"data"`
	Meta  PageMeta                `json:"meta"`
	Error *ErrorResponse          `json:"error,omitempty"`
}

type ChatEnvelope struct {
	Data  any `json:"data"`
	Meta  any `json:"meta"`
	Error any `json:"error"`
}

type ChatListEnvelope struct {
	Data  []ChatListItemResponse `json:"data"`
	Meta  any                    `json:"meta"`
	Error any                    `json:"error"`
}

type ChatMessagesEnvelope struct {
	Data  []ChatMessageResponse `json:"data"`
	Meta  any                   `json:"meta"`
	Error any                   `json:"error"`
}

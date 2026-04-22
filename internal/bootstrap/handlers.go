package bootstrap

import "job_platform_back/internal/handler"

type Handlers struct {
	Auth             *handler.AuthHandler
	User             *handler.UserHandler
	CandidateProfile *handler.CandidateProfileHandler
	Company          *handler.CompanyHandler
	EmployerProfile  *handler.EmployerProfileHandler
	Resume           *handler.ResumeHandler
	Vacancy          *handler.VacancyHandler
	Application      *handler.ApplicationHandler
	Notification     *handler.NotificationHandler
	ContentPage      *handler.ContentPageHandler
	Admin            *handler.AdminHandler
	Chat             *handler.ChatHandler
	ChatWS           *handler.ChatWSHandler
}

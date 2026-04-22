package bootstrap

import (
	"job_platform_back/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, jwtBundle *JWTBundle, h Handlers) {
	api := router.Group("/api/v1")

	// =========================
	// AUTH
	// =========================
	authGroup := api.Group("/auth")
	{
		authGroup.POST("/register", h.User.Register)
		authGroup.POST("/login", h.Auth.Login)
		authGroup.GET("/refresh", h.Auth.Refresh)
		authGroup.POST("/logout", jwtBundle.Middleware.MiddlewareFunc(), h.Auth.Logout)
	}

	// =========================
	// PUBLIC
	// =========================
	public := api.Group("/")
	{
		// vacancies
		public.GET("/vacancies", h.Vacancy.List)
		public.GET("/vacancies/:id", h.Vacancy.GetByID)

		// companies
		public.GET("/companies", h.Company.List)
		public.GET("/companies/:id", h.Company.GetByID)
		public.GET("/companies/slug/:slug", h.Company.GetBySlug)

		// content pages
		public.GET("/content-pages/:slug", h.ContentPage.GetBySlug)
	}

	// =========================
	// AUTHORIZED
	// =========================
	authorized := api.Group("/")
	authorized.Use(jwtBundle.Middleware.MiddlewareFunc())
	{
		// users
		authorized.GET("/users/me", h.User.GetMe)
		authorized.PATCH("/users/me", h.User.UpdateMe)

		// notifications
		authorized.GET("/notifications/me", h.Notification.GetMyList)
		authorized.GET("/notifications/:id", h.Notification.GetByID)
		authorized.PATCH("/notifications/:id/read", h.Notification.MarkRead)
		authorized.PATCH("/notifications/me/read-all", h.Notification.MarkAllRead)

		// chat
		authorized.POST("/chats", h.Chat.Create)
		authorized.GET("/chats/my", h.Chat.GetMyList)
		authorized.GET("/chats/:id/messages", h.Chat.GetMessages)
		authorized.PATCH("/chats/:id/read", h.Chat.MarkRead)
		authorized.GET("/ws/chat", h.ChatWS.Handle)
	}

	// =========================
	// CANDIDATE
	// =========================
	candidate := api.Group("/")
	candidate.Use(
		jwtBundle.Middleware.MiddlewareFunc(),
		middleware.RequireRoles("candidate"),
	)
	{
		// candidate profile
		candidate.POST("/candidate-profile", h.CandidateProfile.Create)
		candidate.GET("/candidate-profile/me", h.CandidateProfile.GetMe)
		candidate.PATCH("/candidate-profile/me", h.CandidateProfile.UpdateMe)

		// resumes
		candidate.POST("/resumes", h.Resume.Create)
		candidate.GET("/resumes/me", h.Resume.GetMyList)
		candidate.PATCH("/resumes/:id", h.Resume.Update)
		candidate.PATCH("/resumes/:id/archive", h.Resume.Archive)

		// applications
		candidate.POST("/applications", h.Application.Create)
		candidate.GET("/applications/my", h.Application.GetMyList)
		candidate.PATCH("/applications/:id/cancel", h.Application.Cancel)
	}

	// =========================
	// EMPLOYER / RECRUITER
	// =========================
	employer := api.Group("/")
	employer.Use(
		jwtBundle.Middleware.MiddlewareFunc(),
		middleware.RequireRoles("employer", "recruiter"),
	)
	{
		// candidate search
		employer.GET("/candidate-profile", h.CandidateProfile.Search)
		employer.GET("/candidate-profile/user/:userId", h.CandidateProfile.GetByUserID)

		// companies
		employer.POST("/companies", h.Company.Create)
		employer.PATCH("/companies/:id", h.Company.Update)

		// employer profile
		employer.POST("/employer-profile", h.EmployerProfile.Create)
		employer.GET("/employer-profile/me", h.EmployerProfile.GetMe)
		employer.PATCH("/employer-profile/me", h.EmployerProfile.UpdateMe)

		// vacancies
		employer.POST("/vacancies", h.Vacancy.Create)
		employer.GET("/vacancies/my", h.Vacancy.GetMyList)
		employer.GET("/vacancies/:id/manage", h.Vacancy.GetManageByID)
		employer.PATCH("/vacancies/:id", h.Vacancy.Update)
		employer.PATCH("/vacancies/:id/send-to-moderation", h.Vacancy.SendToModeration)
		employer.PATCH("/vacancies/:id/archive", h.Vacancy.Archive)

		// applications
		employer.GET("/applications/:id", h.Application.GetByID)
		employer.GET("/applications/vacancy/:vacancyId", h.Application.GetByVacancy)
		employer.PATCH("/applications/:id/status", h.Application.UpdateStatus)

		// resumes access
		employer.GET("/resumes/:id", h.Resume.GetByID)
	}

	// =========================
	// ADMIN
	// =========================
	admin := api.Group("/admin")
	admin.Use(
		jwtBundle.Middleware.MiddlewareFunc(),
		middleware.RequireRoles("admin"),
	)
	{
		// users
		admin.GET("/users", h.Admin.ListUsers)
		admin.PATCH("/users/:id/block", h.Admin.BlockUser)
		admin.PATCH("/users/:id/unblock", h.Admin.UnblockUser)

		// vacancies moderation
		admin.GET("/vacancies/moderation", h.Admin.VacanciesForModeration)
		admin.PATCH("/vacancies/:id/approve", h.Admin.ApproveVacancy)
		admin.PATCH("/vacancies/:id/reject", h.Admin.RejectVacancy)

		// company moderation
		admin.GET("/companies", h.Admin.ListCompanies)
		admin.PATCH("/companies/:id/verify", h.Admin.VerifyCompany)
		admin.PATCH("/companies/:id/reject-verification", h.Admin.RejectCompanyVerification)

		// content pages
		admin.POST("/content-pages", h.ContentPage.Create)
		admin.GET("/content-pages", h.ContentPage.List)
		admin.GET("/content-pages/id/:id", h.ContentPage.GetByID)
		admin.PATCH("/content-pages/:id", h.ContentPage.Update)
		admin.PATCH("/content-pages/:id/publish", h.ContentPage.Publish)

		// audit logs
		admin.GET("/audit-logs", h.Admin.AuditLogs)

		// admin can publish vacancy directly if needed
		admin.PATCH("/vacancies/:id/publish", h.Vacancy.Publish)
	}
}

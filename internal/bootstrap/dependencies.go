package bootstrap

import (
	"job_platform_back/internal/chat"
	"job_platform_back/internal/handler"
	"job_platform_back/internal/repository"
	"job_platform_back/internal/repository/postgres"
	"job_platform_back/internal/service"

	dbpkg "job_platform_back/internal/database"
)

type Dependencies struct {
	// db-backed repositories
	UserRepo             repository.UserRepository
	CandidateProfileRepo repository.CandidateProfileRepository
	CompanyRepo          repository.CompanyRepository
	EmployerProfileRepo  repository.EmployerProfileRepository
	ResumeRepo           repository.ResumeRepository
	VacancyRepo          repository.VacancyRepository
	ApplicationRepo      repository.ApplicationRepository
	NotificationRepo     repository.NotificationRepository
	ContentPageRepo      repository.ContentPageRepository
	AdminAuditLogRepo    repository.AdminAuditLogRepository
	ChatRepo             repository.ChatRepository

	// services
	AuthService             *service.AuthService
	UserService             *service.UserService
	CandidateProfileService *service.CandidateProfileService
	CompanyService          *service.CompanyService
	EmployerProfileService  *service.EmployerProfileService
	ResumeService           *service.ResumeService
	VacancyService          *service.VacancyService
	ApplicationService      *service.ApplicationService
	NotificationService     *service.NotificationService
	ContentPageService      *service.ContentPageService
	AdminAuditLogService    *service.AdminAuditLogService
	ChatService             *service.ChatService

	// hub
	ChatHub *chat.Hub
}

func BuildDependencies(databaseURL string) (*Dependencies, error) {
	db, err := dbpkg.Connect(databaseURL)
	if err != nil {
		return nil, err
	}

	// repositories
	userRepo := postgres.NewUserRepository(db)
	candidateProfileRepo := postgres.NewCandidateProfileRepository(db)
	companyRepo := postgres.NewCompanyRepository(db)
	employerProfileRepo := postgres.NewEmployerProfileRepository(db)
	resumeRepo := postgres.NewResumeRepository(db)
	vacancyRepo := postgres.NewVacancyRepository(db)
	applicationRepo := postgres.NewApplicationRepository(db)
	notificationRepo := postgres.NewNotificationRepository(db)
	contentPageRepo := postgres.NewContentPageRepository(db)
	adminAuditLogRepo := postgres.NewAdminAuditLogRepository(db)
	chatRepo := postgres.NewChatRepository(db)

	// infrastructure
	hasher := service.NewBcryptHasher()

	// services
	authService := service.NewAuthService(userRepo, hasher)
	userService := service.NewUserService(userRepo, hasher)
	candidateProfileService := service.NewCandidateProfileService(candidateProfileRepo)
	companyService := service.NewCompanyService(companyRepo)
	employerProfileService := service.NewEmployerProfileService(employerProfileRepo, companyRepo)
	resumeService := service.NewResumeService(resumeRepo, candidateProfileRepo)
	vacancyService := service.NewVacancyService(vacancyRepo, companyRepo)
	applicationService := service.NewApplicationService(applicationRepo, vacancyRepo, resumeRepo)
	notificationService := service.NewNotificationService(notificationRepo)
	contentPageService := service.NewContentPageService(contentPageRepo)
	adminAuditLogService := service.NewAdminAuditLogService(adminAuditLogRepo)
	chatService := service.NewChatService(chatRepo)

	//hub
	chatHub := chat.NewHub()
	go chatHub.Run()

	return &Dependencies{
		UserRepo:             userRepo,
		CandidateProfileRepo: candidateProfileRepo,
		CompanyRepo:          companyRepo,
		EmployerProfileRepo:  employerProfileRepo,
		ResumeRepo:           resumeRepo,
		VacancyRepo:          vacancyRepo,
		ApplicationRepo:      applicationRepo,
		NotificationRepo:     notificationRepo,
		ContentPageRepo:      contentPageRepo,
		AdminAuditLogRepo:    adminAuditLogRepo,
		ChatRepo:             chatRepo,

		AuthService:             authService,
		UserService:             userService,
		CandidateProfileService: candidateProfileService,
		CompanyService:          companyService,
		EmployerProfileService:  employerProfileService,
		ResumeService:           resumeService,
		VacancyService:          vacancyService,
		ApplicationService:      applicationService,
		NotificationService:     notificationService,
		ContentPageService:      contentPageService,
		AdminAuditLogService:    adminAuditLogService,
		ChatService:             chatService,

		ChatHub: chatHub,
	}, nil
}

func BuildHandlers(dep *Dependencies, jwtBundle *JWTBundle) Handlers {
	return Handlers{
		Auth:             handler.NewAuthHandler(jwtBundle.Middleware),
		User:             handler.NewUserHandler(dep.UserService),
		CandidateProfile: handler.NewCandidateProfileHandler(dep.CandidateProfileService),
		Company:          handler.NewCompanyHandler(dep.CompanyService),
		EmployerProfile:  handler.NewEmployerProfileHandler(dep.EmployerProfileService),
		Resume:           handler.NewResumeHandler(dep.ResumeService),
		Vacancy:          handler.NewVacancyHandler(dep.VacancyService),
		Application:      handler.NewApplicationHandler(dep.ApplicationService),
		Notification:     handler.NewNotificationHandler(dep.NotificationService),
		ContentPage:      handler.NewContentPageHandler(dep.ContentPageService),
		Admin: handler.NewAdminHandler(
			dep.UserService,
			dep.VacancyService,
			dep.CompanyService,
			dep.AdminAuditLogService,
		),
		Chat:   handler.NewChatHandler(dep.ChatService),
		ChatWS: handler.NewChatWSHandler(dep.ChatService, dep.ChatHub),
	}
}

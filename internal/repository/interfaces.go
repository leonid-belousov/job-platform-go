package repository

import (
	"context"
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"
)

type UserRepository interface {
	GetByID(ctx context.Context, id int64) (*entity.User, error)
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	Create(ctx context.Context, user *entity.User) error
	Update(ctx context.Context, user *entity.User) error
	List(ctx context.Context, filter dto.AdminUserListFilter) ([]entity.User, int64, error)
}

type CandidateProfileRepository interface {
	GetByUserID(ctx context.Context, userID int64) (*entity.CandidateProfile, error)
	Create(ctx context.Context, model *entity.CandidateProfile) error
	Update(ctx context.Context, model *entity.CandidateProfile) error
	Search(ctx context.Context, filter dto.CandidateProfileSearchFilter) ([]entity.CandidateProfile, int64, error)
}

type CompanyRepository interface {
	GetByID(ctx context.Context, id int64) (*entity.Company, error)
	GetBySlug(ctx context.Context, slug string) (*entity.Company, error)
	Create(ctx context.Context, model *entity.Company) error
	Update(ctx context.Context, model *entity.Company) error
	List(ctx context.Context, filter dto.CompanyListFilter) ([]entity.Company, int64, error)
}

type EmployerProfileRepository interface {
	GetByUserID(ctx context.Context, userID int64) (*entity.EmployerProfile, error)
	Create(ctx context.Context, model *entity.EmployerProfile) error
	Update(ctx context.Context, model *entity.EmployerProfile) error
}

type ResumeRepository interface {
	GetByID(ctx context.Context, id int64) (*entity.Resume, error)
	GetByCandidateProfileID(ctx context.Context, candidateProfileID int64, filter dto.ResumeListFilter) ([]entity.Resume, int64, error)
	Create(ctx context.Context, model *entity.Resume) error
	Update(ctx context.Context, model *entity.Resume) error
}

type VacancyRepository interface {
	GetByID(ctx context.Context, id int64) (*entity.Vacancy, error)
	Create(ctx context.Context, model *entity.Vacancy) error
	Update(ctx context.Context, model *entity.Vacancy) error
	List(ctx context.Context, filter dto.VacancyListFilter) ([]entity.Vacancy, int64, error)
	ListByOwner(ctx context.Context, userID int64, filter dto.VacancyOwnerListFilter) ([]entity.Vacancy, int64, error)
	ListForModeration(ctx context.Context, filter dto.AdminModerationVacancyFilter) ([]entity.Vacancy, int64, error)
}

type ApplicationRepository interface {
	GetByID(ctx context.Context, id int64) (*entity.Application, error)
	Create(ctx context.Context, model *entity.Application) error
	Update(ctx context.Context, model *entity.Application) error
	ListByCandidate(ctx context.Context, candidateUserID int64, filter dto.ApplicationListFilter) ([]entity.Application, int64, error)
	ListByVacancy(ctx context.Context, vacancyID int64, filter dto.ApplicationListFilter) ([]entity.Application, int64, error)
}

type NotificationRepository interface {
	GetByID(ctx context.Context, id int64) (*entity.Notification, error)
	Create(ctx context.Context, model *entity.Notification) error
	Update(ctx context.Context, model *entity.Notification) error
	ListByUser(ctx context.Context, userID int64, isRead *bool, page, pageSize int) ([]entity.Notification, int64, error)
	MarkAllRead(ctx context.Context, userID int64) (int64, error)
}

type ContentPageRepository interface {
	GetByID(ctx context.Context, id int64) (*entity.ContentPage, error)
	GetBySlug(ctx context.Context, slug, lang string) (*entity.ContentPage, error)
	Create(ctx context.Context, model *entity.ContentPage) error
	Update(ctx context.Context, model *entity.ContentPage) error
	List(ctx context.Context, filter dto.ContentPageListFilter) ([]entity.ContentPage, int64, error)
}

type AdminAuditLogRepository interface {
	Create(ctx context.Context, model *entity.AdminAuditLog) error
	List(ctx context.Context, filter dto.AdminAuditLogFilter) ([]entity.AdminAuditLog, int64, error)
}

type ChatRepository interface {
	CreateChat(ctx context.Context, chat *entity.Chat) error
	GetChatByApplicationID(ctx context.Context, applicationID int64) (*entity.Chat, error)
	GetChatByID(ctx context.Context, chatID int64) (*entity.Chat, error)

	AddParticipant(ctx context.Context, participant *entity.ChatParticipant) error
	GetParticipantsByChatID(ctx context.Context, chatID int64) ([]entity.ChatParticipant, error)
	IsParticipant(ctx context.Context, chatID, userID int64) (bool, error)

	GetUserChats(ctx context.Context, userID int64) ([]dto.ChatListItemResponse, error)

	CreateMessage(ctx context.Context, message *entity.ChatMessage) error
	GetMessagesByChatID(ctx context.Context, chatID int64, limit, offset int) ([]entity.ChatMessage, error)

	UpdateParticipantLastReadMessage(ctx context.Context, chatID, userID, lastReadMessageID int64) error

	GetApplicationCandidateAndEmployer(ctx context.Context, applicationID int64) (candidateUserID int64, employerUserID int64, err error)

	TouchChat(ctx context.Context, chatID int64) error

	GetMessageByID(ctx context.Context, messageID int64) (*entity.ChatMessage, error)
}

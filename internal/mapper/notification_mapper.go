package mapper

import (
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"
	"time"
)

func NewNotificationFromCreateRequest(req dto.CreateNotificationRequest) *entity.Notification {
	return &entity.Notification{
		UserID:            req.UserID,
		Type:              req.Type,
		Title:             req.Title,
		Message:           req.Message,
		IsRead:            false,
		RelatedEntityType: req.RelatedEntityType,
		RelatedEntityID:   req.RelatedEntityID,
	}
}

func ApplyUpdateNotificationRequest(m *entity.Notification, req dto.UpdateNotificationRequest) {
	if req.IsRead != nil {
		m.IsRead = *req.IsRead
		if *req.IsRead {
			now := time.Now()
			m.ReadAt = &now
		}
	}
}

func ToNotificationResponse(m entity.Notification) dto.NotificationResponse {
	return dto.NotificationResponse{
		ID:                m.ID,
		UserID:            m.UserID,
		Type:              m.Type,
		Title:             m.Title,
		Message:           m.Message,
		IsRead:            m.IsRead,
		RelatedEntityType: m.RelatedEntityType,
		RelatedEntityID:   m.RelatedEntityID,
		CreatedAt:         m.CreatedAt.Format(time.RFC3339),
		ReadAt:            formatTimePtr(m.ReadAt),
	}
}

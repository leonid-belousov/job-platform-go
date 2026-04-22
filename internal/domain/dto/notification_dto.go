package dto

type CreateNotificationRequest struct {
	UserID            int64   `json:"userId"`
	Type              string  `json:"type"`
	Title             string  `json:"title"`
	Message           string  `json:"message"`
	RelatedEntityType *string `json:"relatedEntityType,omitempty"`
	RelatedEntityID   *int64  `json:"relatedEntityId,omitempty"`
}

type UpdateNotificationRequest struct {
	IsRead *bool `json:"isRead,omitempty"`
}

type NotificationResponse struct {
	ID                int64   `json:"id"`
	UserID            int64   `json:"userId"`
	Type              string  `json:"type"`
	Title             string  `json:"title"`
	Message           string  `json:"message"`
	IsRead            bool    `json:"isRead"`
	RelatedEntityType *string `json:"relatedEntityType,omitempty"`
	RelatedEntityID   *int64  `json:"relatedEntityId,omitempty"`
	CreatedAt         string  `json:"createdAt"`
	ReadAt            *string `json:"readAt,omitempty"`
}

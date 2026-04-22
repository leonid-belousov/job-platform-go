package mapper

import (
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"
	"time"
)

func NewContentPageFromCreateRequest(req dto.CreateContentPageRequest) *entity.ContentPage {
	return &entity.ContentPage{
		Slug:            req.Slug,
		LanguageCode:    req.LanguageCode,
		Title:           req.Title,
		Content:         req.Content,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		Status:          entity.ContentPageStatusDraft,
	}
}

func ApplyUpdateContentPageRequest(m *entity.ContentPage, req dto.UpdateContentPageRequest) {
	if req.Title != nil {
		m.Title = *req.Title
	}
	if req.Content != nil {
		m.Content = *req.Content
	}
	if req.MetaTitle != nil {
		m.MetaTitle = req.MetaTitle
	}
	if req.MetaDescription != nil {
		m.MetaDescription = req.MetaDescription
	}
	if req.Status != nil {
		m.Status = entity.ContentPageStatus(*req.Status)
	}
}

func ToContentPageResponse(m entity.ContentPage) dto.ContentPageResponse {
	return dto.ContentPageResponse{
		ID:              m.ID,
		Slug:            m.Slug,
		LanguageCode:    m.LanguageCode,
		Title:           m.Title,
		Content:         m.Content,
		MetaTitle:       m.MetaTitle,
		MetaDescription: m.MetaDescription,
		Status:          string(m.Status),
		PublishedAt:     formatTimePtr(m.PublishedAt),
		CreatedAt:       m.CreatedAt.Format(time.RFC3339),
		UpdatedAt:       m.UpdatedAt.Format(time.RFC3339),
	}
}

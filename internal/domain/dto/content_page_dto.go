package dto

type CreateContentPageRequest struct {
	Slug            string  `json:"slug" validate:"required"`
	LanguageCode    string  `json:"languageCode" validate:"required"`
	Title           string  `json:"title" validate:"required"`
	Content         string  `json:"content" validate:"required"`
	MetaTitle       *string `json:"metaTitle,omitempty"`
	MetaDescription *string `json:"metaDescription,omitempty"`
}

type UpdateContentPageRequest struct {
	Title           *string `json:"title,omitempty"`
	Content         *string `json:"content,omitempty"`
	MetaTitle       *string `json:"metaTitle,omitempty"`
	MetaDescription *string `json:"metaDescription,omitempty"`
	Status          *string `json:"status,omitempty"`
}

type ContentPageResponse struct {
	ID              int64   `json:"id"`
	Slug            string  `json:"slug"`
	LanguageCode    string  `json:"languageCode"`
	Title           string  `json:"title"`
	Content         string  `json:"content"`
	MetaTitle       *string `json:"metaTitle,omitempty"`
	MetaDescription *string `json:"metaDescription,omitempty"`
	Status          string  `json:"status"`
	PublishedAt     *string `json:"publishedAt,omitempty"`
	CreatedAt       string  `json:"createdAt"`
	UpdatedAt       string  `json:"updatedAt"`
}

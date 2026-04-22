package entity

import "time"

type ContentPage struct {
	ID              int64             `db:"id"`
	Slug            string            `db:"slug"`
	LanguageCode    string            `db:"language_code"`
	Title           string            `db:"title"`
	Content         string            `db:"content"`
	MetaTitle       *string           `db:"meta_title"`
	MetaDescription *string           `db:"meta_description"`
	Status          ContentPageStatus `db:"status"`
	PublishedAt     *time.Time        `db:"published_at"`
	CreatedAt       time.Time         `db:"created_at"`
	UpdatedAt       time.Time         `db:"updated_at"`
}

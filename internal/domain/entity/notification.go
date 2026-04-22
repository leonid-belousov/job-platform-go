package entity

import "time"

type Notification struct {
	ID                int64      `db:"id"`
	UserID            int64      `db:"user_id"`
	Type              string     `db:"type"`
	Title             string     `db:"title"`
	Message           string     `db:"message"`
	IsRead            bool       `db:"is_read"`
	RelatedEntityType *string    `db:"related_entity_type"`
	RelatedEntityID   *int64     `db:"related_entity_id"`
	CreatedAt         time.Time  `db:"created_at"`
	ReadAt            *time.Time `db:"read_at"`
}

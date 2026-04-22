package postgres

import (
	"context"
	"job_platform_back/internal/domain/entity"

	"github.com/jmoiron/sqlx"
)

type NotificationRepository struct {
	BaseRepository
}

func NewNotificationRepository(db *sqlx.DB) *NotificationRepository {
	return &NotificationRepository{
		BaseRepository: NewBaseRepository(db),
	}
}

func (r *NotificationRepository) GetByID(ctx context.Context, id int64) (*entity.Notification, error) {
	const query = `
		SELECT
			id, user_id, type, title, message, is_read,
			related_entity_type, related_entity_id, created_at, read_at
		FROM notifications
		WHERE id = $1
	`

	var model entity.Notification
	if err := r.DB().GetContext(ctx, &model, query, id); err != nil {
		return nil, err
	}

	return &model, nil
}

func (r *NotificationRepository) Create(ctx context.Context, model *entity.Notification) error {
	const query = `
		INSERT INTO notifications (
			user_id, type, title, message, is_read,
			related_entity_type, related_entity_id, created_at, read_at
		)
		VALUES (
			:user_id, :type, :title, :message, :is_read,
			:related_entity_type, :related_entity_id, NOW(), :read_at
		)
		RETURNING id, created_at
	`

	rows, err := r.DB().NamedQueryContext(ctx, query, model)
	if err != nil {
		return err
	}
	defer rows.Close()

	if rows.Next() {
		if err := rows.Scan(&model.ID, &model.CreatedAt); err != nil {
			return err
		}
	}

	return nil
}

func (r *NotificationRepository) Update(ctx context.Context, model *entity.Notification) error {
	const query = `
		UPDATE notifications
		SET
			is_read = :is_read,
			read_at = :read_at
		WHERE id = :id
	`

	_, err := r.DB().NamedExecContext(ctx, query, model)
	return err
}

func (r *NotificationRepository) ListByUser(ctx context.Context, userID int64, isRead *bool, page, pageSize int) ([]entity.Notification, int64, error) {
	page, pageSize, offset := normalizePage(page, pageSize)

	base := ` FROM notifications `
	conditions := []string{"user_id = :user_id"}
	args := map[string]interface{}{
		"user_id": userID,
		"limit":   pageSize,
		"offset":  offset,
	}

	if isRead != nil {
		conditions = append(conditions, "is_read = :is_read")
		args["is_read"] = *isRead
	}

	fromWhere := appendWhere(base, conditions)

	countQuery := `SELECT COUNT(*) ` + fromWhere
	var total int64
	countRows, err := r.DB().NamedQueryContext(ctx, countQuery, args)
	if err != nil {
		return nil, 0, err
	}
	defer countRows.Close()

	if countRows.Next() {
		if err := countRows.Scan(&total); err != nil {
			return nil, 0, err
		}
	}

	dataQuery := `
		SELECT
			id, user_id, type, title, message, is_read,
			related_entity_type, related_entity_id, created_at, read_at
	` + fromWhere + `
		ORDER BY created_at DESC
		LIMIT :limit OFFSET :offset
	`

	rows, err := r.DB().NamedQueryContext(ctx, dataQuery, args)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]entity.Notification, 0)
	for rows.Next() {
		var item entity.Notification
		if err := rows.StructScan(&item); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}

	return items, total, nil
}

func (r *NotificationRepository) MarkAllRead(ctx context.Context, userID int64) (int64, error) {
	const query = `
		UPDATE notifications
		SET
			is_read = TRUE,
			read_at = NOW()
		WHERE user_id = $1
		  AND is_read = FALSE
	`

	result, err := r.DB().ExecContext(ctx, query, userID)
	if err != nil {
		return 0, err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	return affected, nil
}

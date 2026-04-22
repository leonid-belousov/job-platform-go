package postgres

import (
	"context"
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"

	"github.com/jmoiron/sqlx"
)

type AdminAuditLogRepository struct {
	BaseRepository
}

func NewAdminAuditLogRepository(db *sqlx.DB) *AdminAuditLogRepository {
	return &AdminAuditLogRepository{
		BaseRepository: NewBaseRepository(db),
	}
}

func (r *AdminAuditLogRepository) Create(ctx context.Context, model *entity.AdminAuditLog) error {
	const query = `
		INSERT INTO admin_audit_logs (
			admin_user_id, action_type, entity_type,
			entity_id, old_value, new_value, comment, created_at
		)
		VALUES (
			:admin_user_id, :action_type, :entity_type,
			:entity_id, :old_value, :new_value, :comment, NOW()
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

func (r *AdminAuditLogRepository) List(ctx context.Context, filter dto.AdminAuditLogFilter) ([]entity.AdminAuditLog, int64, error) {
	_, pageSize, offset := normalizePage(parseInt(filter.Page, 1), parseInt(filter.PageSize, 20))

	base := ` FROM admin_audit_logs `
	conditions := []string{}
	args := map[string]interface{}{
		"limit":  pageSize,
		"offset": offset,
	}

	if filter.AdminUserID != "" {
		conditions = append(conditions, "admin_user_id = :admin_user_id")
		args["admin_user_id"] = parseInt(filter.AdminUserID, 0)
	}
	if filter.EntityType != "" {
		conditions = append(conditions, "entity_type = :entity_type")
		args["entity_type"] = filter.EntityType
	}
	if filter.EntityID != "" {
		conditions = append(conditions, "entity_id = :entity_id")
		args["entity_id"] = parseInt(filter.EntityID, 0)
	}
	if filter.ActionType != "" {
		conditions = append(conditions, "action_type = :action_type")
		args["action_type"] = filter.ActionType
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
			id, admin_user_id, action_type, entity_type,
			entity_id, old_value, new_value, comment, created_at
	` + fromWhere + `
		ORDER BY created_at DESC
		LIMIT :limit OFFSET :offset
	`

	rows, err := r.DB().NamedQueryContext(ctx, dataQuery, args)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]entity.AdminAuditLog, 0)
	for rows.Next() {
		var item entity.AdminAuditLog
		if err := rows.StructScan(&item); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}

	return items, total, nil
}

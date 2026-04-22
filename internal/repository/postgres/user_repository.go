package postgres

import (
	"context"
	"database/sql"
	"errors"
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"

	"github.com/jmoiron/sqlx"
)

type UserRepository struct {
	BaseRepository
}

func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{
		BaseRepository: NewBaseRepository(db),
	}
}

func (r *UserRepository) GetByID(ctx context.Context, id int64) (*entity.User, error) {
	const query = `
		SELECT
			id, email, phone, password_hash, role, status,
			is_email_verified, is_phone_verified,
			last_login_at, created_at, updated_at, deleted_at
		FROM users
		WHERE id = $1
		  AND deleted_at IS NULL
	`

	var model entity.User
	if err := r.DB().GetContext(ctx, &model, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		return nil, err
	}

	return &model, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	const query = `
		SELECT
			id, email, phone, password_hash, role, status,
			is_email_verified, is_phone_verified,
			last_login_at, created_at, updated_at, deleted_at
		FROM users
		WHERE email = $1
		  AND deleted_at IS NULL
	`

	var model entity.User
	if err := r.DB().GetContext(ctx, &model, query, email); err != nil {
		return nil, err
	}

	return &model, nil
}

func (r *UserRepository) Create(ctx context.Context, user *entity.User) error {
	const query = `
		INSERT INTO users (
			email, phone, password_hash, role, status,
			is_email_verified, is_phone_verified,
			last_login_at, created_at, updated_at, deleted_at
		)
		VALUES (
			:email, :phone, :password_hash, :role, :status,
			:is_email_verified, :is_phone_verified,
			:last_login_at, NOW(), NOW(), :deleted_at
		)
		RETURNING id, created_at, updated_at
	`

	rows, err := r.DB().NamedQueryContext(ctx, query, user)
	if err != nil {
		return err
	}
	defer rows.Close()

	if rows.Next() {
		if err := rows.Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt); err != nil {
			return err
		}
	}

	return nil
}

func (r *UserRepository) Update(ctx context.Context, user *entity.User) error {
	const query = `
		UPDATE users
		SET
			phone = :phone,
			status = :status,
			is_email_verified = :is_email_verified,
			is_phone_verified = :is_phone_verified,
			last_login_at = :last_login_at,
			updated_at = NOW()
		WHERE id = :id
	`

	_, err := r.DB().NamedExecContext(ctx, query, user)
	return err
}

func (r *UserRepository) List(ctx context.Context, filter dto.AdminUserListFilter) ([]entity.User, int64, error) {
	_, pageSize, offset := normalizePage(parseInt(filter.Page, 1), parseInt(filter.PageSize, 20))

	base := `
		FROM users
	`
	conditions := []string{"deleted_at IS NULL"}
	args := map[string]interface{}{
		"limit":  pageSize,
		"offset": offset,
	}

	if filter.Role != "" {
		conditions = append(conditions, "role = :role")
		args["role"] = filter.Role
	}
	if filter.Status != "" {
		conditions = append(conditions, "status = :status")
		args["status"] = filter.Status
	}
	if filter.Query != "" {
		conditions = append(conditions, "(email ILIKE '%' || :query || '%' OR phone ILIKE '%' || :query || '%')")
		args["query"] = filter.Query
	}

	fromWhere := appendWhere(base, conditions)

	countQuery := "SELECT COUNT(*) " + fromWhere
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
			id, email, phone, password_hash, role, status,
			is_email_verified, is_phone_verified,
			last_login_at, created_at, updated_at, deleted_at
	` + fromWhere + `
		ORDER BY created_at DESC
		LIMIT :limit OFFSET :offset
	`

	rows, err := r.DB().NamedQueryContext(ctx, dataQuery, args)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]entity.User, 0)
	for rows.Next() {
		var item entity.User
		if err := rows.StructScan(&item); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}

	return items, total, nil
}

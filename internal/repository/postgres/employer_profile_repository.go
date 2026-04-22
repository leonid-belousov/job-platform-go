package postgres

import (
	"context"
	"job_platform_back/internal/domain/entity"

	"github.com/jmoiron/sqlx"
)

type EmployerProfileRepository struct {
	BaseRepository
}

func NewEmployerProfileRepository(db *sqlx.DB) *EmployerProfileRepository {
	return &EmployerProfileRepository{
		BaseRepository: NewBaseRepository(db),
	}
}

func (r *EmployerProfileRepository) GetByUserID(ctx context.Context, userID int64) (*entity.EmployerProfile, error) {
	const query = `
		SELECT
			id, user_id, company_id, first_name, last_name, job_title,
			created_at, updated_at
		FROM employer_profiles
		WHERE user_id = $1
	`

	var model entity.EmployerProfile
	if err := r.DB().GetContext(ctx, &model, query, userID); err != nil {
		return nil, err
	}

	return &model, nil
}

func (r *EmployerProfileRepository) Create(ctx context.Context, model *entity.EmployerProfile) error {
	const query = `
		INSERT INTO employer_profiles (
			user_id, company_id, first_name, last_name, job_title,
			created_at, updated_at
		)
		VALUES (
			:user_id, :company_id, :first_name, :last_name, :job_title,
			NOW(), NOW()
		)
		RETURNING id, created_at, updated_at
	`

	rows, err := r.DB().NamedQueryContext(ctx, query, model)
	if err != nil {
		return err
	}
	defer rows.Close()

	if rows.Next() {
		if err := rows.Scan(&model.ID, &model.CreatedAt, &model.UpdatedAt); err != nil {
			return err
		}
	}

	return nil
}

func (r *EmployerProfileRepository) Update(ctx context.Context, model *entity.EmployerProfile) error {
	const query = `
		UPDATE employer_profiles
		SET
			first_name = :first_name,
			last_name = :last_name,
			job_title = :job_title,
			updated_at = NOW()
		WHERE id = :id
	`

	_, err := r.DB().NamedExecContext(ctx, query, model)
	return err
}

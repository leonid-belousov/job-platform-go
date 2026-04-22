package postgres

import (
	"context"
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"

	"github.com/jmoiron/sqlx"
)

type ApplicationRepository struct {
	BaseRepository
}

func NewApplicationRepository(db *sqlx.DB) *ApplicationRepository {
	return &ApplicationRepository{
		BaseRepository: NewBaseRepository(db),
	}
}

func (r *ApplicationRepository) GetByID(ctx context.Context, id int64) (*entity.Application, error) {
	const query = `
		SELECT
			id, vacancy_id, candidate_user_id, resume_id,
			cover_letter, status, applied_at, updated_at
		FROM applications
		WHERE id = $1
	`

	var model entity.Application
	if err := r.DB().GetContext(ctx, &model, query, id); err != nil {
		return nil, err
	}

	return &model, nil
}

func (r *ApplicationRepository) Create(ctx context.Context, model *entity.Application) error {
	const query = `
		INSERT INTO applications (
			vacancy_id, candidate_user_id, resume_id,
			cover_letter, status, applied_at, updated_at
		)
		VALUES (
			:vacancy_id, :candidate_user_id, :resume_id,
			:cover_letter, :status, :applied_at, :updated_at
		)
		RETURNING id
	`

	rows, err := r.DB().NamedQueryContext(ctx, query, model)
	if err != nil {
		return err
	}
	defer rows.Close()

	if rows.Next() {
		if err := rows.Scan(&model.ID); err != nil {
			return err
		}
	}

	return nil
}

func (r *ApplicationRepository) Update(ctx context.Context, model *entity.Application) error {
	const query = `
		UPDATE applications
		SET
			resume_id = :resume_id,
			cover_letter = :cover_letter,
			status = :status,
			updated_at = :updated_at
		WHERE id = :id
	`

	_, err := r.DB().NamedExecContext(ctx, query, model)
	return err
}

func (r *ApplicationRepository) ListByCandidate(ctx context.Context, candidateUserID int64, filter dto.ApplicationListFilter) ([]entity.Application, int64, error) {
	_, pageSize, offset := normalizePage(parseInt(filter.Page, 1), parseInt(filter.PageSize, 20))

	base := ` FROM applications `
	conditions := []string{"candidate_user_id = :candidate_user_id"}
	args := map[string]interface{}{
		"candidate_user_id": candidateUserID,
		"limit":             pageSize,
		"offset":            offset,
	}

	if filter.Status != "" {
		conditions = append(conditions, "status = :status")
		args["status"] = filter.Status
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
			id, vacancy_id, candidate_user_id, resume_id,
			cover_letter, status, applied_at, updated_at
	` + fromWhere + `
		ORDER BY applied_at DESC
		LIMIT :limit OFFSET :offset
	`

	rows, err := r.DB().NamedQueryContext(ctx, dataQuery, args)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]entity.Application, 0)
	for rows.Next() {
		var item entity.Application
		if err := rows.StructScan(&item); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}

	return items, total, nil
}

func (r *ApplicationRepository) ListByVacancy(ctx context.Context, vacancyID int64, filter dto.ApplicationListFilter) ([]entity.Application, int64, error) {
	_, pageSize, offset := normalizePage(parseInt(filter.Page, 1), parseInt(filter.PageSize, 20))

	base := ` FROM applications `
	conditions := []string{"vacancy_id = :vacancy_id"}
	args := map[string]interface{}{
		"vacancy_id": vacancyID,
		"limit":      pageSize,
		"offset":     offset,
	}

	if filter.Status != "" {
		conditions = append(conditions, "status = :status")
		args["status"] = filter.Status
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
			id, vacancy_id, candidate_user_id, resume_id,
			cover_letter, status, applied_at, updated_at
	` + fromWhere + `
		ORDER BY applied_at DESC
		LIMIT :limit OFFSET :offset
	`

	rows, err := r.DB().NamedQueryContext(ctx, dataQuery, args)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]entity.Application, 0)
	for rows.Next() {
		var item entity.Application
		if err := rows.StructScan(&item); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}

	return items, total, nil
}

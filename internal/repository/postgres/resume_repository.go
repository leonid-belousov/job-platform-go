package postgres

import (
	"context"
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"

	"github.com/jmoiron/sqlx"
)

type ResumeRepository struct {
	BaseRepository
}

func NewResumeRepository(db *sqlx.DB) *ResumeRepository {
	return &ResumeRepository{
		BaseRepository: NewBaseRepository(db),
	}
}

func (r *ResumeRepository) GetByID(ctx context.Context, id int64) (*entity.Resume, error) {
	const query = `
		SELECT
			id, candidate_profile_id, title, summary, file_url,
			is_primary, is_public, status, created_at, updated_at
		FROM resumes
		WHERE id = $1
	`

	var model entity.Resume
	if err := r.DB().GetContext(ctx, &model, query, id); err != nil {
		return nil, err
	}

	return &model, nil
}

func (r *ResumeRepository) GetByCandidateProfileID(ctx context.Context, candidateProfileID int64, filter dto.ResumeListFilter) ([]entity.Resume, int64, error) {
	_, pageSize, offset := normalizePage(parseInt(filter.Page, 1), parseInt(filter.PageSize, 20))

	base := ` FROM resumes `
	conditions := []string{"candidate_profile_id = :candidate_profile_id"}
	args := map[string]interface{}{
		"candidate_profile_id": candidateProfileID,
		"limit":                pageSize,
		"offset":               offset,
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
			id, candidate_profile_id, title, summary, file_url,
			is_primary, is_public, status, created_at, updated_at
	` + fromWhere + `
		ORDER BY is_primary DESC, updated_at DESC
		LIMIT :limit OFFSET :offset
	`

	rows, err := r.DB().NamedQueryContext(ctx, dataQuery, args)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]entity.Resume, 0)
	for rows.Next() {
		var item entity.Resume
		if err := rows.StructScan(&item); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}

	return items, total, nil
}

func (r *ResumeRepository) Create(ctx context.Context, model *entity.Resume) error {
	const query = `
		INSERT INTO resumes (
			candidate_profile_id, title, summary, file_url,
			is_primary, is_public, status, created_at, updated_at
		)
		VALUES (
			:candidate_profile_id, :title, :summary, :file_url,
			:is_primary, :is_public, :status, NOW(), NOW()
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

func (r *ResumeRepository) Update(ctx context.Context, model *entity.Resume) error {
	const query = `
		UPDATE resumes
		SET
			title = :title,
			summary = :summary,
			file_url = :file_url,
			is_primary = :is_primary,
			is_public = :is_public,
			status = :status,
			updated_at = NOW()
		WHERE id = :id
	`

	_, err := r.DB().NamedExecContext(ctx, query, model)
	return err
}

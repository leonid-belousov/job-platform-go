package postgres

import (
	"context"
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"

	"github.com/jmoiron/sqlx"
)

type ContentPageRepository struct {
	BaseRepository
}

func NewContentPageRepository(db *sqlx.DB) *ContentPageRepository {
	return &ContentPageRepository{
		BaseRepository: NewBaseRepository(db),
	}
}

func (r *ContentPageRepository) GetByID(ctx context.Context, id int64) (*entity.ContentPage, error) {
	const query = `
		SELECT
			id, slug, language_code, title, content,
			meta_title, meta_description, status,
			published_at, created_at, updated_at
		FROM content_pages
		WHERE id = $1
	`

	var model entity.ContentPage
	if err := r.DB().GetContext(ctx, &model, query, id); err != nil {
		return nil, err
	}

	return &model, nil
}

func (r *ContentPageRepository) GetBySlug(ctx context.Context, slug, lang string) (*entity.ContentPage, error) {
	const query = `
		SELECT
			id, slug, language_code, title, content,
			meta_title, meta_description, status,
			published_at, created_at, updated_at
		FROM content_pages
		WHERE slug = $1
		  AND language_code = $2
		  AND status = 'published'
	`

	var model entity.ContentPage
	if err := r.DB().GetContext(ctx, &model, query, slug, lang); err != nil {
		return nil, err
	}

	return &model, nil
}

func (r *ContentPageRepository) Create(ctx context.Context, model *entity.ContentPage) error {
	const query = `
		INSERT INTO content_pages (
			slug, language_code, title, content,
			meta_title, meta_description, status,
			published_at, created_at, updated_at
		)
		VALUES (
			:slug, :language_code, :title, :content,
			:meta_title, :meta_description, :status,
			:published_at, NOW(), NOW()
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

func (r *ContentPageRepository) Update(ctx context.Context, model *entity.ContentPage) error {
	const query = `
		UPDATE content_pages
		SET
			title = :title,
			content = :content,
			meta_title = :meta_title,
			meta_description = :meta_description,
			status = :status,
			published_at = :published_at,
			updated_at = NOW()
		WHERE id = :id
	`

	_, err := r.DB().NamedExecContext(ctx, query, model)
	return err
}

func (r *ContentPageRepository) List(ctx context.Context, filter dto.ContentPageListFilter) ([]entity.ContentPage, int64, error) {
	_, pageSize, offset := normalizePage(parseInt(filter.Page, 1), parseInt(filter.PageSize, 20))

	base := ` FROM content_pages `
	conditions := []string{}
	args := map[string]interface{}{
		"limit":  pageSize,
		"offset": offset,
	}

	if filter.Status != "" {
		conditions = append(conditions, "status = :status")
		args["status"] = filter.Status
	}
	if filter.Lang != "" {
		conditions = append(conditions, "language_code = :lang")
		args["lang"] = filter.Lang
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
			id, slug, language_code, title, content,
			meta_title, meta_description, status,
			published_at, created_at, updated_at
	` + fromWhere + `
		ORDER BY updated_at DESC
		LIMIT :limit OFFSET :offset
	`

	rows, err := r.DB().NamedQueryContext(ctx, dataQuery, args)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]entity.ContentPage, 0)
	for rows.Next() {
		var item entity.ContentPage
		if err := rows.StructScan(&item); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}

	return items, total, nil
}

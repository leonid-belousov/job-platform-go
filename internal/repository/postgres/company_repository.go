package postgres

import (
	"context"
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"

	"github.com/jmoiron/sqlx"
)

type CompanyRepository struct {
	BaseRepository
}

func NewCompanyRepository(db *sqlx.DB) *CompanyRepository {
	return &CompanyRepository{
		BaseRepository: NewBaseRepository(db),
	}
}

func (r *CompanyRepository) GetByID(ctx context.Context, id int64) (*entity.Company, error) {
	const query = `
		SELECT
			id, name, slug, description, website_url, logo_url,
			country, city, address, verification_status,
			created_at, updated_at
		FROM companies
		WHERE id = $1
	`

	var model entity.Company
	if err := r.DB().GetContext(ctx, &model, query, id); err != nil {
		return nil, err
	}
	return &model, nil
}

func (r *CompanyRepository) GetBySlug(ctx context.Context, slug string) (*entity.Company, error) {
	const query = `
		SELECT
			id, name, slug, description, website_url, logo_url,
			country, city, address, verification_status,
			created_at, updated_at
		FROM companies
		WHERE slug = $1
	`

	var model entity.Company
	if err := r.DB().GetContext(ctx, &model, query, slug); err != nil {
		return nil, err
	}
	return &model, nil
}

func (r *CompanyRepository) Create(ctx context.Context, model *entity.Company) error {
	const query = `
		INSERT INTO companies (
			name, slug, description, website_url, logo_url,
			country, city, address, verification_status,
			created_at, updated_at
		)
		VALUES (
			:name, :slug, :description, :website_url, :logo_url,
			:country, :city, :address, :verification_status,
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

func (r *CompanyRepository) Update(ctx context.Context, model *entity.Company) error {
	const query = `
		UPDATE companies
		SET
			name = :name,
			description = :description,
			website_url = :website_url,
			logo_url = :logo_url,
			country = :country,
			city = :city,
			address = :address,
			verification_status = :verification_status,
			updated_at = NOW()
		WHERE id = :id
	`

	_, err := r.DB().NamedExecContext(ctx, query, model)
	return err
}

func (r *CompanyRepository) List(ctx context.Context, filter dto.CompanyListFilter) ([]entity.Company, int64, error) {
	_, pageSize, offset := normalizePage(parseInt(filter.Page, 1), parseInt(filter.PageSize, 20))

	base := ` FROM companies `
	conditions := []string{}
	args := map[string]interface{}{
		"limit":  pageSize,
		"offset": offset,
	}

	if filter.Query != "" {
		conditions = append(conditions, `(name ILIKE '%' || :query || '%' OR description ILIKE '%' || :query || '%')`)
		args["query"] = filter.Query
	}
	if filter.City != "" {
		conditions = append(conditions, `city ILIKE '%' || :city || '%'`)
		args["city"] = filter.City
	}
	if filter.VerificationStatus != "" {
		conditions = append(conditions, `verification_status = :verification_status`)
		args["verification_status"] = filter.VerificationStatus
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
			id, name, slug, description, website_url, logo_url,
			country, city, address, verification_status,
			created_at, updated_at
	` + fromWhere + `
		ORDER BY created_at DESC
		LIMIT :limit OFFSET :offset
	`

	rows, err := r.DB().NamedQueryContext(ctx, dataQuery, args)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]entity.Company, 0)
	for rows.Next() {
		var item entity.Company
		if err := rows.StructScan(&item); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}

	return items, total, nil
}

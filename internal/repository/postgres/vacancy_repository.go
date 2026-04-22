package postgres

import (
	"context"
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"

	"github.com/jmoiron/sqlx"
)

type VacancyRepository struct {
	BaseRepository
}

func NewVacancyRepository(db *sqlx.DB) *VacancyRepository {
	return &VacancyRepository{
		BaseRepository: NewBaseRepository(db),
	}
}

func (r *VacancyRepository) GetByID(ctx context.Context, id int64) (*entity.Vacancy, error) {
	const query = `
		SELECT
			id, company_id, created_by_user_id, title, description,
			requirements, responsibilities, employment_type, work_format,
			experience_level, city, country, salary_from, salary_to,
			salary_currency, status, published_at, archived_at,
			created_at, updated_at
		FROM vacancies
		WHERE id = $1
	`

	var model entity.Vacancy
	if err := r.DB().GetContext(ctx, &model, query, id); err != nil {
		return nil, err
	}

	return &model, nil
}

func (r *VacancyRepository) Create(ctx context.Context, model *entity.Vacancy) error {
	const query = `
		INSERT INTO vacancies (
			company_id, created_by_user_id, title, description,
			requirements, responsibilities, employment_type, work_format,
			experience_level, city, country, salary_from, salary_to,
			salary_currency, status, published_at, archived_at,
			created_at, updated_at
		)
		VALUES (
			:company_id, :created_by_user_id, :title, :description,
			:requirements, :responsibilities, :employment_type, :work_format,
			:experience_level, :city, :country, :salary_from, :salary_to,
			:salary_currency, :status, :published_at, :archived_at,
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

func (r *VacancyRepository) Update(ctx context.Context, model *entity.Vacancy) error {
	const query = `
		UPDATE vacancies
		SET
			company_id = :company_id,
			title = :title,
			description = :description,
			requirements = :requirements,
			responsibilities = :responsibilities,
			employment_type = :employment_type,
			work_format = :work_format,
			experience_level = :experience_level,
			city = :city,
			country = :country,
			salary_from = :salary_from,
			salary_to = :salary_to,
			salary_currency = :salary_currency,
			status = :status,
			published_at = :published_at,
			archived_at = :archived_at,
			updated_at = NOW()
		WHERE id = :id
	`

	_, err := r.DB().NamedExecContext(ctx, query, model)
	return err
}

func (r *VacancyRepository) List(ctx context.Context, filter dto.VacancyListFilter) ([]entity.Vacancy, int64, error) {
	_, pageSize, offset := normalizePage(parseInt(filter.Page, 1), parseInt(filter.PageSize, 20))

	base := ` FROM vacancies `
	conditions := []string{"status = 'published'"}
	args := map[string]interface{}{
		"limit":  pageSize,
		"offset": offset,
	}

	if filter.Query != "" {
		conditions = append(conditions, `(title ILIKE '%' || :query || '%' OR description ILIKE '%' || :query || '%' OR requirements ILIKE '%' || :query || '%')`)
		args["query"] = filter.Query
	}
	if filter.City != "" {
		conditions = append(conditions, `city ILIKE '%' || :city || '%'`)
		args["city"] = filter.City
	}
	if filter.Country != "" {
		conditions = append(conditions, `country ILIKE '%' || :country || '%'`)
		args["country"] = filter.Country
	}
	if filter.EmploymentType != "" {
		conditions = append(conditions, `employment_type = :employment_type`)
		args["employment_type"] = filter.EmploymentType
	}
	if filter.WorkFormat != "" {
		conditions = append(conditions, `work_format = :work_format`)
		args["work_format"] = filter.WorkFormat
	}
	if filter.ExperienceLevel != "" {
		conditions = append(conditions, `experience_level = :experience_level`)
		args["experience_level"] = filter.ExperienceLevel
	}
	if filter.SalaryFrom != "" {
		conditions = append(conditions, `(salary_to IS NULL OR salary_to >= :salary_from)`)
		args["salary_from"] = parseInt(filter.SalaryFrom, 0)
	}
	if filter.SalaryTo != "" {
		conditions = append(conditions, `(salary_from IS NULL OR salary_from <= :salary_to)`)
		args["salary_to"] = parseInt(filter.SalaryTo, 0)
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

	orderBy := "published_at DESC NULLS LAST, created_at DESC"
	if filter.SortBy == "salaryFrom" {
		if filter.SortOrder == "asc" {
			orderBy = "salary_from ASC NULLS LAST"
		} else {
			orderBy = "salary_from DESC NULLS LAST"
		}
	}
	if filter.SortBy == "createdAt" {
		if filter.SortOrder == "asc" {
			orderBy = "created_at ASC"
		} else {
			orderBy = "created_at DESC"
		}
	}

	dataQuery := `
		SELECT
			id, company_id, created_by_user_id, title, description,
			requirements, responsibilities, employment_type, work_format,
			experience_level, city, country, salary_from, salary_to,
			salary_currency, status, published_at, archived_at,
			created_at, updated_at
	` + fromWhere + `
		ORDER BY ` + orderBy + `
		LIMIT :limit OFFSET :offset
	`

	rows, err := r.DB().NamedQueryContext(ctx, dataQuery, args)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]entity.Vacancy, 0)
	for rows.Next() {
		var item entity.Vacancy
		if err := rows.StructScan(&item); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}

	return items, total, nil
}

func (r *VacancyRepository) ListByOwner(ctx context.Context, userID int64, filter dto.VacancyOwnerListFilter) ([]entity.Vacancy, int64, error) {
	_, pageSize, offset := normalizePage(parseInt(filter.Page, 1), parseInt(filter.PageSize, 20))

	base := ` FROM vacancies `
	conditions := []string{"created_by_user_id = :user_id"}
	args := map[string]interface{}{
		"user_id": userID,
		"limit":   pageSize,
		"offset":  offset,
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
			id, company_id, created_by_user_id, title, description,
			requirements, responsibilities, employment_type, work_format,
			experience_level, city, country, salary_from, salary_to,
			salary_currency, status, published_at, archived_at,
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

	items := make([]entity.Vacancy, 0)
	for rows.Next() {
		var item entity.Vacancy
		if err := rows.StructScan(&item); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}

	return items, total, nil
}

func (r *VacancyRepository) ListForModeration(ctx context.Context, filter dto.AdminModerationVacancyFilter) ([]entity.Vacancy, int64, error) {
	_, pageSize, offset := normalizePage(parseInt(filter.Page, 1), parseInt(filter.PageSize, 20))

	args := map[string]interface{}{
		"limit":  pageSize,
		"offset": offset,
	}

	countQuery := `SELECT COUNT(*) FROM vacancies WHERE status = 'moderation'`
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
			id, company_id, created_by_user_id, title, description,
			requirements, responsibilities, employment_type, work_format,
			experience_level, city, country, salary_from, salary_to,
			salary_currency, status, published_at, archived_at,
			created_at, updated_at
		FROM vacancies
		WHERE status = 'moderation'
		ORDER BY updated_at DESC
		LIMIT :limit OFFSET :offset
	`

	rows, err := r.DB().NamedQueryContext(ctx, dataQuery, args)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]entity.Vacancy, 0)
	for rows.Next() {
		var item entity.Vacancy
		if err := rows.StructScan(&item); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}

	return items, total, nil
}

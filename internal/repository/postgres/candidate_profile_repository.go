package postgres

import (
	"context"
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/domain/entity"

	"github.com/jmoiron/sqlx"
)

type CandidateProfileRepository struct {
	BaseRepository
}

func NewCandidateProfileRepository(db *sqlx.DB) *CandidateProfileRepository {
	return &CandidateProfileRepository{
		BaseRepository: NewBaseRepository(db),
	}
}

func (r *CandidateProfileRepository) GetByUserID(ctx context.Context, userID int64) (*entity.CandidateProfile, error) {
	const query = `
		SELECT
			id, user_id, first_name, last_name, middle_name, birth_date, gender,
			city, country, desired_position, experience_years, expected_salary,
			salary_currency, about, is_profile_public, is_search_active,
			photo_url, created_at, updated_at
		FROM candidate_profiles
		WHERE user_id = $1
	`

	var model entity.CandidateProfile
	if err := r.DB().GetContext(ctx, &model, query, userID); err != nil {
		return nil, err
	}
	return &model, nil
}

func (r *CandidateProfileRepository) Create(ctx context.Context, model *entity.CandidateProfile) error {
	const query = `
		INSERT INTO candidate_profiles (
			user_id, first_name, last_name, middle_name, birth_date, gender,
			city, country, desired_position, experience_years, expected_salary,
			salary_currency, about, is_profile_public, is_search_active,
			photo_url, created_at, updated_at
		)
		VALUES (
			:user_id, :first_name, :last_name, :middle_name, :birth_date, :gender,
			:city, :country, :desired_position, :experience_years, :expected_salary,
			:salary_currency, :about, :is_profile_public, :is_search_active,
			:photo_url, NOW(), NOW()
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

func (r *CandidateProfileRepository) Update(ctx context.Context, model *entity.CandidateProfile) error {
	const query = `
		UPDATE candidate_profiles
		SET
			first_name = :first_name,
			last_name = :last_name,
			middle_name = :middle_name,
			birth_date = :birth_date,
			gender = :gender,
			city = :city,
			country = :country,
			desired_position = :desired_position,
			experience_years = :experience_years,
			expected_salary = :expected_salary,
			salary_currency = :salary_currency,
			about = :about,
			is_profile_public = :is_profile_public,
			is_search_active = :is_search_active,
			photo_url = :photo_url,
			updated_at = NOW()
		WHERE id = :id
	`

	_, err := r.DB().NamedExecContext(ctx, query, model)
	return err
}

func (r *CandidateProfileRepository) Search(ctx context.Context, filter dto.CandidateProfileSearchFilter) ([]entity.CandidateProfile, int64, error) {
	_, pageSize, offset := normalizePage(parseInt(filter.Page, 1), parseInt(filter.PageSize, 20))

	base := ` FROM candidate_profiles `
	conditions := []string{"is_profile_public = TRUE"}
	args := map[string]interface{}{
		"limit":  pageSize,
		"offset": offset,
	}

	if filter.Query != "" {
		conditions = append(conditions, `(first_name ILIKE '%' || :query || '%' OR last_name ILIKE '%' || :query || '%' OR desired_position ILIKE '%' || :query || '%')`)
		args["query"] = filter.Query
	}
	if filter.City != "" {
		conditions = append(conditions, "city ILIKE '%' || :city || '%'")
		args["city"] = filter.City
	}
	if filter.DesiredPosition != "" {
		conditions = append(conditions, "desired_position ILIKE '%' || :desired_position || '%'")
		args["desired_position"] = filter.DesiredPosition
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
			id, user_id, first_name, last_name, middle_name, birth_date, gender,
			city, country, desired_position, experience_years, expected_salary,
			salary_currency, about, is_profile_public, is_search_active,
			photo_url, created_at, updated_at
	` + fromWhere + `
		ORDER BY updated_at DESC
		LIMIT :limit OFFSET :offset
	`

	rows, err := r.DB().NamedQueryContext(ctx, dataQuery, args)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]entity.CandidateProfile, 0)
	for rows.Next() {
		var item entity.CandidateProfile
		if err := rows.StructScan(&item); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}

	return items, total, nil
}

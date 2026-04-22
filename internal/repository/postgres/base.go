package postgres

import (
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
)

type BaseRepository struct {
	db *sqlx.DB
}

func NewBaseRepository(db *sqlx.DB) BaseRepository {
	return BaseRepository{db: db}
}

func (r BaseRepository) DB() *sqlx.DB {
	return r.db
}

func normalizePage(page, pageSize int) (int, int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	offset := (page - 1) * pageSize
	return page, pageSize, offset
}

func appendWhere(base string, conditions []string) string {
	if len(conditions) == 0 {
		return base
	}
	return base + " WHERE " + strings.Join(conditions, " AND ")
}

func appendOrderLimitOffset(query, orderBy string) string {
	if orderBy != "" {
		query += " ORDER BY " + orderBy
	}
	query += " LIMIT :limit OFFSET :offset"
	return query
}

func iLike(column string, param string) string {
	return fmt.Sprintf("%s ILIKE '%%' || :%s || '%%'", column, param)
}

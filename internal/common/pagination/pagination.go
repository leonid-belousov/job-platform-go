package pagination

import "strconv"

type PageMeta struct {
	Page     int   `json:"page"`
	PageSize int   `json:"pageSize"`
	Total    int64 `json:"total"`
}

func ParsePage(v string, fallback int) int {
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

func BuildPageMeta(pageStr, pageSizeStr string, total int64) PageMeta {
	page := ParsePage(pageStr, 1)
	pageSize := ParsePage(pageSizeStr, 20)
	if pageSize > 100 {
		pageSize = 100
	}

	return PageMeta{
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}
}

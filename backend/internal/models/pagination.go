package models

// PaginationParams holds query parameters for pagination
type PaginationParams struct {
	Page    int `form:"page" binding:"min=1"`
	PerPage int `form:"per_page" binding:"min=1,max=100"`
}

// NewPaginationParams creates pagination params with defaults
func NewPaginationParams(page, perPage int) PaginationParams {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20 // Default to 20 items per page
	}
	return PaginationParams{
		Page:    page,
		PerPage: perPage,
	}
}

// Offset calculates the database offset from page number
func (p PaginationParams) Offset() int {
	return (p.Page - 1) * p.PerPage
}

// Limit returns the per-page limit
func (p PaginationParams) Limit() int {
	return p.PerPage
}

// PaginatedResult wraps paginated data with metadata
type PaginatedResult struct {
	Data       interface{} `json:"data"`
	Page       int         `json:"page"`
	PerPage    int         `json:"per_page"`
	Total      int64       `json:"total"`
	TotalPages int         `json:"total_pages"`
}

// NewPaginatedResult creates a paginated result
func NewPaginatedResult(data interface{}, pagination PaginationParams, total int64) PaginatedResult {
	totalPages := int(total) / pagination.PerPage
	if int(total)%pagination.PerPage > 0 {
		totalPages++
	}

	return PaginatedResult{
		Data:       data,
		Page:       pagination.Page,
		PerPage:    pagination.PerPage,
		Total:      total,
		TotalPages: totalPages,
	}
}

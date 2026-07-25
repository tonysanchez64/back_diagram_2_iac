package dto

// PaginationQuery represents the incoming query parameters for list endpoints.
type PaginationQuery struct {
	Page  int `form:"page" binding:"omitempty,min=1"`
	Limit int `form:"limit" binding:"omitempty,min=1,max=100"`
}

// SetDefaults ensures page and limit values are valid fallbacks.
func (p *PaginationQuery) SetDefaults() {
	if p.Page <= 0 {
		p.Page = 1
	}
	if p.Limit <= 0 {
		p.Limit = 10
	} else if p.Limit > 100 {
		p.Limit = 100
	}
}

// PaginatedResponse wraps list endpoint output with metadata.
type PaginatedResponse struct {
	Total int64       `json:"total"`
	Page  int         `json:"page"`
	Limit int         `json:"limit"`
	Data  interface{} `json:"data"`
}

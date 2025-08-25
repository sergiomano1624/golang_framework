package models

import (
	"time"

	"gorm.io/gorm"
)

type Test struct {
	ID          uint           `json:"id" gorm:"primarykey"`
	Title       string         `json:"title" gorm:"not null;size:255" validate:"required,min=2,max=255"`
	Description string         `json:"description" gorm:"type:text" validate:"max=1000"`
	Score       int            `json:"score" gorm:"not null" validate:"required,min=0,max=100"`
	Active      bool           `json:"active" gorm:"default:true"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

type CreateTestRequest struct {
	Title       string `json:"title" validate:"required,min=2,max=255"`
	Description string `json:"description" validate:"max=1000"`
	Score       int    `json:"score" validate:"required,min=0,max=100"`
	Active      *bool  `json:"active,omitempty"`
}

type UpdateTestRequest struct {
	Title       *string `json:"title,omitempty" validate:"omitempty,min=2,max=255"`
	Description *string `json:"description,omitempty" validate:"omitempty,max=1000"`
	Score       *int    `json:"score,omitempty" validate:"omitempty,min=0,max=100"`
	Active      *bool   `json:"active,omitempty"`
}

type TestResponse struct {
	ID          uint      `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Score       int       `json:"score"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (t *Test) ToResponse() *TestResponse {
	return &TestResponse{
		ID:          t.ID,
		Title:       t.Title,
		Description: t.Description,
		Score:       t.Score,
		Active:      t.Active,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
}

type PaginatedTestsResponse struct {
	Tests      []TestResponse `json:"tests"`
	Total      int64          `json:"total"`
	Page       int            `json:"page"`
	Limit      int            `json:"limit"`
	TotalPages int            `json:"total_pages"`
}

type TestFilters struct {
	Active *bool  `form:"active"`
	Search string `form:"search"`
	Score  *int   `form:"score"`
	Page   int    `form:"page"`
	Limit  int    `form:"limit"`
}

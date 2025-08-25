package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/redis/go-redis/v9"
	"time"

	"gorm.io/gorm"
	"hybrid-go-framework/internal/core"
	"hybrid-go-framework/internal/models"
)

type TestRepository interface {
	Create(ctx context.Context, test *models.Test) error
	GetByID(ctx context.Context, id uint) (*models.Test, error)
	GetAll(ctx context.Context, filters models.TestFilters) (*models.PaginatedTestsResponse, error)
	Update(ctx context.Context, test *models.Test) error
	Delete(ctx context.Context, id uint) error
	GetByTitle(ctx context.Context, title string) (*models.Test, error)
}

type testRepository struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewTestRepository(db *gorm.DB, redis *redis.Client) TestRepository {
	return &testRepository{
		db:    db,
		redis: redis,
	}
}

// Create uses GORM
func (r *testRepository) Create(ctx context.Context, test *models.Test) error {
	if err := r.db.WithContext(ctx).Create(test).Error; err != nil {
		return fmt.Errorf("failed to create test: %w", err)
	}

	r.cacheTest(ctx, test)
	return nil
}

// GetByID uses raw SQL
func (r *testRepository) GetByID(ctx context.Context, id uint) (*models.Test, error) {
	cacheKey := fmt.Sprintf("test:%d", id)
	cached, err := r.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var test models.Test
		if err := json.Unmarshal([]byte(cached), &test); err == nil {
			return &test, nil
		}
	}

	query := `
		SELECT id, title, description, score, active, created_at, updated_at, deleted_at
		FROM tests 
		WHERE id = $1 AND deleted_at IS NULL
	`

	var test models.Test
	var deletedAt sql.NullTime

	row := r.db.Raw(query, id).Row()
	err = row.Scan(
		&test.ID,
		&test.Title,
		&test.Description,
		&test.Score,
		&test.Active,
		&test.CreatedAt,
		&test.UpdatedAt,
		&deletedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, core.ErrRecordNotFound
		}
		return nil, fmt.Errorf("failed to get test by id: %w", err)
	}

	r.cacheTest(ctx, &test)
	return &test, nil
}

// GetAll uses raw SQL
func (r *testRepository) GetAll(ctx context.Context, filters models.TestFilters) (*models.PaginatedTestsResponse, error) {
	if filters.Page <= 0 {
		filters.Page = 1
	}
	if filters.Limit <= 0 {
		filters.Limit = 10
	}
	if filters.Limit > 100 {
		filters.Limit = 100
	}

	offset := (filters.Page - 1) * filters.Limit
	whereClause := "WHERE deleted_at IS NULL"
	args := []interface{}{}
	argIndex := 1

	if filters.Active != nil {
		whereClause += fmt.Sprintf(" AND active = $%d", argIndex)
		args = append(args, *filters.Active)
		argIndex++
	}

	// Count query
	countQuery := "SELECT COUNT(*) FROM tests " + whereClause
	var total int64
	err := r.db.Raw(countQuery, args...).Scan(&total).Error
	if err != nil {
		return nil, fmt.Errorf("failed to count tests: %w", err)
	}

	// Data query
	query := fmt.Sprintf(`
		SELECT id, title, description, score, active, created_at, updated_at
		FROM tests %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, filters.Limit, offset)

	var tests []models.TestResponse
	err = r.db.Raw(query, args...).Scan(&tests).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get tests: %w", err)
	}

	totalPages := int((total + int64(filters.Limit) - 1) / int64(filters.Limit))

	return &models.PaginatedTestsResponse{
		Tests:      tests,
		Total:      total,
		Page:       filters.Page,
		Limit:      filters.Limit,
		TotalPages: totalPages,
	}, nil
}

// Update uses GORM with proper existence check
func (r *testRepository) Update(ctx context.Context, test *models.Test) error {
	// Use Updates with Where to only update existing records
	result := r.db.WithContext(ctx).Model(&models.Test{}).Where("id = ?", test.ID).Updates(test)
	if result.Error != nil {
		return fmt.Errorf("failed to update test: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return core.ErrRecordNotFound
	}

	r.cacheTest(ctx, test)
	return nil
}

// Delete uses raw SQL
func (r *testRepository) Delete(ctx context.Context, id uint) error {
	query := `
		UPDATE tests 
		SET deleted_at = $1, updated_at = $2
		WHERE id = $3 AND deleted_at IS NULL
	`

	now := time.Now()
	result := r.db.Exec(query, now, now, id)
	if result.Error != nil {
		return fmt.Errorf("failed to delete test: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return core.ErrRecordNotFound
	}

	cacheKey := fmt.Sprintf("test:%d", id)
	r.redis.Del(ctx, cacheKey)
	return nil
}

// GetByTitle uses GORM
func (r *testRepository) GetByTitle(ctx context.Context, title string) (*models.Test, error) {
	var test models.Test
	err := r.db.WithContext(ctx).Where("title = ?", title).First(&test).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, core.ErrRecordNotFound
		}
		return nil, fmt.Errorf("failed to get test by title: %w", err)
	}

	r.cacheTest(ctx, &test)
	return &test, nil
}

func (r *testRepository) cacheTest(ctx context.Context, test *models.Test) {
	cacheKey := fmt.Sprintf("test:%d", test.ID)
	testJSON, err := json.Marshal(test)
	if err == nil {
		r.redis.Set(ctx, cacheKey, testJSON, 5*time.Minute)
	}
}

package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"hybrid-go-framework/internal/core"
	"hybrid-go-framework/internal/database"
	"hybrid-go-framework/internal/models"
	"testing"
)

func setupTestRepo(t *testing.T) (TestRepository, func()) {
	db, err := database.NewConnection()
	require.NoError(t, err)

	redisClient := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		DB:   1,
	})

	// Verify Redis connection
	ctx := context.Background()
	_, err = redisClient.Ping(ctx).Result()
	if err != nil {
		t.Skipf("Redis not available, skipping test: %v", err)
	}

	// Clean up database by truncating the tests table
	err = db.Exec("TRUNCATE TABLE tests RESTART IDENTITY").Error
	require.NoError(t, err, "Failed to truncate tests table")

	// Clean up Redis by flushing the test database
	err = redisClient.FlushDB(ctx).Err()
	require.NoError(t, err, "Failed to flush Redis database")

	repo := NewTestRepository(db, redisClient)

	// Return cleanup function
	teardown := func() {
		sqlDB, err := db.DB()
		require.NoError(t, err)
		sqlDB.Close()
		redisClient.Close()
	}

	return repo, teardown
}

func TestTestRepository_Create_Success(t *testing.T) {
	repo, teardown := setupTestRepo(t)
	defer teardown()

	ctx := context.Background()
	test := &models.Test{
		Title:       "Sample Test",
		Description: "Test description",
		Score:       85,
		Active:      true,
	}

	err := repo.Create(ctx, test)

	assert.NoError(t, err, "Create should succeed")
	assert.NotZero(t, test.ID, "Created test should have a non-zero ID")
	assert.NotZero(t, test.CreatedAt, "Created test should have a non-zero CreatedAt")
	assert.NotZero(t, test.UpdatedAt, "Created test should have a non-zero UpdatedAt")

	// Verify Redis cache
	cacheKey := fmt.Sprintf("test:%d", test.ID)
	cached, err := repo.(*testRepository).redis.Get(ctx, cacheKey).Result()
	assert.NoError(t, err, "Test should be cached in Redis")
	var cachedTest models.Test
	err = json.Unmarshal([]byte(cached), &cachedTest)
	assert.NoError(t, err, "Cached test should be valid JSON")
	assert.Equal(t, test.ID, cachedTest.ID, "Cached test should match created test")
}

func TestTestRepository_GetByID_Success(t *testing.T) {
	repo, teardown := setupTestRepo(t)
	defer teardown()

	ctx := context.Background()
	test := &models.Test{
		Title:       "Sample Test",
		Description: "Test description",
		Score:       85,
		Active:      true,
	}
	err := repo.Create(ctx, test)
	require.NoError(t, err, "Failed to create test")

	foundTest, err := repo.GetByID(ctx, test.ID)

	assert.NoError(t, err, "GetByID should succeed")
	assert.Equal(t, test.ID, foundTest.ID, "ID should match")
	assert.Equal(t, test.Title, foundTest.Title, "Title should match")
	assert.Equal(t, test.Description, foundTest.Description, "Description should match")
	assert.Equal(t, test.Score, foundTest.Score, "Score should match")
	assert.Equal(t, test.Active, foundTest.Active, "Active status should match")
}

func TestTestRepository_GetByID_NotFound(t *testing.T) {
	repo, teardown := setupTestRepo(t)
	defer teardown()

	ctx := context.Background()
	_, err := repo.GetByID(ctx, 999)

	assert.Error(t, err, "GetByID should return an error for non-existent ID")
	assert.Equal(t, gorm.ErrRecordNotFound, err, "Error should be ErrRecordNotFound")
}

func TestTestRepository_GetAll_AllTests(t *testing.T) {
	repo, teardown := setupTestRepo(t)
	defer teardown()

	ctx := context.Background()
	tests := []*models.Test{
		{Title: "Test 1", Description: "Desc 1", Score: 85, Active: true},
		{Title: "Test 2", Description: "Desc 2", Score: 90, Active: true},
		{Title: "Test 3", Description: "Desc 3", Score: 95, Active: false},
	}

	for _, test := range tests {
		err := repo.Create(ctx, test)
		require.NoError(t, err, "Failed to create test")
	}

	filters := models.TestFilters{Page: 1, Limit: 10}
	result, err := repo.GetAll(ctx, filters)

	assert.NoError(t, err, "GetAll should succeed")
	assert.Equal(t, 3, len(result.Tests), "Should return all 3 tests")
	assert.Equal(t, int64(3), result.Total, "Total should be 3")
	assert.Equal(t, 1, result.Page, "Page should be 1")
	assert.Equal(t, 1, result.TotalPages, "TotalPages should be 1")
}

func TestTestRepository_GetAll_FilterByActive(t *testing.T) {
	repo, teardown := setupTestRepo(t)
	defer teardown()

	ctx := context.Background()
	tests := []*models.Test{
		{Title: "Test 1", Description: "Desc 1", Score: 85, Active: true},
		{Title: "Test 2", Description: "Desc 2", Score: 90, Active: true},
		{Title: "Test 3", Description: "Desc 3", Score: 95, Active: false},
	}

	for _, test := range tests {
		err := repo.Create(ctx, test)
		require.NoError(t, err, "Failed to create test")
	}

	active := true
	filters := models.TestFilters{Active: &active, Page: 1, Limit: 10}
	result, err := repo.GetAll(ctx, filters)

	assert.NoError(t, err, "GetAll should succeed")
	assert.Equal(t, 3, len(result.Tests), "Should return 3 active tests")
	assert.Equal(t, int64(3), result.Total, "Total should be 3")
	assert.Equal(t, 1, result.Page, "Page should be 1")
	assert.Equal(t, 1, result.TotalPages, "TotalPages should be 1")
}

func TestTestRepository_GetAll_Pagination(t *testing.T) {
	repo, teardown := setupTestRepo(t)
	defer teardown()

	ctx := context.Background()
	tests := []*models.Test{
		{Title: "Test 1", Description: "Desc 1", Score: 85, Active: true},
		{Title: "Test 2", Description: "Desc 2", Score: 90, Active: true},
		{Title: "Test 3", Description: "Desc 3", Score: 95, Active: false},
	}

	for _, test := range tests {
		err := repo.Create(ctx, test)
		require.NoError(t, err, "Failed to create test")
	}

	filters := models.TestFilters{Page: 1, Limit: 2}
	result, err := repo.GetAll(ctx, filters)

	assert.NoError(t, err, "GetAll should succeed")
	assert.Equal(t, 2, len(result.Tests), "Should return 2 tests per page")
	assert.Equal(t, int64(3), result.Total, "Total should be 3")
	assert.Equal(t, 1, result.Page, "Page should be 1")
	assert.Equal(t, 2, result.TotalPages, "TotalPages should be 2")
}

func TestTestRepository_Update_Success(t *testing.T) {
	repo, teardown := setupTestRepo(t)
	defer teardown()

	ctx := context.Background()
	test := &models.Test{
		Title:       "Sample Test",
		Description: "Test description",
		Score:       85,
		Active:      true,
	}
	err := repo.Create(ctx, test)
	require.NoError(t, err, "Failed to create test")

	test.Title = "Updated Test"
	test.Score = 90
	err = repo.Update(ctx, test)

	assert.NoError(t, err, "Update should succeed")

	updatedTest, err := repo.GetByID(ctx, test.ID)
	require.NoError(t, err, "Failed to get updated test")
	assert.Equal(t, "Updated Test", updatedTest.Title, "Title should be updated")
	assert.Equal(t, 90, updatedTest.Score, "Score should be updated")

	// Verify Redis cache
	cacheKey := fmt.Sprintf("test:%d", test.ID)
	cached, err := repo.(*testRepository).redis.Get(ctx, cacheKey).Result()
	assert.NoError(t, err, "Updated test should be cached in Redis")
	var cachedTest models.Test
	err = json.Unmarshal([]byte(cached), &cachedTest)
	assert.NoError(t, err, "Cached test should be valid JSON")
	assert.Equal(t, "Updated Test", cachedTest.Title, "Cached test title should match")
}

func TestTestRepository_Update_NotFound(t *testing.T) {
	repo, teardown := setupTestRepo(t)
	defer teardown()

	ctx := context.Background()
	test := &models.Test{
		ID:          999,
		Title:       "Nonexistent Test",
		Description: "Test description",
		Score:       85,
		Active:      true,
	}
	err := repo.Update(ctx, test)

	assert.Error(t, err, "Update should return an error for non-existent test")
	assert.Equal(t, core.ErrRecordNotFound, err, "Error should be ErrRecordNotFound")
}

func TestTestRepository_Delete_Success(t *testing.T) {
	repo, teardown := setupTestRepo(t)
	defer teardown()

	ctx := context.Background()
	test := &models.Test{
		Title:       "Sample Test",
		Description: "Test description",
		Score:       85,
		Active:      true,
	}
	err := repo.Create(ctx, test)
	require.NoError(t, err, "Failed to create test")

	err = repo.Delete(ctx, test.ID)
	assert.NoError(t, err, "Delete should succeed")

	_, err = repo.GetByID(ctx, test.ID)
	assert.Error(t, err, "GetByID should return an error for deleted test")
	assert.Equal(t, gorm.ErrRecordNotFound, err, "Error should be ErrRecordNotFound")

	// Verify Redis cache
	cacheKey := fmt.Sprintf("test:%d", test.ID)
	_, err = repo.(*testRepository).redis.Get(ctx, cacheKey).Result()
	assert.Error(t, err, "Cache should be cleared after deletion")
	assert.Equal(t, redis.Nil, err, "Cache should return redis.Nil")
}

func TestTestRepository_GetByTitle_Success(t *testing.T) {
	repo, teardown := setupTestRepo(t)
	defer teardown()

	ctx := context.Background()
	test := &models.Test{
		Title:       "Sample Test",
		Description: "Test description",
		Score:       85,
		Active:      true,
	}
	err := repo.Create(ctx, test)
	require.NoError(t, err, "Failed to create test")

	foundTest, err := repo.GetByTitle(ctx, "Sample Test")

	assert.NoError(t, err, "GetByTitle should succeed")
	assert.Equal(t, test.ID, foundTest.ID, "ID should match")
	assert.Equal(t, test.Title, foundTest.Title, "Title should match")
}

func TestTestRepository_GetByTitle_NotFound(t *testing.T) {
	repo, teardown := setupTestRepo(t)
	defer teardown()

	ctx := context.Background()
	_, err := repo.GetByTitle(ctx, "Nonexistent Test")

	assert.Error(t, err, "GetByTitle should return an error for non-existent title")
	assert.Equal(t, gorm.ErrRecordNotFound, err, "Error should be ErrRecordNotFound")
}

func boolPtr(b bool) *bool {
	return &b
}

func intPtr(i int) *int {
	return &i
}

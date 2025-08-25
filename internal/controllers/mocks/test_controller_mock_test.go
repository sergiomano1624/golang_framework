package mocks

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"hybrid-go-framework/internal/core"
	"hybrid-go-framework/internal/models"
)

func TestMockTestService_CreateTest(t *testing.T) {
	// Setup
	mockService := NewMockTestService()
	ctx := context.Background()
	req := &models.CreateTestRequest{
		Title:       "Test Title",
		Description: "Test Description",
		Score:       100,
		Active:      boolPtr(true),
	}
	expectedResponse := &models.TestResponse{
		ID:          1,
		Title:       req.Title,
		Description: req.Description,
		Score:       req.Score,
		Active:      *req.Active,
		CreatedAt:   time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
	}

	// Test: Successful response
	t.Run("Success", func(t *testing.T) {
		mockService.On("CreateTest", ctx, req).Return(expectedResponse, nil).Once()

		response, err := mockService.CreateTest(ctx, req)

		assert.NoError(t, err)
		assertTestResponseEqual(t, expectedResponse, response)
		mockService.AssertExpectations(t)
	})

	// Test: Error response
	t.Run("Error", func(t *testing.T) {
		mockService.On("CreateTest", ctx, req).Return((*models.TestResponse)(nil), core.ErrDuplicateEntry).Once()

		response, err := mockService.CreateTest(ctx, req)

		assert.ErrorIs(t, err, core.ErrDuplicateEntry)
		assert.Nil(t, response)
		mockService.AssertExpectations(t)
	})
}

func TestMockTestService_GetTestByID(t *testing.T) {
	// Setup
	mockService := NewMockTestService()
	ctx := context.Background()
	id := uint(1)
	expectedResponse := &models.TestResponse{
		ID:          id,
		Title:       "Test Title",
		Description: "Test Description",
		Score:       100,
		Active:      true,
		CreatedAt:   time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
	}

	// Test: Successful response
	t.Run("Success", func(t *testing.T) {
		mockService.On("GetTestByID", ctx, id).Return(expectedResponse, nil).Once()

		response, err := mockService.GetTestByID(ctx, id)

		assert.NoError(t, err)
		assertTestResponseEqual(t, expectedResponse, response)
		mockService.AssertExpectations(t)
	})

	// Test: Error response
	t.Run("Error", func(t *testing.T) {
		mockService.On("GetTestByID", ctx, id).Return((*models.TestResponse)(nil), core.ErrRecordNotFound).Once()

		response, err := mockService.GetTestByID(ctx, id)

		assert.ErrorIs(t, err, core.ErrRecordNotFound)
		assert.Nil(t, response)
		mockService.AssertExpectations(t)
	})
}

func TestMockTestService_GetTests(t *testing.T) {
	// Setup
	mockService := NewMockTestService()
	ctx := context.Background()
	filters := models.TestFilters{
		Page:   1,
		Limit:  10,
		Active: boolPtr(true),
	}
	expectedResponse := &models.PaginatedTestsResponse{
		Tests: []models.TestResponse{{
			ID:          1,
			Title:       "Test 1",
			Description: "",
			Score:       0,
			Active:      false,
			CreatedAt:   time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
			UpdatedAt:   time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
		}},
		Total:      1,
		Page:       1,
		Limit:      10,
		TotalPages: 1,
	}

	// Test: Successful response
	t.Run("Success", func(t *testing.T) {
		mockService.On("GetTests", ctx, filters).Return(expectedResponse, nil).Once()

		response, err := mockService.GetTests(ctx, filters)

		assert.NoError(t, err)
		assertPaginatedTestsResponseEqual(t, expectedResponse, response)
		mockService.AssertExpectations(t)
	})

	// Test: Error response
	t.Run("Error", func(t *testing.T) {
		mockService.On("GetTests", ctx, filters).Return((*models.PaginatedTestsResponse)(nil), core.ErrInvalidInput).Once()

		response, err := mockService.GetTests(ctx, filters)

		assert.ErrorIs(t, err, core.ErrInvalidInput)
		assert.Nil(t, response)
		mockService.AssertExpectations(t)
	})
}

func TestMockTestService_UpdateTest(t *testing.T) {
	// Setup
	mockService := NewMockTestService()
	ctx := context.Background()
	id := uint(1)
	req := &models.UpdateTestRequest{
		Title:       stringPtr("Updated Title"),
		Description: stringPtr("Updated Description"),
	}
	expectedResponse := &models.TestResponse{
		ID:          id,
		Title:       *req.Title,
		Description: *req.Description,
		Score:       100,
		Active:      true,
		CreatedAt:   time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
	}

	// Test: Successful response
	t.Run("Success", func(t *testing.T) {
		mockService.On("UpdateTest", ctx, id, req).Return(expectedResponse, nil).Once()

		response, err := mockService.UpdateTest(ctx, id, req)

		assert.NoError(t, err)
		assertTestResponseEqual(t, expectedResponse, response)
		mockService.AssertExpectations(t)
	})

	// Test: Error response
	t.Run("Error", func(t *testing.T) {
		mockService.On("UpdateTest", ctx, id, req).Return((*models.TestResponse)(nil), core.ErrRecordNotFound).Once()

		response, err := mockService.UpdateTest(ctx, id, req)

		assert.ErrorIs(t, err, core.ErrRecordNotFound)
		assert.Nil(t, response)
		mockService.AssertExpectations(t)
	})
}

func TestMockTestService_DeleteTest(t *testing.T) {
	// Setup
	mockService := NewMockTestService()
	ctx := context.Background()
	id := uint(1)

	// Test: Successful response
	t.Run("Success", func(t *testing.T) {
		mockService.On("DeleteTest", ctx, id).Return(nil).Once()

		err := mockService.DeleteTest(ctx, id)

		assert.NoError(t, err)
		mockService.AssertExpectations(t)
	})

	// Test: Error response
	t.Run("Error", func(t *testing.T) {
		mockService.On("DeleteTest", ctx, id).Return(core.ErrRecordNotFound).Once()

		err := mockService.DeleteTest(ctx, id)

		assert.ErrorIs(t, err, core.ErrRecordNotFound)
		mockService.AssertExpectations(t)
	})
}

func TestMockTestService_GetTestByTitle(t *testing.T) {
	// Setup
	mockService := NewMockTestService()
	ctx := context.Background()
	title := "Test Title"
	expectedResponse := &models.TestResponse{
		ID:          1,
		Title:       title,
		Description: "Test Description",
		Score:       100,
		Active:      true,
		CreatedAt:   time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
	}

	// Test: Successful response
	t.Run("Success", func(t *testing.T) {
		mockService.On("GetTestByTitle", ctx, title).Return(expectedResponse, nil).Once()

		response, err := mockService.GetTestByTitle(ctx, title)

		assert.NoError(t, err)
		assertTestResponseEqual(t, expectedResponse, response)
		mockService.AssertExpectations(t)
	})

	// Test: Error response
	t.Run("Error", func(t *testing.T) {
		mockService.On("GetTestByTitle", ctx, title).Return((*models.TestResponse)(nil), core.ErrRecordNotFound).Once()

		response, err := mockService.GetTestByTitle(ctx, title)

		assert.ErrorIs(t, err, core.ErrRecordNotFound)
		assert.Nil(t, response)
		mockService.AssertExpectations(t)
	})
}

// Helper function to compare TestResponse fields
func assertTestResponseEqual(t *testing.T, expected, actual *models.TestResponse) {
	assert.Equal(t, expected.ID, actual.ID, "ID mismatch")
	assert.Equal(t, expected.Title, actual.Title, "Title mismatch")
	assert.Equal(t, expected.Description, actual.Description, "Description mismatch")
	assert.Equal(t, expected.Score, actual.Score, "Score mismatch")
	assert.Equal(t, expected.Active, actual.Active, "Active mismatch")
}

// Helper function to compare PaginatedTestsResponse fields
func assertPaginatedTestsResponseEqual(t *testing.T, expected, actual *models.PaginatedTestsResponse) {
	assert.Equal(t, expected.Total, actual.Total, "Total mismatch")
	assert.Equal(t, expected.Page, actual.Page, "Page mismatch")
	assert.Equal(t, expected.Limit, actual.Limit, "Limit mismatch")
	assert.Equal(t, expected.TotalPages, actual.TotalPages, "TotalPages mismatch")
	assert.Equal(t, len(expected.Tests), len(actual.Tests), "Tests length mismatch")
	for i := range expected.Tests {
		assertTestResponseEqual(t, &expected.Tests[i], &actual.Tests[i])
	}
}

// Helper function
func boolPtr(b bool) *bool {
	return &b
}

func stringPtr(s string) *string {
	return &s
}

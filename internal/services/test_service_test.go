package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"hybrid-go-framework/internal/core"
	"hybrid-go-framework/internal/models"
	"hybrid-go-framework/test/mocks"
)

// CreateTest Test Cases
func TestService_CreateTest_SuccessfulCreation(t *testing.T) {
	mockRepo := &mocks.MockTestRepository{}
	request := &models.CreateTestRequest{
		Title:       "Sample Test",
		Description: "Test description",
		Score:       85,
	}

	// Fix: Use (*models.Test)(nil) instead of nil
	mockRepo.On("GetByTitle", mock.Anything, "Sample Test").Return((*models.Test)(nil), core.ErrRecordNotFound)
	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*models.Test")).Return(nil).Run(func(args mock.Arguments) {
		test := args.Get(1).(*models.Test)
		test.ID = 1
	})

	service := NewTestService(mockRepo)
	ctx := context.Background()

	result, err := service.CreateTest(ctx, request)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, request.Title, result.Title)
	assert.Equal(t, request.Description, result.Description)
	assert.Equal(t, request.Score, result.Score)
	assert.True(t, result.Active) // Default active should be true

	mockRepo.AssertExpectations(t)
}

func TestService_CreateTest_SuccessfulCreationWithActiveFlag(t *testing.T) {
	mockRepo := &mocks.MockTestRepository{}
	active := false
	request := &models.CreateTestRequest{
		Title:       "Sample Test",
		Description: "Test description",
		Score:       85,
		Active:      &active,
	}

	mockRepo.On("GetByTitle", mock.Anything, "Sample Test").Return((*models.Test)(nil), core.ErrRecordNotFound)
	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*models.Test")).Return(nil).Run(func(args mock.Arguments) {
		test := args.Get(1).(*models.Test)
		test.ID = 1
	})

	service := NewTestService(mockRepo)
	ctx := context.Background()

	result, err := service.CreateTest(ctx, request)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, request.Title, result.Title)
	assert.False(t, result.Active)

	mockRepo.AssertExpectations(t)
}

func TestService_CreateTest_TitleAlreadyExists(t *testing.T) {
	mockRepo := &mocks.MockTestRepository{}
	request := &models.CreateTestRequest{
		Title:       "Existing Test",
		Description: "Test description",
		Score:       85,
	}

	existingTest := &models.Test{ID: 1, Title: "Existing Test"}
	mockRepo.On("GetByTitle", mock.Anything, "Existing Test").Return(existingTest, nil)

	service := NewTestService(mockRepo)
	ctx := context.Background()

	result, err := service.CreateTest(ctx, request)

	assert.Error(t, err)
	assert.Equal(t, core.ErrDuplicateEntry, err)
	assert.Nil(t, result)

	mockRepo.AssertExpectations(t)
}

func TestService_CreateTest_RepositoryCreateError(t *testing.T) {
	mockRepo := &mocks.MockTestRepository{}
	request := &models.CreateTestRequest{
		Title:       "Sample Test",
		Description: "Test description",
		Score:       85,
	}

	mockRepo.On("GetByTitle", mock.Anything, "Sample Test").Return((*models.Test)(nil), core.ErrRecordNotFound)
	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*models.Test")).Return(errors.New("database error"))

	service := NewTestService(mockRepo)
	ctx := context.Background()

	result, err := service.CreateTest(ctx, request)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to create test")
	assert.Nil(t, result)

	mockRepo.AssertExpectations(t)
}

func TestService_CreateTest_GetByTitleError(t *testing.T) {
	mockRepo := &mocks.MockTestRepository{}
	request := &models.CreateTestRequest{
		Title:       "Sample Test",
		Description: "Test description",
		Score:       85,
	}

	mockRepo.On("GetByTitle", mock.Anything, "Sample Test").Return((*models.Test)(nil), errors.New("database connection error"))

	service := NewTestService(mockRepo)
	ctx := context.Background()

	result, err := service.CreateTest(ctx, request)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to validate test")
	assert.Nil(t, result)

	mockRepo.AssertExpectations(t)
}

// GetTestByID Test Cases
func TestService_GetTestByID_SuccessfulRetrieval(t *testing.T) {
	mockRepo := &mocks.MockTestRepository{}
	testID := uint(1)

	test := &models.Test{
		ID:          1,
		Title:       "Sample Test",
		Description: "Test description",
		Score:       85,
		Active:      true,
	}
	mockRepo.On("GetByID", mock.Anything, testID).Return(test, nil)

	service := NewTestService(mockRepo)
	ctx := context.Background()

	result, err := service.GetTestByID(ctx, testID)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, testID, result.ID)
	assert.Equal(t, test.Title, result.Title)
	assert.Equal(t, test.Description, result.Description)
	assert.Equal(t, test.Score, result.Score)
	assert.Equal(t, test.Active, result.Active)

	mockRepo.AssertExpectations(t)
}

func TestService_GetTestByID_TestNotFound(t *testing.T) {
	mockRepo := &mocks.MockTestRepository{}
	testID := uint(999)

	mockRepo.On("GetByID", mock.Anything, testID).Return((*models.Test)(nil), core.ErrRecordNotFound)

	service := NewTestService(mockRepo)
	ctx := context.Background()

	result, err := service.GetTestByID(ctx, testID)

	assert.Error(t, err)
	assert.Equal(t, core.ErrRecordNotFound, err)
	assert.Nil(t, result)

	mockRepo.AssertExpectations(t)
}

func TestService_GetTestByID_RepositoryError(t *testing.T) {
	mockRepo := &mocks.MockTestRepository{}
	testID := uint(1)

	mockRepo.On("GetByID", mock.Anything, testID).Return((*models.Test)(nil), errors.New("database error"))

	service := NewTestService(mockRepo)
	ctx := context.Background()

	result, err := service.GetTestByID(ctx, testID)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to get test")
	assert.Nil(t, result)

	mockRepo.AssertExpectations(t)
}

// GetTests Test Cases
func TestService_GetTests_SuccessfulRetrieval(t *testing.T) {
	mockRepo := &mocks.MockTestRepository{}

	expectedResponse := &models.PaginatedTestsResponse{
		Tests: []models.TestResponse{
			{ID: 1, Title: "Test 1", Description: "Desc 1", Score: 85, Active: true},
			{ID: 2, Title: "Test 2", Description: "Desc 2", Score: 90, Active: true},
		},
		Total:      2,
		Page:       1,
		Limit:      10,
		TotalPages: 1,
	}

	filters := models.TestFilters{Page: 1, Limit: 10}
	mockRepo.On("GetAll", mock.Anything, filters).Return(expectedResponse, nil)

	service := NewTestService(mockRepo)
	ctx := context.Background()

	result, err := service.GetTests(ctx, filters)

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, result)
	assert.Equal(t, 2, len(result.Tests))
	assert.Equal(t, int64(2), result.Total)

	mockRepo.AssertExpectations(t)
}

func TestService_GetTests_WithFilters(t *testing.T) {
	mockRepo := &mocks.MockTestRepository{}
	active := true

	expectedResponse := &models.PaginatedTestsResponse{
		Tests: []models.TestResponse{
			{ID: 1, Title: "Active Test", Description: "Desc 1", Score: 85, Active: true},
		},
		Total:      1,
		Page:       1,
		Limit:      10,
		TotalPages: 1,
	}

	filters := models.TestFilters{Active: &active, Page: 1, Limit: 10}
	mockRepo.On("GetAll", mock.Anything, filters).Return(expectedResponse, nil)

	service := NewTestService(mockRepo)
	ctx := context.Background()

	result, err := service.GetTests(ctx, filters)

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, result)
	assert.Equal(t, 1, len(result.Tests))
	assert.True(t, result.Tests[0].Active)

	mockRepo.AssertExpectations(t)
}

func TestService_GetTests_RepositoryError(t *testing.T) {
	mockRepo := &mocks.MockTestRepository{}

	filters := models.TestFilters{Page: 1, Limit: 10}
	mockRepo.On("GetAll", mock.Anything, filters).Return((*models.PaginatedTestsResponse)(nil), errors.New("database error"))

	service := NewTestService(mockRepo)
	ctx := context.Background()

	result, err := service.GetTests(ctx, filters)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to get tests")
	assert.Nil(t, result)

	mockRepo.AssertExpectations(t)
}

// UpdateTest Test Cases
func TestService_UpdateTest_SuccessfulUpdate(t *testing.T) {
	mockRepo := &mocks.MockTestRepository{}
	testID := uint(1)

	existingTest := &models.Test{
		ID:          1,
		Title:       "Sample Test",
		Description: "Test description",
		Score:       85,
		Active:      true,
	}

	request := &models.UpdateTestRequest{
		Title: stringPtr("Updated Test"),
		Score: intPtr(90),
	}

	mockRepo.On("GetByID", mock.Anything, testID).Return(existingTest, nil)
	mockRepo.On("GetByTitle", mock.Anything, "Updated Test").Return((*models.Test)(nil), core.ErrRecordNotFound)
	mockRepo.On("Update", mock.Anything, mock.AnythingOfType("*models.Test")).Return(nil)

	service := NewTestService(mockRepo)
	ctx := context.Background()

	result, err := service.UpdateTest(ctx, testID, request)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Updated Test", result.Title)
	assert.Equal(t, 90, result.Score)

	mockRepo.AssertExpectations(t)
}

func TestService_UpdateTest_PartialUpdate(t *testing.T) {
	mockRepo := &mocks.MockTestRepository{}
	testID := uint(1)

	existingTest := &models.Test{
		ID:          1,
		Title:       "Sample Test",
		Description: "Test description",
		Score:       85,
		Active:      true,
	}

	request := &models.UpdateTestRequest{
		Score: intPtr(95),
	}

	mockRepo.On("GetByID", mock.Anything, testID).Return(existingTest, nil)
	mockRepo.On("Update", mock.Anything, mock.AnythingOfType("*models.Test")).Return(nil)

	service := NewTestService(mockRepo)
	ctx := context.Background()

	result, err := service.UpdateTest(ctx, testID, request)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Sample Test", result.Title) // Should remain unchanged
	assert.Equal(t, 95, result.Score)            // Should be updated

	mockRepo.AssertExpectations(t)
}

func TestService_UpdateTest_TestNotFound(t *testing.T) {
	mockRepo := &mocks.MockTestRepository{}
	testID := uint(999)

	request := &models.UpdateTestRequest{
		Title: stringPtr("Updated Test"),
	}

	mockRepo.On("GetByID", mock.Anything, testID).Return((*models.Test)(nil), core.ErrRecordNotFound)

	service := NewTestService(mockRepo)
	ctx := context.Background()

	result, err := service.UpdateTest(ctx, testID, request)

	assert.Error(t, err)
	assert.Equal(t, core.ErrRecordNotFound, err)
	assert.Nil(t, result)

	mockRepo.AssertExpectations(t)
}

func TestService_UpdateTest_TitleAlreadyExists(t *testing.T) {
	mockRepo := &mocks.MockTestRepository{}
	testID := uint(1)

	existingTest := &models.Test{
		ID:          1,
		Title:       "Sample Test",
		Description: "Test description",
		Score:       85,
		Active:      true,
	}

	otherTest := &models.Test{
		ID:    2,
		Title: "Existing Test",
	}

	request := &models.UpdateTestRequest{
		Title: stringPtr("Existing Test"),
	}

	mockRepo.On("GetByID", mock.Anything, testID).Return(existingTest, nil)
	mockRepo.On("GetByTitle", mock.Anything, "Existing Test").Return(otherTest, nil)

	service := NewTestService(mockRepo)
	ctx := context.Background()

	result, err := service.UpdateTest(ctx, testID, request)

	assert.Error(t, err)
	assert.Equal(t, core.ErrDuplicateEntry, err)
	assert.Nil(t, result)

	mockRepo.AssertExpectations(t)
}

func TestService_UpdateTest_SameTitleUpdate(t *testing.T) {
	mockRepo := &mocks.MockTestRepository{}
	testID := uint(1)

	existingTest := &models.Test{
		ID:          1,
		Title:       "Sample Test",
		Description: "Test description",
		Score:       85,
		Active:      true,
	}

	request := &models.UpdateTestRequest{
		Title: stringPtr("Sample Test"), // Same title
		Score: intPtr(90),
	}

	mockRepo.On("GetByID", mock.Anything, testID).Return(existingTest, nil)
	mockRepo.On("Update", mock.Anything, mock.AnythingOfType("*models.Test")).Return(nil)

	service := NewTestService(mockRepo)
	ctx := context.Background()

	result, err := service.UpdateTest(ctx, testID, request)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Sample Test", result.Title)
	assert.Equal(t, 90, result.Score)

	mockRepo.AssertExpectations(t)
}

func TestService_UpdateTest_GetByTitleError(t *testing.T) {
	mockRepo := &mocks.MockTestRepository{}
	testID := uint(1)

	existingTest := &models.Test{
		ID:          1,
		Title:       "Sample Test",
		Description: "Test description",
		Score:       85,
		Active:      true,
	}

	request := &models.UpdateTestRequest{
		Title: stringPtr("New Title"),
	}

	mockRepo.On("GetByID", mock.Anything, testID).Return(existingTest, nil)
	mockRepo.On("GetByTitle", mock.Anything, "New Title").Return((*models.Test)(nil), errors.New("database error"))

	service := NewTestService(mockRepo)
	ctx := context.Background()

	result, err := service.UpdateTest(ctx, testID, request)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to validate title")
	assert.Nil(t, result)

	mockRepo.AssertExpectations(t)
}

func TestService_UpdateTest_RepositoryUpdateError(t *testing.T) {
	mockRepo := &mocks.MockTestRepository{}
	testID := uint(1)

	existingTest := &models.Test{
		ID:          1,
		Title:       "Sample Test",
		Description: "Test description",
		Score:       85,
		Active:      true,
	}

	request := &models.UpdateTestRequest{
		Score: intPtr(90),
	}

	mockRepo.On("GetByID", mock.Anything, testID).Return(existingTest, nil)
	mockRepo.On("Update", mock.Anything, mock.AnythingOfType("*models.Test")).Return(errors.New("database error"))

	service := NewTestService(mockRepo)
	ctx := context.Background()

	result, err := service.UpdateTest(ctx, testID, request)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to update test")
	assert.Nil(t, result)

	mockRepo.AssertExpectations(t)
}

// DeleteTest Test Cases
func TestService_DeleteTest_SuccessfulDeletion(t *testing.T) {
	mockRepo := &mocks.MockTestRepository{}
	testID := uint(1)

	mockRepo.On("Delete", mock.Anything, testID).Return(nil)

	service := NewTestService(mockRepo)
	ctx := context.Background()

	err := service.DeleteTest(ctx, testID)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestService_DeleteTest_TestNotFound(t *testing.T) {
	mockRepo := &mocks.MockTestRepository{}
	testID := uint(999)

	mockRepo.On("Delete", mock.Anything, testID).Return(core.ErrRecordNotFound)

	service := NewTestService(mockRepo)
	ctx := context.Background()

	err := service.DeleteTest(ctx, testID)

	assert.Error(t, err)
	assert.Equal(t, core.ErrRecordNotFound, err)
	mockRepo.AssertExpectations(t)
}

func TestService_DeleteTest_RepositoryError(t *testing.T) {
	mockRepo := &mocks.MockTestRepository{}
	testID := uint(1)

	mockRepo.On("Delete", mock.Anything, testID).Return(errors.New("database error"))

	service := NewTestService(mockRepo)
	ctx := context.Background()

	err := service.DeleteTest(ctx, testID)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to delete test")
	mockRepo.AssertExpectations(t)
}

// GetTestByTitle Test Cases
func TestService_GetTestByTitle_SuccessfulRetrieval(t *testing.T) {
	mockRepo := &mocks.MockTestRepository{}
	title := "Sample Test"

	test := &models.Test{
		ID:          1,
		Title:       title,
		Description: "Test description",
		Score:       85,
		Active:      true,
	}
	mockRepo.On("GetByTitle", mock.Anything, title).Return(test, nil)

	service := NewTestService(mockRepo)
	ctx := context.Background()

	result, err := service.GetTestByTitle(ctx, title)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, test.ID, result.ID)
	assert.Equal(t, title, result.Title)
	assert.Equal(t, test.Description, result.Description)
	assert.Equal(t, test.Score, result.Score)
	assert.Equal(t, test.Active, result.Active)

	mockRepo.AssertExpectations(t)
}

func TestService_GetTestByTitle_TestNotFound(t *testing.T) {
	mockRepo := &mocks.MockTestRepository{}
	title := "Nonexistent Test"

	mockRepo.On("GetByTitle", mock.Anything, title).Return((*models.Test)(nil), core.ErrRecordNotFound)

	service := NewTestService(mockRepo)
	ctx := context.Background()

	result, err := service.GetTestByTitle(ctx, title)

	assert.Error(t, err)
	assert.Equal(t, core.ErrRecordNotFound, err)
	assert.Nil(t, result)

	mockRepo.AssertExpectations(t)
}

func TestService_GetTestByTitle_RepositoryError(t *testing.T) {
	mockRepo := &mocks.MockTestRepository{}
	title := "Sample Test"

	mockRepo.On("GetByTitle", mock.Anything, title).Return((*models.Test)(nil), errors.New("database error"))

	service := NewTestService(mockRepo)
	ctx := context.Background()

	result, err := service.GetTestByTitle(ctx, title)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to get test")
	assert.Nil(t, result)

	mockRepo.AssertExpectations(t)
}

// Helper functions
func stringPtr(s string) *string {
	return &s
}

func intPtr(i int) *int {
	return &i
}

func boolPtr(b bool) *bool {
	return &b
}

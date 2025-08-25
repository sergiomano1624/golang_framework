package resolvers

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"hybrid-go-framework/internal/models"
)

// mockTestService is a mock implementation of the TestService interface.
type mockTestService struct {
	mock.Mock
}

func (m *mockTestService) GetTestByID(ctx context.Context, id uint) (*models.TestResponse, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*models.TestResponse), args.Error(1)
}

func (m *mockTestService) GetTests(ctx context.Context, filters models.TestFilters) (*models.PaginatedTestsResponse, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).(*models.PaginatedTestsResponse), args.Error(1)
}

func (m *mockTestService) GetTestByTitle(ctx context.Context, title string) (*models.TestResponse, error) {
	args := m.Called(ctx, title)
	return args.Get(0).(*models.TestResponse), args.Error(1)
}

func (m *mockTestService) CreateTest(ctx context.Context, input *models.CreateTestRequest) (*models.TestResponse, error) {
	args := m.Called(ctx, input)
	return args.Get(0).(*models.TestResponse), args.Error(1)
}

func (m *mockTestService) UpdateTest(ctx context.Context, id uint, input *models.UpdateTestRequest) (*models.TestResponse, error) {
	args := m.Called(ctx, id, input)
	return args.Get(0).(*models.TestResponse), args.Error(1)
}

func (m *mockTestService) DeleteTest(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// TestResolver_Test_Success tests the Test resolver with a valid ID.
func TestResolver_Test_Success(t *testing.T) {
	mockService := &mockTestService{}
	resolver := &Resolver{TestService: mockService}

	ctx := context.Background()
	testID := uint(1)
	expectedTest := &models.TestResponse{
		ID:          testID,
		Title:       "Sample Test",
		Description: "Test description",
		Score:       85,
		Active:      true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	mockService.On("GetTestByID", ctx, testID).Return(expectedTest, nil)

	result, err := resolver.Test(ctx, "1")
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, expectedTest.ID, result.ID)
	assert.Equal(t, expectedTest.Title, result.Title)
	assert.Equal(t, expectedTest.Description, result.Description)
	assert.Equal(t, expectedTest.Score, result.Score)
	assert.Equal(t, expectedTest.Active, result.Active)
	mockService.AssertExpectations(t)
}

// TestResolver_Test_InvalidID tests the Test resolver with an invalid ID.
func TestResolver_Test_InvalidID(t *testing.T) {
	mockService := &mockTestService{}
	resolver := &Resolver{TestService: mockService}

	ctx := context.Background()
	result, err := resolver.Test(ctx, "invalid")
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "invalid syntax") // From strconv.ParseUint
	mockService.AssertNotCalled(t, "GetTestByID")
}

// TestResolver_Test_ServiceError tests the Test resolver when the service returns an error.
func TestResolver_Test_ServiceError(t *testing.T) {
	mockService := &mockTestService{}
	resolver := &Resolver{TestService: mockService}

	ctx := context.Background()
	testID := uint(1)
	mockService.On("GetTestByID", ctx, testID).Return((*models.TestResponse)(nil), errors.New("service error"))

	result, err := resolver.Test(ctx, "1")
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, "service error", err.Error())
	mockService.AssertExpectations(t)
}

// TestResolver_Tests_Success tests the Tests resolver with valid filters.
func TestResolver_Tests_Success(t *testing.T) {
	mockService := &mockTestService{}
	resolver := &Resolver{TestService: mockService}

	ctx := context.Background()
	filters := &models.TestFilters{Page: 2, Limit: 20}
	expectedResponse := &models.PaginatedTestsResponse{
		Tests: []models.TestResponse{
			{ID: 1, Title: "Test 1", Description: "Desc 1", Score: 85, Active: true},
			{ID: 2, Title: "Test 2", Description: "Desc 2", Score: 90, Active: false},
		},
		Total: 2,
	}

	mockService.On("GetTests", ctx, *filters).Return(expectedResponse, nil)

	result, err := resolver.Tests(ctx, filters)
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, expectedResponse, result)
	mockService.AssertExpectations(t)
}

// TestResolver_Tests_NilFilters tests the Tests resolver with nil filters.
func TestResolver_Tests_NilFilters(t *testing.T) {
	mockService := &mockTestService{}
	resolver := &Resolver{TestService: mockService}

	ctx := context.Background()
	defaultFilters := models.TestFilters{Page: 1, Limit: 10}
	expectedResponse := &models.PaginatedTestsResponse{
		Tests: []models.TestResponse{},
		Total: 0,
	}

	mockService.On("GetTests", ctx, defaultFilters).Return(expectedResponse, nil)

	result, err := resolver.Tests(ctx, nil)
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, expectedResponse, result)
	mockService.AssertExpectations(t)
}

// TestResolver_Tests_InvalidPagination tests the Tests resolver with invalid pagination values.
func TestResolver_Tests_InvalidPagination(t *testing.T) {
	mockService := &mockTestService{}
	resolver := &Resolver{TestService: mockService}

	ctx := context.Background()
	filters := &models.TestFilters{Page: 0, Limit: -1}
	defaultFilters := models.TestFilters{Page: 1, Limit: 10}
	expectedResponse := &models.PaginatedTestsResponse{
		Tests: []models.TestResponse{},
		Total: 0,
	}

	mockService.On("GetTests", ctx, defaultFilters).Return(expectedResponse, nil)

	result, err := resolver.Tests(ctx, filters)
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, expectedResponse, result)
	mockService.AssertExpectations(t)
}

// TestResolver_Tests_ServiceError tests the Tests resolver when the service returns an error.
func TestResolver_Tests_ServiceError(t *testing.T) {
	mockService := &mockTestService{}
	resolver := &Resolver{TestService: mockService}

	ctx := context.Background()
	filters := &models.TestFilters{Page: 1, Limit: 10}
	mockService.On("GetTests", ctx, *filters).Return((*models.PaginatedTestsResponse)(nil), errors.New("service error"))

	result, err := resolver.Tests(ctx, filters)
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, "service error", err.Error())
	mockService.AssertExpectations(t)
}

// TestResolver_TestByTitle_Success tests the TestByTitle resolver with a valid title.
func TestResolver_TestByTitle_Success(t *testing.T) {
	mockService := &mockTestService{}
	resolver := &Resolver{TestService: mockService}

	ctx := context.Background()
	title := "Sample Test"
	expectedTest := &models.TestResponse{
		ID:          1,
		Title:       title,
		Description: "Test description",
		Score:       85,
		Active:      true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	mockService.On("GetTestByTitle", ctx, title).Return(expectedTest, nil)

	result, err := resolver.TestByTitle(ctx, title)
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, expectedTest.ID, result.ID)
	assert.Equal(t, expectedTest.Title, result.Title)
	assert.Equal(t, expectedTest.Description, result.Description)
	assert.Equal(t, expectedTest.Score, result.Score)
	assert.Equal(t, expectedTest.Active, result.Active)
	mockService.AssertExpectations(t)
}

// TestResolver_TestByTitle_ServiceError tests the TestByTitle resolver when the service returns an error.
func TestResolver_TestByTitle_ServiceError(t *testing.T) {
	mockService := &mockTestService{}
	resolver := &Resolver{TestService: mockService}

	ctx := context.Background()
	title := "Sample Test"
	mockService.On("GetTestByTitle", ctx, title).Return((*models.TestResponse)(nil), errors.New("service error"))

	result, err := resolver.TestByTitle(ctx, title)
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, "service error", err.Error())
	mockService.AssertExpectations(t)
}

// TestResolver_CreateTest_Success tests the CreateTest resolver with valid input.
func TestResolver_CreateTest_Success(t *testing.T) {
	mockService := &mockTestService{}
	resolver := &Resolver{TestService: mockService}

	ctx := context.Background()
	input := models.CreateTestRequest{
		Title:       "New Test",
		Description: "New description",
		Score:       90,
	}
	expectedTest := &models.TestResponse{
		ID:          1,
		Title:       input.Title,
		Description: input.Description,
		Score:       input.Score,
		Active:      true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	mockService.On("CreateTest", ctx, &input).Return(expectedTest, nil)

	result, err := resolver.CreateTest(ctx, input)
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, expectedTest.ID, result.ID)
	assert.Equal(t, expectedTest.Title, result.Title)
	assert.Equal(t, expectedTest.Description, result.Description)
	assert.Equal(t, expectedTest.Score, result.Score)
	assert.Equal(t, expectedTest.Active, result.Active)
	mockService.AssertExpectations(t)
}

// TestResolver_CreateTest_ServiceError tests the CreateTest resolver when the service returns an error.
func TestResolver_CreateTest_ServiceError(t *testing.T) {
	mockService := &mockTestService{}
	resolver := &Resolver{TestService: mockService}

	ctx := context.Background()
	input := models.CreateTestRequest{
		Title:       "New Test",
		Description: "New description",
		Score:       90,
	}
	mockService.On("CreateTest", ctx, &input).Return((*models.TestResponse)(nil), errors.New("service error"))

	result, err := resolver.CreateTest(ctx, input)
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, "service error", err.Error())
	mockService.AssertExpectations(t)
}

// TestResolver_UpdateTest_Success tests the UpdateTest resolver with valid input.
func TestResolver_UpdateTest_Success(t *testing.T) {
	mockService := &mockTestService{}
	resolver := &Resolver{TestService: mockService}

	ctx := context.Background()
	testID := uint(1)
	input := models.UpdateTestRequest{
		Title:       stringPtr("Updated Test"),
		Description: stringPtr("Updated description"),
		Score:       intPtr(95),
	}
	expectedTest := &models.TestResponse{
		ID:          testID,
		Title:       *input.Title,
		Description: *input.Description,
		Score:       *input.Score,
		Active:      true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	mockService.On("UpdateTest", ctx, testID, &input).Return(expectedTest, nil)

	result, err := resolver.UpdateTest(ctx, "1", input)
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, expectedTest.ID, result.ID)
	assert.Equal(t, expectedTest.Title, result.Title)
	assert.Equal(t, expectedTest.Description, result.Description)
	assert.Equal(t, expectedTest.Score, result.Score)
	assert.Equal(t, expectedTest.Active, result.Active)
	mockService.AssertExpectations(t)
}

// TestResolver_UpdateTest_InvalidID tests the UpdateTest resolver with an invalid ID.
func TestResolver_UpdateTest_InvalidID(t *testing.T) {
	mockService := &mockTestService{}
	resolver := &Resolver{TestService: mockService}

	ctx := context.Background()
	input := models.UpdateTestRequest{
		Title: stringPtr("Updated Test"),
	}
	result, err := resolver.UpdateTest(ctx, "invalid", input)
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "invalid syntax")
	mockService.AssertNotCalled(t, "UpdateTest")
}

// TestResolver_UpdateTest_ServiceError tests the UpdateTest resolver when the service returns an error.
func TestResolver_UpdateTest_ServiceError(t *testing.T) {
	mockService := &mockTestService{}
	resolver := &Resolver{TestService: mockService}

	ctx := context.Background()
	testID := uint(1)
	input := models.UpdateTestRequest{
		Title: stringPtr("Updated Test"),
	}
	mockService.On("UpdateTest", ctx, testID, &input).Return((*models.TestResponse)(nil), errors.New("service error"))

	result, err := resolver.UpdateTest(ctx, "1", input)
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, "service error", err.Error())
	mockService.AssertExpectations(t)
}

// TestResolver_DeleteTest_Success tests the DeleteTest resolver with a valid ID.
func TestResolver_DeleteTest_Success(t *testing.T) {
	mockService := &mockTestService{}
	resolver := &Resolver{TestService: mockService}

	ctx := context.Background()
	testID := uint(1)
	mockService.On("DeleteTest", ctx, testID).Return(nil)

	result, err := resolver.DeleteTest(ctx, "1")
	assert.NoError(t, err)
	assert.True(t, result)
	mockService.AssertExpectations(t)
}

// TestResolver_DeleteTest_InvalidID tests the DeleteTest resolver with an invalid ID.
func TestResolver_DeleteTest_InvalidID(t *testing.T) {
	mockService := &mockTestService{}
	resolver := &Resolver{TestService: mockService}

	ctx := context.Background()
	result, err := resolver.DeleteTest(ctx, "invalid")
	assert.Error(t, err)
	assert.False(t, result)
	assert.Contains(t, err.Error(), "invalid syntax")
	mockService.AssertNotCalled(t, "DeleteTest")
}

// TestResolver_DeleteTest_ServiceError tests the DeleteTest resolver when the service returns an error.
func TestResolver_DeleteTest_ServiceError(t *testing.T) {
	mockService := &mockTestService{}
	resolver := &Resolver{TestService: mockService}

	ctx := context.Background()
	testID := uint(1)
	mockService.On("DeleteTest", ctx, testID).Return(errors.New("service error"))

	result, err := resolver.DeleteTest(ctx, "1")
	assert.Error(t, err)
	assert.False(t, result)
	assert.Equal(t, "service error", err.Error())
	mockService.AssertExpectations(t)
}

// stringPtr is a helper function to get a pointer to a string.
func stringPtr(s string) *string {
	return &s
}

// intPtr is a helper function to get a pointer to an integer.
func intPtr(i int) *int {
	return &i
}

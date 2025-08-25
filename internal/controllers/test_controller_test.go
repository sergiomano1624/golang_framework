package controllers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"hybrid-go-framework/internal/controllers/mocks"
	"hybrid-go-framework/internal/core"
	"hybrid-go-framework/internal/models"
	"hybrid-go-framework/pkg/utils"
)

func setupTestController() (*TestController, *mocks.MockTestService, *gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	mockService := mocks.NewMockTestService()
	controller := NewTestController(mockService)
	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)
	return controller, mockService, ctx, w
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

func TestNewTestController(t *testing.T) {
	mockService := mocks.NewMockTestService()
	controller := NewTestController(mockService)

	assert.NotNil(t, controller, "Controller should not be nil")
	assert.Equal(t, mockService, controller.testService, "TestService should match")
	assert.NotNil(t, controller.validator, "Validator should not be nil")
}

func TestCreateTest_Success(t *testing.T) {
	controller, mockService, ctx, w := setupTestController()

	req := models.CreateTestRequest{
		Title:       "Test Title",
		Description: "Test Description",
		Score:       100,
		Active:      boolPtr(true),
	}
	response := &models.TestResponse{
		ID:          1,
		Title:       req.Title,
		Description: req.Description,
		Score:       req.Score,
		Active:      *req.Active,
		CreatedAt:   time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC),
	}

	body, _ := json.Marshal(req)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/tests", bytes.NewBuffer(body))
	ctx.Request.Header.Set("Content-Type", "application/json")

	mockService.On("CreateTest", ctx.Request.Context(), &req).Return(response, nil)

	controller.CreateTest(ctx)

	assert.Equal(t, http.StatusCreated, w.Code)
	var resp utils.SuccessResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "Test created successfully", resp.Message)

	// Unmarshal the Data field into a TestResponse
	var actualResponse models.TestResponse
	dataBytes, _ := json.Marshal(resp.Data)
	err = json.Unmarshal(dataBytes, &actualResponse)
	assert.NoError(t, err)
	assertTestResponseEqual(t, response, &actualResponse)
	mockService.AssertExpectations(t)
}

func TestCreateTest_InvalidJSON(t *testing.T) {
	controller, _, ctx, w := setupTestController()

	ctx.Request = httptest.NewRequest(http.MethodPost, "/tests", bytes.NewBuffer([]byte(`{invalid json}`)))
	ctx.Request.Header.Set("Content-Type", "application/json")

	controller.CreateTest(ctx)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp utils.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "Invalid request body", resp.Message)
}

func TestCreateTest_ValidationFailed(t *testing.T) {
	controller, _, ctx, w := setupTestController()

	req := models.CreateTestRequest{
		Title: "A", // Too short
	}
	body, _ := json.Marshal(req)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/tests", bytes.NewBuffer(body))
	ctx.Request.Header.Set("Content-Type", "application/json")

	controller.CreateTest(ctx)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp utils.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "Validation failed", resp.Message)
	assert.Contains(t, resp.Error, "title must be at least 2 characters long")
}

func TestCreateTest_DuplicateEntry(t *testing.T) {
	controller, mockService, ctx, w := setupTestController()

	req := models.CreateTestRequest{
		Title:       "Test Title",
		Description: "Test Description",
		Score:       100,
		Active:      boolPtr(true),
	}
	body, _ := json.Marshal(req)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/tests", bytes.NewBuffer(body))
	ctx.Request.Header.Set("Content-Type", "application/json")

	mockService.On("CreateTest", ctx.Request.Context(), &req).Return((*models.TestResponse)(nil), core.ErrDuplicateEntry)

	controller.CreateTest(ctx)

	assert.Equal(t, http.StatusConflict, w.Code)
	var resp utils.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "Test already exists", resp.Message)
	mockService.AssertExpectations(t)
}

func TestCreateTest_ServiceValidationFailed(t *testing.T) {
	controller, mockService, ctx, w := setupTestController()

	req := models.CreateTestRequest{
		Title:       "Test Title",
		Description: "Test Description",
		Score:       100,
		Active:      boolPtr(true),
	}
	body, _ := json.Marshal(req)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/tests", bytes.NewBuffer(body))
	ctx.Request.Header.Set("Content-Type", "application/json")

	mockService.On("CreateTest", ctx.Request.Context(), &req).Return((*models.TestResponse)(nil), core.ErrValidationFailed)

	controller.CreateTest(ctx)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp utils.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "Validation failed", resp.Message)
	mockService.AssertExpectations(t)
}

func TestGetTests_Success(t *testing.T) {
	controller, mockService, ctx, w := setupTestController()

	filters := models.TestFilters{
		Page:   1,
		Limit:  10,
		Active: boolPtr(true),
	}
	response := &models.PaginatedTestsResponse{
		Tests: []models.TestResponse{{
			ID:          1,
			Title:       "Test 1",
			Description: "",
			Score:       0,
			Active:      false,
			CreatedAt:   time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC),
			UpdatedAt:   time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC),
		}},
		Total:      1,
		Page:       1,
		Limit:      10,
		TotalPages: 1,
	}

	ctx.Request = httptest.NewRequest(http.MethodGet, "/tests?page=1&limit=10&active=true", nil)

	mockService.On("GetTests", ctx.Request.Context(), filters).Return(response, nil)

	controller.GetTests(ctx)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp utils.SuccessResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "Tests retrieved successfully", resp.Message)

	// Unmarshal the Data field into a PaginatedTestsResponse
	var actualResponse models.PaginatedTestsResponse
	dataBytes, _ := json.Marshal(resp.Data)
	err = json.Unmarshal(dataBytes, &actualResponse)
	assert.NoError(t, err)
	assertPaginatedTestsResponseEqual(t, response, &actualResponse)
	mockService.AssertExpectations(t)
}

func TestGetTests_InvalidQueryParams(t *testing.T) {
	controller, _, ctx, w := setupTestController()

	ctx.Request = httptest.NewRequest(http.MethodGet, "/tests?page=invalid", nil)

	controller.GetTests(ctx)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp utils.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "Invalid query parameters", resp.Message)
}

func TestGetTests_InvalidInput(t *testing.T) {
	controller, mockService, ctx, w := setupTestController()

	filters := models.TestFilters{
		Page:   1,
		Limit:  10,
		Active: boolPtr(true),
	}
	ctx.Request = httptest.NewRequest(http.MethodGet, "/tests?page=1&limit=10&active=true", nil)

	mockService.On("GetTests", ctx.Request.Context(), filters).Return((*models.PaginatedTestsResponse)(nil), core.ErrInvalidInput)

	controller.GetTests(ctx)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp utils.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "Invalid input", resp.Message)
	mockService.AssertExpectations(t)
}

func TestGetTestByID_Success(t *testing.T) {
	controller, mockService, ctx, w := setupTestController()

	id := uint(1)
	response := &models.TestResponse{
		ID:          id,
		Title:       "Test Title",
		Description: "Test Description",
		Score:       100,
		Active:      true,
		CreatedAt:   time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC),
	}

	ctx.Request = httptest.NewRequest(http.MethodGet, "/tests/1", nil)
	ctx.Params = gin.Params{{Key: "id", Value: "1"}}

	mockService.On("GetTestByID", ctx.Request.Context(), id).Return(response, nil)

	controller.GetTestByID(ctx)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp utils.SuccessResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "Test retrieved successfully", resp.Message)

	// Unmarshal the Data field into a TestResponse
	var actualResponse models.TestResponse
	dataBytes, _ := json.Marshal(resp.Data)
	err = json.Unmarshal(dataBytes, &actualResponse)
	assert.NoError(t, err)
	assertTestResponseEqual(t, response, &actualResponse)
	mockService.AssertExpectations(t)
}

func TestGetTestByID_InvalidID(t *testing.T) {
	controller, _, ctx, w := setupTestController()

	ctx.Request = httptest.NewRequest(http.MethodGet, "/tests/invalid", nil)
	ctx.Params = gin.Params{{Key: "id", Value: "invalid"}}

	controller.GetTestByID(ctx)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp utils.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "Invalid test ID", resp.Message)
}

func TestGetTestByID_NotFound(t *testing.T) {
	controller, mockService, ctx, w := setupTestController()

	id := uint(1)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/tests/1", nil)
	ctx.Params = gin.Params{{Key: "id", Value: "1"}}

	mockService.On("GetTestByID", ctx.Request.Context(), id).Return((*models.TestResponse)(nil), core.ErrRecordNotFound)

	controller.GetTestByID(ctx)

	assert.Equal(t, http.StatusNotFound, w.Code)
	var resp utils.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "Test not found", resp.Message)
	mockService.AssertExpectations(t)
}

func TestUpdateTest_Success(t *testing.T) {
	controller, mockService, ctx, w := setupTestController()

	id := uint(1)
	req := models.UpdateTestRequest{
		Title:       stringPtr("Updated Title"),
		Description: stringPtr("Updated Description"),
	}
	response := &models.TestResponse{
		ID:          id,
		Title:       *req.Title,
		Description: *req.Description,
		Score:       100,
		Active:      true,
		CreatedAt:   time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC),
	}

	body, _ := json.Marshal(req)
	ctx.Request = httptest.NewRequest(http.MethodPut, "/tests/1", bytes.NewBuffer(body))
	ctx.Request.Header.Set("Content-Type", "application/json")
	ctx.Params = gin.Params{{Key: "id", Value: "1"}}

	mockService.On("UpdateTest", ctx.Request.Context(), id, &req).Return(response, nil)

	controller.UpdateTest(ctx)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp utils.SuccessResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "Test updated successfully", resp.Message)

	// Unmarshal the Data field into a TestResponse
	var actualResponse models.TestResponse
	dataBytes, _ := json.Marshal(resp.Data)
	err = json.Unmarshal(dataBytes, &actualResponse)
	assert.NoError(t, err)
	assertTestResponseEqual(t, response, &actualResponse)
	mockService.AssertExpectations(t)
}

func TestUpdateTest_InvalidID(t *testing.T) {
	controller, _, ctx, w := setupTestController()

	ctx.Request = httptest.NewRequest(http.MethodPut, "/tests/invalid", bytes.NewBuffer([]byte{}))
	ctx.Params = gin.Params{{Key: "id", Value: "invalid"}}

	controller.UpdateTest(ctx)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp utils.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "Invalid test ID", resp.Message)
}

func TestUpdateTest_ValidationFailed(t *testing.T) {
	controller, _, ctx, w := setupTestController()

	req := models.UpdateTestRequest{
		Title: stringPtr("A"), // Too short
	}
	body, _ := json.Marshal(req)
	ctx.Request = httptest.NewRequest(http.MethodPut, "/tests/1", bytes.NewBuffer(body))
	ctx.Request.Header.Set("Content-Type", "application/json")
	ctx.Params = gin.Params{{Key: "id", Value: "1"}}

	controller.UpdateTest(ctx)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp utils.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "Validation failed", resp.Message)
	assert.Contains(t, resp.Error, "title must be at least 2 characters long")
}

func TestUpdateTest_NotFound(t *testing.T) {
	controller, mockService, ctx, w := setupTestController()

	id := uint(1)
	req := models.UpdateTestRequest{
		Title: stringPtr("Updated Title"),
	}
	body, _ := json.Marshal(req)
	ctx.Request = httptest.NewRequest(http.MethodPut, "/tests/1", bytes.NewBuffer(body))
	ctx.Request.Header.Set("Content-Type", "application/json")
	ctx.Params = gin.Params{{Key: "id", Value: "1"}}

	mockService.On("UpdateTest", ctx.Request.Context(), id, &req).Return((*models.TestResponse)(nil), core.ErrRecordNotFound)

	controller.UpdateTest(ctx)

	assert.Equal(t, http.StatusNotFound, w.Code)
	var resp utils.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "Test not found", resp.Message)
	mockService.AssertExpectations(t)
}

func TestUpdateTest_DuplicateEntry(t *testing.T) {
	controller, mockService, ctx, w := setupTestController()

	id := uint(1)
	req := models.UpdateTestRequest{
		Title: stringPtr("Updated Title"),
	}
	body, _ := json.Marshal(req)
	ctx.Request = httptest.NewRequest(http.MethodPut, "/tests/1", bytes.NewBuffer(body))
	ctx.Request.Header.Set("Content-Type", "application/json")
	ctx.Params = gin.Params{{Key: "id", Value: "1"}}

	mockService.On("UpdateTest", ctx.Request.Context(), id, &req).Return((*models.TestResponse)(nil), core.ErrDuplicateEntry)

	controller.UpdateTest(ctx)

	assert.Equal(t, http.StatusConflict, w.Code)
	var resp utils.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "Title already exists", resp.Message)
	mockService.AssertExpectations(t)
}

func TestUpdateTest_ServiceValidationFailed(t *testing.T) {
	controller, mockService, ctx, w := setupTestController()

	id := uint(1)
	req := models.UpdateTestRequest{
		Title: stringPtr("Updated Title"),
	}
	body, _ := json.Marshal(req)
	ctx.Request = httptest.NewRequest(http.MethodPut, "/tests/1", bytes.NewBuffer(body))
	ctx.Request.Header.Set("Content-Type", "application/json")
	ctx.Params = gin.Params{{Key: "id", Value: "1"}}

	mockService.On("UpdateTest", ctx.Request.Context(), id, &req).Return((*models.TestResponse)(nil), core.ErrValidationFailed)

	controller.UpdateTest(ctx)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp utils.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "Validation failed", resp.Message)
	mockService.AssertExpectations(t)
}

func TestDeleteTest_Success(t *testing.T) {
	controller, mockService, ctx, w := setupTestController()

	id := uint(1)
	ctx.Request = httptest.NewRequest(http.MethodDelete, "/tests/1", nil)
	ctx.Params = gin.Params{{Key: "id", Value: "1"}}

	mockService.On("DeleteTest", ctx.Request.Context(), id).Return(nil)

	controller.DeleteTest(ctx)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp utils.SuccessResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "Test deleted successfully", resp.Message)
	assert.Nil(t, resp.Data)
	mockService.AssertExpectations(t)
}

func TestDeleteTest_InvalidID(t *testing.T) {
	controller, _, ctx, w := setupTestController()

	ctx.Request = httptest.NewRequest(http.MethodDelete, "/tests/invalid", nil)
	ctx.Params = gin.Params{{Key: "id", Value: "invalid"}}

	controller.DeleteTest(ctx)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp utils.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "Invalid test ID", resp.Message)
}

func TestDeleteTest_NotFound(t *testing.T) {
	controller, mockService, ctx, w := setupTestController()

	id := uint(1)
	ctx.Request = httptest.NewRequest(http.MethodDelete, "/tests/1", nil)
	ctx.Params = gin.Params{{Key: "id", Value: "1"}}

	mockService.On("DeleteTest", ctx.Request.Context(), id).Return(core.ErrRecordNotFound)

	controller.DeleteTest(ctx)

	assert.Equal(t, http.StatusNotFound, w.Code)
	var resp utils.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "Test not found", resp.Message)
	mockService.AssertExpectations(t)
}

// Helper functions
func boolPtr(b bool) *bool {
	return &b
}

func stringPtr(s string) *string {
	return &s
}

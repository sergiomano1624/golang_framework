package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"hybrid-go-framework/internal/controllers"
	"hybrid-go-framework/internal/core"
	"hybrid-go-framework/internal/models"
	"hybrid-go-framework/internal/services"
	"hybrid-go-framework/pkg/utils"
	"hybrid-go-framework/test/mocks"
)

func setupRouter(testService services.TestService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	controller := controllers.NewTestController(testService)
	api := r.Group("/api/v1")
	{
		api.POST("/tests", controller.CreateTest)
	}
	return r
}

func TestCreateTest_Success(t *testing.T) {
	// Setup mock repository
	mockRepo := mocks.NewMockTestRepository()
	expectedTest := &models.Test{
		ID:          1,
		Title:       "Sample Test",
		Description: "Test description",
		Score:       85,
		Active:      true,
		CreatedAt:   time.Now().UTC().Truncate(time.Second),
		UpdatedAt:   time.Now().UTC().Truncate(time.Second),
	}
	mockRepo.On("GetByTitle", mock.Anything, "Sample Test").Return((*models.Test)(nil), core.ErrRecordNotFound)
	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*models.Test")).Return(nil).Run(func(args mock.Arguments) {
		test := args.Get(1).(*models.Test)
		test.ID = 1
		test.CreatedAt = expectedTest.CreatedAt
		test.UpdatedAt = expectedTest.UpdatedAt
	})

	// Setup service and router
	testService := services.NewTestService(mockRepo)
	router := setupRouter(testService)

	// Create test request
	input := models.CreateTestRequest{
		Title:       "Sample Test",
		Description: "Test description",
		Score:       85,
		Active:      boolPtr(true),
	}
	body, _ := json.Marshal(input)
	req, _ := http.NewRequest("POST", "/api/v1/tests", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Perform request
	router.ServeHTTP(w, req)

	// Assert response
	assert.Equal(t, http.StatusCreated, w.Code)
	var response utils.SuccessResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "Test created successfully", response.Message)

	// Unmarshal the Data field into a TestResponse
	var actualResponse models.TestResponse
	dataBytes, _ := json.Marshal(response.Data)
	err = json.Unmarshal(dataBytes, &actualResponse)
	assert.NoError(t, err)
	assert.Equal(t, expectedTest.ID, actualResponse.ID)
	assert.Equal(t, expectedTest.Title, actualResponse.Title)
	assert.Equal(t, expectedTest.Description, actualResponse.Description)
	assert.Equal(t, expectedTest.Score, actualResponse.Score)
	assert.Equal(t, expectedTest.Active, actualResponse.Active)

	// Assert mock expectations
	mockRepo.AssertExpectations(t)
}

func TestCreateTest_InvalidJSON(t *testing.T) {
	// Setup mock repository
	mockRepo := mocks.NewMockTestRepository()
	testService := services.NewTestService(mockRepo)
	router := setupRouter(testService)

	// Create invalid JSON request
	req, _ := http.NewRequest("POST", "/api/v1/tests", bytes.NewBuffer([]byte(`{invalid json}`)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Perform request
	router.ServeHTTP(w, req)

	// Assert response
	assert.Equal(t, http.StatusBadRequest, w.Code)
	var response utils.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "Invalid request body", response.Message)
}

func TestCreateTest_ValidationFailed(t *testing.T) {
	// Setup mock repository
	mockRepo := mocks.NewMockTestRepository()
	testService := services.NewTestService(mockRepo)
	router := setupRouter(testService)

	// Create test request with invalid title (too short)
	input := models.CreateTestRequest{
		Title: "A",
	}
	body, _ := json.Marshal(input)
	req, _ := http.NewRequest("POST", "/api/v1/tests", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Perform request
	router.ServeHTTP(w, req)

	// Assert response
	assert.Equal(t, http.StatusBadRequest, w.Code)
	var response utils.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "Validation failed", response.Message)
	assert.Contains(t, response.Error, "title must be at least 2 characters long")
}

func TestCreateTest_DuplicateEntry(t *testing.T) {
	// Setup mock repository
	mockRepo := mocks.NewMockTestRepository()
	existingTest := &models.Test{
		ID:    2,
		Title: "Sample Test",
	}
	mockRepo.On("GetByTitle", mock.Anything, "Sample Test").Return(existingTest, nil)

	// Setup service and router
	testService := services.NewTestService(mockRepo)
	router := setupRouter(testService)

	// Create test request with duplicate title
	input := models.CreateTestRequest{
		Title:       "Sample Test",
		Description: "Test description",
		Score:       85,
		Active:      boolPtr(true),
	}
	body, _ := json.Marshal(input)
	req, _ := http.NewRequest("POST", "/api/v1/tests", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Perform request
	router.ServeHTTP(w, req)

	// Assert response
	assert.Equal(t, http.StatusConflict, w.Code)
	var response utils.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "Test already exists", response.Message)
	mockRepo.AssertExpectations(t)
}

// Helper function
func boolPtr(b bool) *bool {
	return &b
}

package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"hybrid-go-framework/internal/core"
	"hybrid-go-framework/internal/models"
	"hybrid-go-framework/internal/services"
	"hybrid-go-framework/internal/validators"
	"hybrid-go-framework/pkg/utils"
)

type TestController struct {
	testService services.TestService
	validator   *validators.TestValidator
}

func NewTestController(testService services.TestService) *TestController {
	return &TestController{
		testService: testService,
		validator:   validators.NewTestValidator(),
	}
}

// CreateTest godoc
// @Summary Create a new test
// @Description Create a new test with the provided information
// @Tags tests
// @Accept json
// @Produce json
// @Param test body models.CreateTestRequest true "Test creation request"
// @Success 201 {object} utils.SuccessResponse{data=models.TestResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 409 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /tests [post]
func (c *TestController) CreateTest(ctx *gin.Context) {
	var req models.CreateTestRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.Error(ctx, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	if err := c.validator.ValidateCreateRequest(&req); err != nil {
		utils.Error(ctx, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	test, err := c.testService.CreateTest(ctx.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, core.ErrDuplicateEntry) {
			utils.Error(ctx, http.StatusConflict, "Test already exists", err.Error())
			return
		}
		if errors.Is(err, core.ErrValidationFailed) {
			utils.Error(ctx, http.StatusBadRequest, "Validation failed", err.Error())
			return
		}
		utils.Error(ctx, http.StatusInternalServerError, "Failed to create test", err.Error())
		return
	}

	utils.Success(ctx, http.StatusCreated, "Test created successfully", test)
}

// GetTests godoc
// @Summary Get list of tests
// @Description Get paginated list of tests with optional filtering
// @Tags tests
// @Accept json
// @Produce json
// @Param active query bool false "Filter by active status"
// @Param search query string false "Search in title and description"
// @Param score query int false "Filter by score"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Number of items per page" default(10)
// @Success 200 {object} utils.SuccessResponse{data=models.PaginatedTestsResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /tests [get]
func (c *TestController) GetTests(ctx *gin.Context) {
	var filters models.TestFilters

	if err := ctx.ShouldBindQuery(&filters); err != nil {
		utils.Error(ctx, http.StatusBadRequest, "Invalid query parameters", err.Error())
		return
	}

	if filters.Page <= 0 {
		filters.Page = 1
	}
	if filters.Limit <= 0 {
		filters.Limit = 10
	}

	tests, err := c.testService.GetTests(ctx.Request.Context(), filters)
	if err != nil {
		if errors.Is(err, core.ErrInvalidInput) {
			utils.Error(ctx, http.StatusBadRequest, "Invalid input", err.Error())
			return
		}
		utils.Error(ctx, http.StatusInternalServerError, "Failed to get tests", err.Error())
		return
	}

	utils.Success(ctx, http.StatusOK, "Tests retrieved successfully", tests)
}

// GetTestByID godoc
// @Summary Get test by ID
// @Description Get a single test by its ID
// @Tags tests
// @Accept json
// @Produce json
// @Param id path int true "Test ID"
// @Success 200 {object} utils.SuccessResponse{data=models.TestResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /tests/{id} [get]
func (c *TestController) GetTestByID(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		utils.Error(ctx, http.StatusBadRequest, "Invalid test ID", "ID must be a positive integer")
		return
	}

	test, err := c.testService.GetTestByID(ctx.Request.Context(), uint(id))
	if err != nil {
		if errors.Is(err, core.ErrRecordNotFound) {
			utils.Error(ctx, http.StatusNotFound, "Test not found", err.Error())
			return
		}
		utils.Error(ctx, http.StatusInternalServerError, "Failed to get test", err.Error())
		return
	}

	utils.Success(ctx, http.StatusOK, "Test retrieved successfully", test)
}

// UpdateTest godoc
// @Summary Update test
// @Description Update test information by ID
// @Tags tests
// @Accept json
// @Produce json
// @Param id path int true "Test ID"
// @Param test body models.UpdateTestRequest true "Test update request"
// @Success 200 {object} utils.SuccessResponse{data=models.TestResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 409 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /tests/{id} [put]
func (c *TestController) UpdateTest(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		utils.Error(ctx, http.StatusBadRequest, "Invalid test ID", "ID must be a positive integer")
		return
	}

	var req models.UpdateTestRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.Error(ctx, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	if err := c.validator.ValidateUpdateRequest(&req); err != nil {
		utils.Error(ctx, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	test, err := c.testService.UpdateTest(ctx.Request.Context(), uint(id), &req)
	if err != nil {
		if errors.Is(err, core.ErrRecordNotFound) {
			utils.Error(ctx, http.StatusNotFound, "Test not found", err.Error())
			return
		}
		if errors.Is(err, core.ErrDuplicateEntry) {
			utils.Error(ctx, http.StatusConflict, "Title already exists", err.Error())
			return
		}
		if errors.Is(err, core.ErrValidationFailed) {
			utils.Error(ctx, http.StatusBadRequest, "Validation failed", err.Error())
			return
		}
		utils.Error(ctx, http.StatusInternalServerError, "Failed to update test", err.Error())
		return
	}

	utils.Success(ctx, http.StatusOK, "Test updated successfully", test)
}

// DeleteTest godoc
// @Summary Delete test
// @Description Delete a test by ID (soft delete)
// @Tags tests
// @Accept json
// @Produce json
// @Param id path int true "Test ID"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /tests/{id} [delete]
func (c *TestController) DeleteTest(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		utils.Error(ctx, http.StatusBadRequest, "Invalid test ID", "ID must be a positive integer")
		return
	}

	err = c.testService.DeleteTest(ctx.Request.Context(), uint(id))
	if err != nil {
		if errors.Is(err, core.ErrRecordNotFound) {
			utils.Error(ctx, http.StatusNotFound, "Test not found", err.Error())
			return
		}
		utils.Error(ctx, http.StatusInternalServerError, "Failed to delete test", err.Error())
		return
	}

	utils.Success(ctx, http.StatusOK, "Test deleted successfully", nil)
}

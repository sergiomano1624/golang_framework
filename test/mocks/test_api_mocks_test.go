package mocks

import (
	"context"
	"errors"
	"hybrid-go-framework/internal/models"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMockTestRepository_CreateSuccess(t *testing.T) {
	mockRepo := NewMockTestRepository()
	ctx := context.Background()
	test := &models.Test{ID: 1, Title: "Test 1"}

	mockRepo.On("Create", ctx, test).Return(nil).Once()
	err := mockRepo.Create(ctx, test)
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestMockTestRepository_CreateWithError(t *testing.T) {
	mockRepo := NewMockTestRepository()
	ctx := context.Background()
	test := &models.Test{ID: 1, Title: "Test 1"}

	expectedErr := errors.New("database error")
	mockRepo.On("Create", ctx, test).Return(expectedErr).Once()
	err := mockRepo.Create(ctx, test)
	assert.Error(t, err)
	assert.Equal(t, expectedErr, err)
	mockRepo.AssertExpectations(t)
}

func TestMockTestRepository_GetByIDSuccess(t *testing.T) {
	mockRepo := NewMockTestRepository()
	ctx := context.Background()
	test := &models.Test{ID: 1, Title: "Test 1"}

	mockRepo.On("GetByID", ctx, uint(1)).Return(test, nil).Once()
	result, err := mockRepo.GetByID(ctx, 1)
	assert.NoError(t, err)
	assert.Equal(t, test, result)
	mockRepo.AssertExpectations(t)
}

func TestMockTestRepository_GetByIDWithError(t *testing.T) {
	mockRepo := NewMockTestRepository()
	ctx := context.Background()

	expectedErr := errors.New("not found")
	mockRepo.On("GetByID", ctx, uint(1)).Return(nil, expectedErr).Once()
	result, err := mockRepo.GetByID(ctx, 1)
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, expectedErr, err)
	mockRepo.AssertExpectations(t)
}

func TestMockTestRepository_GetAllSuccess(t *testing.T) {
	mockRepo := NewMockTestRepository()
	ctx := context.Background()
	filters := models.TestFilters{Page: 1, Limit: 10}
	response := &models.PaginatedTestsResponse{
		//Items: []*models.Test{{ID: 1, Title: "Test 1"}},
		Total: 1,
	}

	mockRepo.On("GetAll", ctx, filters).Return(response, nil).Once()
	result, err := mockRepo.GetAll(ctx, filters)
	assert.NoError(t, err)
	assert.Equal(t, response, result)
	mockRepo.AssertExpectations(t)
}

func TestMockTestRepository_GetAllWithError(t *testing.T) {
	mockRepo := NewMockTestRepository()
	ctx := context.Background()
	filters := models.TestFilters{Page: 1, Limit: 10}

	expectedErr := errors.New("database error")
	mockRepo.On("GetAll", ctx, filters).Return(nil, expectedErr).Once()
	result, err := mockRepo.GetAll(ctx, filters)
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, expectedErr, err)
	mockRepo.AssertExpectations(t)
}

func TestMockTestRepository_UpdateSuccess(t *testing.T) {
	mockRepo := NewMockTestRepository()
	ctx := context.Background()
	test := &models.Test{ID: 1, Title: "Updated Test"}

	mockRepo.On("Update", ctx, test).Return(nil).Once()
	err := mockRepo.Update(ctx, test)
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestMockTestRepository_UpdateWithError(t *testing.T) {
	mockRepo := NewMockTestRepository()
	ctx := context.Background()
	test := &models.Test{ID: 1, Title: "Updated Test"}

	expectedErr := errors.New("update failed")
	mockRepo.On("Update", ctx, test).Return(expectedErr).Once()
	err := mockRepo.Update(ctx, test)
	assert.Error(t, err)
	assert.Equal(t, expectedErr, err)
	mockRepo.AssertExpectations(t)
}

func TestMockTestRepository_DeleteSuccess(t *testing.T) {
	mockRepo := NewMockTestRepository()
	ctx := context.Background()

	mockRepo.On("Delete", ctx, uint(1)).Return(nil).Once()
	err := mockRepo.Delete(ctx, 1)
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestMockTestRepository_DeleteWithError(t *testing.T) {
	mockRepo := NewMockTestRepository()
	ctx := context.Background()

	expectedErr := errors.New("delete failed")
	mockRepo.On("Delete", ctx, uint(1)).Return(expectedErr).Once()
	err := mockRepo.Delete(ctx, 1)
	assert.Error(t, err)
	assert.Equal(t, expectedErr, err)
	mockRepo.AssertExpectations(t)
}

func TestMockTestRepository_GetByTitleSuccess(t *testing.T) {
	mockRepo := NewMockTestRepository()
	ctx := context.Background()
	test := &models.Test{ID: 1, Title: "Test 1"}

	mockRepo.On("GetByTitle", ctx, "Test 1").Return(test, nil).Once()
	result, err := mockRepo.GetByTitle(ctx, "Test 1")
	assert.NoError(t, err)
	assert.Equal(t, test, result)
	mockRepo.AssertExpectations(t)
}

func TestMockTestRepository_GetByTitleWithError(t *testing.T) {
	mockRepo := NewMockTestRepository()
	ctx := context.Background()

	expectedErr := errors.New("not found")
	mockRepo.On("GetByTitle", ctx, "Test 1").Return(nil, expectedErr).Once()
	result, err := mockRepo.GetByTitle(ctx, "Test 1")
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, expectedErr, err)
	mockRepo.AssertExpectations(t)
}

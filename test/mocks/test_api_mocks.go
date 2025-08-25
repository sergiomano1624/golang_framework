package mocks

import (
	"context"
	"github.com/stretchr/testify/mock"
	"hybrid-go-framework/internal/models"
	"hybrid-go-framework/internal/repositories"
)

// MockTestRepository is a mock implementation of TestRepository for testing
type MockTestRepository struct {
	mock.Mock
}

// NewMockTestRepository creates a new instance of MockTestRepository
func NewMockTestRepository() *MockTestRepository {
	return &MockTestRepository{}
}

// Create mocks the creation of a test
func (m *MockTestRepository) Create(ctx context.Context, test *models.Test) error {
	args := m.Called(ctx, test)
	return args.Error(0)
}

// GetByID mocks fetching a test by ID
func (m *MockTestRepository) GetByID(ctx context.Context, id uint) (*models.Test, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Test), args.Error(1)
}

// GetAll mocks fetching all tests with filters
func (m *MockTestRepository) GetAll(ctx context.Context, filters models.TestFilters) (*models.PaginatedTestsResponse, error) {
	args := m.Called(ctx, filters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.PaginatedTestsResponse), args.Error(1)
}

// Update mocks updating a test
func (m *MockTestRepository) Update(ctx context.Context, test *models.Test) error {
	args := m.Called(ctx, test)
	return args.Error(0)
}

// Delete mocks deleting a test
func (m *MockTestRepository) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// GetByTitle mocks fetching a test by title
func (m *MockTestRepository) GetByTitle(ctx context.Context, title string) (*models.Test, error) {
	args := m.Called(ctx, title)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Test), args.Error(1)
}

// Ensure MockTestRepository implements TestRepository interface
var _ repositories.TestRepository = (*MockTestRepository)(nil)

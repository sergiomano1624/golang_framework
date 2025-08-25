package mocks

import (
	"context"
	"github.com/stretchr/testify/mock"
	"hybrid-go-framework/internal/models"
	"hybrid-go-framework/internal/services"
)

type MockTestService struct {
	mock.Mock
}

func NewMockTestService() *MockTestService {
	return &MockTestService{}
}

func (m *MockTestService) CreateTest(ctx context.Context, req *models.CreateTestRequest) (*models.TestResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*models.TestResponse), args.Error(1)
}

func (m *MockTestService) GetTestByID(ctx context.Context, id uint) (*models.TestResponse, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*models.TestResponse), args.Error(1)
}

func (m *MockTestService) GetTests(ctx context.Context, filters models.TestFilters) (*models.PaginatedTestsResponse, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).(*models.PaginatedTestsResponse), args.Error(1)
}

func (m *MockTestService) UpdateTest(ctx context.Context, id uint, req *models.UpdateTestRequest) (*models.TestResponse, error) {
	args := m.Called(ctx, id, req)
	return args.Get(0).(*models.TestResponse), args.Error(1)
}

func (m *MockTestService) DeleteTest(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockTestService) GetTestByTitle(ctx context.Context, title string) (*models.TestResponse, error) {
	args := m.Called(ctx, title)
	return args.Get(0).(*models.TestResponse), args.Error(1)
}

var _ services.TestService = (*MockTestService)(nil)

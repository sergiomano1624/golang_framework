package services

import (
	"context"
	"errors"
	"fmt"

	"hybrid-go-framework/internal/core"
	"hybrid-go-framework/internal/models"
	"hybrid-go-framework/internal/repositories"
)

type Logger interface {
	Info(msg string)
	Error(msg string, err error)
}

type TestService interface {
	CreateTest(ctx context.Context, req *models.CreateTestRequest) (*models.TestResponse, error)
	GetTestByID(ctx context.Context, id uint) (*models.TestResponse, error)
	GetTests(ctx context.Context, filters models.TestFilters) (*models.PaginatedTestsResponse, error)
	UpdateTest(ctx context.Context, id uint, req *models.UpdateTestRequest) (*models.TestResponse, error)
	DeleteTest(ctx context.Context, id uint) error
	GetTestByTitle(ctx context.Context, title string) (*models.TestResponse, error)
}

type testService struct {
	testRepo repositories.TestRepository
	logger   Logger
}

// NoOpLogger is a no-operation logger for testing
type NoOpLogger struct{}

func (l *NoOpLogger) Info(msg string)             {}
func (l *NoOpLogger) Error(msg string, err error) {}

func NewTestService(testRepo repositories.TestRepository) TestService {
	return &testService{
		testRepo: testRepo,
		logger:   &NoOpLogger{}, // Default to no-op logger for tests
	}
}

func (s *testService) CreateTest(ctx context.Context, req *models.CreateTestRequest) (*models.TestResponse, error) {
	existingTest, err := s.testRepo.GetByTitle(ctx, req.Title)
	if err == nil && existingTest != nil {
		return nil, core.ErrDuplicateEntry
	}
	if err != nil && !errors.Is(err, core.ErrRecordNotFound) {
		s.logger.Error("failed to check existing test", err)
		return nil, fmt.Errorf("failed to validate test: %w", err)
	}

	active := true
	if req.Active != nil {
		active = *req.Active
	}

	test := &models.Test{
		Title:       req.Title,
		Description: req.Description,
		Score:       req.Score,
		Active:      active,
	}

	err = s.testRepo.Create(ctx, test)
	if err != nil {
		s.logger.Error("failed to create test", err)
		return nil, fmt.Errorf("failed to create test: %w", err)
	}

	s.logger.Info(fmt.Sprintf("Test created successfully with ID: %d", test.ID))
	return test.ToResponse(), nil
}

func (s *testService) GetTestByID(ctx context.Context, id uint) (*models.TestResponse, error) {
	test, err := s.testRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, core.ErrRecordNotFound) {
			return nil, core.ErrRecordNotFound
		}
		s.logger.Error("failed to get test by ID", err)
		return nil, fmt.Errorf("failed to get test: %w", err)
	}

	return test.ToResponse(), nil
}

func (s *testService) GetTests(ctx context.Context, filters models.TestFilters) (*models.PaginatedTestsResponse, error) {
	result, err := s.testRepo.GetAll(ctx, filters)
	if err != nil {
		s.logger.Error("failed to get tests", err)
		return nil, fmt.Errorf("failed to get tests: %w", err)
	}

	s.logger.Info(fmt.Sprintf("Retrieved %d tests (page %d, limit %d)", len(result.Tests), filters.Page, filters.Limit))
	return result, nil
}

func (s *testService) UpdateTest(ctx context.Context, id uint, req *models.UpdateTestRequest) (*models.TestResponse, error) {
	test, err := s.testRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, core.ErrRecordNotFound) {
			return nil, core.ErrRecordNotFound
		}
		s.logger.Error("failed to get test for update", err)
		return nil, fmt.Errorf("failed to get test: %w", err)
	}

	if req.Title != nil && *req.Title != test.Title {
		existingTest, err := s.testRepo.GetByTitle(ctx, *req.Title)
		if err == nil && existingTest != nil && existingTest.ID != id {
			return nil, core.ErrDuplicateEntry
		}
		if err != nil && !errors.Is(err, core.ErrRecordNotFound) {
			s.logger.Error("failed to check existing title", err)
			return nil, fmt.Errorf("failed to validate title: %w", err)
		}
	}

	if req.Title != nil {
		test.Title = *req.Title
	}
	if req.Description != nil {
		test.Description = *req.Description
	}
	if req.Score != nil {
		test.Score = *req.Score
	}
	if req.Active != nil {
		test.Active = *req.Active
	}

	err = s.testRepo.Update(ctx, test)
	if err != nil {
		s.logger.Error("failed to update test", err)
		return nil, fmt.Errorf("failed to update test: %w", err)
	}

	s.logger.Info(fmt.Sprintf("Test updated successfully with ID: %d", test.ID))
	return test.ToResponse(), nil
}

func (s *testService) DeleteTest(ctx context.Context, id uint) error {
	err := s.testRepo.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, core.ErrRecordNotFound) {
			return core.ErrRecordNotFound
		}
		s.logger.Error("failed to delete test", err)
		return fmt.Errorf("failed to delete test: %w", err)
	}

	s.logger.Info(fmt.Sprintf("Test deleted successfully with ID: %d", id))
	return nil
}

func (s *testService) GetTestByTitle(ctx context.Context, title string) (*models.TestResponse, error) {
	test, err := s.testRepo.GetByTitle(ctx, title)
	if err != nil {
		if errors.Is(err, core.ErrRecordNotFound) {
			return nil, core.ErrRecordNotFound
		}
		s.logger.Error("failed to get test by title", err)
		return nil, fmt.Errorf("failed to get test: %w", err)
	}

	return test.ToResponse(), nil
}

package resolvers

import (
	"context"
	"strconv"

	"hybrid-go-framework/internal/models"
	"hybrid-go-framework/internal/services"
)

type Resolver struct {
	TestService services.TestService
}

func (r *Resolver) Test(ctx context.Context, id string) (*models.Test, error) {
	testID, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		return nil, err
	}

	testResponse, err := r.TestService.GetTestByID(ctx, uint(testID))
	if err != nil {
		return nil, err
	}

	return &models.Test{
		ID:          testResponse.ID,
		Title:       testResponse.Title,
		Description: testResponse.Description,
		Score:       testResponse.Score,
		Active:      testResponse.Active,
		CreatedAt:   testResponse.CreatedAt,
		UpdatedAt:   testResponse.UpdatedAt,
	}, nil
}

func (r *Resolver) Tests(ctx context.Context, filters *models.TestFilters) (*models.PaginatedTestsResponse, error) {
	if filters == nil {
		filters = &models.TestFilters{
			Page:  1,
			Limit: 10,
		}
	}

	if filters.Page <= 0 {
		filters.Page = 1
	}
	if filters.Limit <= 0 {
		filters.Limit = 10
	}

	return r.TestService.GetTests(ctx, *filters)
}

func (r *Resolver) TestByTitle(ctx context.Context, title string) (*models.Test, error) {
	testResponse, err := r.TestService.GetTestByTitle(ctx, title)
	if err != nil {
		return nil, err
	}

	return &models.Test{
		ID:          testResponse.ID,
		Title:       testResponse.Title,
		Description: testResponse.Description,
		Score:       testResponse.Score,
		Active:      testResponse.Active,
		CreatedAt:   testResponse.CreatedAt,
		UpdatedAt:   testResponse.UpdatedAt,
	}, nil
}

func (r *Resolver) CreateTest(ctx context.Context, input models.CreateTestRequest) (*models.Test, error) {
	testResponse, err := r.TestService.CreateTest(ctx, &input)
	if err != nil {
		return nil, err
	}

	return &models.Test{
		ID:          testResponse.ID,
		Title:       testResponse.Title,
		Description: testResponse.Description,
		Score:       testResponse.Score,
		Active:      testResponse.Active,
		CreatedAt:   testResponse.CreatedAt,
		UpdatedAt:   testResponse.UpdatedAt,
	}, nil
}

func (r *Resolver) UpdateTest(ctx context.Context, id string, input models.UpdateTestRequest) (*models.Test, error) {
	testID, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		return nil, err
	}

	testResponse, err := r.TestService.UpdateTest(ctx, uint(testID), &input)
	if err != nil {
		return nil, err
	}

	return &models.Test{
		ID:          testResponse.ID,
		Title:       testResponse.Title,
		Description: testResponse.Description,
		Score:       testResponse.Score,
		Active:      testResponse.Active,
		CreatedAt:   testResponse.CreatedAt,
		UpdatedAt:   testResponse.UpdatedAt,
	}, nil
}

func (r *Resolver) DeleteTest(ctx context.Context, id string) (bool, error) {
	testID, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		return false, err
	}

	err = r.TestService.DeleteTest(ctx, uint(testID))
	if err != nil {
		return false, err
	}

	return true, nil
}

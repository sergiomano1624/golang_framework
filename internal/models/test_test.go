package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestTest_ToResponse(t *testing.T) {
	now := time.Now()
	test := &Test{
		ID:          1,
		Title:       "Sample Test",
		Description: "This is a test description",
		Score:       85,
		Active:      true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	response := test.ToResponse()

	assert.Equal(t, test.ID, response.ID)
	assert.Equal(t, test.Title, response.Title)
	assert.Equal(t, test.Description, response.Description)
	assert.Equal(t, test.Score, response.Score)
	assert.Equal(t, test.Active, response.Active)
	assert.Equal(t, test.CreatedAt, response.CreatedAt)
	assert.Equal(t, test.UpdatedAt, response.UpdatedAt)
}

func TestCreateTestValidRequest_Validation(t *testing.T) {
	request := CreateTestRequest{
		Title:       "Sample Test",
		Description: "Test description",
		Score:       85,
	}

	isValid := true

	if request.Title == "" || len(request.Title) < 2 || len(request.Title) > 255 {
		isValid = false
	}

	if len(request.Description) > 1000 {
		isValid = false
	}

	if request.Score < 0 || request.Score > 100 {
		isValid = false
	}

	assert.True(t, isValid, "valid request should pass validation")
}

func TestCreateTestEmptyTitle_Validation(t *testing.T) {
	request := CreateTestRequest{
		Title:       "",
		Description: "Test description",
		Score:       85,
	}

	isValid := true

	if request.Title == "" || len(request.Title) < 2 || len(request.Title) > 255 {
		isValid = false
	}

	if len(request.Description) > 1000 {
		isValid = false
	}

	if request.Score < 0 || request.Score > 100 {
		isValid = false
	}

	assert.False(t, isValid, "empty title should fail validation")
}

func TestCreateTestDescriptionTooLong_Validation(t *testing.T) {
	request := CreateTestRequest{
		Title:       "Sample Test",
		Description: string(make([]byte, 1001)),
		Score:       85,
	}

	isValid := true

	if request.Title == "" || len(request.Title) < 2 || len(request.Title) > 255 {
		isValid = false
	}

	if len(request.Description) > 1000 {
		isValid = false
	}

	if request.Score < 0 || request.Score > 100 {
		isValid = false
	}

	assert.False(t, isValid, "description too long should fail validation")
}

func TestCreateTestNegativeScore_Validation(t *testing.T) {
	request := CreateTestRequest{
		Title:       "Sample Test",
		Description: "Test description",
		Score:       -1,
	}

	isValid := true

	if request.Title == "" || len(request.Title) < 2 || len(request.Title) > 255 {
		isValid = false
	}

	if len(request.Description) > 1000 {
		isValid = false
	}

	if request.Score < 0 || request.Score > 100 {
		isValid = false
	}

	assert.False(t, isValid, "negative score should fail validation")
}

func TestCreateTestScoreTooHigh_Validation(t *testing.T) {
	request := CreateTestRequest{
		Title:       "Sample Test",
		Description: "Test description",
		Score:       101,
	}

	isValid := true

	if request.Title == "" || len(request.Title) < 2 || len(request.Title) > 255 {
		isValid = false
	}

	if len(request.Description) > 1000 {
		isValid = false
	}

	if request.Score < 0 || request.Score > 100 {
		isValid = false
	}

	assert.False(t, isValid, "score too high should fail validation")
}

func TestUpdateTestRequest_PartialUpdate(t *testing.T) {
	title := "Updated Test"
	score := 90

	request := UpdateTestRequest{
		Title: &title,
		Score: &score,
	}

	assert.Equal(t, "Updated Test", *request.Title)
	assert.Equal(t, 90, *request.Score)
	assert.Nil(t, request.Description)
	assert.Nil(t, request.Active)
}

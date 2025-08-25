package validators

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"hybrid-go-framework/internal/models"
)

// TestTestValidator_ValidCreateRequest checks a valid creation request.
func TestTestValidator_ValidCreateRequest(t *testing.T) {
	validator := NewTestValidator()
	request := &models.CreateTestRequest{
		Title:       "Sample Test",
		Description: "Test description",
		Score:       85,
	}

	err := validator.ValidateCreateRequest(request)
	assert.NoError(t, err, "valid request should pass validation")
}

// TestTestValidator_MissingTitle_CreateRequest checks for a missing title.
func TestTestValidator_MissingTitle_CreateRequest(t *testing.T) {
	validator := NewTestValidator()
	request := &models.CreateTestRequest{
		Description: "Test description",
		Score:       85,
	}

	err := validator.ValidateCreateRequest(request)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "title is required")
}

// TestTestValidator_InvalidTitleTooShort_CreateRequest checks for a title that is too short.
func TestTestValidator_InvalidTitleTooShort_CreateRequest(t *testing.T) {
	validator := NewTestValidator()
	request := &models.CreateTestRequest{
		Title:       "T",
		Description: "Test description",
		Score:       85,
	}

	err := validator.ValidateCreateRequest(request)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "title must be at least 2 characters long")
}

// TestTestValidator_InvalidTitleTooLong_CreateRequest checks for a title that is too long.
func TestTestValidator_InvalidTitleTooLong_CreateRequest(t *testing.T) {
	validator := NewTestValidator()
	request := &models.CreateTestRequest{
		Title:       strings.Repeat("a", 256),
		Description: "Test description",
		Score:       85,
	}

	err := validator.ValidateCreateRequest(request)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "title cannot exceed 255 characters")
}

// TestTestValidator_InvalidTitleCharacters_CreateRequest checks for invalid characters in the title.
func TestTestValidator_InvalidTitleCharacters_CreateRequest(t *testing.T) {
	validator := NewTestValidator()
	request := &models.CreateTestRequest{
		Title:       "Test@123",
		Description: "Test description",
		Score:       85,
	}

	err := validator.ValidateCreateRequest(request)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "title can only contain letters, numbers, spaces, and hyphens")
}

// TestTestValidator_InvalidDescriptionTooLong_CreateRequest checks for a description that is too long.
func TestTestValidator_InvalidDescriptionTooLong_CreateRequest(t *testing.T) {
	validator := NewTestValidator()
	request := &models.CreateTestRequest{
		Title:       "Sample Test",
		Description: strings.Repeat("a", 1001),
		Score:       85,
	}

	err := validator.ValidateCreateRequest(request)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "description cannot exceed 1000 characters")
}

// TestTestValidator_InvalidScoreNegative_CreateRequest checks for a negative score.
func TestTestValidator_InvalidScoreNegative_CreateRequest(t *testing.T) {
	validator := NewTestValidator()
	request := &models.CreateTestRequest{
		Title:       "Sample Test",
		Description: "Test description",
		Score:       -1,
	}

	err := validator.ValidateCreateRequest(request)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "score must be at least 0")
}

// TestTestValidator_ValidPartialUpdate_UpdateRequest checks a valid partial update request.
func TestTestValidator_ValidPartialUpdate_UpdateRequest(t *testing.T) {
	validator := NewTestValidator()
	request := &models.UpdateTestRequest{
		Title: stringPtr("Updated Test"),
		Score: intPtr(90),
	}

	err := validator.ValidateUpdateRequest(request)
	assert.NoError(t, err, "valid partial update should pass validation")
}

// TestTestValidator_EmptyUpdateRequest_UpdateRequest checks an empty update request (all fields nil).
func TestTestValidator_EmptyUpdateRequest_UpdateRequest(t *testing.T) {
	validator := NewTestValidator()
	request := &models.UpdateTestRequest{}

	err := validator.ValidateUpdateRequest(request)
	assert.NoError(t, err, "empty update request should pass validation")
}

// TestTestValidator_InvalidTitleTooShort_UpdateRequest checks for a too-short title in an update request.
func TestTestValidator_InvalidTitleTooShort_UpdateRequest(t *testing.T) {
	validator := NewTestValidator()
	request := &models.UpdateTestRequest{
		Title: stringPtr("T"),
	}

	err := validator.ValidateUpdateRequest(request)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "title must be at least 2 characters long")
}

// TestTestValidator_InvalidTitleTooLong_UpdateRequest checks for a too-long title in an update request.
func TestTestValidator_InvalidTitleTooLong_UpdateRequest(t *testing.T) {
	validator := NewTestValidator()
	request := &models.UpdateTestRequest{
		Title: stringPtr(strings.Repeat("a", 256)),
	}

	err := validator.ValidateUpdateRequest(request)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "title cannot exceed 255 characters")
}

// TestTestValidator_InvalidTitleCharacters_UpdateRequest checks for invalid characters in the title in an update request.
func TestTestValidator_InvalidTitleCharacters_UpdateRequest(t *testing.T) {
	validator := NewTestValidator()
	request := &models.UpdateTestRequest{
		Title: stringPtr("Test@123"),
	}

	err := validator.ValidateUpdateRequest(request)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "title can only contain letters, numbers, spaces, and hyphens")
}

// TestTestValidator_InvalidDescriptionTooLong_UpdateRequest checks for a too-long description in an update request.
func TestTestValidator_InvalidDescriptionTooLong_UpdateRequest(t *testing.T) {
	validator := NewTestValidator()
	request := &models.UpdateTestRequest{
		Description: stringPtr(strings.Repeat("a", 1001)),
	}

	err := validator.ValidateUpdateRequest(request)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "description cannot exceed 1000 characters")
}

// TestTestValidator_FormatValidationError_UnknownTag checks the default case in formatValidationError.
//func TestTestValidator_FormatValidationError_UnknownTag(t *testing.T) {
//	validator := NewTestValidator()
//	vErrs := validator.ValidationErrors{
//		&mockFieldError{
//			namespace: "CreateTestRequest.Title",
//			field:     "Title",
//			tag:       "unknown",
//			param:     "",
//		},
//	}
//	err := validator.formatValidationError(vErrs)
//	assert.Error(t, err)
//	assert.Contains(t, err.Error(), "title is invalid")
//}

// TestTestValidator_FormatValidationError_NonValidationError checks handling of non-validation errors.
func TestTestValidator_FormatValidationError_NonValidationError(t *testing.T) {
	validator := NewTestValidator()
	nonValidationErr := errors.New("non-validation error")
	err := validator.formatValidationError(nonValidationErr)
	assert.Error(t, err)
	assert.Equal(t, nonValidationErr, err)
}

// stringPtr is a helper function to get a pointer to a string.
func stringPtr(s string) *string {
	return &s
}

// intPtr is a helper function to get a pointer to an integer.
func intPtr(i int) *int {
	return &i
}

// mockFieldError is a custom implementation of validator.FieldError for testing.
type mockFieldError struct {
	namespace string
	field     string
	tag       string
	param     string
}

func (f *mockFieldError) Namespace() string       { return f.namespace }
func (f *mockFieldError) Field() string           { return f.field }
func (f *mockFieldError) Tag() string             { return f.tag }
func (f *mockFieldError) Param() string           { return f.param }
func (f *mockFieldError) StructNamespace() string { return f.namespace }
func (f *mockFieldError) StructField() string     { return f.field }
func (f *mockFieldError) Value() interface{}      { return nil }
func (f *mockFieldError) ActualTag() string       { return f.tag }
func (f *mockFieldError) Kind() reflect.Kind      { return reflect.String }
func (f *mockFieldError) Type() reflect.Type      { return reflect.TypeOf("") }
func (f *mockFieldError) Error() string           { return fmt.Sprintf("%s is invalid", f.field) }

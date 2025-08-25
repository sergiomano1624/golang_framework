package validators

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
	"hybrid-go-framework/internal/models"
)

type TestValidator struct {
	validator *validator.Validate
}

func NewTestValidator() *TestValidator {
	v := validator.New()
	return &TestValidator{
		validator: v,
	}
}

func (tv *TestValidator) ValidateCreateRequest(req *models.CreateTestRequest) error {
	if err := tv.validator.Struct(req); err != nil {
		return tv.formatValidationError(err)
	}

	if err := tv.validateTitle(req.Title); err != nil {
		return err
	}

	if err := tv.validateDescription(req.Description); err != nil {
		return err
	}

	return nil
}

func (tv *TestValidator) ValidateUpdateRequest(req *models.UpdateTestRequest) error {
	if err := tv.validator.Struct(req); err != nil {
		return tv.formatValidationError(err)
	}

	if req.Title != nil {
		if err := tv.validateTitle(*req.Title); err != nil {
			return err
		}
	}

	if req.Description != nil {
		if err := tv.validateDescription(*req.Description); err != nil {
			return err
		}
	}

	return nil
}

func (tv *TestValidator) validateTitle(title string) error {
	title = strings.TrimSpace(title)

	if len(title) < 2 {
		return fmt.Errorf("title must be at least 2 characters long")
	}

	if len(title) > 255 {
		return fmt.Errorf("title cannot exceed 255 characters")
	}

	// Allow letters, numbers, spaces, hyphens
	titleRegex := regexp.MustCompile(`^[a-zA-Z0-9\s\-]+$`)
	if !titleRegex.MatchString(title) {
		return fmt.Errorf("title can only contain letters, numbers, spaces, and hyphens")
	}

	return nil
}

func (tv *TestValidator) validateDescription(description string) error {
	if len(description) > 1000 {
		return fmt.Errorf("description cannot exceed 1000 characters")
	}
	return nil
}

func (tv *TestValidator) formatValidationError(err error) error {
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		var errorMessages []string

		for _, fieldError := range validationErrors {
			// Use lowercase field names to match test expectations
			field := strings.ToLower(fieldError.Field())
			switch fieldError.Tag() {
			case "required":
				errorMessages = append(errorMessages, fmt.Sprintf("%s is required", field))
			case "min":
				errorMessages = append(errorMessages, fmt.Sprintf("%s must be at least %s characters long", field, fieldError.Param()))
			case "max":
				errorMessages = append(errorMessages, fmt.Sprintf("%s cannot exceed %s characters", field, fieldError.Param()))
			default:
				errorMessages = append(errorMessages, fmt.Sprintf("%s is invalid", field))
			}
		}

		return fmt.Errorf(strings.Join(errorMessages, "; "))
	}

	return err
}

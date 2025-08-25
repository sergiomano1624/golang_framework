package core

import "errors"

// Common application errors
var (
	ErrRecordNotFound     = errors.New("record not found")
	ErrInvalidInput       = errors.New("invalid input")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrForbidden          = errors.New("forbidden")
	ErrConflict           = errors.New("resource conflict")
	ErrInternalServer     = errors.New("internal server error")
	ErrDatabaseConnection = errors.New("database connection error")
	ErrCacheConnection    = errors.New("cache connection error")
	ErrValidationFailed   = errors.New("validation failed")
	ErrDuplicateEntry     = errors.New("duplicate entry")
)

// Error messages
const (
	MsgRecordNotFound     = "No Record Found"
	MsgInvalidInput       = "Invalid Input Provided"
	MsgUnauthorized       = "Unauthorized Access"
	MsgForbidden          = "Access Forbidden"
	MsgConflict           = "Resource Conflict"
	MsgInternalServer     = "Internal Server Error"
	MsgDatabaseConnection = "Database Connection Error"
	MsgCacheConnection    = "Cache Connection Error"
	MsgValidationFailed   = "Validation Failed"
	MsgDuplicateEntry     = "Duplicate Entry"
)

// CustomError represents an application error with additional context
type CustomError struct {
	Code    string
	Message string
	Err     error
}

func (e *CustomError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func (e *CustomError) Unwrap() error {
	return e.Err
}

// NewCustomError creates a new custom error
func NewCustomError(code, message string, err error) *CustomError {
	return &CustomError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// Helper functions for common errors
func NewRecordNotFoundError(err error) *CustomError {
	return NewCustomError("RECORD_NOT_FOUND", MsgRecordNotFound, err)
}

func NewValidationError(err error) *CustomError {
	return NewCustomError("VALIDATION_FAILED", MsgValidationFailed, err)
}

func NewDatabaseError(err error) *CustomError {
	return NewCustomError("DATABASE_ERROR", MsgDatabaseConnection, err)
}

func NewCacheError(err error) *CustomError {
	return NewCustomError("CACHE_ERROR", MsgCacheConnection, err)
}

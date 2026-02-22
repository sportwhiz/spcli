package errors

import (
	"errors"
	"fmt"
)

type Code string

const (
	CodeValidation     Code = "validation_error"
	CodeAuth           Code = "auth_error"
	CodeRateLimited    Code = "rate_limited"
	CodeNotImplemented Code = "not_implemented"
	CodeProvider       Code = "provider_error"
	CodeSafety         Code = "safety_policy_violation"
	CodePartial        Code = "partial_failure"
	CodeInternal       Code = "internal_error"
	CodeAsync          Code = "async_operation"
	CodeAsyncTimeout   Code = "async_timeout"
)

type AppError struct {
	Code      Code           `json:"code"`
	Message   string         `json:"message"`
	Details   map[string]any `json:"details,omitempty"`
	Retryable bool           `json:"retryable"`
	Cause     error          `json:"-"`
}

func (e *AppError) Error() string {
	if e == nil {
		return ""
	}
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

func (e *AppError) Unwrap() error { return e.Cause }

func New(code Code, msg string) *AppError {
	return &AppError{Code: code, Message: msg}
}

func Wrap(code Code, msg string, cause error) *AppError {
	return &AppError{Code: code, Message: msg, Cause: cause}
}

func ExitCode(err error) int {
	if err == nil {
		return 0
	}

	var appErr *AppError
	if As(err, &appErr) {
		switch appErr.Code {
		case CodeValidation:
			return 2
		case CodeAuth:
			return 3
		case CodeRateLimited:
			return 4
		case CodeNotImplemented:
			return 10
		case CodeProvider, CodeInternal:
			return 5
		case CodeSafety:
			return 6
		case CodePartial:
			return 7
		case CodeAsync:
			return 8
		case CodeAsyncTimeout:
			return 9
		default:
			return 5
		}
	}
	return 5
}

func As(err error, target **AppError) bool {
	if err == nil {
		return false
	}
	var result *AppError
	if !errors.As(err, &result) {
		return false
	}
	*target = result
	return true
}

package v1

import (
	"fmt"
	"net/http"
	"strings"
)

// Error
type Error[T error] struct {
	Code    int    `json:"code"`
	Class   string `json:"class"`
	Context T      `json:"context,omitempty"`
}

func (e Error[T]) Error() string {
	return fmt.Sprintf(
		"Code: %d\nClass: %s\nContext: %s",
		e.Code,
		e.Class,
		e.Context,
	)
}

func (e Error[T]) Unwrap() error {
	return e.Context
}

func Err[T error](code int, err T) Error[T] {
	return Error[T]{
		Code:    code,
		Class:   fmt.Sprintf("%T", err),
		Context: err,
	}
}

// ErrorFieldRequired
type ErrorFieldRequired struct {
	Field string `json:"field"`
}

func (e ErrorFieldRequired) Error() string {
	return fmt.Sprintf("required field not specified: %s", e.Field)
}

func RequiredError(field string) error {
	return Err(http.StatusBadRequest, ErrorFieldRequired{
		Field: field,
	})
}

// ErrorOneOfFieldRequired
type ErrorOneOfFieldRequired struct {
	Fields []string `json:"fields"`
}

func (e ErrorOneOfFieldRequired) Error() string {
	return fmt.Sprintf("required field not specified: One of %s", strings.Join(e.Fields, ", "))
}

func OneOfRequiredError(fields ...string) error {
	return Err(http.StatusBadRequest, ErrorOneOfFieldRequired{
		Fields: fields,
	})
}

// ErrorNotFound
type ErrorNotFound struct{}

func (e ErrorNotFound) Error() string {
	return "resource not found"
}

var _ error = *new(ErrorNotFound)

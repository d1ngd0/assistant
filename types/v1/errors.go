package v1

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrRequired = errors.New("required field not specified")
)

func RequiredError(field string) error {
	return fmt.Errorf("%w: %s", ErrRequired, field)
}

func OneOfRequiredError(fields ...string) error {
	return fmt.Errorf("%w: One of %s", ErrRequired, strings.Join(fields, ", "))
}

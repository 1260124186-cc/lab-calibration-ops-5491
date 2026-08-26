package domain

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrNotFound = errors.New("resource not found")
	ErrInvalid  = errors.New("invalid request")
	ErrConflict = errors.New("state conflict")
	ErrBlocked  = errors.New("operation blocked")
)

func Invalid(field, message string) error {
	return fmt.Errorf("%w: %s %s", ErrInvalid, field, message)
}

func RequireText(field, value string, max int) (string, error) {
	cleaned := strings.TrimSpace(value)
	if cleaned == "" {
		return "", Invalid(field, "is required")
	}
	if len(cleaned) > max {
		return "", Invalid(field, "is too long")
	}
	return cleaned, nil
}

func IsClientError(err error) bool {
	return errors.Is(err, ErrInvalid) || errors.Is(err, ErrConflict) || errors.Is(err, ErrBlocked)
}

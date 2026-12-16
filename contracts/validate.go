// SPDX-License-Identifier: Apache-2.0

package contracts

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

// ErrInvalid is the sentinel wrapped by every wire-validation failure in this
// package. Callers classify validation failures with errors.Is and read the
// offending wire field with errors.As on *ValidationError; they never match
// error text.
var ErrInvalid = errors.New("contracts: invalid wire value")

// ValidationError names the wire field and the rule a value violated. Field is
// the JSON field name (for example "event_id" or "evidence[2].kind").
type ValidationError struct {
	Field string
	Rule  string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("contracts: %s: %s", e.Field, e.Rule)
}

// Unwrap reports ErrInvalid so errors.Is(err, contracts.ErrInvalid) succeeds.
func (e *ValidationError) Unwrap() error { return ErrInvalid }

func invalid(field, rule string) error {
	return &ValidationError{Field: field, Rule: rule}
}

// validateLabel requires a non-blank, control-free wire identifier.
func validateLabel(field, value string) error {
	if strings.TrimSpace(value) == "" {
		return invalid(field, "required")
	}
	if strings.IndexFunc(value, unicode.IsControl) >= 0 {
		return invalid(field, "must not contain control characters")
	}
	return nil
}

// required checks only that an opaque wire value is present (non-empty). It
// deliberately imposes no grammar, encoding or content rule on the value.
func required(field, value string) error {
	if value == "" {
		return invalid(field, "required")
	}
	return nil
}

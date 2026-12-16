// SPDX-License-Identifier: Apache-2.0

package contracts_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/VERA-Toolkit/VERA-Core/contracts"
)

// requireInvalid asserts that err is a contracts validation failure for
// wantField and returns it for rule-specific assertions.
func requireInvalid(t *testing.T, err error, wantField string) *contracts.ValidationError {
	t.Helper()
	if err == nil {
		t.Fatalf("Validate() = nil; want invalid field %q", wantField)
	}
	if !errors.Is(err, contracts.ErrInvalid) {
		t.Fatalf("error %v does not wrap contracts.ErrInvalid", err)
	}
	var ve *contracts.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("error %T does not carry *contracts.ValidationError", err)
	}
	if ve.Field != wantField {
		t.Fatalf("validation field = %q; want %q (%v)", ve.Field, wantField, err)
	}
	if strings.TrimSpace(ve.Rule) == "" {
		t.Fatalf("validation error has an empty rule: %#v", ve)
	}
	if !strings.Contains(ve.Error(), wantField) || !strings.Contains(ve.Error(), ve.Rule) {
		t.Fatalf("Error() = %q; want field and rule", ve.Error())
	}
	return ve
}

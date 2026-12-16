// SPDX-License-Identifier: Apache-2.0

package contracts_test

import (
	"slices"
	"testing"

	"github.com/VERA-Toolkit/VERA-Core/contracts"
)

func TestRefusalCodesAreTheFrozenFive(t *testing.T) {
	tests := []struct {
		code contracts.RefusalCode
		wire string
	}{
		{contracts.RefusalInvalid, "invalid"},
		{contracts.RefusalUnsupported, "unsupported"},
		{contracts.RefusalDenied, "denied"},
		{contracts.RefusalConflict, "conflict"},
		{contracts.RefusalUnavailable, "unavailable"},
	}
	wantOrder := make([]contracts.RefusalCode, 0, len(tests))
	for _, tc := range tests {
		if string(tc.code) != tc.wire {
			t.Errorf("RefusalCode = %q; want wire %q", tc.code, tc.wire)
		}
		if !tc.code.Valid() {
			t.Errorf("%q: Valid() = false; want true", tc.code)
		}
		wantOrder = append(wantOrder, tc.code)
	}
	if len(tests) != 5 {
		t.Fatalf("refusal code vocabulary size = %d; want 5", len(tests))
	}
	if got := contracts.RefusalCodes(); !slices.Equal(got, wantOrder) {
		t.Fatalf("RefusalCodes() = %v; want %v", got, wantOrder)
	}
	got := contracts.RefusalCodes()
	got[0] = "mutated"
	if contracts.RefusalCodes()[0] != contracts.RefusalInvalid {
		t.Fatal("RefusalCodes() exposes the package slice")
	}
}

func TestUnknownRefusalCodeIsNotValid(t *testing.T) {
	for _, wire := range []string{
		"", "unknown", "bogus", "Invalid", "invalid ", "invalid/operation_mismatch", "refused", "error",
		// M3 development and client-429 extension codes are not members of the
		// frozen turn/run/session-input five-code set.
		"cancelled", "not_configured", "capacity_denied",
	} {
		if contracts.RefusalCode(wire).Valid() {
			t.Errorf("%q: Valid() = true; want false", wire)
		}
	}
}

func TestManagedCallCapacityCodeIsNotARefusalCode(t *testing.T) {
	// capacity_denied belongs to the separate managed-call v1 error vocabulary;
	// the two protocols must not be folded together by string equality.
	if got := string(contracts.ManagedCallErrorCapacityDenied); got != "capacity_denied" {
		t.Fatalf("managed-call capacity code = %q; want capacity_denied", got)
	}
	if contracts.RefusalCode(contracts.ManagedCallErrorCapacityDenied).Valid() {
		t.Fatal("a managed-call error code validated as a frozen refusal code")
	}
}

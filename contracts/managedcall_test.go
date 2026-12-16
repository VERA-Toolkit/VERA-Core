// SPDX-License-Identifier: Apache-2.0

package contracts_test

import (
	"slices"
	"testing"

	"github.com/VERA-Toolkit/VERA-Core/contracts"
)

func TestManagedCallErrorCodesArePinned(t *testing.T) {
	tests := []struct {
		code contracts.ManagedCallErrorCode
		wire string
	}{
		{contracts.ManagedCallErrorInvalidEnvelope, "invalid_envelope"},
		{contracts.ManagedCallErrorUnauthenticated, "unauthenticated"},
		{contracts.ManagedCallErrorForbidden, "forbidden"},
		{contracts.ManagedCallErrorBindingConflict, "binding_conflict"},
		{contracts.ManagedCallErrorPositionConflict, "position_conflict"},
		{contracts.ManagedCallErrorGenerationClosed, "generation_closed"},
		{contracts.ManagedCallErrorUnsupportedContract, "unsupported_contract"},
		{contracts.ManagedCallErrorUnsupportedProtocol, "unsupported_protocol"},
		{contracts.ManagedCallErrorRecordingUnavailable, "recording_unavailable"},
		{contracts.ManagedCallErrorVerificationUnavailable, "verification_unavailable"},
		{contracts.ManagedCallErrorCapacityDenied, "capacity_denied"},
		{contracts.ManagedCallErrorResourceDenied, "resource_denied"},
		{contracts.ManagedCallErrorOperationTimeout, "operation_timeout"},
	}
	wantOrder := make([]contracts.ManagedCallErrorCode, 0, len(tests))
	for _, tc := range tests {
		if string(tc.code) != tc.wire {
			t.Errorf("ManagedCallErrorCode = %q; want wire %q", tc.code, tc.wire)
		}
		if !tc.code.Valid() {
			t.Errorf("%q: Valid() = false; want true", tc.code)
		}
		wantOrder = append(wantOrder, tc.code)
	}
	if len(tests) != 13 {
		t.Fatalf("managed-call error code vocabulary size = %d; want 13", len(tests))
	}
	if got := contracts.ManagedCallErrorCodes(); !slices.Equal(got, wantOrder) {
		t.Fatalf("ManagedCallErrorCodes() = %v; want %v", got, wantOrder)
	}
	got := contracts.ManagedCallErrorCodes()
	got[0] = "mutated"
	if contracts.ManagedCallErrorCodes()[0] != contracts.ManagedCallErrorInvalidEnvelope {
		t.Fatal("ManagedCallErrorCodes() exposes the package slice")
	}
	for _, wire := range []string{"", "unknown", "refused", "invalid", "capacity_denied ", "Forbidden"} {
		if contracts.ManagedCallErrorCode(wire).Valid() {
			t.Errorf("%q: Valid() = true; want false", wire)
		}
	}
}

func TestManagedCallResultsArePinned(t *testing.T) {
	tests := []struct {
		result contracts.ManagedCallResult
		wire   string
	}{
		{contracts.ManagedCallResultAccepted, "accepted"},
		{contracts.ManagedCallResultFound, "found"},
		{contracts.ManagedCallResultUnknown, "unknown"},
		{contracts.ManagedCallResultAcknowledged, "acknowledged"},
		{contracts.ManagedCallResultError, "error"},
	}
	wantOrder := make([]contracts.ManagedCallResult, 0, len(tests))
	for _, tc := range tests {
		if string(tc.result) != tc.wire {
			t.Errorf("ManagedCallResult = %q; want wire %q", tc.result, tc.wire)
		}
		if !tc.result.Valid() {
			t.Errorf("%q: Valid() = false; want true", tc.result)
		}
		wantOrder = append(wantOrder, tc.result)
	}
	if len(tests) != 5 {
		t.Fatalf("managed-call result vocabulary size = %d; want 5", len(tests))
	}
	if got := contracts.ManagedCallResults(); !slices.Equal(got, wantOrder) {
		t.Fatalf("ManagedCallResults() = %v; want %v", got, wantOrder)
	}
	for _, wire := range []string{"", "ok", "success", "Accepted", "accepted "} {
		if contracts.ManagedCallResult(wire).Valid() {
			t.Errorf("%q: Valid() = true; want false", wire)
		}
	}
}

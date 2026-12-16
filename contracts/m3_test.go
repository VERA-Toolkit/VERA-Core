// SPDX-License-Identifier: Apache-2.0

package contracts_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/VERA-Toolkit/VERA-Core/contracts"
)

func TestGateStatusVocabularyIsPinned(t *testing.T) {
	tests := []struct {
		status contracts.GateStatus
		wire   string
	}{
		{contracts.GateStatusRunning, "running"},
		{contracts.GateStatusPrecheckFailed, "precheck_failed"},
		{contracts.GateStatusPrecheckError, "precheck_error"},
		{contracts.GateStatusAwaitingReview, "awaiting_review"},
		{contracts.GateStatusVerificationError, "verification_error"},
		{contracts.GateStatusRunStopped, "run_stopped"},
		{contracts.GateStatusRunFailed, "run_failed"},
		{contracts.GateStatusRunUnknown, "run_unknown"},
	}
	wantOrder := make([]contracts.GateStatus, 0, len(tests))
	for _, tc := range tests {
		if string(tc.status) != tc.wire {
			t.Errorf("GateStatus = %q; want wire %q", tc.status, tc.wire)
		}
		if !tc.status.Valid() {
			t.Errorf("%q: Valid() = false; want true", tc.status)
		}
		wantOrder = append(wantOrder, tc.status)
	}
	if len(tests) != 8 {
		t.Fatalf("gate status vocabulary size = %d; want 8", len(tests))
	}
	if got := contracts.GateStatuses(); !slices.Equal(got, wantOrder) {
		t.Fatalf("GateStatuses() = %v; want %v", got, wantOrder)
	}
	got := contracts.GateStatuses()
	got[0] = "mutated"
	if contracts.GateStatuses()[0] != contracts.GateStatusRunning {
		t.Fatal("GateStatuses() exposes the package slice")
	}
	for _, wire := range []string{"", "awaiting_review ", "passed", "completed", "precheck_fail"} {
		if contracts.GateStatus(wire).Valid() {
			t.Errorf("%q: Valid() = true; want false", wire)
		}
	}
}

func TestGateVerificationVocabularyIsPinned(t *testing.T) {
	tests := []struct {
		value contracts.GateVerification
		wire  string
	}{
		{contracts.GateVerificationPassed, "passed"},
		{contracts.GateVerificationFailed, "failed"},
		{contracts.GateVerificationNotRun, "not_run"},
		{contracts.GateVerificationError, "error"},
	}
	for _, tc := range tests {
		if string(tc.value) != tc.wire {
			t.Errorf("GateVerification = %q; want wire %q", tc.value, tc.wire)
		}
		if !tc.value.Valid() {
			t.Errorf("%q: Valid() = false; want true", tc.value)
		}
	}
	if len(tests) != 4 {
		t.Fatalf("gate verification vocabulary size = %d; want 4", len(tests))
	}
	// timed_out, cancelled and unknown belong to VerificationStatus, not to the
	// four-value gate field.
	for _, wire := range []string{"", "ok", "Passed", "passed ", "timed_out", "cancelled", "unknown"} {
		if contracts.GateVerification(wire).Valid() {
			t.Errorf("%q: GateVerification.Valid() = true; want false", wire)
		}
	}
}

func TestVerificationStatusVocabularyIsPinned(t *testing.T) {
	tests := []struct {
		status contracts.VerificationStatus
		wire   string
	}{
		{contracts.VerificationPassed, "passed"},
		{contracts.VerificationFailed, "failed"},
		{contracts.VerificationTimedOut, "timed_out"},
		{contracts.VerificationCancelled, "cancelled"},
		{contracts.VerificationNotRun, "not_run"},
		{contracts.VerificationUnknown, "unknown"},
	}
	for _, tc := range tests {
		if string(tc.status) != tc.wire {
			t.Errorf("VerificationStatus = %q; want wire %q", tc.status, tc.wire)
		}
		if !tc.status.Valid() {
			t.Errorf("%q: Valid() = false; want true", tc.status)
		}
	}
	if len(tests) != 6 {
		t.Fatalf("verification status vocabulary size = %d; want 6", len(tests))
	}
	// error is a gate-only value and not one of the six fixed-verification
	// outcome values.
	for _, wire := range []string{"", "error", "ok", "pass", "Passed", "not-run", "timeout"} {
		if contracts.VerificationStatus(wire).Valid() {
			t.Errorf("%q: VerificationStatus.Valid() = true; want false", wire)
		}
	}
}

func TestGateValidation(t *testing.T) {
	valid := contracts.Gate{
		Status:       contracts.GateStatusAwaitingReview,
		Reason:       "prepared",
		Verification: contracts.GateVerificationPassed,
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid gate refused: %v", err)
	}
	// Reason is not closed or validated by this package; Validate does not
	// inspect it.
	for _, reason := range []string{"", "   ", "any host reason text", "reason with spaces and punctuation!"} {
		gate := valid
		gate.Reason = reason
		if err := gate.Validate(); err != nil {
			t.Errorf("reason %q must not make the gate invalid: %v", reason, err)
		}
	}
	tests := []struct {
		name   string
		field  string
		mutate func(*contracts.Gate)
	}{
		{"missing status", "status", func(g *contracts.Gate) { g.Status = "" }},
		{"unknown status", "status", func(g *contracts.Gate) { g.Status = "approved" }},
		{"missing verification", "verification", func(g *contracts.Gate) { g.Verification = "" }},
		{"unknown verification", "verification", func(g *contracts.Gate) { g.Verification = "ok" }},
		{"verification timed_out rejected by gate", "verification", func(g *contracts.Gate) {
			g.Verification = contracts.GateVerification(contracts.VerificationTimedOut)
		}},
		{"verification cancelled rejected by gate", "verification", func(g *contracts.Gate) {
			g.Verification = contracts.GateVerification(contracts.VerificationCancelled)
		}},
		{"verification unknown rejected by gate", "verification", func(g *contracts.Gate) {
			g.Verification = contracts.GateVerification(contracts.VerificationUnknown)
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gate := valid
			tc.mutate(&gate)
			requireInvalid(t, gate.Validate(), tc.field)
		})
	}
}

func TestGateJSONFieldNamesArePinned(t *testing.T) {
	gate := contracts.Gate{
		Status:       contracts.GateStatusAwaitingReview,
		Reason:       "prepared",
		Verification: contracts.GateVerificationPassed,
	}
	raw, err := json.Marshal(gate)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var fields map[string]string
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	want := map[string]string{
		"status":       "awaiting_review",
		"reason":       "prepared",
		"verification": "passed",
	}
	if len(fields) != len(want) {
		t.Fatalf("gate JSON fields = %d; want %d: %s", len(fields), len(want), raw)
	}
	for name, value := range want {
		if fields[name] != value {
			t.Errorf("JSON %s = %q; want %q", name, fields[name], value)
		}
	}
	minimal, err := json.Marshal(contracts.Gate{
		Status:       contracts.GateStatusRunning,
		Verification: contracts.GateVerificationNotRun,
	})
	if err != nil {
		t.Fatalf("marshal minimal gate: %v", err)
	}
	var minimalFields map[string]json.RawMessage
	if err := json.Unmarshal(minimal, &minimalFields); err != nil {
		t.Fatalf("unmarshal minimal gate: %v", err)
	}
	if _, ok := minimalFields["reason"]; ok {
		t.Errorf("empty reason must be omitted: %s", minimal)
	}
}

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
		{contracts.GateRunning, "running"},
		{contracts.GatePrecheckFailed, "precheck_failed"},
		{contracts.GatePrecheckError, "precheck_error"},
		{contracts.GateAwaitingReview, "awaiting_review"},
		{contracts.GateVerificationError, "verification_error"},
		{contracts.GateRunStopped, "run_stopped"},
		{contracts.GateRunFailed, "run_failed"},
		{contracts.GateRunUnknown, "run_unknown"},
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
	if contracts.GateStatuses()[0] != contracts.GateRunning {
		t.Fatal("GateStatuses() exposes the package slice")
	}
	for _, wire := range []string{"", "awaiting_review ", "passed", "completed", "precheck_fail"} {
		if contracts.GateStatus(wire).Valid() {
			t.Errorf("%q: Valid() = true; want false", wire)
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
		{contracts.VerificationError, "error"},
	}
	for _, tc := range tests {
		if string(tc.status) != tc.wire {
			t.Errorf("VerificationStatus = %q; want wire %q", tc.status, tc.wire)
		}
		if !tc.status.Valid() {
			t.Errorf("%q: Valid() = false; want true", tc.status)
		}
	}
	if len(tests) != 7 {
		t.Fatalf("verification vocabulary size = %d; want 7", len(tests))
	}
	for _, wire := range []string{"", "ok", "pass", "Passed", "not-run", "timeout"} {
		if contracts.VerificationStatus(wire).Valid() {
			t.Errorf("%q: Valid() = true; want false", wire)
		}
	}
}

func TestGateValidation(t *testing.T) {
	valid := contracts.Gate{
		Status:       contracts.GateAwaitingReview,
		Reason:       "prepared",
		Verification: contracts.VerificationPassed,
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid gate refused: %v", err)
	}
	noReason := valid
	noReason.Reason = ""
	if err := noReason.Validate(); err != nil {
		t.Fatalf("gate without optional reason refused: %v", err)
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
		{"blank reason", "reason", func(g *contracts.Gate) { g.Reason = "   " }},
		{"control char in reason", "reason", func(g *contracts.Gate) { g.Reason = "run\nfailed" }},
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
		Status:       contracts.GateAwaitingReview,
		Reason:       "prepared",
		Verification: contracts.VerificationPassed,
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
	minimal, err := json.Marshal(contracts.Gate{Status: contracts.GateRunning, Verification: contracts.VerificationNotRun})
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

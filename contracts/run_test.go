// SPDX-License-Identifier: Apache-2.0

package contracts_test

import (
	"slices"
	"testing"

	"github.com/VERA-Toolkit/VERA-Core/contracts"
)

func TestRunStateVocabularyIsPinned(t *testing.T) {
	tests := []struct {
		name     string
		state    contracts.RunState
		wire     string
		terminal bool
		active   bool
	}{
		{"turn started", contracts.RunStateTurnStarted, "turn-started", false, true},
		{"streaming", contracts.RunStateStreaming, "streaming", false, true},
		{"stopping", contracts.RunStateStopping, "stopping", false, true},
		{"completed", contracts.RunStateCompleted, "completed", true, false},
		{"stopped", contracts.RunStateStopped, "stopped", true, false},
		{"failed", contracts.RunStateFailed, "failed", true, false},
		{"unknown", contracts.RunStateUnknown, "unknown", true, false},
	}
	wantOrder := make([]contracts.RunState, 0, len(tests))
	for _, tc := range tests {
		if string(tc.state) != tc.wire {
			t.Errorf("%s: constant = %q; want wire %q", tc.name, tc.state, tc.wire)
		}
		if !tc.state.Valid() {
			t.Errorf("%s: Valid() = false; want true", tc.name)
		}
		if got := tc.state.Terminal(); got != tc.terminal {
			t.Errorf("%s: Terminal() = %v; want %v", tc.name, got, tc.terminal)
		}
		if got := tc.state.Active(); got != tc.active {
			t.Errorf("%s: Active() = %v; want %v", tc.name, got, tc.active)
		}
		wantOrder = append(wantOrder, tc.state)
	}
	if len(tests) != 7 {
		t.Fatalf("run state vocabulary size = %d; want 7", len(tests))
	}
	if got := contracts.RunStates(); !slices.Equal(got, wantOrder) {
		t.Fatalf("RunStates() = %v; want %v", got, wantOrder)
	}
	got := contracts.RunStates()
	got[0] = "mutated"
	if contracts.RunStates()[0] != contracts.RunStateTurnStarted {
		t.Fatal("RunStates() exposes the package slice")
	}
}

func TestUnknownRunStateIsNotValidTerminalOrActive(t *testing.T) {
	for _, wire := range []string{"", "queued", "cancelled", "turn_completed", "Completed", "complete"} {
		s := contracts.RunState(wire)
		if s.Valid() {
			t.Errorf("%q: Valid() = true; want false", wire)
		}
		if s.Terminal() {
			t.Errorf("%q: Terminal() = true; an unknown state must never be terminal", wire)
		}
		if s.Active() {
			t.Errorf("%q: Active() = true; want false", wire)
		}
	}
}

func TestStopOutcomeVocabularyIsPinned(t *testing.T) {
	tests := []struct {
		outcome contracts.StopOutcome
		wire    string
	}{
		{contracts.StopOutcomeRequested, "stop-requested"},
		{contracts.StopOutcomeAlreadyFinished, "already-finished"},
		{contracts.StopOutcomeStopped, "stopped"},
		{contracts.StopOutcomeUnknown, "stop-unknown"},
	}
	for _, tc := range tests {
		if string(tc.outcome) != tc.wire {
			t.Errorf("StopOutcome = %q; want wire %q", tc.outcome, tc.wire)
		}
		if !tc.outcome.Valid() {
			t.Errorf("%q: Valid() = false; want true", tc.outcome)
		}
	}
	for _, wire := range []string{"", "stopping", "unknown", "requested", "stop_requested"} {
		if contracts.StopOutcome(wire).Valid() {
			t.Errorf("%q: Valid() = true; want false", wire)
		}
	}
}

func TestMessageVocabularyIsPinned(t *testing.T) {
	if contracts.MessageStateStreaming != "streaming" || contracts.MessageStateCompleted != "completed" {
		t.Fatalf("message wire spellings drifted: %q %q", contracts.MessageStateStreaming, contracts.MessageStateCompleted)
	}
	if !contracts.MessageStateStreaming.Valid() || !contracts.MessageStateCompleted.Valid() {
		t.Fatal("defined message states must be valid")
	}
	for _, wire := range []string{"", "pending", "failed", "Streaming"} {
		if contracts.MessageState(wire).Valid() {
			t.Errorf("%q: Valid() = true; want false", wire)
		}
	}
	if contracts.MessageRoleAssistant != "assistant" {
		t.Fatalf("MessageRoleAssistant = %q; want %q", contracts.MessageRoleAssistant, "assistant")
	}
}

// SPDX-License-Identifier: Apache-2.0

package contracts_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/VERA-Toolkit/VERA-Core/contracts"
)

func TestEventTypeVocabularyIsPinned(t *testing.T) {
	tests := []struct {
		name     string
		typ      contracts.EventType
		wire     string
		terminal bool
	}{
		{"turn started", contracts.EventTurnStarted, "turn.started", false},
		{"message started", contracts.EventMessageStarted, "message.started", false},
		{"message delta", contracts.EventMessageDelta, "message.delta", false},
		{"message completed", contracts.EventMessageCompleted, "message.completed", false},
		{"turn stopping", contracts.EventTurnStopping, "turn.stopping", false},
		{"turn completed", contracts.EventTurnCompleted, "turn.completed", true},
		{"turn stopped", contracts.EventTurnStopped, "turn.stopped", true},
		{"turn failed", contracts.EventTurnFailed, "turn.failed", true},
		{"turn unknown", contracts.EventTurnUnknown, "turn.unknown", true},
		{"tool call settled", contracts.EventToolCallSettled, "tool_call.settled", false},
		{"tool batch settled", contracts.EventToolBatchSettled, "tool_batch.settled", false},
		{"context compacted", contracts.EventContextCompacted, "context.compacted", false},
		{"context compaction failed", contracts.EventContextCompactionFailed, "context.compaction_failed", false},
	}
	wantOrder := make([]contracts.EventType, 0, len(tests))
	for _, tc := range tests {
		if string(tc.typ) != tc.wire {
			t.Errorf("%s: constant = %q; want wire %q", tc.name, tc.typ, tc.wire)
		}
		if !tc.typ.Valid() {
			t.Errorf("%s: Valid() = false; want true", tc.name)
		}
		if got := tc.typ.Terminal(); got != tc.terminal {
			t.Errorf("%s: Terminal() = %v; want %v", tc.name, got, tc.terminal)
		}
		wantClass := contracts.EventClassKnownNonTerminal
		if tc.terminal {
			wantClass = contracts.EventClassKnownTerminal
		}
		if got := tc.typ.Class(); got != wantClass {
			t.Errorf("%s: Class() = %v; want %v", tc.name, got, wantClass)
		}
		wantOrder = append(wantOrder, tc.typ)
	}
	if len(tests) != 13 {
		t.Fatalf("event vocabulary size = %d; want 13", len(tests))
	}
	if got := contracts.EventTypes(); !slices.Equal(got, wantOrder) {
		t.Fatalf("EventTypes() = %v; want %v", got, wantOrder)
	}
	got := contracts.EventTypes()
	got[0] = "mutated"
	if contracts.EventTypes()[0] != contracts.EventTurnStarted {
		t.Fatal("EventTypes() exposes the package slice")
	}
}

func TestUnknownEventTypeIsNonTerminalAndPassesThrough(t *testing.T) {
	for _, wire := range []string{"message.reasoning_delta", "context.compaction_retried", "turn.paused"} {
		typ := contracts.EventType(wire)
		if typ.Valid() {
			t.Errorf("%q: Valid() = true; want false", wire)
		}
		if typ.Terminal() {
			t.Errorf("%q: Terminal() = true; an unknown type must be non-terminal", wire)
		}
		if typ.Class() != contracts.EventClassUnknown {
			t.Errorf("%q: Class() = %v; want unknown", wire, typ.Class())
		}
		env := contracts.EventEnvelope{
			EventID: "00000000-0000-4000-8000-000000001048:9",
			RunID:   "00000000-0000-4000-8000-000000001048",
			TurnID:  "00000000-0000-4000-8000-000000001047",
			Seq:     9,
			Type:    typ,
			At:      "2026-12-16T09:30:00.125Z",
			Payload: json.RawMessage(`{"opaque":{"v":1}}`),
		}
		if err := env.Validate(); err != nil {
			t.Fatalf("%q: unknown event in a valid envelope was refused: %v", wire, err)
		}
		raw, err := json.Marshal(env)
		if err != nil {
			t.Fatalf("%q: marshal: %v", wire, err)
		}
		var decoded contracts.EventEnvelope
		if err := json.Unmarshal(raw, &decoded); err != nil {
			t.Fatalf("%q: unmarshal: %v", wire, err)
		}
		if decoded.Type != typ || string(decoded.Payload) != string(env.Payload) {
			t.Fatalf("%q: round trip changed the event: %+v", wire, decoded)
		}
		if decoded.Type.Terminal() || decoded.Type.Class() != contracts.EventClassUnknown {
			t.Fatalf("%q: decoded unknown event changed class: %v", wire, decoded.Type.Class())
		}
	}
}

func TestCompactionEventsAreKnownNonTerminal(t *testing.T) {
	for _, typ := range []contracts.EventType{contracts.EventContextCompacted, contracts.EventContextCompactionFailed} {
		if !typ.Valid() || typ.Terminal() || typ.Class() != contracts.EventClassKnownNonTerminal {
			t.Fatalf("%q: got valid=%v terminal=%v class=%v", typ, typ.Valid(), typ.Terminal(), typ.Class())
		}
		env := contracts.EventEnvelope{
			EventID: contracts.EventID("run-1", 5),
			RunID:   "run-1",
			TurnID:  "turn-1",
			Seq:     5,
			Type:    typ,
			At:      "2026-12-16T09:30:00Z",
			Payload: json.RawMessage(`{"outcome":"completed"}`),
		}
		if err := env.Validate(); err != nil {
			t.Fatalf("%q: valid envelope refused: %v", typ, err)
		}
	}
}

func validEvent() contracts.EventEnvelope {
	return contracts.EventEnvelope{
		EventID: "00000000-0000-4000-8000-000000001048:7",
		RunID:   "00000000-0000-4000-8000-000000001048",
		TurnID:  "00000000-0000-4000-8000-000000001047",
		Seq:     7,
		Type:    contracts.EventMessageDelta,
		At:      "2026-12-16T09:30:00.125Z",
		Payload: json.RawMessage(`{"message_id":"m1","text":"hello"}`),
	}
}

func TestEventIDMatchesContract(t *testing.T) {
	if got := contracts.EventID("run-1", 12); got != "run-1:12" {
		t.Fatalf("EventID = %q; want %q", got, "run-1:12")
	}
}

func TestEventEnvelopeRejectsInvalidFields(t *testing.T) {
	tests := []struct {
		name   string
		field  string
		mutate func(*contracts.EventEnvelope)
	}{
		{"missing event_id", "event_id", func(e *contracts.EventEnvelope) { e.EventID = "" }},
		{"missing run_id", "run_id", func(e *contracts.EventEnvelope) { e.RunID = "" }},
		{"missing turn_id", "turn_id", func(e *contracts.EventEnvelope) { e.TurnID = "" }},
		{"control char in run_id", "run_id", func(e *contracts.EventEnvelope) { e.RunID = "run\n1" }},
		{"zero seq", "seq", func(e *contracts.EventEnvelope) { e.Seq = 0; e.EventID = "run-1:0" }},
		{"negative seq", "seq", func(e *contracts.EventEnvelope) { e.Seq = -1; e.EventID = "run-1:-1" }},
		{"missing type", "type", func(e *contracts.EventEnvelope) { e.Type = "" }},
		{"blank type", "type", func(e *contracts.EventEnvelope) { e.Type = " \t" }},
		{"control char in type", "type", func(e *contracts.EventEnvelope) { e.Type = "turn.started\n" }},
		{"missing seq suffix", "event_id", func(e *contracts.EventEnvelope) {
			e.EventID = "00000000-0000-4000-8000-000000001048"
		}},
		{"wrong seq suffix", "event_id", func(e *contracts.EventEnvelope) {
			e.EventID = "00000000-0000-4000-8000-000000001048:8"
		}},
		{"padded seq suffix", "event_id", func(e *contracts.EventEnvelope) {
			e.EventID = "00000000-0000-4000-8000-000000001048:07"
		}},
		{"wrong run id in event_id", "event_id", func(e *contracts.EventEnvelope) {
			e.EventID = "00000000-0000-4000-8000-000000001049:7"
		}},
		{"malformed at", "at", func(e *contracts.EventEnvelope) { e.At = "2026-12-16 09:30:00" }},
		{"malformed payload", "payload", func(e *contracts.EventEnvelope) { e.Payload = json.RawMessage(`{"m":`) }},
		{"non-object payload", "payload", func(e *contracts.EventEnvelope) { e.Payload = json.RawMessage(`not json`) }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			env := validEvent()
			tc.mutate(&env)
			requireInvalid(t, env.Validate(), tc.field)
		})
	}
}

func TestEventEnvelopeAcceptsOptionalFields(t *testing.T) {
	minimal := contracts.EventEnvelope{
		EventID: "run-1:1",
		RunID:   "run-1",
		TurnID:  "turn-1",
		Seq:     1,
		Type:    contracts.EventTurnStarted,
	}
	if err := minimal.Validate(); err != nil {
		t.Fatalf("minimal envelope refused: %v", err)
	}
	withOffset := minimal
	withOffset.Seq = 2
	withOffset.EventID = "run-1:2"
	withOffset.At = "2026-12-16T09:30:00+08:00"
	withOffset.Payload = json.RawMessage(`null`)
	if err := withOffset.Validate(); err != nil {
		t.Fatalf("envelope with offset time and null payload refused: %v", err)
	}
}

func TestEventEnvelopeJSONFieldNamesArePinned(t *testing.T) {
	raw, err := json.Marshal(validEvent())
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	for _, name := range []string{"event_id", "run_id", "turn_id", "seq", "type", "at", "payload"} {
		if _, ok := fields[name]; !ok {
			t.Errorf("JSON envelope has no %q field: %s", name, raw)
		}
	}
	if len(fields) != 7 {
		t.Errorf("JSON envelope fields = %d; want 7: %s", len(fields), raw)
	}
}

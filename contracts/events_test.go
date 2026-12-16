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

// TestEventVocabularyHistoricalLiteralSnapshotComparison compares fixed
// historical literal snapshots recorded when this candidate was written: the
// Agent dictionary had 13 event types (including the two compaction events),
// while the Client runwire literal list had 11. It is a fixed comparison, not a
// live check of consumer source. The two compaction events are the contract
// addition and are not yet accepted by the current Client stream reader
// (wiring GAP).
func TestEventVocabularyHistoricalLiteralSnapshotComparison(t *testing.T) {
	agent := []contracts.EventType{
		"turn.started", "message.started", "message.delta", "message.completed",
		"turn.stopping", "turn.completed", "turn.stopped", "turn.failed", "turn.unknown",
		"tool_call.settled", "tool_batch.settled",
		"context.compacted", "context.compaction_failed",
	}
	client := []contracts.EventType{
		"turn.started", "message.started", "message.delta", "message.completed",
		"turn.stopping", "turn.completed", "turn.stopped", "turn.failed", "turn.unknown",
		"tool_call.settled", "tool_batch.settled",
	}
	compaction := []contracts.EventType{contracts.EventContextCompacted, contracts.EventContextCompactionFailed}
	if len(agent) != 13 || len(client) != 11 || len(compaction) != 2 {
		t.Fatalf("vocabulary sizes = agent %d, client %d, compaction %d; want 13, 11, 2", len(agent), len(client), len(compaction))
	}
	contractSet := contracts.EventTypes()
	if !slices.Equal(contractSet, agent) {
		t.Fatalf("contracts.EventTypes() = %v; want the fixed Agent 13 list %v", contractSet, agent)
	}
	missingFromClient := make([]contracts.EventType, 0, 2)
	for _, typ := range contractSet {
		if !slices.Contains(client, typ) {
			missingFromClient = append(missingFromClient, typ)
		}
	}
	if !slices.Equal(missingFromClient, compaction) {
		t.Fatalf("events in contract but not in current Client 11 = %v; want the two compaction events %v", missingFromClient, compaction)
	}
	terminal := []contracts.EventType{"turn.completed", "turn.stopped", "turn.failed", "turn.unknown"}
	for _, typ := range client {
		if !typ.Valid() {
			t.Errorf("current Client known event %q is not valid in the contract", typ)
		}
		if got, want := typ.Terminal(), slices.Contains(terminal, typ); got != want {
			t.Errorf("current Client event %q: Terminal() = %v; want %v", typ, got, want)
		}
	}
	for _, typ := range compaction {
		if !typ.Valid() || typ.Terminal() {
			t.Errorf("compaction event %q: valid=%v terminal=%v; want known non-terminal", typ, typ.Valid(), typ.Terminal())
		}
		if slices.Contains(client, typ) {
			t.Errorf("compaction event %q unexpectedly listed in the current Client 11 set", typ)
		}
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

func TestFixedEventEnvelopeVectors(t *testing.T) {
	const prefix = `"run_id":"00000000-0000-4000-8000-000000001048","turn_id":"00000000-0000-4000-8000-000000001047"`
	vectors := []struct {
		name     string
		raw      string
		known    bool
		terminal bool
	}{
		{
			name: "agent turn.started",
			raw: `{"event_id":"00000000-0000-4000-8000-000000001048:1",` + prefix +
				`,"seq":1,"type":"turn.started","at":"2026-12-04T02:00:00.000Z","payload":{"turn_id":"00000000-0000-4000-8000-000000001047","run_id":"00000000-0000-4000-8000-000000001048","session_id":"00000000-0000-4000-8000-000000001049","input_operation_id":"00000000-0000-4000-8000-00000000104a"}}`,
			known: true,
		},
		{
			name: "agent tool_call.settled",
			raw: `{"event_id":"00000000-0000-4000-8000-000000001048:4",` + prefix +
				`,"seq":4,"type":"tool_call.settled","at":"2026-12-04T02:00:00.300Z","payload":{"tool_call_id":"call-1","tool":"read_file","tool_disposition":"executed"}}`,
			known: true,
		},
		{
			name: "agent context.compacted (target; current Client rejects it)",
			raw: `{"event_id":"00000000-0000-4000-8000-000000001048:5",` + prefix +
				`,"seq":5,"type":"context.compacted","at":"2026-12-04T02:00:00.350Z","payload":{"outcome":"completed"}}`,
			known: true,
		},
		{
			name: "agent context.compaction_failed (target; current Client rejects it)",
			raw: `{"event_id":"00000000-0000-4000-8000-000000001048:6",` + prefix +
				`,"seq":6,"type":"context.compaction_failed","at":"2026-12-04T02:00:00.360Z","payload":{"outcome":"failed","reason":"provider_error"}}`,
			known: true,
		},
		{
			name: "unknown future non-terminal event",
			raw: `{"event_id":"00000000-0000-4000-8000-000000001048:7",` + prefix +
				`,"seq":7,"type":"message.reasoning_delta","at":"2026-12-04T02:00:00.370Z","payload":{"delta":"opaque"}}`,
			known: false,
		},
		{
			name: "known terminal turn.completed",
			raw: `{"event_id":"00000000-0000-4000-8000-000000001048:8",` + prefix +
				`,"seq":8,"type":"turn.completed","at":"2026-12-04T02:00:00.400Z","payload":{"outcome":"completed"}}`,
			known: true, terminal: true,
		},
	}
	for _, tc := range vectors {
		t.Run(tc.name, func(t *testing.T) {
			var env contracts.EventEnvelope
			if err := json.Unmarshal([]byte(tc.raw), &env); err != nil {
				t.Fatalf("fixed vector is not a valid JSON envelope: %v", err)
			}
			if err := env.Validate(); err != nil {
				t.Fatalf("fixed vector envelope refused: %v", err)
			}
			if got := env.Type.Valid(); got != tc.known {
				t.Errorf("Valid() = %v; want %v", got, tc.known)
			}
			if got := env.Type.Terminal(); got != tc.terminal {
				t.Errorf("Terminal() = %v; want %v", got, tc.terminal)
			}
			if !tc.known && env.Type.Class() != contracts.EventClassUnknown {
				t.Errorf("unknown fixed vector class = %v; want unknown", env.Type.Class())
			}
			if tc.terminal && env.Type.Class() != contracts.EventClassKnownTerminal {
				t.Errorf("terminal fixed vector class = %v; want known terminal", env.Type.Class())
			}
		})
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

// SPDX-License-Identifier: Apache-2.0

package contracts

import (
	"encoding/json"
	"fmt"
	"time"
)

// EventType is a VERA run-event type. The constants below are the event types
// the proposed target contract defines. A type outside this set is not a
// protocol error under the proposed target contract: it is an unknown,
// forward-compatible, non-terminal event. See the package documentation and
// contracts/README.md for the current vera-client wiring gap.
type EventType string

// Known event types. The first nine are the turn/message lifecycle; the tool
// settlement and context-compaction events are durable, non-terminal facts
// appended to the same stream.
const (
	EventTurnStarted             EventType = "turn.started"
	EventMessageStarted          EventType = "message.started"
	EventMessageDelta            EventType = "message.delta"
	EventMessageCompleted        EventType = "message.completed"
	EventTurnStopping            EventType = "turn.stopping"
	EventTurnCompleted           EventType = "turn.completed"
	EventTurnStopped             EventType = "turn.stopped"
	EventTurnFailed              EventType = "turn.failed"
	EventTurnUnknown             EventType = "turn.unknown"
	EventToolCallSettled         EventType = "tool_call.settled"
	EventToolBatchSettled        EventType = "tool_batch.settled"
	EventContextCompacted        EventType = "context.compacted"
	EventContextCompactionFailed EventType = "context.compaction_failed"
)

var eventTypes = [...]EventType{
	EventTurnStarted,
	EventMessageStarted,
	EventMessageDelta,
	EventMessageCompleted,
	EventTurnStopping,
	EventTurnCompleted,
	EventTurnStopped,
	EventTurnFailed,
	EventTurnUnknown,
	EventToolCallSettled,
	EventToolBatchSettled,
	EventContextCompacted,
	EventContextCompactionFailed,
}

// EventClass classifies an event type for a consumer.
type EventClass uint8

const (
	// EventClassUnknown means this version of the contract does not define the
	// type. The proposed target contract requires a consumer to pass the event
	// through, not reject the stream as a protocol error, and not treat the
	// event as terminal. Current vera-client does not implement this yet
	// (wiring gap).
	EventClassUnknown EventClass = iota
	// EventClassKnownNonTerminal means a known event that never ends the run.
	EventClassKnownNonTerminal
	// EventClassKnownTerminal means a known event that ends the run stream.
	EventClassKnownTerminal
)

// EventTypes returns the currently defined event types in lifecycle order.
func EventTypes() []EventType {
	return append([]EventType(nil), eventTypes[:]...)
}

// Class classifies t. Unknown types are forward-compatible and non-terminal.
func (t EventType) Class() EventClass {
	switch t {
	case EventTurnCompleted, EventTurnStopped, EventTurnFailed, EventTurnUnknown:
		return EventClassKnownTerminal
	case EventTurnStarted, EventMessageStarted, EventMessageDelta, EventMessageCompleted,
		EventTurnStopping, EventToolCallSettled, EventToolBatchSettled,
		EventContextCompacted, EventContextCompactionFailed:
		return EventClassKnownNonTerminal
	default:
		return EventClassUnknown
	}
}

// Valid reports whether t is one of the currently defined event types. An
// unknown type is invalid only as a known value; under the proposed target
// contract it is still a legal, forward-compatible event on the wire.
func (t EventType) Valid() bool { return t.Class() != EventClassUnknown }

// Terminal reports whether t is a known terminal event type. A run has at most
// one terminal event and it is the last event of the stream. Under the
// proposed target contract an unknown event type is never terminal:
// forward-compatible consumers keep reading, and only a known terminal event or
// an explicit stream end may end the run.
func (t EventType) Terminal() bool { return t.Class() == EventClassKnownTerminal }

// EventID returns the contract identity of one run event: run_id + ":" + seq.
func EventID(runID string, seq int64) string {
	return fmt.Sprintf("%s:%d", runID, seq)
}

// EventEnvelope is the wire envelope of one run event. Payload is the
// type-specific JSON object, passed through untouched. At and Payload may be
// absent for compatibility with existing readers; when present they must be a
// valid RFC 3339 timestamp and valid JSON respectively.
type EventEnvelope struct {
	EventID string          `json:"event_id"`
	RunID   string          `json:"run_id"`
	TurnID  string          `json:"turn_id"`
	Seq     int64           `json:"seq"`
	Type    EventType       `json:"type"`
	At      string          `json:"at,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// Validate checks the envelope invariants shared by every consumer. It does
// not require Type to be known: an unknown type in an otherwise valid envelope
// is a forward-compatible, non-terminal event.
func (e EventEnvelope) Validate() error {
	if err := validateLabel("event_id", e.EventID); err != nil {
		return err
	}
	if err := validateLabel("run_id", e.RunID); err != nil {
		return err
	}
	if err := validateLabel("turn_id", e.TurnID); err != nil {
		return err
	}
	if e.Seq <= 0 {
		return invalid("seq", "must be positive")
	}
	if err := validateLabel("type", string(e.Type)); err != nil {
		return err
	}
	if want := EventID(e.RunID, e.Seq); e.EventID != want {
		return invalid("event_id", fmt.Sprintf("must equal run_id + \":\" + seq (%q)", want))
	}
	if e.At != "" {
		if _, err := time.Parse(time.RFC3339Nano, e.At); err != nil {
			return invalid("at", "must be an RFC 3339 timestamp")
		}
	}
	if len(e.Payload) > 0 && !json.Valid(e.Payload) {
		return invalid("payload", "must be valid JSON")
	}
	return nil
}

// SPDX-License-Identifier: Apache-2.0

package contracts

// RunState is one run state of the turn/run contract. The set is closed: a
// value outside the seven states below is not a run state. A terminal state is
// the consumer's end state and never moves again; unknown is terminal for the
// consumer and is never auto-retried or rewritten into another state.
type RunState string

const (
	// RunStateTurnStarted means the run exists and the turn has started.
	RunStateTurnStarted RunState = "turn-started"
	// RunStateStreaming means assistant text is being produced.
	RunStateStreaming RunState = "streaming"
	// RunStateStopping means a Stop was reliably accepted but actual stopping
	// is not yet proven.
	RunStateStopping RunState = "stopping"
	// RunStateCompleted means the turn finished normally.
	RunStateCompleted RunState = "completed"
	// RunStateStopped means Stop took effect and the turn ended.
	RunStateStopped RunState = "stopped"
	// RunStateFailed means the turn failed.
	RunStateFailed RunState = "failed"
	// RunStateUnknown means the run could not be confirmed either way.
	RunStateUnknown RunState = "unknown"
)

var runStates = [...]RunState{
	RunStateTurnStarted,
	RunStateStreaming,
	RunStateStopping,
	RunStateCompleted,
	RunStateStopped,
	RunStateFailed,
	RunStateUnknown,
}

// RunStates returns the seven defined run states in lifecycle order.
func RunStates() []RunState { return append([]RunState(nil), runStates[:]...) }

// Valid reports whether s is one of the seven defined run states.
func (s RunState) Valid() bool {
	switch s {
	case RunStateTurnStarted, RunStateStreaming, RunStateStopping,
		RunStateCompleted, RunStateStopped, RunStateFailed, RunStateUnknown:
		return true
	default:
		return false
	}
}

// Terminal reports whether s is a terminal run state for the consumer.
func (s RunState) Terminal() bool {
	switch s {
	case RunStateCompleted, RunStateStopped, RunStateFailed, RunStateUnknown:
		return true
	default:
		return false
	}
}

// Active reports whether s is a valid, non-terminal run state.
func (s RunState) Active() bool { return s.Valid() && !s.Terminal() }

// StopOutcome is the honest outcome of one idempotent Stop request. A requested
// Stop is not a stopped run, and stop-unknown never claims the run stopped.
type StopOutcome string

const (
	// StopOutcomeRequested means Stop was reliably accepted; stopping is not yet
	// proven and a later turn.stopped proves it.
	StopOutcomeRequested StopOutcome = "stop-requested"
	// StopOutcomeAlreadyFinished means the run was already terminal; its history
	// is not rewritten.
	StopOutcomeAlreadyFinished StopOutcome = "already-finished"
	// StopOutcomeStopped means the run's terminal state is already stopped.
	StopOutcomeStopped StopOutcome = "stopped"
	// StopOutcomeUnknown means the run cannot be confirmed either way.
	StopOutcomeUnknown StopOutcome = "stop-unknown"
)

// Valid reports whether o is one of the four defined Stop outcomes.
func (o StopOutcome) Valid() bool {
	switch o {
	case StopOutcomeRequested, StopOutcomeAlreadyFinished, StopOutcomeStopped, StopOutcomeUnknown:
		return true
	default:
		return false
	}
}

// MessageState is the state of one assistant message fact. A streaming message
// carries no final text or digest; only a completed message does.
type MessageState string

const (
	// MessageStateStreaming means the message exists but is not final.
	MessageStateStreaming MessageState = "streaming"
	// MessageStateCompleted means the message carries its final text.
	MessageStateCompleted MessageState = "completed"
)

// Valid reports whether s is one of the two defined message states.
func (s MessageState) Valid() bool {
	return s == MessageStateStreaming || s == MessageStateCompleted
}

// MessageRoleAssistant is the only assistant message role the contract
// currently defines.
const MessageRoleAssistant = "assistant"

// SPDX-License-Identifier: Apache-2.0

package contracts

// GateStatus is the closed status vocabulary of the automatic
// precheck -> verification gate of a controlled-change run, extracted from the
// current Agent M3 host gate wire.
type GateStatus string

const (
	// GateStatusRunning means the run or its automatic gate step is still in progress.
	GateStatusRunning GateStatus = "running"
	// GateStatusPrecheckFailed means the precheck refused the candidate.
	GateStatusPrecheckFailed GateStatus = "precheck_failed"
	// GateStatusPrecheckError means the host could not produce a precheck result.
	GateStatusPrecheckError GateStatus = "precheck_error"
	// GateStatusAwaitingReview means precheck passed, verification was recorded, and
	// the candidate awaits the human review decision.
	GateStatusAwaitingReview GateStatus = "awaiting_review"
	// GateStatusVerificationError means precheck passed but the host could not record
	// a fixed-verification result.
	GateStatusVerificationError GateStatus = "verification_error"
	// GateStatusRunStopped, GateStatusRunFailed and GateStatusRunUnknown mean the run ended
	// without an editing completion, so no precheck was run.
	GateStatusRunStopped GateStatus = "run_stopped"
	GateStatusRunFailed  GateStatus = "run_failed"
	GateStatusRunUnknown GateStatus = "run_unknown"
)

var gateStatuses = [...]GateStatus{
	GateStatusRunning,
	GateStatusPrecheckFailed,
	GateStatusPrecheckError,
	GateStatusAwaitingReview,
	GateStatusVerificationError,
	GateStatusRunStopped,
	GateStatusRunFailed,
	GateStatusRunUnknown,
}

// GateStatuses returns the eight defined gate statuses.
func GateStatuses() []GateStatus { return append([]GateStatus(nil), gateStatuses[:]...) }

// Valid reports whether s is one of the eight defined gate statuses.
func (s GateStatus) Valid() bool {
	switch s {
	case GateStatusRunning, GateStatusPrecheckFailed, GateStatusPrecheckError, GateStatusAwaitingReview,
		GateStatusVerificationError, GateStatusRunStopped, GateStatusRunFailed, GateStatusRunUnknown:
		return true
	default:
		return false
	}
}

// GateVerification is the closed four-value verification field carried by the
// gate wire: passed, failed, not_run or error. It is a different dimension from
// VerificationStatus: timed_out, cancelled and unknown belong to the
// fixed-verification result vocabulary, not to the gate field.
type GateVerification string

const (
	GateVerificationPassed GateVerification = "passed"
	GateVerificationFailed GateVerification = "failed"
	GateVerificationNotRun GateVerification = "not_run"
	GateVerificationError  GateVerification = "error"
)

// Valid reports whether v is one of the four defined gate verification values.
func (v GateVerification) Valid() bool {
	switch v {
	case GateVerificationPassed, GateVerificationFailed, GateVerificationNotRun, GateVerificationError:
		return true
	default:
		return false
	}
}

// VerificationStatus is the closed six-value outcome vocabulary of one fixed
// verification result, extracted from m3verify: passed, failed, timed_out,
// cancelled, not_run or unknown. It is a different dimension from
// GateVerification; error is a gate-only value and is not a VerificationStatus.
type VerificationStatus string

const (
	VerificationPassed    VerificationStatus = "passed"
	VerificationFailed    VerificationStatus = "failed"
	VerificationTimedOut  VerificationStatus = "timed_out"
	VerificationCancelled VerificationStatus = "cancelled"
	VerificationNotRun    VerificationStatus = "not_run"
	VerificationUnknown   VerificationStatus = "unknown"
)

// Valid reports whether s is one of the six defined verification statuses.
func (s VerificationStatus) Valid() bool {
	switch s {
	case VerificationPassed, VerificationFailed, VerificationTimedOut,
		VerificationCancelled, VerificationNotRun, VerificationUnknown:
		return true
	default:
		return false
	}
}

// Gate is the automatic-gate document of the latest controlled-change run.
// Reason is an optional machine-readable code whose vocabulary is owned by the
// M3 surface; this package does not close or validate it. Validate does not
// inspect Reason. Verification is always present and is a GateVerification
// value.
type Gate struct {
	Status       GateStatus       `json:"status"`
	Reason       string           `json:"reason,omitempty"`
	Verification GateVerification `json:"verification"`
}

// Validate checks only that the gate names a known gate status and a known
// four-value gate verification. Reason is deliberately not inspected.
func (g Gate) Validate() error {
	if !g.Status.Valid() {
		return invalid("status", "must be a defined gate status")
	}
	if !g.Verification.Valid() {
		return invalid("verification", "must be a defined gate verification value")
	}
	return nil
}

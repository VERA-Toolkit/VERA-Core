// SPDX-License-Identifier: Apache-2.0

package contracts

// GateStatus is the closed status vocabulary of the automatic
// precheck -> verification gate of a controlled-change run.
type GateStatus string

const (
	// GateRunning means the run or its automatic gate step is still in progress.
	GateRunning GateStatus = "running"
	// GatePrecheckFailed means the precheck refused the candidate.
	GatePrecheckFailed GateStatus = "precheck_failed"
	// GatePrecheckError means the host could not produce a precheck result.
	GatePrecheckError GateStatus = "precheck_error"
	// GateAwaitingReview means precheck passed, verification was recorded, and
	// the candidate awaits the human review decision.
	GateAwaitingReview GateStatus = "awaiting_review"
	// GateVerificationError means precheck passed but the host could not record
	// a fixed-verification result.
	GateVerificationError GateStatus = "verification_error"
	// GateRunStopped, GateRunFailed and GateRunUnknown mean the run ended
	// without an editing completion, so no precheck was run.
	GateRunStopped GateStatus = "run_stopped"
	GateRunFailed  GateStatus = "run_failed"
	GateRunUnknown GateStatus = "run_unknown"
)

var gateStatuses = [...]GateStatus{
	GateRunning,
	GatePrecheckFailed,
	GatePrecheckError,
	GateAwaitingReview,
	GateVerificationError,
	GateRunStopped,
	GateRunFailed,
	GateRunUnknown,
}

// GateStatuses returns the eight defined gate statuses.
func GateStatuses() []GateStatus { return append([]GateStatus(nil), gateStatuses[:]...) }

// Valid reports whether s is one of the eight defined gate statuses.
func (s GateStatus) Valid() bool {
	switch s {
	case GateRunning, GatePrecheckFailed, GatePrecheckError, GateAwaitingReview,
		GateVerificationError, GateRunStopped, GateRunFailed, GateRunUnknown:
		return true
	default:
		return false
	}
}

// VerificationStatus is the closed verification vocabulary always carried by a
// gate. Passed and failed reuse the fixed-verification outcome spelling; error
// is a host failure and not_run means verification was not reached.
type VerificationStatus string

const (
	VerificationPassed    VerificationStatus = "passed"
	VerificationFailed    VerificationStatus = "failed"
	VerificationTimedOut  VerificationStatus = "timed_out"
	VerificationCancelled VerificationStatus = "cancelled"
	VerificationNotRun    VerificationStatus = "not_run"
	VerificationUnknown   VerificationStatus = "unknown"
	VerificationError     VerificationStatus = "error"
)

// Valid reports whether s is one of the seven defined verification statuses.
func (s VerificationStatus) Valid() bool {
	switch s {
	case VerificationPassed, VerificationFailed, VerificationTimedOut, VerificationCancelled,
		VerificationNotRun, VerificationUnknown, VerificationError:
		return true
	default:
		return false
	}
}

// Gate is the bounded automatic-gate document of the latest controlled-change
// run. Reason is an optional bounded machine-readable code, never model or
// provider text. Verification is always present.
type Gate struct {
	Status       GateStatus         `json:"status"`
	Reason       string             `json:"reason,omitempty"`
	Verification VerificationStatus `json:"verification"`
}

// Validate checks that the gate names a known status and verification value,
// and that an optional reason is a non-blank, control-free code.
func (g Gate) Validate() error {
	if !g.Status.Valid() {
		return invalid("status", "must be a defined gate status")
	}
	if !g.Verification.Valid() {
		return invalid("verification", "must be a defined verification status")
	}
	if g.Reason != "" {
		if err := validateLabel("reason", g.Reason); err != nil {
			return err
		}
	}
	return nil
}

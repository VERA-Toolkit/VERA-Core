// SPDX-License-Identifier: Apache-2.0

package contracts

// EvidenceKind is the closed vocabulary of the five mandatory human-review
// evidence classes, in contract order. It is extracted from the current
// m3review decision vocabulary and the client review wire.
//
// This package owns only the vocabulary and reference structure. Packet
// validation, normalization, byte bounds and the accept/reject completeness
// rules remain owned by the m3review domain and are not redefined here.
type EvidenceKind string

const (
	// EvidenceCandidateBaselineDiff is the candidate, baseline and diff class.
	EvidenceCandidateBaselineDiff EvidenceKind = "candidate_baseline_diff"
	// EvidencePrecheck is the deterministic and semantic precheck class.
	EvidencePrecheck EvidenceKind = "precheck"
	// EvidenceVerification is the step-by-step fixed-verification class.
	EvidenceVerification EvidenceKind = "verification"
	// EvidenceUnknownCleanupCost is the unknown, cleanup and cost class.
	EvidenceUnknownCleanupCost EvidenceKind = "unknown_cleanup_cost"
	// EvidenceLimitsUncovered is the limits and uncovered-items class.
	EvidenceLimitsUncovered EvidenceKind = "limits_uncovered"
)

var evidenceKinds = [...]EvidenceKind{
	EvidenceCandidateBaselineDiff,
	EvidencePrecheck,
	EvidenceVerification,
	EvidenceUnknownCleanupCost,
	EvidenceLimitsUncovered,
}

// EvidenceKinds returns the five mandatory evidence classes in contract order.
func EvidenceKinds() []EvidenceKind {
	return append([]EvidenceKind(nil), evidenceKinds[:]...)
}

// Valid reports whether k is one of the five mandatory evidence classes.
func (k EvidenceKind) Valid() bool {
	switch k {
	case EvidenceCandidateBaselineDiff, EvidencePrecheck, EvidenceVerification,
		EvidenceUnknownCleanupCost, EvidenceLimitsUncovered:
		return true
	default:
		return false
	}
}

// EvidenceStatus is the closed status vocabulary of one evidence class in a
// live controlled-change evidence read, extracted from the current Agent M3
// host wire: present, missing, stale or unknown.
type EvidenceStatus string

const (
	// EvidencePresent means the class is bound to the live candidate.
	EvidencePresent EvidenceStatus = "present"
	// EvidenceMissing means no fact for the class exists yet.
	EvidenceMissing EvidenceStatus = "missing"
	// EvidenceStale means a recorded fact exists but binds a different
	// candidate.
	EvidenceStale EvidenceStatus = "stale"
	// EvidenceUnknown means the class could not be confirmed; it is never shown
	// as present.
	EvidenceUnknown EvidenceStatus = "unknown"
)

// Valid reports whether s is one of the four defined evidence statuses.
func (s EvidenceStatus) Valid() bool {
	switch s {
	case EvidencePresent, EvidenceMissing, EvidenceStale, EvidenceUnknown:
		return true
	default:
		return false
	}
}

// Decision is the human verdict on a candidate. It is not a commit, push,
// deploy or publication. The domain rules that require a reason for reject or
// evidence content for accept remain owned by m3review.
type Decision string

const (
	// DecisionAccept accepts the candidate.
	DecisionAccept Decision = "accept"
	// DecisionReject rejects the candidate.
	DecisionReject Decision = "reject"
)

// Valid reports whether d is accept or reject.
func (d Decision) Valid() bool { return d == DecisionAccept || d == DecisionReject }

// EvidenceRef is one opaque reference to an evidence document a human saw,
// plus optional packet text of that class. Ref is an identifier or digest; it
// is never resolved or validated by this package.
type EvidenceRef struct {
	Kind    EvidenceKind `json:"kind"`
	Ref     string       `json:"ref"`
	Content string       `json:"content,omitempty"`
}

// ReviewCandidateKey is the wire structure that names the candidate a human
// decision or a verification fact is bound to. This package contracts only the
// field names and JSON tags. Required-field validation, digest grammars and
// canonicalization remain owned by m3review and the workspace domain.
type ReviewCandidateKey struct {
	TaskID         string `json:"task_id"`
	BaselineCommit string `json:"baseline_commit"`
	RepoRef        string `json:"repo_ref"`
	WriteSetDigest string `json:"write_set_digest"`
	DiffSHA256     string `json:"diff_sha256"`
	ManifestSHA256 string `json:"manifest_sha256"`
}

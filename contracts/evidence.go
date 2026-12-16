// SPDX-License-Identifier: Apache-2.0

package contracts

import (
	"fmt"
	"strings"
)

// Shared bounds of the human-review evidence packet. The same values apply to
// every producer and consumer so a packet refused by one side is not accepted
// as a different size by the other.
const (
	// ReviewRecordSchemaVersion is the current review-decision schema version.
	ReviewRecordSchemaVersion = 1
	// MaxReviewIdentifierBytes bounds a task or operation identifier.
	MaxReviewIdentifierBytes = 256
	// MaxEvidenceRefBytes bounds one opaque evidence reference.
	MaxEvidenceRefBytes = 512
	// MaxEvidenceContentBytes bounds the packet content of one evidence class.
	MaxEvidenceContentBytes = 64 << 10
	// MaxEvidenceContentTotalBytes bounds the packet content of the whole
	// evidence set.
	MaxEvidenceContentTotalBytes = 256 << 10
	// MaxCandidateManifestBytes bounds the canonical candidate manifest document.
	MaxCandidateManifestBytes = 1 << 20
	// MaxReviewDecisionListLimit bounds one decision-history page.
	MaxReviewDecisionListLimit = 100
)

// EvidenceKind is the closed vocabulary of the five mandatory human-review
// evidence classes, in contract order. An accept requires at least one
// reference with non-blank content in every class.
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

// EvidenceStatus is the closed status of one evidence class in a live evidence
// read: present, missing, stale or unknown.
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
// deploy or publication.
type Decision string

const (
	// DecisionAccept accepts the candidate. It requires all five evidence
	// classes with content.
	DecisionAccept Decision = "accept"
	// DecisionReject rejects the candidate. It requires a non-empty reason at
	// the review-record layer and may carry no evidence.
	DecisionReject Decision = "reject"
)

// Valid reports whether d is accept or reject.
func (d Decision) Valid() bool { return d == DecisionAccept || d == DecisionReject }

// EvidenceRef is one opaque reference to an evidence document the human saw,
// plus the optional packet text of that class. Ref is an identifier or digest;
// it is never resolved by the validator.
type EvidenceRef struct {
	Kind    EvidenceKind `json:"kind"`
	Ref     string       `json:"ref"`
	Content string       `json:"content,omitempty"`
}

// ReviewCandidateKey is the content-addressed identity of the candidate a
// human decision or a precheck/verification fact is bound to. DiffSHA256 and
// ManifestSHA256 are bare lowercase hex SHA-256 digests; WriteSetDigest uses
// the canonical "sha256:"-prefixed spelling.
type ReviewCandidateKey struct {
	TaskID         string `json:"task_id"`
	BaselineCommit string `json:"baseline_commit"`
	RepoRef        string `json:"repo_ref"`
	WriteSetDigest string `json:"write_set_digest"`
	DiffSHA256     string `json:"diff_sha256"`
	ManifestSHA256 string `json:"manifest_sha256"`
}

// Validate checks the required candidate-key fields and the digest spellings.
func (k ReviewCandidateKey) Validate() error {
	if err := validateLabel("task_id", k.TaskID); err != nil {
		return err
	}
	if err := validateLabel("baseline_commit", k.BaselineCommit); err != nil {
		return err
	}
	if err := validateLabel("repo_ref", k.RepoRef); err != nil {
		return err
	}
	if !isPrefixedSHA256(k.WriteSetDigest) {
		return invalid("write_set_digest", `must be "sha256:" followed by 64 lowercase hex digits`)
	}
	if !isLowerHexSHA256(k.DiffSHA256) {
		return invalid("diff_sha256", "must be 64 lowercase hex digits")
	}
	if !isLowerHexSHA256(k.ManifestSHA256) {
		return invalid("manifest_sha256", "must be 64 lowercase hex digits")
	}
	return nil
}

// ValidateReviewEvidence checks the shared review-packet rules:
//
//   - the decision is accept or reject;
//   - every reference names one of the five evidence classes and carries a
//     non-blank reference of at most MaxEvidenceRefBytes bytes;
//   - content is bounded per reference, per class and in total;
//   - the (kind, trimmed ref) identity is unique;
//   - accept requires at least one reference and non-blank content in every
//     mandatory class; reject may carry no evidence.
//
// The function does not trim or rewrite the caller's slice and never resolves
// a reference.
func ValidateReviewEvidence(refs []EvidenceRef, decision Decision) error {
	if !decision.Valid() {
		return invalid("decision", `must be "accept" or "reject"`)
	}
	seen := make(map[[2]string]bool, len(refs))
	classContent := make(map[EvidenceKind]int, len(evidenceKinds))
	totalContent := 0
	for i, ref := range refs {
		field := fmt.Sprintf("evidence[%d]", i)
		if !ref.Kind.Valid() {
			return invalid(field+".kind", "must be one of the five mandatory evidence classes")
		}
		trimmed := strings.TrimSpace(ref.Ref)
		if trimmed == "" || len(trimmed) > MaxEvidenceRefBytes {
			return invalid(field+".ref", fmt.Sprintf("must be 1-%d non-space bytes", MaxEvidenceRefBytes))
		}
		if len(ref.Content) > MaxEvidenceContentBytes {
			return invalid(field+".content", fmt.Sprintf("must be at most %d bytes", MaxEvidenceContentBytes))
		}
		classContent[ref.Kind] += len(ref.Content)
		if classContent[ref.Kind] > MaxEvidenceContentBytes {
			return invalid(field+".content", fmt.Sprintf("class %s exceeds %d bytes", ref.Kind, MaxEvidenceContentBytes))
		}
		totalContent += len(ref.Content)
		if totalContent > MaxEvidenceContentTotalBytes {
			return invalid(field+".content", fmt.Sprintf("total evidence content exceeds %d bytes", MaxEvidenceContentTotalBytes))
		}
		key := [2]string{string(ref.Kind), trimmed}
		if seen[key] {
			return invalid(field+".ref", "duplicate (kind, ref) evidence reference")
		}
		seen[key] = true
	}
	if decision != DecisionAccept {
		return nil
	}
	for _, kind := range evidenceKinds {
		present, content := false, false
		for _, ref := range refs {
			if ref.Kind != kind {
				continue
			}
			present = true
			if strings.TrimSpace(ref.Content) != "" {
				content = true
				break
			}
		}
		if !present {
			return invalid("evidence", fmt.Sprintf("accept requires evidence in class %q", kind))
		}
		if !content {
			return invalid("evidence", fmt.Sprintf("accept requires content in class %q", kind))
		}
	}
	return nil
}

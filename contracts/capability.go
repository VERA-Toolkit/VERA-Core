// SPDX-License-Identifier: Apache-2.0

package contracts

import (
	"context"
	"fmt"
	"time"
)

// MaxCapabilityAliasBytes bounds a capability or tool display alias. An alias
// is presentation text only: it is never an authorization, audit or
// fingerprint identity, and this package provides no field that turns it into
// one.
const MaxCapabilityAliasBytes = 64

// CapabilityToolRef is the canonical identity of one capability tool in
// authorization, audit and fingerprint records. Version and Digest are opaque
// non-empty strings: version is not an integer and digest spelling is not
// interpreted here. A display alias is not part of this identity.
type CapabilityToolRef struct {
	ServerID string `json:"server_id"`
	Version  string `json:"version"`
	ToolName string `json:"tool_name"`
	Digest   string `json:"digest"`
}

// Validate checks only that all four identity fields are non-empty opaque
// strings. It imposes no digest grammar and no integer or semantic-version
// grammar on Version.
func (r CapabilityToolRef) Validate() error {
	if err := required("server_id", r.ServerID); err != nil {
		return err
	}
	if err := required("version", r.Version); err != nil {
		return err
	}
	if err := required("tool_name", r.ToolName); err != nil {
		return err
	}
	return required("digest", r.Digest)
}

// ValidateCapabilityAlias checks only the display alias byte bound: absent
// (empty) is valid and any value of at most MaxCapabilityAliasBytes bytes is
// valid. Alias text is otherwise opaque; no encoding, blank or control rule is
// imposed here.
func ValidateCapabilityAlias(alias string) error {
	if len(alias) > MaxCapabilityAliasBytes {
		return invalid("alias", fmt.Sprintf("must be at most %d bytes", MaxCapabilityAliasBytes))
	}
	return nil
}

// ReleaseID, ReviewID, GrantID and RevocationID are the caller-supplied,
// stable opaque identifiers of the capability-authority facts. Each is a
// plain string with no UUID, prefix, encoding or non-empty grammar imposed in
// this package; the authority's commands own their input rules.
type (
	// ReleaseID identifies one immutable capability Release.
	ReleaseID string
	// ReviewID identifies one append-only capability ReviewRecord.
	ReviewID string
	// GrantID identifies one append-only capability Grant.
	GrantID string
	// RevocationID identifies one append-only capability Revocation.
	RevocationID string
)

// TrustedCaller is the host-authenticated runtime identity supplied to a
// CapabilityAuthorizer. Subject is the service/host principal (not a
// model-reported field); Roles is the role set the host granted that
// principal; Scope is the per-run/task trusted access scope. This package
// pins only the value shape and JSON names; it performs no authentication,
// role rule check or scope parsing.
type TrustedCaller struct {
	Subject string   `json:"subject"`
	Roles   []string `json:"roles"`
	Scope   string   `json:"scope"`
}

// TrustedActor is the host-authenticated governance actor shape passed by a
// composition root to capability-authority write commands. It is deliberately
// separate from TrustedCaller: runtime code receives only the read-side
// CapabilityAuthorizer, never the governance interface.
//
// The capability-authority design (section 3.1) places the governance-side
// TrustedActor in the vera-capability module; the CA-1 assignment requested
// this neutral {Subject, Roles} value shape in contracts as well. This
// package defines only the two fields, not roles, commands or governance
// interfaces.
type TrustedActor struct {
	Subject string   `json:"subject"`
	Roles   []string `json:"roles"`
}

// AuthorizationReason is the closed reason vocabulary of
// AuthorizationDecision.Reason. The spellings are fixed by the
// capability-authority design: "allowed" plus the capability_* refusal codes.
//
// The runflow/synthetic-result reasons "capability_denied" and
// "capability_unavailable" are a different vocabulary and are not members of
// this set. This package pins the closed set only; it does not decide when
// each reason applies or validate a decision.
type AuthorizationReason string

const (
	// AuthorizationReasonAllowed is the only reason paired with a permitted decision.
	AuthorizationReasonAllowed AuthorizationReason = "allowed"
	// AuthorizationReasonReleaseUnknown means no Release matched the exact ref.
	AuthorizationReasonReleaseUnknown AuthorizationReason = "capability_release_unknown"
	// AuthorizationReasonReleaseRevoked means the matched Release is revoked.
	AuthorizationReasonReleaseRevoked AuthorizationReason = "capability_release_revoked"
	// AuthorizationReasonReviewMissing means the Release has no effective review.
	AuthorizationReasonReviewMissing AuthorizationReason = "capability_review_missing"
	// AuthorizationReasonReviewRejected means the latest review rejected the Release.
	AuthorizationReasonReviewRejected AuthorizationReason = "capability_review_rejected"
	// AuthorizationReasonReviewExpired means the latest review's valid_until has passed.
	AuthorizationReasonReviewExpired AuthorizationReason = "capability_review_expired"
	// AuthorizationReasonGrantMissing means no Grant matched the caller, ref and sub_key.
	AuthorizationReasonGrantMissing AuthorizationReason = "capability_grant_missing"
	// AuthorizationReasonGrantRevoked means matching Grants exist but all are revoked.
	AuthorizationReasonGrantRevoked AuthorizationReason = "capability_grant_revoked"
	// AuthorizationReasonInputInvalid means the request (caller, ref or sub_key)
	// failed the authorizer's input validation; it is a deterministic refusal,
	// not an authority-unavailable error.
	AuthorizationReasonInputInvalid AuthorizationReason = "capability_input_invalid"
)

var authorizationReasons = [...]AuthorizationReason{
	AuthorizationReasonAllowed,
	AuthorizationReasonReleaseUnknown,
	AuthorizationReasonReleaseRevoked,
	AuthorizationReasonReviewMissing,
	AuthorizationReasonReviewRejected,
	AuthorizationReasonReviewExpired,
	AuthorizationReasonGrantMissing,
	AuthorizationReasonGrantRevoked,
	AuthorizationReasonInputInvalid,
}

// AuthorizationReasons returns the nine defined authorization reasons in
// contract order.
func AuthorizationReasons() []AuthorizationReason {
	return append([]AuthorizationReason(nil), authorizationReasons[:]...)
}

// Valid reports whether r is one of the nine defined authorization reasons.
func (r AuthorizationReason) Valid() bool {
	switch r {
	case AuthorizationReasonAllowed, AuthorizationReasonReleaseUnknown,
		AuthorizationReasonReleaseRevoked, AuthorizationReasonReviewMissing,
		AuthorizationReasonReviewRejected, AuthorizationReasonReviewExpired,
		AuthorizationReasonGrantMissing, AuthorizationReasonGrantRevoked,
		AuthorizationReasonInputInvalid:
		return true
	default:
		return false
	}
}

// AuthorizationDecision is the result of one CapabilityAuthorizer.Authorize
// call for one exact (Caller, Ref, SubKey) request. Ref and SubKey bind the
// decision to the exact capability identity it was made for; Reason is the
// closed AuthorizationReason; GrantID, ReleaseID and ReviewID name matched
// facts and stay empty when no such fact was matched; ObservedAt is the
// authority's evidence time.
//
// This is a neutral value shape only. The authority and runtime own the
// semantics: a nil error with Allowed=true requires non-empty GrantID,
// ReleaseID and ReviewID; a nil error with Allowed=false carries a closed
// refusal reason; a non-nil error is always unavailable regardless of the
// populated decision fields. The zero value is not an allow decision. JSON
// names follow the optional capability evidence block (ref, sub_key, allowed,
// reason, grant_id, release_id, review_id, observed_at).
type AuthorizationDecision struct {
	Allowed    bool                `json:"allowed"`
	Reason     AuthorizationReason `json:"reason"`
	GrantID    GrantID             `json:"grant_id,omitempty"`
	ReleaseID  ReleaseID           `json:"release_id,omitempty"`
	ReviewID   ReviewID            `json:"review_id,omitempty"`
	ObservedAt time.Time           `json:"observed_at"`
	Ref        CapabilityToolRef   `json:"ref"`
	SubKey     string              `json:"sub_key"`
}

// CapabilityAuthorizer is the read-side capability authorization contract
// implemented by the independent capability authority and consumed by runtime
// callers. Authorize is read-only and has no side effects: it must not write
// audit or journal facts. Implementations read current committed authority
// facts on every call; this package provides only the interface, not an
// implementation, storage or policy.
type CapabilityAuthorizer interface {
	Authorize(ctx context.Context, caller TrustedCaller, ref CapabilityToolRef, subKey string) (AuthorizationDecision, error)
}

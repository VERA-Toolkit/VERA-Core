// SPDX-License-Identifier: Apache-2.0

package contracts

import (
	"context"
	"time"
)

// AuditEvent is the typed flat metadata-only audit event of the single audit
// seam (SL2-b S8). It carries identities, classification, digests and lengths
// only: there is no body, prompt, snippet, command output or credential field
// by construction. EventID/OccurredAt are filled by a durable outbox so a
// retried delivery reuses the same signal identity and timestamp.
type AuditEvent struct {
	EventID    string    `json:"event_id,omitempty"`
	OccurredAt time.Time `json:"occurred_at,omitempty"`
	Event      string    `json:"event"`
	Outcome    string    `json:"outcome,omitempty"`
	Reason     string    `json:"reason,omitempty"`
	Kind       string    `json:"kind,omitempty"`
	TargetKind string    `json:"target_kind,omitempty"`
	TargetID   string    `json:"target_id,omitempty"`
	SkillID    string    `json:"skill_id,omitempty"`
	Version    string    `json:"version,omitempty"`
	Digest     string    `json:"digest,omitempty"`
	Scope      string    `json:"scope,omitempty"`
	SessionID  string    `json:"session_id,omitempty"`
	TurnID     string    `json:"turn_id,omitempty"`
	Actor      string    `json:"actor,omitempty"`
	// Caller is the host-trusted requesting identity (for runtime capability
	// decisions this is the service caller, distinct from a governance actor).
	Caller        string   `json:"caller,omitempty"`
	ContentLength int      `json:"content_length,omitempty"`
	Round         int      `json:"round,omitempty"`
	FindingRules  []string `json:"finding_rules,omitempty"`
}

// AuditSink is the single append owner for audit metadata. Implementations
// map the typed event onto the closed audited payload key set; they must never
// add body fields or a second writer.
type AuditSink interface {
	Emit(ctx context.Context, event AuditEvent) error
}

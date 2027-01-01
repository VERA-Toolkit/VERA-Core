// SPDX-License-Identifier: Apache-2.0

package contracts

import "fmt"

// Neutral MCP identity and closed lifecycle/review vocabulary. This package
// owns only the frozen grammar, constructors, byte bound and closed value sets;
// registration, persistence, governance and authorization stay with the
// capability authority.
const (
	// MCPSubKeyPrefix is prepended to an MCP tool name to form its exact
	// grant sub_key ("mcp:<tool_name>").
	MCPSubKeyPrefix = "mcp:"
	// MCPMaxQualifiedToolNameBytes bounds the canonical qualified name
	// "mcp:<server_id>:<tool_name>" in bytes.
	MCPMaxQualifiedToolNameBytes = 64
)

// ValidMCPIdentityPart reports whether value matches the frozen MCP identity
// grammar for a server_id or tool_name part: non-empty, the first byte is an
// ASCII letter or digit, and every remaining byte is an ASCII letter, digit,
// '_', '-' or '.' ([A-Za-z0-9][A-Za-z0-9_.-]*).
func ValidMCPIdentityPart(value string) bool {
	if value == "" {
		return false
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		isLetter := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		isDigit := c >= '0' && c <= '9'
		if i == 0 {
			if !isLetter && !isDigit {
				return false
			}
			continue
		}
		if !isLetter && !isDigit && c != '_' && c != '-' && c != '.' {
			return false
		}
	}
	return true
}

// MCPSubKey returns the exact sub_key "mcp:<tool_name>" of one MCP tool.
func MCPSubKey(toolName string) string { return MCPSubKeyPrefix + toolName }

// MCPCapabilityID returns the capability identity "<server_id>:<tool_name>"
// of one MCP tool release row.
func MCPCapabilityID(serverID, toolName string) string { return serverID + ":" + toolName }

// MCPQualifiedToolName returns the canonical qualified tool name
// "mcp:<server_id>:<tool_name>" exposed to the model.
func MCPQualifiedToolName(serverID, toolName string) string {
	return MCPSubKeyPrefix + serverID + ":" + toolName
}

// ValidateMCPToolIdentity checks server_id and tool_name against the frozen
// identity grammar and the qualified-name byte bound. Failures wrap ErrInvalid
// with field "server_id", "tool_name" or "qualified_tool_name".
func ValidateMCPToolIdentity(serverID, toolName string) error {
	if !ValidMCPIdentityPart(serverID) {
		return invalid("server_id", "must match [A-Za-z0-9][A-Za-z0-9_.-]*")
	}
	if !ValidMCPIdentityPart(toolName) {
		return invalid("tool_name", "must match [A-Za-z0-9][A-Za-z0-9_.-]*")
	}
	if len(MCPQualifiedToolName(serverID, toolName)) > MCPMaxQualifiedToolNameBytes {
		return invalid("qualified_tool_name", fmt.Sprintf("must be at most %d bytes", MCPMaxQualifiedToolNameBytes))
	}
	return nil
}

// LifecycleState is the closed asset lifecycle vocabulary: a release is
// active until a revocation targets it, then revoked; there are no other
// states or scheduled transitions.
type LifecycleState string

const (
	// LifecycleActive marks a release that has no revocation recorded.
	LifecycleActive LifecycleState = "active"
	// LifecycleRevoked marks a release with a recorded soft revocation.
	LifecycleRevoked LifecycleState = "revoked"
)

// Valid reports whether the lifecycle state is in the closed set.
func (s LifecycleState) Valid() bool {
	return s == LifecycleActive || s == LifecycleRevoked
}

// MCPReviewState is the closed derived state of one MCP release's latest
// review. Only MCPReviewStateApproved should be treated as reviewed for
// exposure; availability is still decided by authorization.
type MCPReviewState string

const (
	MCPReviewStateMissing    MCPReviewState = "missing"
	MCPReviewStateRejected   MCPReviewState = "rejected"
	MCPReviewStateMismatched MCPReviewState = "mismatched"
	MCPReviewStateExpired    MCPReviewState = "expired"
	MCPReviewStateMalformed  MCPReviewState = "malformed"
	MCPReviewStateApproved   MCPReviewState = "approved"
)

// Valid reports whether the review state is in the closed set.
func (s MCPReviewState) Valid() bool {
	switch s {
	case MCPReviewStateMissing, MCPReviewStateRejected, MCPReviewStateMismatched,
		MCPReviewStateExpired, MCPReviewStateMalformed, MCPReviewStateApproved:
		return true
	}
	return false
}

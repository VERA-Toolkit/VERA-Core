// SPDX-License-Identifier: Apache-2.0

package contracts

// Model-visible MCP wire alias vocabulary. The alias
// "mcp__<server_id>__<tool_name>" is the provider-safe tool name exposed to
// the model: deterministic over [A-Za-z0-9_-], at most 64 bytes, never
// truncated, escaped or rewritten. The canonical qualified name
// "mcp:<server_id>:<tool_name>" (MCPQualifiedToolName) remains the only
// authorization, sub_key, capability-library and audit identity; the reverse
// mapping is an explicit alias-to-canonical lookup table built by the caller
// from known tools, never a parser that splits on "__".
const (
	// MCPWireAliasPrefix starts every model-visible MCP wire alias.
	MCPWireAliasPrefix = "mcp__"
	// MCPWireAliasSeparator separates server_id and tool_name in the alias.
	MCPWireAliasSeparator = "__"
	// MCPWireAliasMaxBytes bounds the wire alias in bytes (the same 64-byte
	// bound as the canonical qualified name, independent of it).
	MCPWireAliasMaxBytes = 64
)

// MCPWireAlias builds the provider-safe wire alias
// "mcp__<server_id>__<tool_name>". ok is false when either part is empty, when
// the alias contains a byte outside [A-Za-z0-9_-] (for example the
// canonical-legal "."), or when the alias exceeds 64 bytes. The alias is never
// truncated, escaped or rewritten.
func MCPWireAlias(serverID, toolName string) (string, bool) {
	if serverID == "" || toolName == "" {
		return "", false
	}
	alias := MCPWireAliasPrefix + serverID + MCPWireAliasSeparator + toolName
	if !ValidMCPWireAlias(alias) {
		return "", false
	}
	return alias, true
}

// ValidMCPWireAlias reports whether name is a well-formed wire alias:
// non-empty, at most 64 bytes, and every byte in [A-Za-z0-9_-].
func ValidMCPWireAlias(name string) bool {
	if name == "" || len(name) > MCPWireAliasMaxBytes {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		ok := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') || c == '_' || c == '-'
		if !ok {
			return false
		}
	}
	return true
}

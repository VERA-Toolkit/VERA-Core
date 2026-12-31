// SPDX-License-Identifier: Apache-2.0

package contracts

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Neutral MCP gateway vocabulary: request/response shapes, tool descriptors,
// closed status and error-code sets, protocol revision pin and bounded limits.
// This package owns no transport, policy or authority logic; a gateway
// implementation lives behind MCPGateway and enforces these bounds fail-closed.
const (
	// MCPProtocolVersion is the single pinned protocol revision. Modern
	// protocol requests declare it per request in _meta and on HTTP in the
	// MCP-Protocol-Version header; there is no initialize handshake.
	MCPProtocolVersion = "2026-07-28"

	// Transport kinds accepted by the gateway.
	MCPTransportStdio          MCPTransportKind = "stdio"
	MCPTransportStreamableHTTP MCPTransportKind = "streamable_http"

	// Bounded limits (frozen defaults enforced by the gateway and pinned by
	// contract tests).
	MCPMaxMessageBytes          = 4 << 20  // 4 MiB per JSON-RPC message / frame / HTTP body
	MCPMaxTools                 = 1024     // per discovered server
	MCPMaxListPages             = 64       // tools/list pages per discovery
	MCPMaxToolNameBytes         = 128      // tool name length
	MCPMaxToolDescriptionBytes  = 16 << 10 // tool description UTF-8 bytes
	MCPMaxToolSchemaBytes       = 256 << 10
	MCPMaxInstructionsBytes     = 64 << 10
	MCPMaxConcurrentCalls       = 8
	MCPMinCallTimeoutMillis     = 1000
	MCPMaxCallTimeoutMillis     = 120000
	MCPDefaultCallTimeoutMillis = 30000
)

// MCPDefaultCallTimeout returns the default per-call timeout.
func MCPDefaultCallTimeout() time.Duration {
	return time.Duration(MCPDefaultCallTimeoutMillis) * time.Millisecond
}

// MCPTransportKind is the closed transport vocabulary.
type MCPTransportKind string

// Valid reports whether the transport kind is in the closed set.
func (t MCPTransportKind) Valid() bool {
	return t == MCPTransportStdio || t == MCPTransportStreamableHTTP
}

// MCPStatus is the closed outcome vocabulary of one gateway operation.
type MCPStatus string

const (
	MCPStatusOK        MCPStatus = "ok"
	MCPStatusRefused   MCPStatus = "refused"
	MCPStatusUnknown   MCPStatus = "unknown"
	MCPStatusCancelled MCPStatus = "cancelled"
)

// Valid reports whether the status is in the closed set.
func (s MCPStatus) Valid() bool {
	switch s {
	case MCPStatusOK, MCPStatusRefused, MCPStatusUnknown, MCPStatusCancelled:
		return true
	}
	return false
}

// MCPErrorCode is the closed error-code set of gateway outcomes. Empty is
// allowed only with MCPStatusOK.
type MCPErrorCode string

const (
	MCPErrorModuleDisabled             MCPErrorCode = "module_disabled"
	MCPErrorInvalidRequest             MCPErrorCode = "invalid_request"
	MCPErrorServerUnknown              MCPErrorCode = "server_unknown"
	MCPErrorServerUnavailable          MCPErrorCode = "server_unavailable"
	MCPErrorCredentialMissing          MCPErrorCode = "credential_missing"
	MCPErrorEndpointNotApproved        MCPErrorCode = "endpoint_not_approved"
	MCPErrorTLSInvalid                 MCPErrorCode = "tls_invalid"
	MCPErrorAuthFailed                 MCPErrorCode = "auth_failed"
	MCPErrorUnsupportedProtocolVersion MCPErrorCode = "unsupported_protocol_version"
	MCPErrorUnsupportedCapability      MCPErrorCode = "unsupported_capability"
	MCPErrorProtocolError              MCPErrorCode = "protocol_error"
	MCPErrorResponseTooLarge           MCPErrorCode = "response_too_large"
	MCPErrorTooManyPages               MCPErrorCode = "too_many_pages"
	MCPErrorTooManyTools               MCPErrorCode = "too_many_tools"
	MCPErrorTimeout                    MCPErrorCode = "timeout"
	MCPErrorCancelled                  MCPErrorCode = "cancelled"
	MCPErrorDisconnected               MCPErrorCode = "disconnected"
)

// Valid reports whether the error code is in the closed set.
func (c MCPErrorCode) Valid() bool {
	switch c {
	case MCPErrorModuleDisabled, MCPErrorInvalidRequest, MCPErrorServerUnknown,
		MCPErrorServerUnavailable, MCPErrorCredentialMissing, MCPErrorEndpointNotApproved,
		MCPErrorTLSInvalid, MCPErrorAuthFailed, MCPErrorUnsupportedProtocolVersion,
		MCPErrorUnsupportedCapability, MCPErrorProtocolError, MCPErrorResponseTooLarge,
		MCPErrorTooManyPages, MCPErrorTooManyTools, MCPErrorTimeout, MCPErrorCancelled,
		MCPErrorDisconnected:
		return true
	}
	return false
}

// MCPRoutingConstraints are the caller-side policy constraints evaluated
// before the router selects a target. An HTTP endpoint is only eligible when
// its canonical origin is explicitly approved. The list applies to
// streamable_http targets; stdio targets have no network origin.
type MCPRoutingConstraints struct {
	ApprovedOrigins []string `json:"approved_origins,omitempty"`
}

// Validate checks that each approved origin is an exact canonical origin
// ("scheme://host[:port]") with scheme http or https and no path, query,
// fragment, userinfo or wildcard.
func (c MCPRoutingConstraints) Validate() error {
	for i, origin := range c.ApprovedOrigins {
		field := fmt.Sprintf("constraints.approved_origins[%d]", i)
		if strings.TrimSpace(origin) == "" {
			return invalid(field, "required")
		}
		if strings.ContainsAny(origin, "*?") || strings.IndexFunc(origin, unicode.IsSpace) >= 0 ||
			strings.IndexFunc(origin, unicode.IsControl) >= 0 {
			return invalid(field, "must be an exact origin without wildcards or spaces")
		}
		u, err := url.Parse(origin)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" ||
			u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
			return invalid(field, "must be an exact origin scheme://host[:port]")
		}
	}
	return nil
}

// MCPToolDescriptor is one tool exposed by a server's tools/list result.
type MCPToolDescriptor struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	InputSchema json.RawMessage `json:"input_schema,omitempty"`
}

func validateMCPToolName(field, name string) error {
	if name == "" {
		return invalid(field, "required")
	}
	if len(name) > MCPMaxToolNameBytes {
		return invalid(field, fmt.Sprintf("must be at most %d bytes", MCPMaxToolNameBytes))
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		ok := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') ||
			c == '_' || c == '-' || c == '.'
		if !ok {
			return invalid(field, "must contain only ASCII letters, digits, '_', '-' or '.'")
		}
	}
	return nil
}

// Validate checks the bounded descriptor fields: closed tool-name grammar,
// bounded UTF-8 description and, when present, a JSON-object input schema.
func (t MCPToolDescriptor) Validate() error {
	if err := validateMCPToolName("tool.name", t.Name); err != nil {
		return err
	}
	if len(t.Description) > MCPMaxToolDescriptionBytes {
		return invalid("tool.description", fmt.Sprintf("must be at most %d bytes", MCPMaxToolDescriptionBytes))
	}
	if !utf8.ValidString(t.Description) || strings.IndexFunc(t.Description, func(r rune) bool {
		return unicode.IsControl(r) && r != '\n' && r != '\t'
	}) >= 0 {
		return invalid("tool.description", "must be valid UTF-8 without control characters")
	}
	if len(t.InputSchema) > 0 {
		if len(t.InputSchema) > MCPMaxToolSchemaBytes {
			return invalid("tool.input_schema", fmt.Sprintf("must be at most %d bytes", MCPMaxToolSchemaBytes))
		}
		if !json.Valid(t.InputSchema) || firstNonSpace(t.InputSchema) != '{' {
			return invalid("tool.input_schema", "must be a valid JSON object")
		}
	}
	return nil
}

func firstNonSpace(raw []byte) byte {
	for _, b := range raw {
		if b != ' ' && b != '\t' && b != '\n' && b != '\r' {
			return b
		}
	}
	return 0
}

// MCPDiscoveryRequest asks the gateway to discover one pinned server release
// and its tools.
type MCPDiscoveryRequest struct {
	ServerID    string                `json:"server_id"`
	Version     string                `json:"version"`
	Constraints MCPRoutingConstraints `json:"constraints"`
}

// Validate checks the request fields.
func (r MCPDiscoveryRequest) Validate() error {
	if err := validateLabel("server_id", r.ServerID); err != nil {
		return err
	}
	if err := validateLabel("version", r.Version); err != nil {
		return err
	}
	return r.Constraints.Validate()
}

// MCPDiscoveryResponse is the gateway outcome of one discovery. On ok it
// carries the negotiated protocol version, server identity, bounded
// instructions and the complete bounded tool list; otherwise only status and
// error metadata are populated.
type MCPDiscoveryResponse struct {
	ServerID        string              `json:"server_id"`
	Version         string              `json:"version"`
	Status          MCPStatus           `json:"status"`
	ErrorCode       MCPErrorCode        `json:"error_code,omitempty"`
	ErrorMessage    string              `json:"error_message,omitempty"`
	ProtocolVersion string              `json:"protocol_version,omitempty"`
	ServerName      string              `json:"server_name,omitempty"`
	ServerVersion   string              `json:"server_version,omitempty"`
	Instructions    string              `json:"instructions,omitempty"`
	Tools           []MCPToolDescriptor `json:"tools,omitempty"`
}

// Validate checks the response shape and closed sets. Identity echoes may be
// blank only on an invalid_request refusal.
func (r MCPDiscoveryResponse) Validate() error {
	if !r.Status.Valid() {
		return invalid("status", "must be a known MCP status")
	}
	if r.Status != MCPStatusOK {
		if r.ErrorCode == "" || !r.ErrorCode.Valid() {
			return invalid("error_code", "must be a known MCP error code")
		}
		if r.ErrorCode != MCPErrorInvalidRequest {
			if err := validateLabel("server_id", r.ServerID); err != nil {
				return err
			}
			if err := validateLabel("version", r.Version); err != nil {
				return err
			}
		}
		if len(r.Tools) != 0 || r.ProtocolVersion != "" || r.Instructions != "" {
			return invalid("status", "non-ok discovery response must not carry ok fields")
		}
		return nil
	}
	if err := validateLabel("server_id", r.ServerID); err != nil {
		return err
	}
	if err := validateLabel("version", r.Version); err != nil {
		return err
	}
	if r.ErrorCode != "" {
		return invalid("error_code", "must be empty when status is ok")
	}
	if r.ProtocolVersion != MCPProtocolVersion {
		return invalid("protocol_version", fmt.Sprintf("must equal %q", MCPProtocolVersion))
	}
	if len(r.ServerName) > 128 || len(r.ServerVersion) > 64 {
		return invalid("server_name", "must be bounded")
	}
	if len(r.Instructions) > MCPMaxInstructionsBytes || !utf8.ValidString(r.Instructions) {
		return invalid("instructions", fmt.Sprintf("must be valid UTF-8 at most %d bytes", MCPMaxInstructionsBytes))
	}
	if len(r.Tools) > MCPMaxTools {
		return invalid("tools", fmt.Sprintf("must contain at most %d tools", MCPMaxTools))
	}
	seen := make(map[string]struct{}, len(r.Tools))
	for i, tool := range r.Tools {
		if err := tool.Validate(); err != nil {
			return err
		}
		if _, exists := seen[tool.Name]; exists {
			return invalid(fmt.Sprintf("tools[%d].name", i), "duplicate tool name")
		}
		seen[tool.Name] = struct{}{}
	}
	return nil
}

// MCPCallRequest asks the gateway to execute one tool on a pinned server
// release. Arguments is the raw JSON object produced by the caller.
type MCPCallRequest struct {
	ServerID      string                `json:"server_id"`
	Version       string                `json:"version"`
	ToolName      string                `json:"tool_name"`
	Arguments     json.RawMessage       `json:"arguments,omitempty"`
	TimeoutMillis int                   `json:"timeout_millis,omitempty"`
	Constraints   MCPRoutingConstraints `json:"constraints"`
}

// Validate checks request fields and bounds.
func (r MCPCallRequest) Validate() error {
	if err := validateLabel("server_id", r.ServerID); err != nil {
		return err
	}
	if err := validateLabel("version", r.Version); err != nil {
		return err
	}
	if err := validateMCPToolName("tool_name", r.ToolName); err != nil {
		return err
	}
	if len(r.Arguments) > MCPMaxMessageBytes {
		return invalid("arguments", fmt.Sprintf("must be at most %d bytes", MCPMaxMessageBytes))
	}
	if len(r.Arguments) > 0 {
		if !json.Valid(r.Arguments) || firstNonSpace(r.Arguments) != '{' {
			return invalid("arguments", "must be a valid JSON object")
		}
	}
	if r.TimeoutMillis != 0 && (r.TimeoutMillis < MCPMinCallTimeoutMillis || r.TimeoutMillis > MCPMaxCallTimeoutMillis) {
		return invalid("timeout_millis", fmt.Sprintf("must be between %d and %d", MCPMinCallTimeoutMillis, MCPMaxCallTimeoutMillis))
	}
	return r.Constraints.Validate()
}

// MCPCallResponse is the gateway outcome of one tools/call. Status ok carries
// the raw tool result JSON and the protocol isError flag; refused, unknown and
// cancelled carry a closed error code and no result. Callers must never turn
// unknown into success and must not automatically retry it.
type MCPCallResponse struct {
	ServerID     string          `json:"server_id"`
	Version      string          `json:"version"`
	ToolName     string          `json:"tool_name"`
	Status       MCPStatus       `json:"status"`
	ErrorCode    MCPErrorCode    `json:"error_code,omitempty"`
	ErrorMessage string          `json:"error_message,omitempty"`
	Result       json.RawMessage `json:"result,omitempty"`
	IsError      bool            `json:"is_error,omitempty"`
}

// Validate checks the response shape and closed sets. Identity echoes may be
// blank only on an invalid_request refusal.
func (r MCPCallResponse) Validate() error {
	if !r.Status.Valid() {
		return invalid("status", "must be a known MCP status")
	}
	if r.Status == MCPStatusOK {
		if err := validateLabel("server_id", r.ServerID); err != nil {
			return err
		}
		if err := validateLabel("version", r.Version); err != nil {
			return err
		}
		if err := validateMCPToolName("tool_name", r.ToolName); err != nil {
			return err
		}
		if r.ErrorCode != "" {
			return invalid("error_code", "must be empty when status is ok")
		}
		if len(r.Result) == 0 || len(r.Result) > MCPMaxMessageBytes || !json.Valid(r.Result) {
			return invalid("result", "must be valid JSON within the message bound")
		}
		return nil
	}
	if r.ErrorCode == "" || !r.ErrorCode.Valid() {
		return invalid("error_code", "must be a known MCP error code")
	}
	if r.ErrorCode != MCPErrorInvalidRequest {
		if err := validateLabel("server_id", r.ServerID); err != nil {
			return err
		}
		if err := validateLabel("version", r.Version); err != nil {
			return err
		}
		if err := validateMCPToolName("tool_name", r.ToolName); err != nil {
			return err
		}
	}
	if len(r.Result) != 0 || r.IsError {
		return invalid("status", "non-ok call response must not carry a result")
	}
	return nil
}

// MCPGateway is the neutral runtime/agent to router MCP port. Implementations
// return non-nil error only when the gateway itself cannot be consulted (for
// example after Close); deterministic refusals, unknown outcomes and
// cancellation are encoded in the response Status and MCPErrorCode.
type MCPGateway interface {
	Discover(ctx context.Context, req MCPDiscoveryRequest) (MCPDiscoveryResponse, error)
	Call(ctx context.Context, req MCPCallRequest) (MCPCallResponse, error)
	Close() error
}

// SPDX-License-Identifier: Apache-2.0

package contracts_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/VERA-Toolkit/VERA-Core/contracts"
)

func testOrigin(scheme, host string) string { return scheme + "://" + host }

func TestMCPPinnedVocabulary(t *testing.T) {
	if contracts.MCPProtocolVersion != "2026-07-28" {
		t.Fatalf("MCPProtocolVersion = %q", contracts.MCPProtocolVersion)
	}
	if contracts.MCPMaxMessageBytes != 4<<20 || contracts.MCPMaxTools != 1024 ||
		contracts.MCPMaxListPages != 64 || contracts.MCPMaxToolNameBytes != 128 ||
		contracts.MCPMaxConcurrentCalls != 8 || contracts.MCPDefaultCallTimeoutMillis != 30000 ||
		contracts.MCPMinCallTimeoutMillis != 1000 || contracts.MCPMaxCallTimeoutMillis != 120000 {
		t.Fatalf("MCP limits drifted from the pinned defaults")
	}
	if !contracts.MCPTransportStdio.Valid() || !contracts.MCPTransportStreamableHTTP.Valid() ||
		contracts.MCPTransportKind("other").Valid() {
		t.Fatalf("transport kind vocabulary mismatch")
	}
	for _, s := range []contracts.MCPStatus{contracts.MCPStatusOK, contracts.MCPStatusRefused,
		contracts.MCPStatusUnknown, contracts.MCPStatusCancelled} {
		if !s.Valid() {
			t.Fatalf("status %q should be valid", s)
		}
	}
	if contracts.MCPStatus("done").Valid() {
		t.Fatalf("unknown status should be invalid")
	}
	codes := []contracts.MCPErrorCode{
		contracts.MCPErrorModuleDisabled, contracts.MCPErrorInvalidRequest, contracts.MCPErrorServerUnknown,
		contracts.MCPErrorServerUnavailable, contracts.MCPErrorCredentialMissing,
		contracts.MCPErrorEndpointNotApproved, contracts.MCPErrorTLSInvalid, contracts.MCPErrorAuthFailed,
		contracts.MCPErrorUnsupportedProtocolVersion, contracts.MCPErrorUnsupportedCapability,
		contracts.MCPErrorProtocolError, contracts.MCPErrorResponseTooLarge,
		contracts.MCPErrorTooManyPages, contracts.MCPErrorTooManyTools,
		contracts.MCPErrorTimeout, contracts.MCPErrorCancelled, contracts.MCPErrorDisconnected,
	}
	for _, c := range codes {
		if !c.Valid() {
			t.Fatalf("error code %q should be valid", c)
		}
	}
	if contracts.MCPErrorCode("other").Valid() {
		t.Fatalf("unknown error code should be invalid")
	}
}

func TestMCPDiscoveryAndCallJSONShape(t *testing.T) {
	req := contracts.MCPCallRequest{
		ServerID: "searchsvc", Version: "v1", ToolName: "search",
		Arguments: json.RawMessage(`{"query":"x"}`), TimeoutMillis: 5000,
		Constraints: contracts.MCPRoutingConstraints{ApprovedOrigins: []string{testOrigin("https", "127.0.0.1:8443")}},
	}
	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(raw), `"tool_name":"search"`) || !strings.Contains(string(raw), `"approved_origins":["`+testOrigin("https", "127.0.0.1:8443")+`"]`) {
		t.Fatalf("call request JSON = %s", raw)
	}
	var decoded contracts.MCPCallRequest
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if err := decoded.Validate(); err != nil {
		t.Fatalf("decoded call request rejected: %v", err)
	}

	ok := contracts.MCPCallResponse{
		ServerID: "searchsvc", Version: "v1", ToolName: "search",
		Status: contracts.MCPStatusOK, Result: json.RawMessage(`{"content":[]}`),
	}
	if err := ok.Validate(); err != nil {
		t.Fatalf("ok response rejected: %v", err)
	}
	disc := contracts.MCPDiscoveryResponse{
		ServerID: "searchsvc", Version: "v1",
		Status: contracts.MCPStatusOK, ProtocolVersion: contracts.MCPProtocolVersion,
		ServerName: "fixture", ServerVersion: "1.0",
		Instructions: "synthetic test server",
		Tools: []contracts.MCPToolDescriptor{
			{Name: "search", Description: "read", InputSchema: json.RawMessage(`{"type":"object"}`)},
			{Name: "index_doc"},
		},
	}
	if err := disc.Validate(); err != nil {
		t.Fatalf("discovery response rejected: %v", err)
	}
}

func TestMCPValidationFailClosed(t *testing.T) {
	origin := func(o string) contracts.MCPRoutingConstraints {
		return contracts.MCPRoutingConstraints{ApprovedOrigins: []string{o}}
	}
	badConstraints := []contracts.MCPRoutingConstraints{
		origin(" "),
		origin(testOrigin("https", "example.test/path")),
		origin(testOrigin("https", "*.example.test")),
		origin(testOrigin("ftp", "example.test")),
		origin(testOrigin("https", "example.test:bad")),
		origin(testOrigin("https", "example.test?x=1")),
		origin(testOrigin("https", "example.test #x")),
	}
	for i, c := range badConstraints {
		if err := c.Validate(); !errors.Is(err, contracts.ErrInvalid) {
			t.Fatalf("bad constraints[%d] = %v, want ErrInvalid", i, err)
		}
	}

	validOrigins := []string{
		testOrigin("https", "127.0.0.1:8443"),
		testOrigin("http", "localhost:9000"),
		testOrigin("https", "[::1]:9443"),
	}
	for _, o := range validOrigins {
		if err := origin(o).Validate(); err != nil {
			t.Fatalf("valid origin %q rejected: %v", o, err)
		}
	}

	tooLong := strings.Repeat("a", 129)
	badTools := []contracts.MCPToolDescriptor{
		{Name: ""},
		{Name: tooLong},
		{Name: "bad name"},
		{Name: "bad/name"},
		{Name: "ok", Description: strings.Repeat("x", contracts.MCPMaxToolDescriptionBytes+1)},
		{Name: "ok", Description: "bad\x00control"},
		{Name: "ok", InputSchema: json.RawMessage(`[]`)},
		{Name: "ok", InputSchema: json.RawMessage(`{"a":`)},
		{Name: "ok", InputSchema: json.RawMessage("{\"x\":\"" + strings.Repeat("a", contracts.MCPMaxToolSchemaBytes) + "\"}")},
	}
	for i, tool := range badTools {
		if err := tool.Validate(); !errors.Is(err, contracts.ErrInvalid) {
			t.Fatalf("bad tool[%d] = %v, want ErrInvalid", i, err)
		}
	}

	badRequests := []contracts.MCPCallRequest{
		{ServerID: "", Version: "v1", ToolName: "search"},
		{ServerID: "s", Version: "", ToolName: "search"},
		{ServerID: "s", Version: "v1", ToolName: "bad tool"},
		{ServerID: "s", Version: "v1", ToolName: "search", Arguments: json.RawMessage(`[]`)},
		{ServerID: "s", Version: "v1", ToolName: "search", Arguments: json.RawMessage(`{"a":`)},
		{ServerID: "s", Version: "v1", ToolName: "search", TimeoutMillis: 999},
		{ServerID: "s", Version: "v1", ToolName: "search", TimeoutMillis: 120001},
	}
	for i, req := range badRequests {
		if err := req.Validate(); !errors.Is(err, contracts.ErrInvalid) {
			t.Fatalf("bad call request[%d] = %v, want ErrInvalid", i, err)
		}
	}
	if err := (contracts.MCPDiscoveryRequest{ServerID: "s", Version: "v1"}).Validate(); err != nil {
		t.Fatalf("valid discovery request rejected: %v", err)
	}

	badCallResponses := []contracts.MCPCallResponse{
		{ServerID: "s", Version: "v1", ToolName: "search", Status: contracts.MCPStatusOK},
		{ServerID: "s", Version: "v1", ToolName: "search", Status: contracts.MCPStatusOK, Result: json.RawMessage(`{"a":`)},
		{ServerID: "s", Version: "v1", ToolName: "search", Status: contracts.MCPStatusOK, Result: json.RawMessage(`{}`), ErrorCode: contracts.MCPErrorTimeout},
		{ServerID: "s", Version: "v1", ToolName: "search", Status: contracts.MCPStatusRefused},
		{ServerID: "s", Version: "v1", ToolName: "search", Status: contracts.MCPStatusRefused, ErrorCode: contracts.MCPErrorCode("bad_request")},
		{ServerID: "s", Version: "v1", ToolName: "search", Status: contracts.MCPStatusUnknown, ErrorCode: contracts.MCPErrorTimeout, Result: json.RawMessage(`{}`)},
		{ServerID: "s", Version: "v1", ToolName: "search", Status: "other"},
	}
	for i, resp := range badCallResponses {
		if err := resp.Validate(); !errors.Is(err, contracts.ErrInvalid) {
			t.Fatalf("bad call response[%d] = %v, want ErrInvalid", i, err)
		}
	}
	invalidReq := contracts.MCPCallResponse{Status: contracts.MCPStatusRefused, ErrorCode: contracts.MCPErrorInvalidRequest}
	if err := invalidReq.Validate(); err != nil {
		t.Fatalf("blank invalid_request refusal rejected: %v", err)
	}

	badDiscovery := []contracts.MCPDiscoveryResponse{
		{ServerID: "s", Version: "v1", Status: contracts.MCPStatusOK, ProtocolVersion: "2025-11-25"},
		{ServerID: "s", Version: "v1", Status: contracts.MCPStatusOK, ProtocolVersion: contracts.MCPProtocolVersion, Instructions: strings.Repeat("x", contracts.MCPMaxInstructionsBytes+1)},
		{ServerID: "s", Version: "v1", Status: contracts.MCPStatusOK, ProtocolVersion: contracts.MCPProtocolVersion,
			Tools: []contracts.MCPToolDescriptor{{Name: "dup"}, {Name: "dup"}}},
		{ServerID: "s", Version: "v1", Status: contracts.MCPStatusRefused, ErrorCode: contracts.MCPErrorTimeout,
			Tools: []contracts.MCPToolDescriptor{{Name: "leak"}}},
		{ServerID: "s", Version: "v1", Status: contracts.MCPStatusRefused},
	}
	for i, resp := range badDiscovery {
		if err := resp.Validate(); !errors.Is(err, contracts.ErrInvalid) {
			t.Fatalf("bad discovery response[%d] = %v, want ErrInvalid", i, err)
		}
	}
}

type mcpGatewayStub struct {
	discover contracts.MCPDiscoveryResponse
	call     contracts.MCPCallResponse
	closed   bool
}

func (g *mcpGatewayStub) Discover(context.Context, contracts.MCPDiscoveryRequest) (contracts.MCPDiscoveryResponse, error) {
	return g.discover, nil
}

func (g *mcpGatewayStub) Call(context.Context, contracts.MCPCallRequest) (contracts.MCPCallResponse, error) {
	return g.call, nil
}

func (g *mcpGatewayStub) Close() error { g.closed = true; return nil }

func TestMCPGatewayInterfaceShape(t *testing.T) {
	var gw contracts.MCPGateway = &mcpGatewayStub{
		discover: contracts.MCPDiscoveryResponse{
			ServerID: "s", Version: "v1", Status: contracts.MCPStatusRefused, ErrorCode: contracts.MCPErrorModuleDisabled,
		},
		call: contracts.MCPCallResponse{
			ServerID: "s", Version: "v1", ToolName: "t", Status: contracts.MCPStatusUnknown, ErrorCode: contracts.MCPErrorTimeout,
		},
	}
	ctx := context.Background()
	disc, err := gw.Discover(ctx, contracts.MCPDiscoveryRequest{ServerID: "s", Version: "v1"})
	if err != nil || disc.ErrorCode != contracts.MCPErrorModuleDisabled {
		t.Fatalf("stub discover = %+v, err %v", disc, err)
	}
	call, err := gw.Call(ctx, contracts.MCPCallRequest{ServerID: "s", Version: "v1", ToolName: "t"})
	if err != nil || call.Status != contracts.MCPStatusUnknown {
		t.Fatalf("stub call = %+v, err %v", call, err)
	}
	if err := gw.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
}

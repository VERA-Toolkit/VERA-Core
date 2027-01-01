// SPDX-License-Identifier: Apache-2.0

package contracts_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/VERA-Toolkit/VERA-Core/contracts"
)

func TestMCPIdentityConstructorsAndBound(t *testing.T) {
	if contracts.MCPSubKeyPrefix != "mcp:" || contracts.MCPMaxQualifiedToolNameBytes != 64 {
		t.Fatalf("MCP identity constants drifted: prefix=%q bound=%d",
			contracts.MCPSubKeyPrefix, contracts.MCPMaxQualifiedToolNameBytes)
	}
	if got := contracts.MCPSubKey("search"); got != "mcp:search" {
		t.Fatalf("MCPSubKey = %q, want mcp:search", got)
	}
	if got := contracts.MCPCapabilityID("searchsvc", "search"); got != "searchsvc:search" {
		t.Fatalf("MCPCapabilityID = %q, want searchsvc:search", got)
	}
	if got := contracts.MCPQualifiedToolName("searchsvc", "search"); got != "mcp:searchsvc:search" {
		t.Fatalf("MCPQualifiedToolName = %q, want mcp:searchsvc:search", got)
	}
}

func TestMCPIdentityPartGrammar(t *testing.T) {
	for _, value := range []string{"a", "9", "searchsvc", "a_b.c-d", "A1", "x.", "z-"} {
		if !contracts.ValidMCPIdentityPart(value) {
			t.Errorf("ValidMCPIdentityPart(%q) = false, want true", value)
		}
	}
	for _, value := range []string{
		"", "-leading", ".leading", "_leading", "bad server", "svc:colon",
		"bad/tool", "café", "line\nbreak", "tab\tname", "under_score tail",
	} {
		if contracts.ValidMCPIdentityPart(value) {
			t.Errorf("ValidMCPIdentityPart(%q) = true, want false", value)
		}
	}
}

func TestValidateMCPToolIdentityAcceptAndBound(t *testing.T) {
	valid := []struct{ server, tool string }{
		{"searchsvc", "search"},
		{"a_b.c-d", "tool_1.x-y"},
		{strings.Repeat("a", 30), strings.Repeat("b", 29)},
	}
	for _, tc := range valid {
		if err := contracts.ValidateMCPToolIdentity(tc.server, tc.tool); err != nil {
			t.Fatalf("ValidateMCPToolIdentity(%q, %q) = %v, want nil", tc.server, tc.tool, err)
		}
	}
	over := contracts.ValidateMCPToolIdentity(strings.Repeat("a", 30), strings.Repeat("b", 30))
	if !errors.Is(over, contracts.ErrInvalid) {
		t.Fatalf("overlong qualified name error = %v, want ErrInvalid", over)
	}
	var verr *contracts.ValidationError
	if !errors.As(over, &verr) || verr.Field != "qualified_tool_name" {
		t.Fatalf("overlong qualified name field = %+v, want qualified_tool_name", verr)
	}
}

func TestValidateMCPToolIdentityRejectsBadParts(t *testing.T) {
	cases := []struct {
		server, tool string
		field        string
	}{
		{"", "search", "server_id"},
		{"-leading", "search", "server_id"},
		{"bad server", "search", "server_id"},
		{"searchsvc", "", "tool_name"},
		{"searchsvc", ".leading", "tool_name"},
		{"searchsvc", "bad/tool", "tool_name"},
	}
	for _, tc := range cases {
		err := contracts.ValidateMCPToolIdentity(tc.server, tc.tool)
		if !errors.Is(err, contracts.ErrInvalid) {
			t.Fatalf("ValidateMCPToolIdentity(%q, %q) = %v, want ErrInvalid", tc.server, tc.tool, err)
		}
		var verr *contracts.ValidationError
		if !errors.As(err, &verr) || verr.Field != tc.field {
			t.Fatalf("ValidateMCPToolIdentity(%q, %q) field = %+v, want %q", tc.server, tc.tool, verr, tc.field)
		}
	}
}

func TestMCPLifecycleAndReviewClosedSets(t *testing.T) {
	for _, state := range []contracts.LifecycleState{contracts.LifecycleActive, contracts.LifecycleRevoked} {
		if !state.Valid() {
			t.Errorf("lifecycle state %q should be valid", state)
		}
	}
	if contracts.LifecycleState("pending").Valid() {
		t.Errorf("unknown lifecycle state should be invalid")
	}
	states := []contracts.MCPReviewState{
		contracts.MCPReviewStateMissing, contracts.MCPReviewStateRejected,
		contracts.MCPReviewStateMismatched, contracts.MCPReviewStateExpired,
		contracts.MCPReviewStateMalformed, contracts.MCPReviewStateApproved,
	}
	seen := map[contracts.MCPReviewState]bool{}
	for _, state := range states {
		if !state.Valid() {
			t.Errorf("review state %q should be valid", state)
		}
		seen[state] = true
	}
	if len(seen) != 6 {
		t.Fatalf("review state set has %d distinct values, want 6", len(seen))
	}
	if contracts.MCPReviewState("unknown").Valid() {
		t.Errorf("unknown review state should be invalid")
	}
	want := []contracts.MCPReviewState{"missing", "rejected", "mismatched", "expired", "malformed", "approved"}
	for i, state := range states {
		if state != want[i] {
			t.Fatalf("review state %d = %q, want %q", i, state, want[i])
		}
	}
}

// SPDX-License-Identifier: Apache-2.0

package contracts

import (
	"strings"
	"testing"
)

func TestMCPWireAliasVocabularyConstants(t *testing.T) {
	if MCPWireAliasPrefix != "mcp__" || MCPWireAliasSeparator != "__" || MCPWireAliasMaxBytes != 64 {
		t.Fatalf("wire alias constants = %q %q %d", MCPWireAliasPrefix, MCPWireAliasSeparator, MCPWireAliasMaxBytes)
	}
}

func TestMCPWireAliasBuildsDeterministicProviderSafeName(t *testing.T) {
	alias, ok := MCPWireAlias("search", "search")
	if !ok || alias != "mcp__search__search" {
		t.Fatalf("MCPWireAlias(search, search) = %q ok=%v", alias, ok)
	}
	again, ok := MCPWireAlias("search", "search")
	if !ok || again != alias {
		t.Fatalf("MCPWireAlias is not deterministic: %q vs %q", alias, again)
	}
	for _, tc := range []struct{ server, tool, want string }{
		{"calc", "add", "mcp__calc__add"},
		{"Server_1", "tool-2", "mcp__Server_1__tool-2"},
		// Parts may contain "__": the alias stays valid and is only
		// unambiguous through the caller's explicit alias table.
		{"a", "b__c", "mcp__a__b__c"},
		{"a__b", "c", "mcp__a__b__c"},
	} {
		got, ok := MCPWireAlias(tc.server, tc.tool)
		if !ok || got != tc.want {
			t.Fatalf("MCPWireAlias(%q, %q) = %q ok=%v, want %q", tc.server, tc.tool, got, ok, tc.want)
		}
	}
}

func TestMCPWireAliasRejectsInvalidCharactersAndOverlongWithoutRewriting(t *testing.T) {
	for _, tc := range []struct{ server, tool string }{
		{"search.svc", "search"},
		{"search", "search.v1"},
		{"search", "search:v1"},
		{"search name", "search"},
		{"search", ""},
		{"", "search"},
		{"search", "工具"},
	} {
		if alias, ok := MCPWireAlias(tc.server, tc.tool); ok || alias != "" {
			t.Fatalf("MCPWireAlias(%q, %q) = %q ok=%v, want rejection", tc.server, tc.tool, alias, ok)
		}
	}
	exactServer, exactTool := strings.Repeat("s", 30), strings.Repeat("t", 27)
	exact, ok := MCPWireAlias(exactServer, exactTool)
	if !ok || len(exact) != MCPWireAliasMaxBytes {
		t.Fatalf("64-byte alias rejected: %q len=%d ok=%v", exact, len(exact), ok)
	}
	overServer, overTool := strings.Repeat("s", 30), strings.Repeat("t", 28)
	if got := len(MCPQualifiedToolName(overServer, overTool)); got > MCPMaxQualifiedToolNameBytes {
		t.Fatalf("test canonical length = %d, want <= %d", got, MCPMaxQualifiedToolNameBytes)
	}
	if alias, ok := MCPWireAlias(overServer, overTool); ok || alias != "" {
		t.Fatalf("65-byte alias accepted: %q ok=%v", alias, ok)
	}
}

func TestValidMCPWireAliasChecksCharsetAndByteBound(t *testing.T) {
	if !ValidMCPWireAlias("mcp__search__search") || !ValidMCPWireAlias("A-Z_a-z-0-9") {
		t.Fatalf("valid alias rejected")
	}
	if ValidMCPWireAlias("") || ValidMCPWireAlias("mcp:search:search") ||
		ValidMCPWireAlias("mcp__search__search.") || ValidMCPWireAlias(strings.Repeat("a", MCPWireAliasMaxBytes+1)) {
		t.Fatalf("invalid alias accepted")
	}
}

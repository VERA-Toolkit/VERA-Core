// SPDX-License-Identifier: Apache-2.0

package contracts_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/VERA-Toolkit/VERA-Core/contracts"
)

func validCapabilityRef() contracts.CapabilityToolRef {
	return contracts.CapabilityToolRef{
		ServerID: "mcp://server-alpha",
		Version:  "2026-07-28",
		ToolName: "read_file",
		Digest:   "sha256:" + validHex,
	}
}

func TestCapabilityToolRefValidation(t *testing.T) {
	if err := validCapabilityRef().Validate(); err != nil {
		t.Fatalf("valid CapabilityToolRef refused: %v", err)
	}
	tests := []struct {
		name   string
		field  string
		mutate func(*contracts.CapabilityToolRef)
	}{
		{"missing server_id", "server_id", func(r *contracts.CapabilityToolRef) { r.ServerID = "" }},
		{"blank server_id", "server_id", func(r *contracts.CapabilityToolRef) { r.ServerID = "  " }},
		{"control char in server_id", "server_id", func(r *contracts.CapabilityToolRef) { r.ServerID = "server\none" }},
		{"missing version", "version", func(r *contracts.CapabilityToolRef) { r.Version = "" }},
		{"blank version", "version", func(r *contracts.CapabilityToolRef) { r.Version = "\t" }},
		{"control char in version", "version", func(r *contracts.CapabilityToolRef) { r.Version = "v1\n" }},
		{"missing tool_name", "tool_name", func(r *contracts.CapabilityToolRef) { r.ToolName = "" }},
		{"blank tool_name", "tool_name", func(r *contracts.CapabilityToolRef) { r.ToolName = "   " }},
		{"control char in tool_name", "tool_name", func(r *contracts.CapabilityToolRef) { r.ToolName = "read\tfile" }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ref := validCapabilityRef()
			tc.mutate(&ref)
			requireInvalid(t, ref.Validate(), tc.field)
		})
	}
}

func TestCapabilityToolRefVersionIsOpaque(t *testing.T) {
	for _, version := range []string{"1", "7", "2026-07-28", "v1.2.3+build.4", "release-7", "latest"} {
		ref := validCapabilityRef()
		ref.Version = version
		if err := ref.Validate(); err != nil {
			t.Errorf("opaque version %q refused: %v", version, err)
		}
	}
}

func TestCapabilityToolRefRejectsNonCanonicalDigest(t *testing.T) {
	bad := []string{
		"",
		validHex,
		"sha256:",
		"sha256:" + validHex[:63],
		"sha256:" + validHex + "0",
		"sha256:" + strings.ToUpper(validHex),
		"SHA256:" + validHex,
		"sha512:" + validHex,
		"sha256:" + strings.Repeat("g", 64),
		"sha256:" + validHex + " ",
		" sha256:" + validHex,
	}
	for _, digest := range bad {
		ref := validCapabilityRef()
		ref.Digest = digest
		requireInvalid(t, ref.Validate(), "digest")
	}
}

func TestCapabilityToolRefJSONIsIdentityOnly(t *testing.T) {
	ref := validCapabilityRef()
	raw, err := json.Marshal(ref)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var fields map[string]string
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	want := map[string]string{
		"server_id": ref.ServerID,
		"version":   ref.Version,
		"tool_name": ref.ToolName,
		"digest":    ref.Digest,
	}
	if len(fields) != len(want) {
		t.Fatalf("CapabilityToolRef JSON fields = %d; want %d: %s", len(fields), len(want), raw)
	}
	for name, value := range want {
		if fields[name] != value {
			t.Errorf("JSON %s = %q; want %q", name, fields[name], value)
		}
	}
	if _, ok := fields["alias"]; ok {
		t.Errorf("display alias leaked into the canonical identity: %s", raw)
	}
	var decoded contracts.CapabilityToolRef
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal into CapabilityToolRef: %v", err)
	}
	if decoded != ref {
		t.Fatalf("round trip = %+v; want %+v", decoded, ref)
	}
}

func TestValidateCapabilityAlias(t *testing.T) {
	if contracts.MaxCapabilityAliasBytes != 64 {
		t.Fatalf("MaxCapabilityAliasBytes = %d; want 64", contracts.MaxCapabilityAliasBytes)
	}
	for _, alias := range []string{"", "Read File", strings.Repeat("a", 64), strings.Repeat("能", 21)} {
		if err := contracts.ValidateCapabilityAlias(alias); err != nil {
			t.Errorf("valid alias %q refused: %v", alias, err)
		}
	}
	bad := []string{
		strings.Repeat("a", 65),
		strings.Repeat("能", 22), // 66 UTF-8 bytes
		"   ",
		"line\nbreak",
		"nul\x00byte",
		"\xff\xfe",
	}
	for _, alias := range bad {
		requireInvalid(t, contracts.ValidateCapabilityAlias(alias), "alias")
	}
}

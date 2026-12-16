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
		ServerID: "server-alpha",
		Version:  "2026-07-28",
		ToolName: "read_file",
		Digest:   "opaque digest value; not a hash grammar",
	}
}

func TestCapabilityToolRefRequiresOnlyNonEmptyFields(t *testing.T) {
	if err := validCapabilityRef().Validate(); err != nil {
		t.Fatalf("valid CapabilityToolRef refused: %v", err)
	}
	tests := []struct {
		name   string
		field  string
		mutate func(*contracts.CapabilityToolRef)
	}{
		{"missing server_id", "server_id", func(r *contracts.CapabilityToolRef) { r.ServerID = "" }},
		{"missing version", "version", func(r *contracts.CapabilityToolRef) { r.Version = "" }},
		{"missing tool_name", "tool_name", func(r *contracts.CapabilityToolRef) { r.ToolName = "" }},
		{"missing digest", "digest", func(r *contracts.CapabilityToolRef) { r.Digest = "" }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ref := validCapabilityRef()
			tc.mutate(&ref)
			requireInvalid(t, ref.Validate(), tc.field)
		})
	}
}

func TestCapabilityToolRefFieldsAreOpaque(t *testing.T) {
	// Version is an opaque string: no integer or semantic-version grammar.
	for _, version := range []string{"1", "7", "2026-07-28", "v1.2.3+build.4", "release-7", "latest", "not a version"} {
		ref := validCapabilityRef()
		ref.Version = version
		if err := ref.Validate(); err != nil {
			t.Errorf("opaque version %q refused: %v", version, err)
		}
	}
	// Digest is an opaque non-empty string: no sha256/hex prefix, length or
	// case rule is imposed by this package.
	for _, digest := range []string{
		"x",
		"deadbeef",
		"sha256:" + strings.Repeat("0", 64),
		"sha256:" + strings.Repeat("A", 64),
		"not a digest",
		"A/B",
		"sha1:legacy",
	} {
		ref := validCapabilityRef()
		ref.Digest = digest
		if err := ref.Validate(); err != nil {
			t.Errorf("opaque digest %q refused: %v", digest, err)
		}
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

func TestValidateCapabilityAliasChecksOnlyByteLength(t *testing.T) {
	if contracts.MaxCapabilityAliasBytes != 64 {
		t.Fatalf("MaxCapabilityAliasBytes = %d; want 64", contracts.MaxCapabilityAliasBytes)
	}
	// Only the 64-byte limit is enforced; alias text is otherwise opaque.
	for _, alias := range []string{
		"",
		"Read File",
		strings.Repeat("a", 64),
		strings.Repeat("能", 21), // 63 UTF-8 bytes
		"   ",
		"line\nbreak",
		"\xff\xfe",
	} {
		if err := contracts.ValidateCapabilityAlias(alias); err != nil {
			t.Errorf("alias within 64 bytes refused: %q: %v", alias, err)
		}
	}
	bad := []string{
		strings.Repeat("a", 65),
		strings.Repeat("能", 22), // 66 UTF-8 bytes
		strings.Repeat("\xff", 65),
	}
	for _, alias := range bad {
		requireInvalid(t, contracts.ValidateCapabilityAlias(alias), "alias")
	}
}

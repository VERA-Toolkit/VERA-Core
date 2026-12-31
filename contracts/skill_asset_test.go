// SPDX-License-Identifier: Apache-2.0

package contracts

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func validAssetRef() CapabilityAssetRef {
	return CapabilityAssetRef{
		Type:    CapabilityAssetTypeSkill,
		ID:      "evidence-checklist",
		Version: "v1",
		Digest:  "sha256:" + strings.Repeat("a", 64),
	}
}

func TestCapabilityAssetRefValidate(t *testing.T) {
	if err := validAssetRef().Validate(); err != nil {
		t.Fatalf("valid ref rejected: %v", err)
	}
	cases := []struct {
		name   string
		mutate func(*CapabilityAssetRef)
	}{
		{"empty type", func(r *CapabilityAssetRef) { r.Type = "" }},
		{"unknown type", func(r *CapabilityAssetRef) { r.Type = "tool" }},
		{"empty id", func(r *CapabilityAssetRef) { r.ID = " " }},
		{"wildcard id", func(r *CapabilityAssetRef) { r.ID = "skill-*" }},
		{"empty version", func(r *CapabilityAssetRef) { r.Version = "" }},
		{"empty digest", func(r *CapabilityAssetRef) { r.Digest = "" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ref := validAssetRef()
			tc.mutate(&ref)
			if err := ref.Validate(); err == nil {
				t.Fatalf("Validate accepted %+v", ref)
			}
		})
	}
	// Digest and version are opaque here: no grammar is imposed.
	opaque := validAssetRef()
	opaque.Version = "release candidate 1"
	opaque.Digest = "opaque-digest"
	if err := opaque.Validate(); err != nil {
		t.Fatalf("opaque digest/version rejected: %v", err)
	}
}

func TestSkillSubKeyIsExact(t *testing.T) {
	if got := SkillSubKey("evidence-checklist"); got != "skill:evidence-checklist" {
		t.Fatalf("SkillSubKey = %q", got)
	}
	if SkillSubKeyPrefix != "skill:" {
		t.Fatalf("SkillSubKeyPrefix = %q", SkillSubKeyPrefix)
	}
}

func TestSkillPortShapesRoundTrip(t *testing.T) {
	ref := validAssetRef()
	entry := SkillCatalogEntry{
		Ref: ref, Name: "Evidence checklist",
		ShortDescription: "Confirm every claim has evidence.", SourceLevel: "internal_shared",
	}
	roundTrip(t, entry, &SkillCatalogEntry{})
	descriptor := SkillDescriptor{
		Ref: ref, Name: "evidence-checklist", Version: "v1",
		Description: "Confirm every claim has evidence.", License: "Apache-2.0",
		Files: []string{"SKILL.md", "references/checklist.md"}, HasScripts: true,
	}
	roundTrip(t, descriptor, &SkillDescriptor{})
	request := SkillLoadRequest{Ref: ref, SubKey: SkillSubKey(ref.ID), Scope: "scope-alpha"}
	roundTrip(t, request, &SkillLoadRequest{})
	content := SkillContent{
		Ref: ref, Name: ref.ID, Version: ref.Version, Digest: ref.Digest,
		SourceLevel: "internal_shared", Freshness: "current",
		Entry:   "---\nname: evidence-checklist\n---\nBody.\n",
		Files:   []SkillContentFile{{Path: "references/checklist.md", Content: "# Checklist\n"}},
		Scripts: []string{"scripts/checksum.sh"}, Truncated: true,
	}
	roundTrip(t, content, &SkillContent{})
	result := SkillLoadResult{Admitted: true, Content: &content}
	roundTrip(t, result, &SkillLoadResult{})
	refused := SkillLoadResult{Admitted: false, Reason: "review_missing"}
	roundTrip(t, refused, &SkillLoadResult{})
	decision := AssetAuthorizationDecision{
		Allowed: true, Reason: AuthorizationReasonAllowed,
		GrantID: "grant-1", ReleaseID: "rel-1", ReviewID: "rev-1",
		ObservedAt: time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC),
		Ref:        ref, SubKey: SkillSubKey(ref.ID),
	}
	roundTrip(t, decision, &AssetAuthorizationDecision{})
	// The decision carries no body-bearing field.
	typ := reflect.TypeOf(decision)
	for i := 0; i < typ.NumField(); i++ {
		name := strings.ToLower(typ.Field(i).Name)
		for _, banned := range []string{"body", "content", "prompt", "text"} {
			if strings.Contains(name, banned) {
				t.Fatalf("AssetAuthorizationDecision has body-bearing field %q", typ.Field(i).Name)
			}
		}
	}
}

func roundTrip[T any](t *testing.T, value T, into *T) {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal %T: %v", value, err)
	}
	if err := json.Unmarshal(encoded, into); err != nil {
		t.Fatalf("unmarshal %T: %v", value, err)
	}
	decoded, err := json.Marshal(*into)
	if err != nil {
		t.Fatalf("re-marshal %T: %v", value, err)
	}
	if string(decoded) != string(encoded) {
		t.Fatalf("json round trip changed: %s -> %s", encoded, decoded)
	}
}

// fakeAssetPorts pins the three port interface shapes: one implementation can
// satisfy them with plain data and no governance code.
type fakeAssetPorts struct{}

func (fakeAssetPorts) AuthorizeCapability(context.Context, TrustedCaller, CapabilityAssetRef, string) (AssetAuthorizationDecision, error) {
	return AssetAuthorizationDecision{}, nil
}

func (fakeAssetPorts) ListSkills(context.Context, TrustedCaller) ([]SkillCatalogEntry, error) {
	return nil, nil
}

func (fakeAssetPorts) DescribeSkill(context.Context, TrustedCaller, CapabilityAssetRef) (SkillDescriptor, error) {
	return SkillDescriptor{}, nil
}

func (fakeAssetPorts) LoadSkill(context.Context, TrustedCaller, SkillLoadRequest) (SkillLoadResult, error) {
	return SkillLoadResult{}, nil
}

func TestSkillPortsArePlainInterfaces(t *testing.T) {
	var ports fakeAssetPorts
	var authorizer CapabilityAssetAuthorizer = ports
	var catalog SkillCatalog = ports
	var loader SkillLoader = ports
	if authorizer == nil || catalog == nil || loader == nil {
		t.Fatal("fake ports must satisfy the interfaces")
	}
	shapes := []struct {
		name   string
		typ    reflect.Type
		method []string
	}{
		{"CapabilityAssetAuthorizer", reflect.TypeOf((*CapabilityAssetAuthorizer)(nil)).Elem(), []string{"AuthorizeCapability"}},
		{"SkillCatalog", reflect.TypeOf((*SkillCatalog)(nil)).Elem(), []string{"DescribeSkill", "ListSkills"}},
		{"SkillLoader", reflect.TypeOf((*SkillLoader)(nil)).Elem(), []string{"LoadSkill"}},
	}
	for _, shape := range shapes {
		if shape.typ.Kind() != reflect.Interface || shape.typ.NumMethod() != len(shape.method) {
			t.Fatalf("%s shape = %v", shape.name, shape.typ)
		}
		for index, want := range shape.method {
			if shape.typ.Method(index).Name != want {
				t.Fatalf("%s method[%d] = %s, want %s", shape.name, index, shape.typ.Method(index).Name, want)
			}
		}
	}
}

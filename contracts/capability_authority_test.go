// SPDX-License-Identifier: Apache-2.0

package contracts_test

import (
	"context"
	"encoding/json"
	"errors"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/VERA-Toolkit/VERA-Core/contracts"
)

func fixedObservedAt() time.Time {
	return time.Date(2026, 12, 16, 5, 4, 3, 0, time.UTC)
}

func TestTrustedCallerJSONShape(t *testing.T) {
	caller := contracts.TrustedCaller{
		Subject: "service:vera-agent",
		Roles:   []string{"agent-runtime", "capability-reviewer"},
		Scope:   "scope:task-17",
	}
	raw, err := json.Marshal(caller)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	const want = `{"subject":"service:vera-agent","roles":["agent-runtime","capability-reviewer"],"scope":"scope:task-17"}`
	if string(raw) != want {
		t.Fatalf("TrustedCaller JSON = %s; want %s", raw, want)
	}
	var decoded contracts.TrustedCaller
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !reflect.DeepEqual(decoded, caller) {
		t.Fatalf("round trip = %+v; want %+v", decoded, caller)
	}
}

func TestTrustedActorJSONShape(t *testing.T) {
	actor := contracts.TrustedActor{
		Subject: "builtin-compiler",
		Roles:   []string{"capability-registrar"},
	}
	raw, err := json.Marshal(actor)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	const want = `{"subject":"builtin-compiler","roles":["capability-registrar"]}`
	if string(raw) != want {
		t.Fatalf("TrustedActor JSON = %s; want %s", raw, want)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("unmarshal fields: %v", err)
	}
	if len(fields) != 2 {
		t.Fatalf("TrustedActor JSON fields = %d; want 2: %s", len(fields), raw)
	}
	if _, ok := fields["scope"]; ok {
		t.Errorf("governance actor unexpectedly carries runtime scope: %s", raw)
	}
	var decoded contracts.TrustedActor
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal into TrustedActor: %v", err)
	}
	if !reflect.DeepEqual(decoded, actor) {
		t.Fatalf("round trip = %+v; want %+v", decoded, actor)
	}
}

func TestCapabilityIdentifierTypesAreOpaqueStrings(t *testing.T) {
	type ids struct {
		Release    contracts.ReleaseID    `json:"release_id"`
		Review     contracts.ReviewID     `json:"review_id"`
		Grant      contracts.GrantID      `json:"grant_id"`
		Revocation contracts.RevocationID `json:"revocation_id"`
	}
	original := ids{
		Release:    contracts.ReleaseID("release/任意 值"),
		Review:     contracts.ReviewID("not-a-uuid"),
		Grant:      contracts.GrantID("grant with spaces"),
		Revocation: contracts.RevocationID("revocation:*"),
	}
	raw, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	const want = `{"release_id":"release/任意 值","review_id":"not-a-uuid","grant_id":"grant with spaces","revocation_id":"revocation:*"}`
	if string(raw) != want {
		t.Fatalf("identifier JSON = %s; want %s", raw, want)
	}
	var decoded ids
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !reflect.DeepEqual(decoded, original) {
		t.Fatalf("round trip = %+v; want %+v", decoded, original)
	}
	// Zero values stay plain strings; no non-empty grammar is enforced here.
	zero, err := json.Marshal(ids{})
	if err != nil {
		t.Fatalf("marshal zero: %v", err)
	}
	const wantZero = `{"release_id":"","review_id":"","grant_id":"","revocation_id":""}`
	if string(zero) != wantZero {
		t.Fatalf("zero identifier JSON = %s; want %s", zero, wantZero)
	}
}

func TestAuthorizationReasonClosedSet(t *testing.T) {
	want := []contracts.AuthorizationReason{
		"allowed",
		"capability_release_unknown",
		"capability_release_revoked",
		"capability_review_missing",
		"capability_review_rejected",
		"capability_review_expired",
		"capability_grant_missing",
		"capability_grant_revoked",
	}
	got := contracts.AuthorizationReasons()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("AuthorizationReasons() = %v; want %v", got, want)
	}
	for _, reason := range want {
		if !reason.Valid() {
			t.Errorf("defined reason %q reported invalid", reason)
		}
	}
	bad := []contracts.AuthorizationReason{
		"",
		"allowed ",
		"ALLOWED",
		"capability_denied",
		"capability_unavailable",
		"capability_input_invalid",
		"capability_release_unknown ",
		"unknown",
	}
	for _, reason := range bad {
		if reason.Valid() {
			t.Errorf("undefined reason %q reported valid", reason)
		}
	}
	got[0] = "mutated"
	if again := contracts.AuthorizationReasons(); !reflect.DeepEqual(again, want) {
		t.Fatalf("AuthorizationReasons() aliases package state: %v", again)
	}
}

func TestAuthorizationDecisionJSONShapeAllow(t *testing.T) {
	decision := contracts.AuthorizationDecision{
		Allowed:    true,
		Reason:     contracts.AuthorizationReasonAllowed,
		GrantID:    "grant-001",
		ReleaseID:  "release-001",
		ReviewID:   "review-001",
		ObservedAt: fixedObservedAt(),
		Ref:        validCapabilityRef(),
		SubKey:     "tool:read_file",
	}
	raw, err := json.Marshal(decision)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	const want = `{"allowed":true,"reason":"allowed","grant_id":"grant-001","release_id":"release-001","review_id":"review-001","observed_at":"2026-12-16T05:04:03Z","ref":{"server_id":"server-alpha","version":"2026-07-28","tool_name":"read_file","digest":"opaque digest value; not a hash grammar"},"sub_key":"tool:read_file"}`
	if string(raw) != want {
		t.Fatalf("allow decision JSON = %s; want %s", raw, want)
	}
	var decoded contracts.AuthorizationDecision
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !decoded.ObservedAt.Equal(decision.ObservedAt) || decoded.ObservedAt.Location() != time.UTC {
		t.Fatalf("observed_at round trip = %v; want UTC %v", decoded.ObservedAt, decision.ObservedAt)
	}
	decoded.ObservedAt = decision.ObservedAt
	if !reflect.DeepEqual(decoded, decision) {
		t.Fatalf("round trip = %+v; want %+v", decoded, decision)
	}
}

func TestAuthorizationDecisionJSONShapeDenyOmitsUnmatchedIDs(t *testing.T) {
	decision := contracts.AuthorizationDecision{
		Allowed:    false,
		Reason:     contracts.AuthorizationReasonGrantMissing,
		ReleaseID:  "release-001",
		ObservedAt: fixedObservedAt(),
		Ref:        validCapabilityRef(),
		SubKey:     "tool:read_file",
	}
	raw, err := json.Marshal(decision)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	const want = `{"allowed":false,"reason":"capability_grant_missing","release_id":"release-001","observed_at":"2026-12-16T05:04:03Z","ref":{"server_id":"server-alpha","version":"2026-07-28","tool_name":"read_file","digest":"opaque digest value; not a hash grammar"},"sub_key":"tool:read_file"}`
	if string(raw) != want {
		t.Fatalf("deny decision JSON = %s; want %s", raw, want)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("unmarshal fields: %v", err)
	}
	for _, name := range []string{"grant_id", "review_id"} {
		if _, ok := fields[name]; ok {
			t.Errorf("unmatched %s was not omitted: %s", name, raw)
		}
	}
	for _, name := range []string{"allowed", "reason", "release_id", "observed_at", "ref", "sub_key"} {
		if _, ok := fields[name]; !ok {
			t.Errorf("deny decision lacks %s: %s", name, raw)
		}
	}
}

func TestAuthorizationDecisionJSONShapeDenyWithKnownGrantID(t *testing.T) {
	decision := contracts.AuthorizationDecision{
		Allowed:    false,
		Reason:     contracts.AuthorizationReasonGrantRevoked,
		GrantID:    "grant-001",
		ReleaseID:  "release-001",
		ObservedAt: fixedObservedAt(),
		Ref:        validCapabilityRef(),
		SubKey:     "tool:read_file",
	}
	raw, err := json.Marshal(decision)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	const want = `{"allowed":false,"reason":"capability_grant_revoked","grant_id":"grant-001","release_id":"release-001","observed_at":"2026-12-16T05:04:03Z","ref":{"server_id":"server-alpha","version":"2026-07-28","tool_name":"read_file","digest":"opaque digest value; not a hash grammar"},"sub_key":"tool:read_file"}`
	if string(raw) != want {
		t.Fatalf("deny decision with known grant JSON = %s; want %s", raw, want)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("unmarshal fields: %v", err)
	}
	if string(fields["grant_id"]) != `"grant-001"` {
		t.Errorf("known grant_id = %s; want \"grant-001\"", fields["grant_id"])
	}
	if _, ok := fields["review_id"]; ok {
		t.Errorf("unknown review_id was not omitted: %s", raw)
	}
}

func TestAuthorizationDecisionZeroValueJSON(t *testing.T) {
	var decision contracts.AuthorizationDecision
	if decision.Allowed || decision.Reason.Valid() {
		t.Fatalf("zero decision = %+v; want not allowed and no valid reason", decision)
	}
	raw, err := json.Marshal(decision)
	if err != nil {
		t.Fatalf("marshal zero decision: %v", err)
	}
	const want = `{"allowed":false,"reason":"","observed_at":"0001-01-01T00:00:00Z","ref":{"server_id":"","version":"","tool_name":"","digest":""},"sub_key":""}`
	if string(raw) != want {
		t.Fatalf("zero decision JSON = %s; want %s", raw, want)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("unmarshal fields: %v", err)
	}
	for _, name := range []string{"grant_id", "release_id", "review_id"} {
		if _, ok := fields[name]; ok {
			t.Errorf("empty %s was not omitted from zero decision: %s", name, raw)
		}
	}
}

// The fake below proves only that CapabilityAuthorizer is a plain interface a
// test double can implement: the compile-time assertion is the interface
// check, and the forwarding/error tests show values cross it unchanged. These
// tests are not evidence of any authority behavior.
type fakeCapabilityAuthorizer struct {
	calls    int
	caller   contracts.TrustedCaller
	ref      contracts.CapabilityToolRef
	subKey   string
	decision contracts.AuthorizationDecision
	err      error
}

func (f *fakeCapabilityAuthorizer) Authorize(
	_ context.Context,
	caller contracts.TrustedCaller,
	ref contracts.CapabilityToolRef,
	subKey string,
) (contracts.AuthorizationDecision, error) {
	f.calls++
	f.caller, f.ref, f.subKey = caller, ref, subKey
	return f.decision, f.err
}

var _ contracts.CapabilityAuthorizer = (*fakeCapabilityAuthorizer)(nil)

func TestCapabilityAuthorizerIsImplementableByFake(t *testing.T) {
	ref := validCapabilityRef()
	caller := contracts.TrustedCaller{
		Subject: "service:vera-agent",
		Roles:   []string{"agent-runtime"},
		Scope:   "scope:task-17",
	}
	wantDecision := contracts.AuthorizationDecision{
		Allowed:    true,
		Reason:     contracts.AuthorizationReasonAllowed,
		GrantID:    "grant-001",
		ReleaseID:  "release-001",
		ReviewID:   "review-001",
		ObservedAt: fixedObservedAt(),
		Ref:        ref,
		SubKey:     "tool:read_file",
	}
	fake := &fakeCapabilityAuthorizer{decision: wantDecision}
	var authorizer contracts.CapabilityAuthorizer = fake
	decision, err := authorizer.Authorize(context.Background(), caller, ref, "tool:read_file")
	if err != nil {
		t.Fatalf("fake Authorize error: %v", err)
	}
	if !reflect.DeepEqual(decision, wantDecision) {
		t.Fatalf("decision = %+v; want %+v", decision, wantDecision)
	}
	if fake.calls != 1 {
		t.Errorf("fake calls = %d; want 1", fake.calls)
	}
	if !reflect.DeepEqual(fake.caller, caller) || fake.ref != ref || fake.subKey != "tool:read_file" {
		t.Errorf("fake got caller=%+v ref=%+v subKey=%q", fake.caller, fake.ref, fake.subKey)
	}
}

func TestCapabilityAuthorizerErrorPropagatesFromFake(t *testing.T) {
	boom := errors.New("authority unavailable")
	fake := &fakeCapabilityAuthorizer{
		decision: contracts.AuthorizationDecision{
			Allowed:    true,
			Reason:     contracts.AuthorizationReasonAllowed,
			GrantID:    "grant-001",
			ReleaseID:  "release-001",
			ReviewID:   "review-001",
			ObservedAt: fixedObservedAt(),
		},
		err: boom,
	}
	var authorizer contracts.CapabilityAuthorizer = fake
	_, err := authorizer.Authorize(context.Background(), contracts.TrustedCaller{Subject: "s"}, validCapabilityRef(), "tool:read_file")
	if !errors.Is(err, boom) {
		t.Fatalf("Authorize error = %v; want %v", err, boom)
	}
}

func TestContractsImportsOnlyStandardLibrary(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read contracts dir: %v", err)
	}
	fset := token.NewFileSet()
	parsed := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(".", name), nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		parsed++
		for _, imp := range file.Imports {
			path, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				t.Fatalf("%s import path: %v", name, err)
			}
			if first := strings.SplitN(path, "/", 2)[0]; strings.Contains(first, ".") {
				t.Errorf("%s imports non-standard-library package %q", name, path)
			}
		}
	}
	if parsed == 0 {
		t.Fatal("no contracts source files parsed")
	}
}

// SPDX-License-Identifier: Apache-2.0

package contracts_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/VERA-Toolkit/VERA-Core/contracts"
)

func TestEvidenceKindVocabularyIsPinned(t *testing.T) {
	tests := []struct {
		kind contracts.EvidenceKind
		wire string
	}{
		{contracts.EvidenceCandidateBaselineDiff, "candidate_baseline_diff"},
		{contracts.EvidencePrecheck, "precheck"},
		{contracts.EvidenceVerification, "verification"},
		{contracts.EvidenceUnknownCleanupCost, "unknown_cleanup_cost"},
		{contracts.EvidenceLimitsUncovered, "limits_uncovered"},
	}
	wantOrder := make([]contracts.EvidenceKind, 0, len(tests))
	for _, tc := range tests {
		if string(tc.kind) != tc.wire {
			t.Errorf("EvidenceKind = %q; want wire %q", tc.kind, tc.wire)
		}
		if !tc.kind.Valid() {
			t.Errorf("%q: Valid() = false; want true", tc.kind)
		}
		wantOrder = append(wantOrder, tc.kind)
	}
	if len(tests) != 5 {
		t.Fatalf("evidence kind vocabulary size = %d; want 5", len(tests))
	}
	if got := contracts.EvidenceKinds(); !slices.Equal(got, wantOrder) {
		t.Fatalf("EvidenceKinds() = %v; want %v", got, wantOrder)
	}
	got := contracts.EvidenceKinds()
	got[0] = "mutated"
	if contracts.EvidenceKinds()[0] != contracts.EvidenceCandidateBaselineDiff {
		t.Fatal("EvidenceKinds() exposes the package slice")
	}
	for _, wire := range []string{"", "diff", "cleanup", "precheck ", "Precheck", "tests"} {
		if contracts.EvidenceKind(wire).Valid() {
			t.Errorf("%q: Valid() = true; want false", wire)
		}
	}
}

func TestEvidenceStatusAndDecisionVocabularyIsPinned(t *testing.T) {
	statuses := []struct {
		status contracts.EvidenceStatus
		wire   string
	}{
		{contracts.EvidencePresent, "present"},
		{contracts.EvidenceMissing, "missing"},
		{contracts.EvidenceStale, "stale"},
		{contracts.EvidenceUnknown, "unknown"},
	}
	for _, tc := range statuses {
		if string(tc.status) != tc.wire || !tc.status.Valid() {
			t.Errorf("evidence status %q (valid=%v); want wire %q", tc.status, tc.status.Valid(), tc.wire)
		}
	}
	for _, wire := range []string{"", "absent", "fresh", "Present"} {
		if contracts.EvidenceStatus(wire).Valid() {
			t.Errorf("%q: Valid() = true; want false", wire)
		}
	}
	decisions := []struct {
		decision contracts.Decision
		wire     string
	}{
		{contracts.DecisionAccept, "accept"},
		{contracts.DecisionReject, "reject"},
	}
	for _, tc := range decisions {
		if string(tc.decision) != tc.wire || !tc.decision.Valid() {
			t.Errorf("decision %q (valid=%v); want wire %q", tc.decision, tc.decision.Valid(), tc.wire)
		}
	}
	for _, wire := range []string{"", "approve", "ACCEPT", "reject ", "deny"} {
		if contracts.Decision(wire).Valid() {
			t.Errorf("%q: Valid() = true; want false", wire)
		}
	}
}

func TestEvidenceStructsJSONFieldNamesArePinned(t *testing.T) {
	ref := contracts.EvidenceRef{
		Kind:    contracts.EvidencePrecheck,
		Ref:     "ref:precheck",
		Content: "packet text",
	}
	raw, err := json.Marshal(ref)
	if err != nil {
		t.Fatalf("marshal EvidenceRef: %v", err)
	}
	var fields map[string]string
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("unmarshal EvidenceRef: %v", err)
	}
	wantFields := map[string]string{"kind": "precheck", "ref": "ref:precheck", "content": "packet text"}
	if len(fields) != len(wantFields) {
		t.Fatalf("EvidenceRef JSON fields = %d; want %d: %s", len(fields), len(wantFields), raw)
	}
	for name, value := range wantFields {
		if fields[name] != value {
			t.Errorf("EvidenceRef JSON %s = %q; want %q", name, fields[name], value)
		}
	}
	empty, err := json.Marshal(contracts.EvidenceRef{Kind: contracts.EvidencePrecheck, Ref: "ref:precheck"})
	if err != nil {
		t.Fatalf("marshal EvidenceRef without content: %v", err)
	}
	var emptyFields map[string]json.RawMessage
	if err := json.Unmarshal(empty, &emptyFields); err != nil {
		t.Fatalf("unmarshal EvidenceRef without content: %v", err)
	}
	if _, ok := emptyFields["content"]; ok {
		t.Errorf("empty EvidenceRef content must be omitted: %s", empty)
	}
}

func TestReviewCandidateKeyJSONFieldNamesArePinned(t *testing.T) {
	// ReviewCandidateKey is structure only here; no digest grammar is asserted
	// by this package, so opaque sample values are preserved verbatim.
	key := contracts.ReviewCandidateKey{
		TaskID:         "task-1",
		BaselineCommit: "baseline-commit",
		RepoRef:        "vera-core",
		WriteSetDigest: "opaque-write-set-digest",
		DiffSHA256:     "opaque-diff-digest",
		ManifestSHA256: "opaque-manifest-digest",
	}
	raw, err := json.Marshal(key)
	if err != nil {
		t.Fatalf("marshal ReviewCandidateKey: %v", err)
	}
	var keyFields map[string]string
	if err := json.Unmarshal(raw, &keyFields); err != nil {
		t.Fatalf("unmarshal ReviewCandidateKey: %v", err)
	}
	wantKeyFields := map[string]string{
		"task_id":          key.TaskID,
		"baseline_commit":  key.BaselineCommit,
		"repo_ref":         key.RepoRef,
		"write_set_digest": key.WriteSetDigest,
		"diff_sha256":      key.DiffSHA256,
		"manifest_sha256":  key.ManifestSHA256,
	}
	if len(keyFields) != len(wantKeyFields) {
		t.Fatalf("ReviewCandidateKey JSON fields = %d; want %d: %s", len(keyFields), len(wantKeyFields), raw)
	}
	for name, value := range wantKeyFields {
		if keyFields[name] != value {
			t.Errorf("ReviewCandidateKey JSON %s = %q; want %q", name, keyFields[name], value)
		}
	}
}

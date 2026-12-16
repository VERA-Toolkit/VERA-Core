// SPDX-License-Identifier: Apache-2.0

package contracts_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/VERA-Toolkit/VERA-Core/contracts"
)

const validHex = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func validCandidateKey() contracts.ReviewCandidateKey {
	return contracts.ReviewCandidateKey{
		TaskID:         "task-1",
		BaselineCommit: "0123456789abcdef0123456789abcdef01234567",
		RepoRef:        "vera-core",
		WriteSetDigest: "sha256:" + validHex,
		DiffSHA256:     validHex,
		ManifestSHA256: validHex,
	}
}

func fullEvidence() []contracts.EvidenceRef {
	kinds := contracts.EvidenceKinds()
	refs := make([]contracts.EvidenceRef, 0, len(kinds))
	for _, kind := range kinds {
		refs = append(refs, contracts.EvidenceRef{
			Kind:    kind,
			Ref:     "ref:" + string(kind),
			Content: "content of " + string(kind),
		})
	}
	return refs
}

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

func TestReviewCandidateKeyValidation(t *testing.T) {
	if err := validCandidateKey().Validate(); err != nil {
		t.Fatalf("valid candidate key refused: %v", err)
	}
	tests := []struct {
		name   string
		field  string
		mutate func(*contracts.ReviewCandidateKey)
	}{
		{"missing task_id", "task_id", func(k *contracts.ReviewCandidateKey) { k.TaskID = "" }},
		{"blank task_id", "task_id", func(k *contracts.ReviewCandidateKey) { k.TaskID = "  " }},
		{"missing baseline_commit", "baseline_commit", func(k *contracts.ReviewCandidateKey) { k.BaselineCommit = "" }},
		{"missing repo_ref", "repo_ref", func(k *contracts.ReviewCandidateKey) { k.RepoRef = "" }},
		{"control char in repo_ref", "repo_ref", func(k *contracts.ReviewCandidateKey) { k.RepoRef = "vera\ncore" }},
		{"write set digest bare hex", "write_set_digest", func(k *contracts.ReviewCandidateKey) { k.WriteSetDigest = validHex }},
		{"write set digest uppercase", "write_set_digest", func(k *contracts.ReviewCandidateKey) {
			k.WriteSetDigest = "sha256:" + strings.ToUpper(validHex)
		}},
		{"write set digest short", "write_set_digest", func(k *contracts.ReviewCandidateKey) {
			k.WriteSetDigest = "sha256:" + validHex[:63]
		}},
		{"diff digest uppercase", "diff_sha256", func(k *contracts.ReviewCandidateKey) { k.DiffSHA256 = strings.ToUpper(validHex) }},
		{"diff digest missing", "diff_sha256", func(k *contracts.ReviewCandidateKey) { k.DiffSHA256 = "" }},
		{"manifest digest not hex", "manifest_sha256", func(k *contracts.ReviewCandidateKey) {
			k.ManifestSHA256 = strings.Repeat("z", 64)
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			key := validCandidateKey()
			tc.mutate(&key)
			requireInvalid(t, key.Validate(), tc.field)
		})
	}
}

func TestReviewCandidateKeyJSONFieldNamesArePinned(t *testing.T) {
	key := validCandidateKey()
	raw, err := json.Marshal(key)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var fields map[string]string
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	want := map[string]string{
		"task_id":          key.TaskID,
		"baseline_commit":  key.BaselineCommit,
		"repo_ref":         key.RepoRef,
		"write_set_digest": key.WriteSetDigest,
		"diff_sha256":      key.DiffSHA256,
		"manifest_sha256":  key.ManifestSHA256,
	}
	if len(fields) != len(want) {
		t.Fatalf("candidate key JSON fields = %d; want %d: %s", len(fields), len(want), raw)
	}
	for name, value := range want {
		if fields[name] != value {
			t.Errorf("JSON %s = %q; want %q", name, fields[name], value)
		}
	}
}

func TestValidateReviewEvidenceAcceptsValidPackets(t *testing.T) {
	if err := contracts.ValidateReviewEvidence(fullEvidence(), contracts.DecisionAccept); err != nil {
		t.Fatalf("complete accept packet refused: %v", err)
	}
	if err := contracts.ValidateReviewEvidence(nil, contracts.DecisionReject); err != nil {
		t.Fatalf("reject with no evidence refused: %v", err)
	}
	partial := []contracts.EvidenceRef{{Kind: contracts.EvidencePrecheck, Ref: "summary-only"}}
	if err := contracts.ValidateReviewEvidence(partial, contracts.DecisionReject); err != nil {
		t.Fatalf("reject with partial evidence refused: %v", err)
	}
	// Evidence identity is (kind, reference): the same opaque reference in two
	// different classes is not a duplicate.
	refs := fullEvidence()
	refs[1].Ref = refs[0].Ref
	if err := contracts.ValidateReviewEvidence(refs, contracts.DecisionAccept); err != nil {
		t.Fatalf("same reference in two classes refused: %v", err)
	}
	// The inclusive reference and per-class content bounds are accepted.
	refs = fullEvidence()
	refs[0].Ref = strings.Repeat("r", contracts.MaxEvidenceRefBytes)
	refs[0].Content = strings.Repeat("c", contracts.MaxEvidenceContentBytes)
	if err := contracts.ValidateReviewEvidence(refs, contracts.DecisionAccept); err != nil {
		t.Fatalf("evidence at the inclusive class bound refused: %v", err)
	}
}

func TestValidateReviewEvidenceRejectsInvalidDecision(t *testing.T) {
	for _, decision := range []contracts.Decision{"", "approve", "ACCEPT", "accept "} {
		requireInvalid(t, contracts.ValidateReviewEvidence(fullEvidence(), decision), "decision")
	}
}

func TestValidateReviewEvidenceRejectsInvalidReferencesAndBounds(t *testing.T) {
	large := func(n int) string { return strings.Repeat("c", n) }
	tests := []struct {
		name     string
		field    string
		refs     []contracts.EvidenceRef
		decision contracts.Decision
	}{
		{
			name:  "unknown kind",
			field: "evidence[2].kind",
			refs: func() []contracts.EvidenceRef {
				refs := fullEvidence()
				refs[2].Kind = "tests"
				return refs
			}(),
			decision: contracts.DecisionAccept,
		},
		{
			name:     "unknown kind on reject",
			field:    "evidence[0].kind",
			refs:     []contracts.EvidenceRef{{Kind: "diff", Ref: "r"}},
			decision: contracts.DecisionReject,
		},
		{
			name:  "blank ref",
			field: "evidence[0].ref",
			refs: func() []contracts.EvidenceRef {
				refs := fullEvidence()
				refs[0].Ref = "   "
				return refs
			}(),
			decision: contracts.DecisionAccept,
		},
		{
			name:  "oversized ref",
			field: "evidence[0].ref",
			refs: func() []contracts.EvidenceRef {
				refs := fullEvidence()
				refs[0].Ref = strings.Repeat("r", contracts.MaxEvidenceRefBytes+1)
				return refs
			}(),
			decision: contracts.DecisionAccept,
		},
		{
			name:  "oversized content in one reference",
			field: "evidence[0].content",
			refs: func() []contracts.EvidenceRef {
				refs := fullEvidence()
				refs[0].Content = large(contracts.MaxEvidenceContentBytes + 1)
				return refs
			}(),
			decision: contracts.DecisionAccept,
		},
		{
			name:  "per-class content bound across two references",
			field: "evidence[5].content",
			refs: func() []contracts.EvidenceRef {
				refs := fullEvidence()
				refs[1].Content = large(40 << 10)
				refs = append(refs, contracts.EvidenceRef{
					Kind: contracts.EvidencePrecheck, Ref: "ref:second", Content: large(40 << 10),
				})
				return refs
			}(),
			decision: contracts.DecisionAccept,
		},
		{
			name:  "total content bound across classes",
			field: "evidence[4].content",
			refs: func() []contracts.EvidenceRef {
				refs := fullEvidence()
				for i := range refs {
					refs[i].Content = large(60 << 10)
				}
				return refs
			}(),
			decision: contracts.DecisionAccept,
		},
		{
			name:  "duplicate kind and ref",
			field: "evidence[5].ref",
			refs: func() []contracts.EvidenceRef {
				refs := fullEvidence()
				dup := refs[1]
				dup.Content = "other content"
				return append(refs, dup)
			}(),
			decision: contracts.DecisionAccept,
		},
		{
			name:     "reject content is still bounded",
			field:    "evidence[0].content",
			refs:     []contracts.EvidenceRef{{Kind: contracts.EvidencePrecheck, Ref: "r", Content: large(contracts.MaxEvidenceContentBytes + 1)}},
			decision: contracts.DecisionReject,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			requireInvalid(t, contracts.ValidateReviewEvidence(tc.refs, tc.decision), tc.field)
		})
	}
}

func TestValidateReviewEvidenceAcceptRequiresEveryClassWithContent(t *testing.T) {
	kinds := contracts.EvidenceKinds()
	for _, missing := range kinds {
		refs := make([]contracts.EvidenceRef, 0, len(kinds)-1)
		for _, ref := range fullEvidence() {
			if ref.Kind != missing {
				refs = append(refs, ref)
			}
		}
		ve := requireInvalidRule(t, contracts.ValidateReviewEvidence(refs, contracts.DecisionAccept), "evidence", string(missing))
		if !strings.Contains(ve.Rule, "requires evidence") {
			t.Errorf("missing class %q rule = %q; want requires evidence", missing, ve.Rule)
		}
	}
	for _, kind := range kinds {
		for _, blank := range []string{"   ", ""} {
			refs := fullEvidence()
			for i := range refs {
				if refs[i].Kind == kind {
					refs[i].Content = blank
				}
			}
			ve := requireInvalidRule(t, contracts.ValidateReviewEvidence(refs, contracts.DecisionAccept), "evidence", string(kind))
			if !strings.Contains(ve.Rule, "requires content") {
				t.Errorf("blank content %q rule = %q; want requires content", kind, ve.Rule)
			}
		}
	}
}

func TestReviewBoundsArePinned(t *testing.T) {
	cases := []struct {
		name      string
		got, want int
	}{
		{"schema version", contracts.ReviewRecordSchemaVersion, 1},
		{"identifier bytes", contracts.MaxReviewIdentifierBytes, 256},
		{"evidence ref bytes", contracts.MaxEvidenceRefBytes, 512},
		{"evidence content bytes", contracts.MaxEvidenceContentBytes, 64 << 10},
		{"evidence total content bytes", contracts.MaxEvidenceContentTotalBytes, 256 << 10},
		{"candidate manifest bytes", contracts.MaxCandidateManifestBytes, 1 << 20},
		{"decision list limit", contracts.MaxReviewDecisionListLimit, 100},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Errorf("%s = %d; want %d", tc.name, tc.got, tc.want)
		}
	}
}

// SPDX-License-Identifier: Apache-2.0

package contracts

import (
	"errors"
	"strings"
	"testing"
)

func goldSkillManifest() SkillManifest {
	return SkillManifest{
		SkillID: "dev.skill", Version: "1.0.0", Owner: "dept:qa", Supplier: "dept:supplier",
		SourceURI: "https://example.test/skills/dev.skill", Entry: SkillEntryFile,
		Files: []SkillFile{
			{Path: "SKILL.md", SHA256: "sha256:" + strings.Repeat("a", 64), Bytes: 128},
			{Path: "references/guide.md", SHA256: "sha256:" + strings.Repeat("b", 64), Bytes: 64},
		},
		Scan: &SkillScan{
			RuleVersion: "skill-scan-v1", Verdict: SkillScanAnnotated,
			EvidenceDigest: "sha256:" + strings.Repeat("e", 64),
		},
	}
}

func TestSkillManifestGoldenDigest(t *testing.T) {
	m := goldSkillManifest()
	if err := m.Validate(); err != nil {
		t.Fatalf("valid manifest: %v", err)
	}
	const wantContent = "sha256:997aff645026fdc1bbbb9424dd23ab3fa3305dcff7216fbd2c55d485d945bdbf"
	const wantDigest = "sha256:aacad019ab5d2efb43c54e3b568b5c436b7482af49a872d48b14bc1ad5fa8ae8"
	content, err := m.ContentDigest()
	if err != nil || content != wantContent {
		t.Fatalf("ContentDigest = %q err=%v want %q", content, err, wantContent)
	}
	digest, err := m.Digest()
	if err != nil || digest != wantDigest {
		t.Fatalf("Digest = %q err=%v want %q", digest, err, wantDigest)
	}
	mutations := []struct {
		name   string
		mutate func(*SkillManifest)
	}{
		{"owner", func(m *SkillManifest) { m.Owner = "dept:other" }},
		{"supplier", func(m *SkillManifest) { m.Supplier = "dept:other" }},
		{"source_uri", func(m *SkillManifest) { m.SourceURI = "https://example.test/other" }},
		{"version", func(m *SkillManifest) { m.Version = "2.0.0" }},
		{"skill_id", func(m *SkillManifest) { m.SkillID = "dev.other" }},
		{"file_digest", func(m *SkillManifest) { m.Files[0].SHA256 = "sha256:" + strings.Repeat("c", 64) }},
		{"scan_evidence", func(m *SkillManifest) { m.Scan.EvidenceDigest = "sha256:" + strings.Repeat("f", 64) }},
	}
	for _, tc := range mutations {
		t.Run(tc.name, func(t *testing.T) {
			changed := goldSkillManifest()
			tc.mutate(&changed)
			got, err := changed.Digest()
			if err != nil {
				t.Fatalf("Digest: %v", err)
			}
			if got == wantDigest {
				t.Fatalf("Digest did not change for %s", tc.name)
			}
		})
	}
}

func TestSkillManifestValidationRejectsBadShapes(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*SkillManifest)
	}{
		{"missing-scan", func(m *SkillManifest) { m.Scan = nil }},
		{"quarantine-not-registrable", func(m *SkillManifest) { m.Scan.Verdict = SkillScanQuarantine }},
		{"bad-scan-verdict", func(m *SkillManifest) { m.Scan.Verdict = "other" }},
		{"bad-scan-digest", func(m *SkillManifest) { m.Scan.EvidenceDigest = "sha256:XYZ" }},
		{"missing-owner", func(m *SkillManifest) { m.Owner = " " }},
		{"missing-supplier", func(m *SkillManifest) { m.Supplier = "" }},
		{"blank-source", func(m *SkillManifest) { m.SourceURI = "" }},
		{"space-source", func(m *SkillManifest) { m.SourceURI = "https://example.test/a b" }},
		{"wrong-entry", func(m *SkillManifest) { m.Entry = "README.md" }},
		{"empty-files", func(m *SkillManifest) { m.Files = nil }},
		{"unsorted", func(m *SkillManifest) { m.Files[0], m.Files[1] = m.Files[1], m.Files[0] }},
		{"traversal", func(m *SkillManifest) { m.Files[1].Path = "../guide.md" }},
		{"backslash", func(m *SkillManifest) { m.Files[1].Path = "references\\guide.md" }},
		{"bad-file-digest", func(m *SkillManifest) { m.Files[0].SHA256 = "sha256:XYZ" }},
		{"file-too-large", func(m *SkillManifest) { m.Files[0].Bytes = MaxSkillFileBytes + 1 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := goldSkillManifest()
			tc.mutate(&m)
			if err := m.Validate(); err == nil || !errors.Is(err, ErrInvalid) {
				t.Fatalf("Validate() error = %v, want ErrInvalid", err)
			}
		})
	}
}

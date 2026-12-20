// SPDX-License-Identifier: Apache-2.0

package contracts

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"path"
	"strings"
	"unicode"
)

// SkillEntryFile is the mandatory entry document of a skill release.
const SkillEntryFile = "SKILL.md"

// First-slice bounds for one skill release manifest.
const (
	MaxSkillFiles       = 256
	MaxSkillFileBytes   = 1 << 20 // 1 MiB per file
	MaxSkillTotalBytes  = 4 << 20 // 4 MiB per release
	MaxSkillSourceBytes = 1024
	MaxSkillLabelBytes  = 255
	skillDigestHexBytes = 64
	skillDigestPrefix   = "sha256:"
)

const (
	// SkillScanClean and SkillScanAnnotated are the only scan verdicts a
	// registration manifest may carry. A quarantine verdict is never
	// registrable and is represented only by the host quarantine store.
	SkillScanClean      = "clean"
	SkillScanAnnotated  = "annotated"
	SkillScanQuarantine = "quarantine"
)

// SkillFile is one immutable file entry of a skill release manifest.
type SkillFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
}

// SkillScan is the registration scan receipt bound into the manifest digest.
// RuleVersion names the fixed scanner rule set; Verdict is clean or annotated;
// EvidenceDigest is the deterministic digest computed by the scanner over the
// content identity, rule version, verdict and metadata-only findings. A release
// without this receipt is not a registrable skill manifest.
type SkillScan struct {
	RuleVersion    string `json:"rule_version"`
	Verdict        string `json:"verdict"`
	EvidenceDigest string `json:"evidence_digest"`
}

// SkillManifest is the immutable content and provenance descriptor of one skill
// release. The canonical Digest binds SkillID, Version, Owner, Supplier,
// SourceURI, Entry, Files and the registration Scan receipt. Asset bytes live in
// a host content-addressed store keyed by Digest; the manifest contains no
// asset body.
type SkillManifest struct {
	SkillID   string      `json:"skill_id"`
	Version   string      `json:"version"`
	Owner     string      `json:"owner"`
	Supplier  string      `json:"supplier"`
	SourceURI string      `json:"source_uri"`
	Entry     string      `json:"entry"`
	Files     []SkillFile `json:"files"`
	Scan      *SkillScan  `json:"scan"`
}

// ValidSkillDigest reports whether value uses the canonical skill digest
// spelling: "sha256:" followed by 64 lowercase hexadecimal characters.
func ValidSkillDigest(value string) bool {
	if !strings.HasPrefix(value, skillDigestPrefix) {
		return false
	}
	hexPart := strings.TrimPrefix(value, skillDigestPrefix)
	if len(hexPart) != skillDigestHexBytes {
		return false
	}
	decoded, err := hex.DecodeString(hexPart)
	if err != nil || len(decoded) != sha256.Size {
		return false
	}
	return strings.ToLower(hexPart) == hexPart
}

func safeSkillValue(field, value string, maxBytes int) error {
	if strings.TrimSpace(value) == "" {
		return invalid(field, "required")
	}
	if len(value) > maxBytes {
		return invalid(field, "too long")
	}
	if strings.IndexFunc(value, unicode.IsControl) >= 0 {
		return invalid(field, "must not contain control characters")
	}
	return nil
}

func validSkillPath(p string) bool {
	if p == "" || strings.ContainsRune(p, '\x00') || strings.Contains(p, "\\") {
		return false
	}
	if strings.HasPrefix(p, "/") || strings.HasSuffix(p, "/") {
		return false
	}
	cleaned := path.Clean(p)
	if cleaned != p || cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return false
	}
	for _, segment := range strings.Split(p, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return false
		}
	}
	return true
}

// ValidateContent checks identity, provenance and file invariants without
// requiring the Scan receipt. Registration and load always use Validate;
// ValidateContent exists only so a scanner can examine a content manifest
// before attaching the Scan receipt.
func (m SkillManifest) ValidateContent() error {
	if err := safeSkillValue("skill.skill_id", m.SkillID, 128); err != nil {
		return err
	}
	if err := safeSkillValue("skill.version", m.Version, 128); err != nil {
		return err
	}
	if err := safeSkillValue("skill.owner", m.Owner, MaxSkillLabelBytes); err != nil {
		return err
	}
	if err := safeSkillValue("skill.supplier", m.Supplier, MaxSkillLabelBytes); err != nil {
		return err
	}
	if err := safeSkillValue("skill.source_uri", m.SourceURI, MaxSkillSourceBytes); err != nil {
		return err
	}
	if strings.ContainsAny(m.SourceURI, " \t\r\n") {
		return invalid("skill.source_uri", "must not contain whitespace")
	}
	if m.Entry != SkillEntryFile {
		return invalid("skill.entry", "must equal "+SkillEntryFile)
	}
	if len(m.Files) == 0 {
		return invalid("skill.files", "must not be empty")
	}
	if len(m.Files) > MaxSkillFiles {
		return invalid("skill.files", "too many files")
	}
	var total int64
	entryFound := false
	previous := ""
	for index, file := range m.Files {
		field := "skill.files[" + itoa(index) + "]"
		if !validSkillPath(file.Path) {
			return invalid(field+".path", "must be a normalized relative slash path")
		}
		if index > 0 && file.Path <= previous {
			return invalid(field+".path", "files must be sorted strictly by path")
		}
		previous = file.Path
		if !ValidSkillDigest(file.SHA256) {
			return invalid(field+".sha256", "must be sha256:<64 lowercase hex>")
		}
		if file.Bytes < 0 || file.Bytes > MaxSkillFileBytes {
			return invalid(field+".bytes", "must be within file byte bounds")
		}
		total += file.Bytes
		if total > MaxSkillTotalBytes {
			return invalid("skill.files", "total bytes exceed release bound")
		}
		if file.Path == m.Entry {
			entryFound = true
		}
	}
	if !entryFound {
		return invalid("skill.files", "must include the entry file")
	}
	return nil
}

// Validate checks content invariants plus the required scan receipt.
func (m SkillManifest) Validate() error {
	if err := m.ValidateContent(); err != nil {
		return err
	}
	if m.Scan == nil {
		return invalid("skill.scan", "registration scan receipt is required")
	}
	if err := safeSkillValue("skill.scan.rule_version", m.Scan.RuleVersion, 128); err != nil {
		return err
	}
	switch m.Scan.Verdict {
	case SkillScanClean, SkillScanAnnotated:
	case SkillScanQuarantine:
		return invalid("skill.scan.verdict", "quarantined content is not registrable")
	default:
		return invalid("skill.scan.verdict", "must be clean or annotated")
	}
	if !ValidSkillDigest(m.Scan.EvidenceDigest) {
		return invalid("skill.scan.evidence_digest", "must be sha256:<64 lowercase hex>")
	}
	return nil
}

// ContentDigest returns the deterministic content identity without the Scan
// receipt. A scanner binds its evidence to this identity, not to the final
// manifest digest (which contains the receipt itself).
func (m SkillManifest) ContentDigest() (string, error) {
	if err := m.ValidateContent(); err != nil {
		return "", err
	}
	payload, err := json.Marshal(struct {
		SkillID   string      `json:"skill_id"`
		Version   string      `json:"version"`
		Owner     string      `json:"owner"`
		Supplier  string      `json:"supplier"`
		SourceURI string      `json:"source_uri"`
		Entry     string      `json:"entry"`
		Files     []SkillFile `json:"files"`
	}{m.SkillID, m.Version, m.Owner, m.Supplier, m.SourceURI, m.Entry, m.Files})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(payload)
	return skillDigestPrefix + hex.EncodeToString(sum[:]), nil
}

// Digest returns the canonical content-addressed digest of the complete
// manifest: "sha256:" + SHA-256 over its deterministic JSON representation.
func (m SkillManifest) Digest() (string, error) {
	if err := m.Validate(); err != nil {
		return "", err
	}
	payload, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(payload)
	return skillDigestPrefix + hex.EncodeToString(sum[:]), nil
}

// itoa is a tiny decimal helper local to this file.
func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	var buf [20]byte
	pos := len(buf)
	for value > 0 {
		pos--
		buf[pos] = byte('0' + value%10)
		value /= 10
	}
	return string(buf[pos:])
}

// SPDX-License-Identifier: Apache-2.0

package contracts

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// Capability asset and skill port vocabulary: neutral pure-data shapes and
// read-side interfaces. No governance implementation, storage, SQL or decision
// logic lives in this module; the runtime consumes the catalog and loader
// ports through these types and the composition root injects the
// implementations.

// Capability asset type vocabulary (closed set; only skill is defined here).
const CapabilityAssetTypeSkill = "skill"

// SkillSubKeyPrefix is prepended to a skill id to form its exact grant
// sub_key ("skill:<id>").
const SkillSubKeyPrefix = "skill:"

// SkillSubKey returns the exact sub_key of one skill id.
func SkillSubKey(id string) string { return SkillSubKeyPrefix + id }

// CapabilityAssetRef is the canonical identity of one capability asset (a
// skill release) in authorization, audit and fingerprint records. Type, ID,
// Version and Digest are opaque non-empty strings: neither a digest grammar
// nor a version grammar is interpreted here.
type CapabilityAssetRef struct {
	Type    string `json:"type"`
	ID      string `json:"id"`
	Version string `json:"version"`
	Digest  string `json:"digest"`
}

// Validate checks that all four identity fields are non-empty opaque strings,
// that Type is in the closed asset type set and that ID contains no wildcard.
// It imposes no digest or version grammar.
func (r CapabilityAssetRef) Validate() error {
	for _, field := range []struct{ name, value string }{
		{"type", r.Type}, {"id", r.ID}, {"version", r.Version}, {"digest", r.Digest},
	} {
		if strings.TrimSpace(field.value) == "" {
			return fmt.Errorf("contracts: capability asset ref requires non-empty %s", field.name)
		}
	}
	if r.Type != CapabilityAssetTypeSkill {
		return fmt.Errorf("contracts: capability asset ref type %q is not in the closed set", r.Type)
	}
	if strings.ContainsAny(r.ID, "*?") {
		return fmt.Errorf("contracts: capability asset ref id must not contain wildcards")
	}
	return nil
}

// AssetAuthorizationDecision is the neutral decision echo for one asset
// authorization request. The semantics mirror AuthorizationDecision: a nil
// error with Allowed=true requires non-empty GrantID, ReleaseID and ReviewID;
// a nil error with Allowed=false carries a closed refusal reason; a non-nil
// error is unavailable regardless of the populated decision fields.
type AssetAuthorizationDecision struct {
	Allowed    bool                `json:"allowed"`
	Reason     AuthorizationReason `json:"reason"`
	GrantID    GrantID             `json:"grant_id,omitempty"`
	ReleaseID  ReleaseID           `json:"release_id,omitempty"`
	ReviewID   ReviewID            `json:"review_id,omitempty"`
	ObservedAt time.Time           `json:"observed_at"`
	Ref        CapabilityAssetRef  `json:"ref"`
	SubKey     string              `json:"sub_key"`
}

// CapabilityAssetAuthorizer is the read-side port for capability asset
// authorization (skills). Every call reads the authority's current committed
// facts; the caller identity and scope come from the assembly layer, never
// from a model or from the asset text.
type CapabilityAssetAuthorizer interface {
	AuthorizeCapability(ctx context.Context, caller TrustedCaller, ref CapabilityAssetRef, subKey string) (AssetAuthorizationDecision, error)
}

// SkillCatalogEntry is one directory row: identity and a short description
// only, never body content.
type SkillCatalogEntry struct {
	Ref              CapabilityAssetRef `json:"ref"`
	Name             string             `json:"name"`
	ShortDescription string             `json:"short_description"`
	SourceLevel      string             `json:"source_level"`
}

// SkillDescriptor is the on-demand detail row: frontmatter metadata and file
// paths only, never file contents.
type SkillDescriptor struct {
	Ref           CapabilityAssetRef `json:"ref"`
	Name          string             `json:"name"`
	Version       string             `json:"version"`
	Description   string             `json:"description"`
	License       string             `json:"license,omitempty"`
	Compatibility string             `json:"compatibility,omitempty"`
	Files         []string           `json:"files"`
	HasScripts    bool               `json:"has_scripts"`
}

// SkillLoadRequest is one host-selected skill load request for the trusted
// caller. Scope is the trusted project/task scope filled by the runtime from
// the turn scope; it is never model-supplied.
type SkillLoadRequest struct {
	Ref    CapabilityAssetRef `json:"ref"`
	SubKey string             `json:"sub_key"`
	Scope  string             `json:"scope"`
}

// SkillContentFile is one reference file inlined in an admitted skill block.
type SkillContentFile struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// SkillContent is the admitted, digest-verified skill text to be assembled as
// a non-system context block. It carries the provenance labels required for
// the block (source level, freshness, exact ref and digest). Scripts are
// listed by path only: they are never inlined here and never executed here.
type SkillContent struct {
	Ref         CapabilityAssetRef `json:"ref"`
	Name        string             `json:"name"`
	Version     string             `json:"version"`
	Digest      string             `json:"digest"`
	SourceLevel string             `json:"source_level"`
	Freshness   string             `json:"freshness"`
	LowTrust    bool               `json:"low_trust"`
	Entry       string             `json:"entry"`
	Files       []SkillContentFile `json:"files,omitempty"`
	Scripts     []string           `json:"scripts,omitempty"`
	Truncated   bool               `json:"truncated,omitempty"`
}

// SkillLoadResult is the outcome of one load request. Admitted=false carries
// a closed refusal code in Reason and no content; Admitted=true carries the
// content and an empty Reason.
type SkillLoadResult struct {
	Admitted bool          `json:"admitted"`
	Reason   string        `json:"reason,omitempty"`
	Content  *SkillContent `json:"content,omitempty"`
}

// SkillCatalog is the discovery and description read port:
//   - ListSkills returns directory rows only (no body), so a host can show
//     what exists without loading anything;
//   - DescribeSkill returns the metadata detail of one asset on demand
//     (frontmatter fields and file paths, still no body).
//
// Being listed is not being loadable: LoadSkill always goes through
// CapabilityAssetAuthorizer.
type SkillCatalog interface {
	ListSkills(ctx context.Context, caller TrustedCaller) ([]SkillCatalogEntry, error)
	DescribeSkill(ctx context.Context, caller TrustedCaller, ref CapabilityAssetRef) (SkillDescriptor, error)
}

// SkillLoader is the controlled load port. LoadSkill authorizes, retrieves
// and verifies one exact asset for the trusted caller; it is fail-closed and
// never falls back to an uncontrolled copy.
type SkillLoader interface {
	LoadSkill(ctx context.Context, caller TrustedCaller, req SkillLoadRequest) (SkillLoadResult, error)
}

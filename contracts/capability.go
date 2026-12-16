// SPDX-License-Identifier: Apache-2.0

package contracts

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// MaxCapabilityAliasBytes bounds a capability or tool display alias. An alias
// is presentation text only: it is never an authorization, audit or
// fingerprint identity, and this package provides no field that turns it into
// one.
const MaxCapabilityAliasBytes = 64

// CapabilityToolRef is the canonical identity of one capability tool in
// authorization, audit and fingerprint records. Version is an opaque release
// version string, not an integer; Digest is the canonical prefixed SHA-256 of
// the reviewed tool definition. A display alias is not part of this identity.
type CapabilityToolRef struct {
	ServerID string `json:"server_id"`
	Version  string `json:"version"`
	ToolName string `json:"tool_name"`
	Digest   string `json:"digest"`
}

// Validate checks that every identity field is present and control-free and
// that Digest uses the canonical "sha256:<64 lowercase hex>" spelling. It
// places no integer or semantic-version grammar on Version.
func (r CapabilityToolRef) Validate() error {
	if err := validateLabel("server_id", r.ServerID); err != nil {
		return err
	}
	if err := validateLabel("version", r.Version); err != nil {
		return err
	}
	if err := validateLabel("tool_name", r.ToolName); err != nil {
		return err
	}
	if !isPrefixedSHA256(r.Digest) {
		return invalid("digest", `must be "sha256:" followed by 64 lowercase hex digits`)
	}
	return nil
}

// ValidateCapabilityAlias checks display alias text: absent (empty) is valid,
// otherwise the alias must be non-blank valid UTF-8, at most
// MaxCapabilityAliasBytes bytes, and control-free.
func ValidateCapabilityAlias(alias string) error {
	if alias == "" {
		return nil
	}
	if len(alias) > MaxCapabilityAliasBytes {
		return invalid("alias", fmt.Sprintf("must be at most %d bytes", MaxCapabilityAliasBytes))
	}
	if !utf8.ValidString(alias) {
		return invalid("alias", "must be valid UTF-8")
	}
	if strings.TrimSpace(alias) == "" {
		return invalid("alias", "must not be blank when present")
	}
	if strings.IndexFunc(alias, unicode.IsControl) >= 0 {
		return invalid("alias", "must not contain control characters")
	}
	return nil
}

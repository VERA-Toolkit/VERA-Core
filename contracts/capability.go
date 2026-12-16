// SPDX-License-Identifier: Apache-2.0

package contracts

import (
	"fmt"
)

// MaxCapabilityAliasBytes bounds a capability or tool display alias. An alias
// is presentation text only: it is never an authorization, audit or
// fingerprint identity, and this package provides no field that turns it into
// one.
const MaxCapabilityAliasBytes = 64

// CapabilityToolRef is the canonical identity of one capability tool in
// authorization, audit and fingerprint records. Version and Digest are opaque
// non-empty strings: version is not an integer and digest spelling is not
// interpreted here. A display alias is not part of this identity.
type CapabilityToolRef struct {
	ServerID string `json:"server_id"`
	Version  string `json:"version"`
	ToolName string `json:"tool_name"`
	Digest   string `json:"digest"`
}

// Validate checks only that all four identity fields are non-empty opaque
// strings. It imposes no digest grammar and no integer or semantic-version
// grammar on Version.
func (r CapabilityToolRef) Validate() error {
	if err := required("server_id", r.ServerID); err != nil {
		return err
	}
	if err := required("version", r.Version); err != nil {
		return err
	}
	if err := required("tool_name", r.ToolName); err != nil {
		return err
	}
	return required("digest", r.Digest)
}

// ValidateCapabilityAlias checks only the display alias byte bound: absent
// (empty) is valid and any value of at most MaxCapabilityAliasBytes bytes is
// valid. Alias text is otherwise opaque; no encoding, blank or control rule is
// imposed here.
func ValidateCapabilityAlias(alias string) error {
	if len(alias) > MaxCapabilityAliasBytes {
		return invalid("alias", fmt.Sprintf("must be at most %d bytes", MaxCapabilityAliasBytes))
	}
	return nil
}

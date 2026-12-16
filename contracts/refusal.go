// SPDX-License-Identifier: Apache-2.0

package contracts

// RefusalCode is the closed five-code refusal vocabulary of the turn/run and
// session-input contract. The wire also carries a narrower bounded reason
// label next to the code; reason labels are endpoint-specific and are not
// closed by this package. Wider local development surfaces may emit extension
// codes outside this frozen set; consumers must treat an unrecognized code as
// an unclassified refusal, never as success and never by rewriting it into one
// of the five.
type RefusalCode string

const (
	// RefusalInvalid means the request or query is structurally or
	// combinatorially illegal.
	RefusalInvalid RefusalCode = "invalid"
	// RefusalUnsupported means a version, kind, shape or capability is not
	// supported.
	RefusalUnsupported RefusalCode = "unsupported"
	// RefusalDenied means the caller is not permitted, or the target is not
	// attributable to its scope. Existence is never revealed.
	RefusalDenied RefusalCode = "denied"
	// RefusalConflict means the same identity was seen with different content,
	// target or premise, or the request conflicts with a persisted fact.
	RefusalConflict RefusalCode = "conflict"
	// RefusalUnavailable means a dependency or referenced content is not
	// currently available; it is not a structural or permission problem.
	RefusalUnavailable RefusalCode = "unavailable"
)

var refusalCodes = [...]RefusalCode{
	RefusalInvalid,
	RefusalUnsupported,
	RefusalDenied,
	RefusalConflict,
	RefusalUnavailable,
}

// RefusalCodes returns the frozen five refusal codes in contract order.
func RefusalCodes() []RefusalCode { return append([]RefusalCode(nil), refusalCodes[:]...) }

// Valid reports whether c is one of the frozen five refusal codes.
func (c RefusalCode) Valid() bool {
	switch c {
	case RefusalInvalid, RefusalUnsupported, RefusalDenied, RefusalConflict, RefusalUnavailable:
		return true
	default:
		return false
	}
}

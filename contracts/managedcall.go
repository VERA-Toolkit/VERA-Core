// SPDX-License-Identifier: Apache-2.0

package contracts

// ManagedCallErrorCode is the closed error-code set of the managed-call v1
// wire as frozen by docs/specs/managed-call-v1-wire.md section 5. It is a
// separate protocol vocabulary from RefusalCode: the same spelling (for
// example capacity_denied) does not make the two codes interchangeable.
//
// The current Router admission slice emits only invalid_envelope,
// unauthenticated, binding_conflict, unsupported_contract,
// unsupported_protocol, recording_unavailable and verification_unavailable.
// The rest are part of the frozen spec but are not emitted yet. Router-local
// development codes such as not_admitted, dispatch_conflict and
// configuration_unavailable are not members of this frozen set.
type ManagedCallErrorCode string

const (
	ManagedCallErrorInvalidEnvelope         ManagedCallErrorCode = "invalid_envelope"
	ManagedCallErrorUnauthenticated         ManagedCallErrorCode = "unauthenticated"
	ManagedCallErrorForbidden               ManagedCallErrorCode = "forbidden"
	ManagedCallErrorBindingConflict         ManagedCallErrorCode = "binding_conflict"
	ManagedCallErrorPositionConflict        ManagedCallErrorCode = "position_conflict"
	ManagedCallErrorGenerationClosed        ManagedCallErrorCode = "generation_closed"
	ManagedCallErrorUnsupportedContract     ManagedCallErrorCode = "unsupported_contract"
	ManagedCallErrorUnsupportedProtocol     ManagedCallErrorCode = "unsupported_protocol"
	ManagedCallErrorRecordingUnavailable    ManagedCallErrorCode = "recording_unavailable"
	ManagedCallErrorVerificationUnavailable ManagedCallErrorCode = "verification_unavailable"
	ManagedCallErrorCapacityDenied          ManagedCallErrorCode = "capacity_denied"
	ManagedCallErrorResourceDenied          ManagedCallErrorCode = "resource_denied"
	ManagedCallErrorOperationTimeout        ManagedCallErrorCode = "operation_timeout"
)

var managedCallErrorCodes = [...]ManagedCallErrorCode{
	ManagedCallErrorInvalidEnvelope,
	ManagedCallErrorUnauthenticated,
	ManagedCallErrorForbidden,
	ManagedCallErrorBindingConflict,
	ManagedCallErrorPositionConflict,
	ManagedCallErrorGenerationClosed,
	ManagedCallErrorUnsupportedContract,
	ManagedCallErrorUnsupportedProtocol,
	ManagedCallErrorRecordingUnavailable,
	ManagedCallErrorVerificationUnavailable,
	ManagedCallErrorCapacityDenied,
	ManagedCallErrorResourceDenied,
	ManagedCallErrorOperationTimeout,
}

// ManagedCallErrorCodes returns the frozen managed-call v1 error codes.
func ManagedCallErrorCodes() []ManagedCallErrorCode {
	return append([]ManagedCallErrorCode(nil), managedCallErrorCodes[:]...)
}

// Valid reports whether c is one of the frozen managed-call v1 error codes.
func (c ManagedCallErrorCode) Valid() bool {
	switch c {
	case ManagedCallErrorInvalidEnvelope, ManagedCallErrorUnauthenticated,
		ManagedCallErrorForbidden, ManagedCallErrorBindingConflict,
		ManagedCallErrorPositionConflict, ManagedCallErrorGenerationClosed,
		ManagedCallErrorUnsupportedContract, ManagedCallErrorUnsupportedProtocol,
		ManagedCallErrorRecordingUnavailable, ManagedCallErrorVerificationUnavailable,
		ManagedCallErrorCapacityDenied, ManagedCallErrorResourceDenied,
		ManagedCallErrorOperationTimeout:
		return true
	default:
		return false
	}
}

// ManagedCallResult is the closed result discriminator of a non-streaming
// managed-call v1 answer as frozen by docs/specs/managed-call-v1-wire.md.
// The current Router implements accepted, found, unknown and error;
// acknowledged is part of the frozen spec but has no implementation yet.
type ManagedCallResult string

const (
	ManagedCallResultAccepted     ManagedCallResult = "accepted"
	ManagedCallResultFound        ManagedCallResult = "found"
	ManagedCallResultUnknown      ManagedCallResult = "unknown"
	ManagedCallResultAcknowledged ManagedCallResult = "acknowledged"
	ManagedCallResultError        ManagedCallResult = "error"
)

var managedCallResults = [...]ManagedCallResult{
	ManagedCallResultAccepted,
	ManagedCallResultFound,
	ManagedCallResultUnknown,
	ManagedCallResultAcknowledged,
	ManagedCallResultError,
}

// ManagedCallResults returns the five managed-call v1 result discriminators.
func ManagedCallResults() []ManagedCallResult {
	return append([]ManagedCallResult(nil), managedCallResults[:]...)
}

// Valid reports whether r is one of the five managed-call v1 results.
func (r ManagedCallResult) Valid() bool {
	switch r {
	case ManagedCallResultAccepted, ManagedCallResultFound, ManagedCallResultUnknown,
		ManagedCallResultAcknowledged, ManagedCallResultError:
		return true
	default:
		return false
	}
}

// SPDX-License-Identifier: Apache-2.0

// Package contracts is the neutral wire vocabulary shared by VERA modules.
//
// It defines wire-level Go types, constants and validation for the run event
// and state vocabulary, refusal codes, human-review evidence identifiers,
// controlled-change gate statuses, the CapabilityToolRef identity and the
// frozen managed-call v1 result and error codes. The package owns no domain
// behavior: no service, runtime, authorization, persistence or HTTP handling
// lives here, and it depends only on the standard library.
//
// # Forward compatibility
//
// Closed vocabularies (run states, refusal codes, evidence kinds, gate and
// verification statuses, managed-call error codes) reject values they do not
// define. Event types are deliberately different: a consumer must accept an
// unknown event type as a forward-compatible non-terminal event, preserve its
// payload, and keep reading. EventType.Terminal reports true only for the four
// known terminal types; an unknown type is never terminal. An envelope is still
// validated structurally (required identity fields, positive seq, matching
// event_id, well-formed optional fields).
//
// # Validation
//
// Validate methods and functions return *ValidationError wrapping ErrInvalid.
// Callers use errors.Is(err, ErrInvalid) and errors.As to classify a failure
// and locate the offending JSON field.
package contracts

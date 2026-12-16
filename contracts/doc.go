// SPDX-License-Identifier: Apache-2.0

// Package contracts is the neutral wire vocabulary candidate shared across
// VERA modules.
//
// Scope: types, constants and light structural validation for the run event
// envelope and event/run/stop vocabularies, refusal codes, review evidence
// identifiers and structures, controlled-change gate and verification
// vocabularies, the CapabilityToolRef identity, neutral capability-authorizer
// contracts (TrustedCaller, TrustedActor, AuthorizationDecision,
// AuthorizationReason, CapabilityAuthorizer and opaque capability-authority
// IDs), and the frozen managed-call v1 result and error codes. It owns no
// domain rules, review-packet validation, normalization, persistence,
// transport, authorization decisions or enforcement, and depends only on the
// standard library.
//
// # Provenance and status
//
// This branch is a contract candidate: vera-agent, vera-client and vera-router
// do not import it yet. Most constants are extracted from the current Agent
// and Client wire dictionaries; the managed-call codes/results mirror the
// frozen docs/specs/managed-call-v1-wire.md spec; the capability-authorizer
// contracts freeze the CA-1 assignment slice (2026-12-16), derived with
// deviations from the non-frozen design proposal
// docs/specs/capability-authority-first-slice.md v2.1 (pending lead/owner
// decision), and have no authority implementation, storage or runtime wiring
// in this module; unknown-event pass-through is a proposed target rule
// pending wiring implementation and owner confirmation.
// contracts/README.md records provenance per
// vocabulary and the known wiring gaps. In particular, the current vera-client
// runwire has an 11-type closed event set and runstream.go returns
// ErrStreamProtocol for an unknown event type; that gap must be closed by the
// wiring task.
//
// # Forward compatibility (proposed target)
//
// Closed vocabularies reject values they do not define. Event types are
// deliberately open: under the proposed target contract a consumer accepts an
// unknown event type as forward-compatible and non-terminal, preserves its
// payload and keeps reading. EventType.Terminal reports true only for the four
// known terminal types; an unknown type is never terminal. The envelope is
// still validated structurally (required identity fields, positive seq,
// matching event_id, well-formed optional fields).
//
// # Validation
//
// Validate methods return *ValidationError wrapping ErrInvalid. Callers use
// errors.Is(err, ErrInvalid) and errors.As to classify a failure and locate the
// offending JSON field. Validation is limited to structural checks; domain
// rules (review-packet bounds, digest grammars, reason vocabularies) stay in
// their owning modules.
//
// Capability-authorizer JSON tags are CA-1-frozen serialization names for
// outbound decisions and evidence records, not an inbound model/HTTP decoding
// shape; trusted caller and actor values are built by the composition root.
package contracts

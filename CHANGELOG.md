# Changelog

## Unreleased

- Add the neutral `contracts` wire vocabulary (run events and states, refusal
  codes, review evidence identifiers, gate and verification statuses,
  `CapabilityToolRef`, managed-call v1 error codes and results) with
  light structural validation and contract tests. This is a contract candidate
  only; no consumer module imports it yet.
- Add CA-1 neutral capability-authorizer contracts: `TrustedCaller`,
  `TrustedActor`, `AuthorizationDecision`, the closed nine-value (8 + input_invalid errata)
  `AuthorizationReason`, the read-only `CapabilityAuthorizer` interface and
  opaque `ReleaseID`/`ReviewID`/`GrantID`/`RevocationID` string types, with
  JSON-shape, closed-set, fake-implementer and standard-library-only tests.
  Contract shapes only; no authority implementation, storage or runtime
  wiring.
- Narrow the candidate after review: `CapabilityToolRef` version and digest are
  opaque non-empty strings and the alias checks only its 64-byte limit; split
  the four-value `GateVerification` from the six-value `VerificationStatus`;
  keep review evidence to vocabulary and structures only (review-packet
  validation and bounds stay in `m3review`); document provenance and the
  current Client unknown-event wiring gap.
- Local Go module bootstrap; `primitives/` remains a placeholder.

# contracts

Neutral wire contract package:
`github.com/VERA-Toolkit/VERA-Core/contracts`.

Only cross-module wire vocabulary, Go types, constants and side-effect-free
validation live here. The package imports the standard library only, performs
no I/O, and owns no domain state machine, authorization decision, persistence
or transport.

## Vocabulary

| File | Exports | Wire vocabulary |
|---|---|---|
| `event.go` | `EventType`, `EventClass`, `EventEnvelope`, `EventTypes`, `EventID` | 13 run event types; 4 are terminal. Envelope fields `event_id`, `run_id`, `turn_id`, `seq`, `type`, optional `at` and `payload`. |
| `run.go` | `RunState`, `StopOutcome`, `MessageState`, `RunStates`, `MessageRoleAssistant` | 7 run states (4 terminal, 3 active); 4 Stop outcomes; 2 message states. |
| `refusal.go` | `RefusalCode`, `RefusalCodes` | Frozen five-code refusal set: `invalid`, `unsupported`, `denied`, `conflict`, `unavailable`. |
| `evidence.go` | `EvidenceKind`, `EvidenceStatus`, `Decision`, `EvidenceRef`, `ReviewCandidateKey`, `EvidenceKinds`, `ValidateReviewEvidence` | Five mandatory review evidence classes, four evidence statuses, `accept`/`reject`, candidate key fields and shared review bounds. |
| `m3.go` | `GateStatus`, `VerificationStatus`, `Gate`, `GateStatuses` | 8 controlled-change gate statuses and 7 verification statuses. |
| `capability.go` | `CapabilityToolRef`, `ValidateCapabilityAlias`, `MaxCapabilityAliasBytes` | Canonical `{server_id, version, tool_name, digest}` identity; opaque version; alias is presentation text only, never identity. |
| `managedcall.go` | `ManagedCallErrorCode`, `ManagedCallResult`, `ManagedCallErrorCodes`, `ManagedCallResults` | Frozen managed-call v1 13-code error set and 5 result discriminators. |
| `validate.go` | `ErrInvalid`, `ValidationError` | Shared validation error contract: `errors.Is(err, ErrInvalid)` and `errors.As(err, &ValidationError)` for the offending wire field. |

## Forward compatibility

Event types are deliberately open. `EventType.Valid` reports whether this
version of the contract knows the type, while `EventType.Class` returns
`EventClassUnknown`, `EventClassKnownNonTerminal` or `EventClassKnownTerminal`.
`EventType.Terminal` is true only for `turn.completed`, `turn.stopped`,
`turn.failed` and `turn.unknown`.

Consumers must:

- accept an unknown event type as a non-terminal event and keep reading; it is
  not a stream protocol error;
- preserve the unknown event and its payload untouched so a later consumer or
  log can still read it;
- end the run only on a known terminal event or an explicit stream end
  (including a documented gap, resume-unavailable or truncated end), never by
  guessing that an unknown event is terminal.

An unknown event in an otherwise invalid envelope is still refused:
`EventEnvelope.Validate` checks required identity fields, positive `seq`,
`event_id == run_id + ":" + seq`, a well-formed optional RFC 3339 `at`, and
valid JSON for a present `payload`.

Every other vocabulary in this package is closed. An unknown run state,
refusal code, evidence kind, gate status, verification status or managed-call
error code is not valid and must not be folded into a known value. The
managed-call v1 error set and `RefusalCode` are separate vocabularies even
where a spelling overlaps.

## Validation

- `EventEnvelope.Validate`, `ReviewCandidateKey.Validate`, `Gate.Validate` and
  `CapabilityToolRef.Validate` return `*ValidationError` wrapping `ErrInvalid`.
- `ValidateReviewEvidence` enforces the shared review-packet rules: valid
  decision, valid evidence class, non-blank reference up to 512 bytes, content
  bounds per reference/class/total, unique `(kind, ref)`, and all five classes
  with non-blank content for `accept`. `reject` may carry no evidence.
- `ValidateCapabilityAlias` accepts an absent (empty) alias or non-blank valid
  UTF-8 text up to 64 bytes without control characters.
- Candidate key digests: `diff_sha256` and `manifest_sha256` are 64 lowercase
  hex digits; `write_set_digest`, like `CapabilityToolRef.Digest`, is
  `sha256:` followed by 64 lowercase hex digits.

## Consuming the package

Consumers should import these types and constants instead of re-declaring
wire literals. A module that wants to keep its existing exported names can
alias them to the contract, for example
`type RunState = contracts.RunState` and
`const RunStateCompleted = contracts.RunStateCompleted`, so validation and
comparison use one definition.

## Non-goals

No domain state machines, authorization, persistence, HTTP handlers, tool
execution, tool-disposition/precheck/knowledge-axis vocabularies, or generated
JSON Schema files are included until a real consumer needs them.

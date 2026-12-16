# contracts

Neutral wire contract **candidate**:
`github.com/VERA-Toolkit/VERA-Core/contracts`.

**Status: contract candidate only.** No consumer (`vera-agent`, `vera-client`,
`vera-router`) imports this package yet and no runtime behavior changes here.
This branch does not complete Candidate #3 until the consumers are wired and
verified against real fixtures. See the GAP below.

The package owns only cross-module wire vocabulary, Go types, constants and
light structural validation. It owns no domain rules, review-packet validation,
normalization, digest grammars, persistence or transport, and depends only on
the standard library.

## Provenance

- **Current implementation fact**: extracted from the current Agent, Client or
  Router source in this repository.
- **Frozen spec**: copied from a frozen specification document.
- **Proposed target**: a proposed contract direction that current consumers do not implement yet; it is pending wiring implementation and owner confirmation (or the final wiring decision).

| Vocabulary | Provenance | Notes |
|---|---|---|
| Event types (13) | Current Agent implementation + proposed target | Agent `kernel/runflow/types.go` defines 13, including compaction. Current Client `runwire.go` defines 11 and `runstream.go` rejects an unknown type with `ErrStreamProtocol` (GAP below). |
| EventEnvelope, EventID | Current Agent/Client wire shape (`devhttp/runflow.go`, `runwire.go`, `runstream.go`) | Shape only. The extra checks in `EventEnvelope.Validate` (required `turn_id`, strict `event_id == run_id:seq`, optional `at` RFC3339, optional `payload` valid JSON) are candidate-added structural guards, not existing consumer enforcement. |
| RunState (7), StopOutcome (4), MessageState (2) | Current Agent/Client wire | Terminal/active classification mirrors Agent and Client. |
| RefusalCode (5) | Current turn/run/session-input contract | Scope is limited to that contract; extension codes below are not members. |
| EvidenceKind (5), Decision (2), EvidenceRef | Current Agent `m3review/decision.go` + Client `reviewwire.go` | Vocabulary and reference struct only; no packet validator in core. |
| EvidenceStatus (4) | Current Agent `devhttp/m3host.go` evidence read | Enum only. |
| ReviewCandidateKey | Current Agent `m3workspace.CandidateKey` + Client `reviewwire.go` | Structure only (field names and JSON tags); no validation or digest grammar. |
| GateStatus (8), GateVerification (4) | Current Agent `devhttp/m3run.go` gate wire | A gate carries only these four verification values. |
| VerificationStatus (6) | Current Agent `m3verify` fixed-verification outcome | Different dimension from GateVerification: includes `timed_out`, `cancelled`, `unknown`; `error` is gate-only. |
| CapabilityToolRef, alias limit | Frozen spec F2 (`docs/specs/sl1-sl3-self-bootstrap.md`) shape | `server_id`, `version`, `tool_name`, `digest` are opaque non-empty strings; version is not an integer; digest has no grammar in core; alias checks only the 64-byte limit. No capability-authority consumer exists yet. |
| ManagedCallErrorCode (13), ManagedCallResult (5) | Frozen spec `docs/specs/managed-call-v1-wire.md` sections 3 and 5 | Current Router emits only 4 results (`acknowledged` is not implemented) and 7 of 13 codes; see below. |

### Refusal scope and extension codes

`RefusalCode` is the frozen five-code set of the **turn/run and session-input**
contract only. The M3 development surface uses extension codes `cancelled` and
`not_configured`, and the client synthesizes `capacity_denied` for an HTTP 429
answer. Those three are outside the five-code closed set and
`RefusalCode.Valid` rejects them. Reason labels next to the code are
endpoint-specific and are not closed by this package.

### Managed-call v1: frozen spec vs current Router

The frozen spec defines 13 error codes and 5 result discriminators. Current
Router implementation facts:

- **Emitted error codes (7 of 13)**: `invalid_envelope`, `unauthenticated`,
  `binding_conflict`, `unsupported_contract`, `unsupported_protocol`,
  `recording_unavailable`, `verification_unavailable`. The other six
  (`forbidden`, `position_conflict`, `generation_closed`, `capacity_denied`,
  `resource_denied`, `operation_timeout`) are frozen spec members not emitted
  by the current Router admission slice.
- **Emitted results (4 of 5)**: `accepted`, `found`, `unknown`, `error`.
  `acknowledged` is in the frozen spec but has no implementation yet.
- Router-local development codes (`not_admitted`, `dispatch_conflict`,
  `configuration_unavailable`) are not members of the frozen set.

## Forward compatibility: proposed target vs current GAP

**Proposed target (pending wiring implementation and owner confirmation):** an
unknown, non-terminal event type may be passed through forward-compatibly. A
consumer accepts the event, preserves its payload, keeps reading, and ends the
run only on a known terminal event or an explicit stream end/gap.
`EventType.Terminal` is true only for `turn.completed`, `turn.stopped`,
`turn.failed` and `turn.unknown`.

**Current GAP (not yet implemented):** the current `vera-client` `runwire.go`
still defines an 11-type closed set and `runstream.go` returns
`ErrStreamProtocol` for an unknown event type. The wiring task must delete or
change that check and its old tests, and verify the behavior with real fixtures
(such as `context.compacted` and `context.compaction_failed`). Until that
lands, those two events still break the old Client stream and this package is
only a contract candidate.

## Validation

- `EventEnvelope.Validate` checks required identity fields, positive `seq`,
  non-blank `type`, `event_id == run_id + ":" + seq`, optional RFC 3339 `at`
  and valid JSON for a present `payload`. It does not require `type` to be
  known.
- `Gate.Validate` checks only that `status` is a `GateStatus` and
  `verification` is a `GateVerification` (4 values). `reason` is optional and
  is not inspected or validated by this package.
- `CapabilityToolRef.Validate` checks only that all four identity fields are
  non-empty opaque strings. It imposes no digest grammar and no integer or
  semantic-version grammar on `version`.
- `ValidateCapabilityAlias` checks only `len(alias) <= 64` bytes; empty is
  valid and no UTF-8, blank or control-character rule is added.
- Validation failures return `*ValidationError` wrapping `ErrInvalid`; use
  `errors.Is` and `errors.As` for the offending JSON field.

Not in this package: review evidence packet validation, evidence bounds,
normalization, accept/reject completeness, candidate-key digest grammar and
gate reason vocabularies. Those remain owned by `m3review`, `m3workspace`,
the M3 host and the frozen specs.

## Tests

Contract tests pin literal wire spellings, fixed JSON event-envelope vectors,
the historical literal snapshot comparison (Agent 13 vs Client 11), and the two
compaction events. The consumer lists in the test are fixed snapshots, not a
live check of consumer source. Statement coverage of this package is **not**
fidelity evidence and does not prove consumer compatibility; real consumer
wiring and fixture verification are still required.

## Consuming the package

Consumers should import these types and constants instead of re-declaring wire
literals. A module that wants to keep existing exported names can alias them:
`type RunState = contracts.RunState` and
`const RunStateCompleted = contracts.RunStateCompleted`.

## Non-goals

No domain state machines, review-packet rules or bounds, digest grammars,
authorization, persistence, HTTP handlers, tool execution, or generated JSON
Schema files are included until a real consumer needs them.

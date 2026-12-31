# contracts

Neutral wire contract **candidate**:
`github.com/VERA-Toolkit/VERA-Core/contracts`.

**Status: contract candidate only.** The published main-repo pins
(`vera-agent`, `vera-client`, `vera-router`) do not consume the candidate
SL2-b additions yet; only the isolated `VERA-Capability`/`VERA-Agent` SL2-b
candidates (local `go.work`, unpublished pins) import the candidate
`AuditSink`/`AuditEvent` and skill manifest/scan contracts. No runtime
behavior changes in this module. This branch does not complete Candidate #3
until the consumers are wired and verified against real fixtures. See the GAP
below. CA-1 adds only the neutral capability-authorizer shapes and interface;
the `vera-capability` authority implementation, storage and runtime wiring are
not part of this module.

The package owns only cross-module wire vocabulary, Go types, constants and
light structural validation. It owns no domain rules, review-packet validation,
normalization, digest grammars, persistence, transport or authorization
decisions/enforcement, and depends only on the standard library.

## Provenance

- **Current implementation fact**: extracted from the current Agent, Client or
  Router source in this repository.
- **Frozen spec**: copied from a frozen specification document.
- **Design proposal (not frozen)**: proposed shapes in a design document that
  still await a lead/owner decision; the design document alone does not freeze
  them.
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
| CapabilityToolRef, alias limit | Frozen spec F2 (`docs/specs/sl1-sl3-self-bootstrap.md`) shape | `server_id`, `version`, `tool_name`, `digest` are opaque non-empty strings; version is not an integer; digest has no grammar in core; alias checks only the 64-byte limit. No published-pin capability-authority consumer exists yet; the isolated SL2-b capability candidate consumes it. |
| TrustedCaller, TrustedActor | CA-1 assignment frozen contract slice (2026-12-16), derived with deviations from non-frozen design proposal `docs/specs/capability-authority-first-slice.md` v2.1 §3.1 (pending lead/owner decision) | Neutral value shapes only: `TrustedCaller{subject, roles, scope}` and `TrustedActor{subject, roles}`. Adding `TrustedActor` to contracts is a controlled CA-1 increment: the design proposal places governance `TrustedActor` in `vera-capability`; CA-2 must alias/reuse this contracts type and must not define a second `TrustedActor` shape (see CA-1 freeze notes below). No authentication, role rules or governance interface in core. JSON names are CA-1-frozen serialization names, not an inbound model/HTTP decode shape. |
| CapabilityAuthorizer, AuthorizationDecision, AuthorizationReason (9; input_invalid errata), ReleaseID/ReviewID/GrantID/RevocationID | CA-1 assignment frozen contract slice (2026-12-16), derived with deviations from non-frozen design proposal `docs/specs/capability-authority-first-slice.md` v2.1 §2.3, §3.1 (pending lead/owner decision) | Read-side contract only: `Authorize(ctx, caller, ref, subKey) (AuthorizationDecision, error)`. Reasons are the closed eight-value set `allowed` plus the seven `capability_*` refusal codes named by §2.3. IDs are opaque strings. Decision JSON binds `ref` and `sub_key` and carries matched IDs with `omitempty`; these JSON tags are CA-1-frozen outbound serialization names, not an inbound model/HTTP decode shape. No authority implementation, storage or runtime wiring in core. |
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

## Capability authorizer contracts (CA-1, frozen candidate shapes)

CA-1 adds neutral value types and one read-side interface for the capability
authority slice. Nothing here implements, seeds or enforces an authorization
authority.

Provenance: these shapes are derived, with the deviations recorded below, from
`docs/specs/capability-authority-first-slice.md` v2.1, which is a **design
proposal (not frozen; pending lead/owner decision)**. The frozen contract slice
is this CA-1 assignment dated 2026-12-16; the design document alone does not
freeze it. There is no current runtime implementation fact for these shapes yet
in this workspace: no `vera-capability` module, authority implementation or
runtime consumer is wired here. Main-repository spec/ADR errata remain to be
supplemented.

- `TrustedCaller{Subject, Roles, Scope}` (JSON `subject`, `roles`, `scope`):
  host-authenticated runtime identity. Subject/Roles are the host service
  principal and its granted roles; Scope is the trusted per-run/task scope.
  None of the fields is model-reported and this package performs no
  authentication or scope parsing.
- `TrustedActor{Subject, Roles}` (JSON `subject`, `roles`): host-authenticated
  governance write-side actor shape, deliberately separate from
  `TrustedCaller`. Runtime code holds only `CapabilityAuthorizer`, never a
  governance interface.
- `CapabilityAuthorizer`: `Authorize(ctx context.Context, caller TrustedCaller,
  ref CapabilityToolRef, subKey string) (AuthorizationDecision, error)`.
  Read-only and side-effect free; implementations read current committed
  authority facts on each call. `CapabilityToolRef` is reused, not duplicated.
- `AuthorizationDecision` (JSON `allowed`, `reason`, `grant_id`, `release_id`,
  `review_id`, `observed_at`, `ref`, `sub_key`): one decision bound to the exact
  ref and `sub_key` it was made for. `ref` uses the existing
  `CapabilityToolRef` four-field JSON object. The matched IDs are optional on
  the wire (`omitempty`): a deny names only objects that were actually
  determined, never invented matches. `ObservedAt` is the authority's evidence
  time as RFC 3339 JSON. The zero value is not an allow decision.
- `AuthorizationReason`: closed nine-value vocabulary used by
  `AuthorizationDecision.Reason`: `allowed`, `capability_release_unknown`,
  `capability_release_revoked`, `capability_review_missing`,
  `capability_review_rejected`, `capability_review_expired`,
  `capability_grant_missing`, `capability_grant_revoked`,
  `capability_input_invalid`. The first eight are the decision reasons named
  by section 2.3 of the design; `capability_input_invalid` is the 2026-12-16
  lead errata for step-1 deterministic input-validation failures (it had been
  an open handoff because the proposal's closed set had no matching value).
  The runflow and
  synthetic-result reasons `capability_denied` and `capability_unavailable`
  are a different vocabulary and are not members of this set.
- `ReleaseID`, `ReviewID`, `GrantID`, `RevocationID`: distinct opaque string
  types for caller-visible fact identities. No UUID, prefix, encoding or
  non-empty grammar is imposed here; authority commands own their input rules.

The JSON tags on these types are CA-1-frozen serialization names for outbound
decisions and evidence records; they are not an inbound decoding shape for
model or HTTP payloads. In particular, `TrustedCaller` and `TrustedActor` are
constructed by the composition root from host identity and must never be
populated from model or HTTP request input.

Semantic rules stay with `vera-capability` and its runtime callers, not in
this package: role/self-review/self-grant checks, `sub_key` derivation, lookup
order and single-snapshot reads, clock source for `ObservedAt`, the
allow-requires-three-IDs and deny-requires-a-closed-reason invariants,
fail-closed handling of a nil error with a malformed decision, error
precedence, and all storage. `AuthorizationReason.Valid` only answers whether
a value is a member of the closed vocabulary.

### CA-1 freeze notes, deviations and open items

- **`TrustedActor` placement (controlled deviation)**: design proposal
  section 3.1 says the governance `TrustedActor` is defined in `vera-capability`
  and kept separate from `TrustedCaller`. The CA-1 assignment directed adding
  the neutral `{Subject, Roles}` value shape to contracts as a controlled
  increment. Only that two-field value type was added; no governance
  interface, command types or role rules are in core. **CA-2 must alias/reuse
  this contracts type and must not define a second `TrustedActor` shape.**
- **`AuthorizationDecision.Ref` and `SubKey`**: the section 3.1 minimal snippet
  lists only `Allowed`, `Reason`, `GrantID`, `ReleaseID`, `ReviewID` and
  `ObservedAt`. The CA-1 assignment asked the decision to bind the exact
  `CapabilityToolRef` and `sub_key`; the design's I7 and section 3.4(c) also
  require that binding. The JSON names match the optional capability evidence
  block (`ref`, `sub_key`, `allowed`, `reason`, `grant_id`, `release_id`,
  `review_id`, `observed_at`).
- **Typed reasons and IDs**: the section 3.1 snippet shows `Reason` and the
  three matched IDs as plain `string`. CA-1 freezes `Reason` as
  `AuthorizationReason` and the matched IDs as `GrantID`, `ReleaseID` and
  `ReviewID`; the JSON encoding is still a string. `TrustedCaller` and
  `TrustedActor` fields keep the design's plain `string`/`[]string` shapes.
- **JSON tag scope**: the JSON names are a CA-1-frozen serialization naming,
  not an inbound model/HTTP decoding contract. They describe outbound decision
  and evidence records; trusted identity values are built by the composition
  root.
- **Open handoff item for CA-0/CA-2**: section 2.3 step 1 says an
  input-validation failure yields `Allowed=false` with a closed-set refusal
  code, but the proposal does not name a code for that case. This package does
  not invent one; the reason vocabulary above contains only the codes the
  proposal names. The code must be frozen before CA-2 implements step 1.
- **CA-0 relayed status (no owner/ADR errata on file)**: the CA-1 assignment
  relays the lead's acceptance (2026-12-16) of the default landing as an
  independent `vera-capability` Go module/repository and of the first-slice
  `sub_key` rule `tool:<tool_name>`; no owner/ADR errata document is on file
  in the workspace. This README records only that relayed status. The main
  repository spec/ADR errata still need to be supplemented, and the rule
  itself is not encoded or validated by contracts.

## Skill manifest contracts (SL2-b candidate)

`contracts/skill.go` defines the neutral immutable skill release manifest:

- `SkillFile{Path string, SHA256 string, Bytes int64}` — one normalized
  relative slash path, `sha256:<64 lowercase hex>` content digest and byte
  length; files are strictly sorted by path and bounded by
  `MaxSkillFiles=256`, `MaxSkillFileBytes=1 MiB`, `MaxSkillTotalBytes=4 MiB`.
- `SkillScan{RuleVersion, Verdict, EvidenceDigest}` — registration scan
  receipt bound into the manifest; `Verdict` is `clean` or `annotated`
  (`SkillScanClean`/`SkillScanAnnotated`); `quarantine` is never registrable
  (`SkillScanQuarantine` only denotes a host quarantine decision).
- `SkillManifest{SkillID, Version, Owner, Supplier, SourceURI, Entry, Files,
  Scan}` — entry must be `SKILL.md`; identity/provenance labels are bounded
  (`MaxSkillLabelBytes=255`, `MaxSkillSourceBytes=1024`, skill_id/version
  `128` bytes), no control characters, and the source URI has no whitespace.
- `ValidSkillDigest` enforces the canonical `sha256:` + 64 lowercase hex
  spelling. `ValidateContent()` checks identity/provenance/file invariants and
  is used before scanning; `Validate()` additionally requires the `SkillScan`
  receipt and is required for registration/loading.
- `ContentDigest()` hashes the deterministic JSON of identity, provenance,
  entry and files (without the scan receipt) so a scanner can bind evidence to
  content; `Digest()` hashes the complete manifest including `Scan`. Golden
  vector pinned by `contracts/skill_test.go`: content
  `sha256:997aff645026fdc1bbbb9424dd23ab3fa3305dcff7216fbd2c55d485d945bdbf`,
  full manifest digest
  `sha256:aacad019ab5d2efb43c54e3b568b5c436b7482af49a872d48b14bc1ad5fa8ae8`;
  changing owner, supplier, source URI, version, skill_id, any file digest or
  the scan receipt changes the digest.

These are wire/manifest contract types only: asset storage, scanning rules,
authorization and audit are implemented by the agent/capability candidates, not
by this package. Full manifest JSON shape is tested by `skill_test.go`.

## Audit sink contract (SL2-b S8 candidate)

`contracts.AuditSink` 是 SL2-b 候选引入的单一审计接缝：

```go
type AuditEvent struct {
    EventID, OccurredAt        // durable outbox idempotency identity (optional)
    Event, Outcome, Reason     // event classification
    Kind, TargetKind, TargetID // closed metadata; Kind defaults to "skill"
    SkillID, Version, Digest   // exact capability identity (never body)
    Scope, SessionID, TurnID   // trusted caller/run metadata
    Actor, Caller, ContentLength, Round
    FindingRules []string      // scanner rule names only, never matched text
}

type AuditSink interface {
    Emit(ctx context.Context, event AuditEvent) error
}
```

- 合同只描述扁平元数据；`AuditEvent` 没有任何正文、提示词、命令输出或凭据字段，`contracts/audit_test.go` 对字段名做了机械检查。
- 生产实现由 agent 的 `internal/skillaudit.Sink` 提供并映射到既有 `signal.signal_log` 封闭 payload 键；本包不实现 writer，也不新增白名单键。
- 治理事实与审计意图由 capability authority 的同事务 outbox 写入；投递使用 `EventID` + `OccurredAt` 重建同一 signal，重复投递由 sink 幂等处理。
- 当前为隔离候选合同（F11 独立复核与 owner 批准待做）；正式合入前不改既有消费者 pin。

## Capability asset and skill port contracts

`contracts/skill_asset.go` 只定义中性类型与读侧接口（纯数据，不含治理实现或 SQL）：

- `CapabilityAssetRef{Type, ID, Version, Digest}`：资产规范身份（关闭集 `CapabilityAssetTypeSkill = "skill"`；四字段均为不透明非空字符串，不校验 digest/version 语法；ID 不得含通配符）。
- `SkillSubKey(id)`：精确授权键 `skill:<id>`。
- `AssetAuthorizationDecision`：资产授权决策回显（`Allowed/Reason/GrantID/ReleaseID/ReviewID/ObservedAt/Ref/SubKey`），语义与 `AuthorizationDecision` 一致，无任何正文/内容字段。
- `CapabilityAssetAuthorizer`：资产授权读侧端口（`AuthorizeCapability(ctx, caller, ref, subKey)`），每次调用读当前已提交事实。
- `SkillCatalogEntry`、`SkillDescriptor`、`SkillLoadRequest`、`SkillContentFile`、`SkillContent`、`SkillLoadResult`：目录行（仅元数据）/按需详情（仅元数据与文件路径）/取回请求与结果（`SkillContent` 携带来源级、新鲜度、精确 ref 与 digest；`Scripts` 只列路径，不内联不执行）。
- `SkillCatalog`（`ListSkills`、`DescribeSkill`）与 `SkillLoader`（`LoadSkill`）：发现/描述/受控取回端口；被列出不等于可加载，加载始终经 `CapabilityAssetAuthorizer`。

`contracts/skill_asset_test.go` 覆盖 ref 校验、精确 sub_key、全部形状的 JSON 往返、无正文承载字段断言与端口接口形状。实现与接线在 VERA-Agent（`internal/skillcatalog`、`internal/skillassembly`、`internal/skillaudit`）与 VERA-Capability（授权/列出读面）。

## MCP gateway contracts

`contracts/mcp.go` defines the neutral runtime/agent to router MCP gateway vocabulary (pure types/constants/validation; no transport, authority or policy logic):

- `MCPProtocolVersion = "2026-07-28"` (modern per-request `_meta` protocol revision; no initialize handshake), closed `MCPTransportKind` (`stdio` / `streamable_http`), closed `MCPStatus` (`ok` / `refused` / `unknown` / `cancelled`) and closed `MCPErrorCode` set.
- Frozen bounded limits and defaults: `MCPMaxMessageBytes = 4 MiB`, `MCPMaxTools = 1024`, `MCPMaxListPages = 64`, `MCPMaxToolNameBytes = 128`, `MCPMaxToolDescriptionBytes = 16 KiB`, `MCPMaxToolSchemaBytes = 256 KiB`, `MCPMaxInstructionsBytes = 64 KiB`, `MCPMaxConcurrentCalls = 8`, call timeout range `1000..120000 ms` with default `30000 ms`.
- `MCPToolDescriptor` (closed tool-name grammar, bounded UTF-8 description, optional JSON-object input schema), `MCPDiscoveryRequest`/`MCPDiscoveryResponse`, `MCPCallRequest`/`MCPCallResponse`, `MCPRoutingConstraints` (exact canonical `scheme://host[:port]` approved origins without wildcards) and the `MCPGateway` interface (`Discover`, `Call`, `Close`).
- Outcomes are encoded in `Status`/`ErrorCode` (including `unknown`, `timeout`, `cancelled`, `endpoint_not_approved`, `tls_invalid`, `credential_missing`, `unsupported_protocol_version`, `unsupported_capability`, `response_too_large`); non-ok responses never carry a result. No secrets or credentials appear in any contract field.

`contracts/mcp_test.go` pins the protocol revision and limits, JSON round-trips, validation refusal arms (bad origin shapes, bad tool descriptors, out-of-range timeout, mismatched status/error/result combinations) and the gateway interface shape. The gateway implementation is in VERA-Router (`mcp` package); this package owns no transport or enforcement.

## Tests

Contract tests pin literal wire spellings, fixed JSON event-envelope vectors,
the historical literal snapshot comparison (Agent 13 vs Client 11), and the two
compaction events. The consumer lists in the test are fixed snapshots, not a
live check of consumer source. Statement coverage of this package is **not**
fidelity evidence and does not prove consumer compatibility; real consumer
wiring and fixture verification are still required. CA-1 contract tests pin
the JSON shapes of `TrustedCaller`, `TrustedActor`, `AuthorizationDecision`
(allow, deny with unmatched or known IDs, and zero-value variants) and the
opaque ID types, the closed `AuthorizationReason` set, that a fake can
implement `CapabilityAuthorizer`, and that non-test package files import only
the standard library. The fake test is a compile-time
interface/substitutability check, not evidence of authority behavior.

## Consuming the package

Consumers should import these types and constants instead of re-declaring wire
literals. A module that wants to keep existing exported names can alias them:
`type RunState = contracts.RunState` and
`const RunStateCompleted = contracts.RunStateCompleted`.

## Non-goals

No domain state machines, review-packet rules or bounds, digest grammars,
authorization decisions or enforcement, persistence, HTTP handlers, tool
execution, or generated JSON Schema files are included until a real consumer
needs them.

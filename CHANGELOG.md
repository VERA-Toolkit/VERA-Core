# Changelog

## Unreleased

- Add the neutral capability asset and skill port contracts (`contracts/skill_asset.go`): `CapabilityAssetRef` (+`Validate`), `SkillSubKey`, `AssetAuthorizationDecision`, `CapabilityAssetAuthorizer`, the catalog/description/load shapes (`SkillCatalogEntry`, `SkillDescriptor`, `SkillLoadRequest`, `SkillContentFile`, `SkillContent`, `SkillLoadResult`) and the `SkillCatalog`/`SkillLoader` read ports. Additive only: no governance implementation, SQL or decision logic; `AuditEvent` gains the optional metadata field `Caller`.
- W50 r5 candidate note: the SL2-b `AuditSink`/`AuditEvent` and skill
  manifest/scan contracts are consumed by the isolated `VERA-Capability` and
  `VERA-Agent` candidates (updates to `AGENTS.md` only; no contract shape
  change in this round).
- Document and index the SL2-b skill manifest contract surface
  (`SkillFile`, `SkillScan`, `SkillManifest`, `ValidSkillDigest`,
  `ValidateContent`/`Validate`, `ContentDigest`/`Digest`, golden digest) in
  `contracts/README.md` and the module README as part of W47 r4; no new
  contract type was added beyond the existing candidate manifest/audit files.
- Add the SL2-b candidate unified audit metadata contract:
  `contracts.AuditSink` (single `Emit(ctx, AuditEvent)` method) and the flat
  `contracts.AuditEvent` (`EventID`/`OccurredAt` outbox idempotency identity,
  event/outcome/reason, skill exact ref/digest, caller scope/session/turn,
  metadata length/round and scanner rule names only). No body, prompt,
  command-output, secret or credential field exists; `contracts/audit_test.go`
  checks the shape, JSON round-trip and field names. Contract candidate only:
  no writer, storage, whitelist change or consumer pin change.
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

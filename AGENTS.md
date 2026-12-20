# Repository Agent Guide

- Go 1.27.4; use gofmt and the standard Go toolchain.
- Run `bash scripts/check.sh` at this repository root. It checks formatting, vet, test and build independently of a local Go workspace.
- Implemented scope: the neutral `contracts` wire vocabulary candidate, types, light structural validators and contract tests (see `README.md` and `contracts/README.md`), including the SL2-b candidate flat `AuditSink`/`AuditEvent` metadata contract (`contracts/audit.go`, tested by `contracts/audit_test.go`) and the candidate skill manifest/scan contract (`contracts/skill.go`, tested by `contracts/skill_test.go`: `SkillManifest`/`SkillFile`/`SkillScan`, `ValidSkillDigest`, `ValidateContent`/`Validate`, `ContentDigest`/`Digest`). These candidate contracts are consumed only by the isolated `VERA-Capability` and `VERA-Agent` SL2-b candidates; there is still no service, runtime, authorization, audit writer/storage, database schema or UI here, and `primitives/` remains a placeholder. Do not report `[no test files]` as business acceptance.
- Use feature branches; do not commit directly to main. Commits, pushes, remote changes and implementation scope need the active task's authorization.
- Never commit credentials, local machine settings, downloaded dependencies or build caches.
- Keep README and code comments focused on this module. Do not copy private architecture documents or development history into a public release.
- Add dependencies, shared abstractions and runtime side effects only for actual approved implementation requirements, not anticipated frameworks.

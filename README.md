# VERA-Core

**VERA 的共享构件与中性合同模块。**

`contracts/` 提供跨模块共享的 wire 词汇、Go 类型、常量与轻量结构校验；`primitives/` 仍是占位。这里没有服务、运行时、授权实现、持久化或 UI（CA-1 仅提供中性授权合同接口与值类型）。

**状态：合同候选。** `vera-agent`、`vera-client`、`vera-router` 尚未 import 本包；在真实 consumer 接线并用真实 fixture 验证之前，本分支不完成 Candidate #3。每项词汇的 provenance（当前实现事实 / 冻结 spec / 未来目标）与已知接线 GAP 见 [`contracts/README.md`](contracts/README.md)。

## Quickstart

要求：Go 1.27.4（无外部 Go 依赖）、Git（Bash 环境）。

```bash
bash scripts/check.sh   # gofmt / vet / test / build（GOWORK=off）
```

`contracts` 的合同测试会运行；`primitives` 暂无测试文件。

## What it does

- `contracts/`：跨模块共享的 wire 合同，只依赖标准库：
  - 运行事件类型（拟议目标合同 13 种，含 compaction；其中 4 种终态）、事件信封与身份校验、运行状态、Stop 结果、消息状态；
  - 限定 turn/run/session-input 的五码拒绝词表 `RefusalCode`（M3 dev 扩展码 `cancelled`/`not_configured` 与 client 429 合成的 `capacity_denied` 不在闭集内）；
  - 五类人工审查证据标识、证据状态、审查决定、证据引用与候选键结构（证据包校验、边界与规范化仍归 `m3review`）；
  - 受控变更 gate 状态（8）、gate verification 4 值与固定验证结果 6 值（两个维度分开，`Gate.Validate` 只接受 4 值）；
  - `CapabilityToolRef` 规范身份（四字段均为不透明非空字符串，不校验 digest 格式）与展示别名 64 字节上限；
  - CA-1 能力授权中性合同：`TrustedCaller`、`TrustedActor`、`AuthorizationDecision`、九值闭集 `AuthorizationReason`（原八值 + `capability_input_invalid` errata）、`CapabilityAuthorizer` 接口与不透明 `ReleaseID`/`ReviewID`/`GrantID`/`RevocationID`；只冻结形状与 JSON 名，不含授权判定、角色规则、存储或运行时接线；
  - 单一审计接缝 `contracts.AuditSink` 与扁平元数据 `contracts.AuditEvent`（SL2-b S8 候选）：只含事件/结果/原因/目标/精确 ref/长度/会话等元数据，无任何正文、提示词、片段或凭据字段；`EventID`/`OccurredAt` 供持久 outbox 在重试时复用同一 signal 身份。本包只定义类型与接口，不实现 writer、存储或白名单映射；
  - Neutral MCP gateway contracts (`contracts/mcp.go`): pinned protocol revision `2026-07-28`, closed transport/status/error-code vocabularies, tool descriptors, discovery/call request and response shapes, `MCPRoutingConstraints`, frozen limit constants and the `MCPGateway` interface; types and structural validation only, no transport, authority or credential values.
  - Skill manifest 合同（SL2-b 候选）：`SkillFile`、`SkillScan`、`SkillManifest`、`ValidSkillDigest`、`ValidateContent/Validate`、`ContentDigest/Digest` 与金标摘要；只含清单类型与结构校验，不含资产存储、扫描规则、授权或审计实现（详见 [`contracts/README.md`](contracts/README.md) 的 Skill manifest contracts 索引）；
  - 能力资产与 Skill 端口中性合同：`CapabilityAssetRef`、`SkillSubKey`、`AssetAuthorizationDecision`、`CapabilityAssetAuthorizer`、`SkillCatalogEntry`/`SkillDescriptor`/`SkillLoadRequest`/`SkillContent`/`SkillLoadResult` 与 `SkillCatalog`/`SkillLoader` 读侧端口（纯数据与接口，无治理实现或 SQL；`AuditEvent` 增加 `Caller` 元数据字段）。
  - 受管调用 v1 冻结错误码 13 个与结果值 5 个（当前 Router 只实现其中一部分，`acknowledged` 尚无实现）。

接口、兼容规则与边界见 [`contracts/README.md`](contracts/README.md)。

- `primitives/`：基础构件占位（暂无接口/行为）。

**未知事件 GAP**：拟议目标（proposed target，待 wiring 实施并由 owner 确认）是未知非终态事件允许前向透传（不得因未知事件类型拒绝整个流，也不得把它当作终态）。但当前 `vera-client` 的 `runwire.go` 仍是 11 种闭集，`runstream.go` 对未知事件类型返回 `ErrStreamProtocol`。这是待接线 GAP，必须在接线任务中删改该检查与旧测试，并用真实 fixture 验证。其余词表是闭集，未知取值校验失败。

不追加框架、端点、领域模型或跨仓依赖。

## Limits and non-goals

- 不实现服务、运行时、授权判定/执行、审计写入/持久化或 UI（仅含中性授权与审计合同接口与值类型）。
- 不放领域逻辑、HTTP 处理、存储或策略判定。
- 发布边界未确认前不承诺外部发布；工作区内 consumer 可按本批合同接线，接线后的类型/service 迁移另行评审。

## License

Code: Apache-2.0（见 [LICENSE](LICENSE)）。

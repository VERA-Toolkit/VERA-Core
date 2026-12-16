# VERA-Core

**VERA 的共享构件与中性合同模块。**

`contracts/` 提供跨模块共享的 wire 词汇、Go 类型、常量与无副作用校验；`primitives/` 仍是占位。这里没有服务、运行时、授权、持久化或 UI。

## Quickstart

要求：Go 1.27.4（无外部 Go 依赖）、Git（Bash 环境）。

```bash
bash scripts/check.sh   # gofmt / vet / test / build（GOWORK=off）
```

`contracts` 的合同测试会运行；`primitives` 暂无测试文件。

## What it does

- `contracts/`：跨模块共享的 wire 合同，只依赖标准库：
  - 运行事件类型（13 种，其中 4 种终态）、事件信封与身份校验、运行状态、Stop 结果、消息状态；
  - 五码拒绝词表 `RefusalCode`；
  - 五类人工审查证据标识、证据状态、候选键、审查决定与证据包校验；
  - 受控变更 gate 状态与固定验证状态；
  - `CapabilityToolRef` 规范身份（含摘要校验）与展示别名校验；
  - 受管调用 v1 的闭合错误码与结果值。

接口、兼容规则与边界见 [`contracts/README.md`](contracts/README.md)。

- `primitives/`：基础构件占位（暂无接口/行为）。

未知事件类型按非终态透传，是合同的一部分：消费者不得因未知事件类型拒绝整个流，也不得把它当作终态。其余词表是闭集，未知取值校验失败。

不追加框架、端点、领域模型或跨仓依赖。

## Limits and non-goals

- 不实现服务、运行时、授权、持久化或 UI。
- 不放领域逻辑、HTTP 处理、存储或策略判定。
- 公共/私有发布边界在单独确认前不承诺；本仓内容不作为其他模块的实现依据。

## License

Code: Apache-2.0（见 [LICENSE](LICENSE)）。

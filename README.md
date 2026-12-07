# VERA-Core

**VERA 的共享构件与合同占位仓。**

当前是引导脚手架：只有包占位与门禁，没有业务行为。

## Quickstart

要求：Go 1.27.4（无外部 Go 依赖）、Git（Bash 环境）。

```bash
bash scripts/check.sh   # gofmt / vet / test / build（GOWORK=off）
```

包内暂无业务测试，`[no test files]` 是预期结果，不代表功能验收通过。

## What it does

- `primitives/`：基础构件占位（暂无接口/行为）。
- `contracts/`：合同占位（暂无接口/行为）。

不追加框架、端点、领域模型或跨仓依赖。

## Limits and non-goals

- 不实现服务、运行时、授权、持久化或 UI。
- 公共/私有发布边界在单独确认前不承诺；本仓内容不作为其他模块的实现依据。

## License

Code: Apache-2.0（见 [LICENSE](LICENSE)）。

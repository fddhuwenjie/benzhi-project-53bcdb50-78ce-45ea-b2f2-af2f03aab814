# 古籍校勘定稿封存服务

本项目面向古籍数字化团队，提供仅含 JSON 的版本化 HTTP API。服务把批次建档、同页双录、自动差异定位、专家意见、主校裁决、确定性抽检、缺陷整改复验和定稿封存串成一条可审计流程。封存后正文、裁决和抽检数据均只读，可查询包含定稿清单与摘要链事件的完整证据包。

## 构建与运行

要求 Go 1.22 或更高版本。

```bash
go build ./cmd/collation-sealer
go run ./cmd/collation-sealer -addr=127.0.0.1:19127 -data-dir=./data
```

默认监听 `127.0.0.1:19127`。可通过 `-addr=127.0.0.1:<port>` 显式设置回环地址；未传 `-addr` 时也可设置 `PORT`，服务将监听 `127.0.0.1:<PORT>`。为避免误暴露，服务拒绝非回环监听地址。

就绪探针为 `GET /health/ready`，业务 API 前缀为 `/api/v1`。批次审计事件可由 `GET /api/v1/batches/{batch_id}/audit` 查询，封存证据包由 `GET /api/v1/batches/{batch_id}/evidence` 查询。所有写请求都必须携带 `request_id` 和 `expected_revision`；相同 `request_id` 与相同命令会跨重启返回原结果，不同命令复用同一标识会被拒绝。

批次列表支持 `status`、`owner`、`title`、`limit`、`cursor` 组合筛选并返回阶段汇总；`GET /api/v1/batches/{batch_id}/transcriptions/coverage` 返回双录覆盖矩阵；差异入口支持页码、状态、专家意见和分歧筛选及稳定游标；抽检入口返回当前轮、历史轮次和缺陷台账。封存证据查询可用 `from`、`to` 和 `expected_manifest_digest` 参数执行页级及清单摘要核验。

## 自检与测试

自检使用临时数据目录，实际启动回环 HTTP 服务并完成一条从建档到封存的业务链，结束后主动退出：

```bash
go run ./cmd/collation-sealer -self-check -addr=127.0.0.1:19127
```

运行全部测试：

```bash
go test ./...
```

持久化目录包含 `repository.json` 原子聚合快照、跨重启幂等索引和追加式 `audit.jsonl` 摘要链。启动和 readiness 检查会校验事件序号、前序摘要、事件摘要、批次修订及封存清单一致性；校验失败时服务拒绝启动。

# 实验设备校准协同服务

这是一个面向实验室技术员、值班科学家和设备主管的本地 Go 后端服务。它管理实验设备目录、校准活动、运行批次、读数异常和运行摘要，帮助团队协调可追溯的设备校准过程。

## 目录

- `cmd/labops`：HTTP 服务入口。
- `internal/domain`：仪器、活动、运行、读数和告警的领域规则。
- `internal/catalog`：进程内目录与状态快照。
- `internal/scheduler`：优先级队列、执行租约和派发记录。
- `internal/telemetry`：读数窗口和异常分析。
- `internal/service`：跨模块业务流程。
- `internal/httpapi`：JSON HTTP 接口。

## 运行

```bash
go run ./cmd/labops
```

默认监听 `:8086`，可用 `LABOPS_ADDR` 覆盖。健康检查为 `GET /healthz`。

## 构建与测试

```bash
go build ./...
go test ./...
```

## 主要接口

- `GET` / `POST /v1/instruments`
- `POST /v1/campaigns`
- `POST /v1/runs/{id}/readings`
- `POST /v1/alerts/{id}/acknowledge`
- `POST /v1/runs/{id}/complete`
- `GET /v1/reports/{id}`

服务不需要外部数据库；启动时会载入一组可用于演示流程的设备。

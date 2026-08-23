# Skytrace Observatory Coordination Service

Skytrace 是一个用于研究观测准备与执行反馈的 Go HTTP 服务。研究协调员登记天空目标并生成带有曝光预算的观测计划；仪器工程师维护仪器配置；值班观测员记录样本并关闭完成的计划。

## 结构
- `cmd/skytrace`：服务入口和内存演示数据。
- `internal/domain`：目标、计划、窗口、仪器和事件规则。
- `internal/catalog`：目标与仪器配置存储和校验。
- `internal/planning`：可见窗口、曝光预算和计划生成。
- `internal/execution`：计划执行事件及状态推进。
- `internal/api`：HTTP 路由、请求解码和 JSON 响应。

## 运行
```bash
PORT=8080 go run ./cmd/skytrace
go build ./...
go test ./...
```

打开 `GET /health` 确认服务就绪。通过 `POST /targets` 登记目标，使用 `POST /plans` 生成计划，之后向 `POST /plans/{id}/start`、`/samples` 和 `/complete` 提交执行反馈。

服务不需要环境变量；未设置 `PORT` 时使用 `8080`。

# 修复前故障复现（Docker）

## 项目与标准命令
项目为 Skytrace Observatory Coordination Service。当前项目没有容器编排文件，使用 Go 标准命令在 macOS arm64 环境复现：

```bash
go build ./...
go test -race -count=1 -run TestConcurrentPlanStartsAreIdempotent ./internal/api
```

## 环境构建与编译

在项目目录执行 `go build ./...`，编译成功。

## 故障触发步骤

1. 创建一份 draft 观测计划。
2. 使用 8 个并发客户端同时向 `POST /plans/{id}/start` 发起启动请求。
3. 重复执行上述并发启动流程，观察 HTTP 成功响应数量和执行事件记录。

## 实际错误输出

```text
--- FAIL: TestConcurrentPlanStartsAreIdempotent (0.00s)
    concurrent_start_test.go:56: attempt 0: concurrent start successes = 2, want 1
FAIL
FAIL	example.com/skytrace-observatory/internal/api	0.701s
FAIL
```

## 期望行为

同一份 draft 计划只能有一个启动请求返回成功；其余并发请求应返回明确的状态错误，执行记录中只能留下一个 `started` 生命周期事件。

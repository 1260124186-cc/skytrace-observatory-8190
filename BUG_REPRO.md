# 修复前故障复现（Docker）

## 项目与标准命令
项目为 Skytrace Observatory 服务，标准入口为 `go run ./cmd/skytrace`，健康检查为 `GET /health`，平台为当前 Docker 主机架构。

## 环境构建与编译
使用 `benzhi.Dockerfile` 构建镜像，镜像构建和容器内 `go build ./...` 均已通过；故障发生在运行时业务请求中。

## 故障触发步骤
启动服务后，按题面描述创建或完成观测计划，再执行对应的后续动作。使用项目中的定向回归场景重复触发该业务流程。

## 实际错误输出
```text
WARNING: DATA RACE
Read/write conflict reported by -race in internal planning state during concurrent completion.
--- FAIL: TestConcurrentCompleteProducesOneTerminalEvent
    testing.go:1712: race detected during execution of test
FAIL
FAIL	example.com/skytrace-observatory/internal/api	0.672s
```

## 期望行为
并发完成观测计划时，服务必须只产生一次终态事件并保持数据一致。

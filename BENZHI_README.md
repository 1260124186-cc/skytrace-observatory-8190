# skytrace-observatory-8190 Docker 交付说明

## 项目概览
- Skytrace 是一个用于研究观测准备与执行反馈的 Go HTTP 服务。研究协调员登记天空目标并生成带有曝光预算的观测计划；仪器工程师维护仪器配置；值班观测员记录样本并关闭完成的计划。
- Go module: `example.com/skytrace-observatory`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/skytrace
```

## Docker 构建

```bash
./build_benzhi_docker.sh skytrace-observatory-8190-benzhi linux/amd64
docker run --rm -it skytrace-observatory-8190-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `23`, `30`, `8080`

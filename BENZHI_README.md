# lab-calibration-ops__027 Docker 交付说明

基于 Go 实现的实验设备状态协同后端项目，一款后端服务，管理实验设备校准活动、运行读数、异常告警与可追溯的运行摘要。

## 项目概览
- 这是一个面向实验室技术员、值班科学家和设备主管的本地 Go 后端服务。它管理实验设备目录、校准活动、运行批次、读数异常和运行摘要，帮助团队协调可追溯的设备校准过程。
- Go module: `example.com/lab-calibration-ops`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/labops
```

## Docker 构建

```bash
./build_benzhi_docker.sh lab-calibration-ops__027-benzhi linux/amd64
docker run --rm -it lab-calibration-ops__027-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `8086`

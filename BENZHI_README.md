# BENZHI_README

## 项目说明

- 项目：zhanglei10281852-gif/gomark-go-tasks-root
- 项目用途：Agent Tool Governance is a production-oriented Go backend for controlling how enterprise AI agents invoke MCP servers and other privileged tools. It keeps tool releases, trust boundaries, short-lived approvals, execution capacity, policy evidence, and audit history in one durable workflow without calling an external online service.
- Go 工具链：`golang:1.22`
- 前端工具链：无

## 标准构建、运行和测试命令

进入容器后执行：

```bash
# 编译
cd '/app' && GOTOOLCHAIN=local go build ./...

# 启动
cd '/app' && GOTOOLCHAIN=local go run ./cmd/seed-user
cd '/app' && GOTOOLCHAIN=local go run ./cmd/server

# 测试
cd '/app' && GOTOOLCHAIN=local go test ./...
```

## Docker 构建和进入容器

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh benzhi-task-227-amd64 linux/amd64
./build_benzhi_docker.sh benzhi-task-227-arm64 linux/arm64
docker run -it benzhi-task-227-amd64:latest
docker run -it --platform linux/arm64 benzhi-task-227-arm64:latest
```

## 题目验证命令

1. 预期退出码 0：`go test ./internal/service -run ^TestExecutionRequestDetailLoadsOnlyItsOwnToolRevisions$ -count=1`
2. 预期退出码 0：`GOTOOLCHAIN=local go build -buildvcs=false ./... && GOTOOLCHAIN=local go vet ./...`

## Bug 复现

Bug 现象、触发步骤和完整错误信息见 `BUG_REPRO.md`。

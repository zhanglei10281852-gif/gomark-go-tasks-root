# Bug Reproduction

## 包的性质

当前 tasks/0050/test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

执行表里的 started_at 与 completed_at 相差三十分钟，详情响应却把两者显示成同一时刻。目标仓库保持不变，请对照扫描前后的值，找出生命周期时间被折叠的原因。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gomark-go-tasks-root
- 仓库地址：https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git
- parent SHA：27dda48410e58039a97d3367543e509e0eb4ebf0

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git bug-repro
cd bug-repro
git checkout --detach 27dda48410e58039a97d3367543e509e0eb4ebf0
go test ./internal/storage/sqlite -run ^TestExecutionRequestReadPreservesDistinctLifecycleTimes$ -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/storage/sqlite -run ^TestExecutionRequestReadPreservesDistinctLifecycleTimes$ -count=1
--- FAIL: TestExecutionRequestReadPreservesDistinctLifecycleTimes (0.08s)
    annotation_core_behavior_test.go:40: restored start/completion = 2026-08-18 08:40:00 +0000 UTC / 2026-08-18 08:40:00 +0000 UTC, want 2026-08-18 08:10:00 +0000 UTC / 2026-08-18 08:40:00 +0000 UTC
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/storage/sqlite	0.086s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/storage/sqlite -run ^TestExecutionRequestReadPreservesDistinctLifecycleTimes$ -count=1
--- FAIL: TestExecutionRequestReadPreservesDistinctLifecycleTimes (0.32s)
    annotation_core_behavior_test.go:40: restored start/completion = 2026-08-18 08:40:00 +0000 UTC / 2026-08-18 08:40:00 +0000 UTC, want 2026-08-18 08:10:00 +0000 UTC / 2026-08-18 08:40:00 +0000 UTC
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/storage/sqlite	0.532s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

诊断应定位 internal/domain/execution_request.go 的 ExecutionRequest.NormalizeLifecycleTimes 与 scanExecutionRequest，说明扫描所得 started_at、completed_at 在归一化时如何被折叠，并对照原始列值与详情对象给出完整时间线；生产、测试、配置零改动。；诊断结论需指出根因及失效机制，目标仓库代码、测试和配置零改动。

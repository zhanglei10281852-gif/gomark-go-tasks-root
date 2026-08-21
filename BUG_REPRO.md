# Bug Reproduction

## 包的性质

当前 tasks/0060/test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

同一 outbox 批次第一条是无法识别的消息，后面紧跟一条合法执行事件；现在坏消息失败后整批直接结束。请修复单条失败隔离，让后续事件仍在本轮完成。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gomark-go-tasks-root
- 仓库地址：https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git
- parent SHA：cdc0ecf009f92f1b99bc12ff6c31c0d264a15a0c

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git bug-repro
cd bug-repro
git checkout --detach cdc0ecf009f92f1b99bc12ff6c31c0d264a15a0c
go test ./internal/worker -run ^TestPoisonJobDoesNotStopLaterJobsInBatch$ -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/worker -run ^TestPoisonJobDoesNotStopLaterJobsInBatch$ -count=1
2026/08/21 14:50:23 WARN outbox job failed job_id=job_invalid attempt=1 dead=false error="unsupported job kind \"unsupported_event\""
--- FAIL: TestPoisonJobDoesNotStopLaterJobsInBatch (0.00s)
    annotation_repo_behavior_test.go:63: later valid job status = "running", want "succeeded"
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/worker	0.003s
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
$ go test ./internal/worker -run ^TestPoisonJobDoesNotStopLaterJobsInBatch$ -count=1
2026/08/21 14:57:43 WARN outbox job failed job_id=job_invalid attempt=1 dead=false error="unsupported job kind \"unsupported_event\""
--- FAIL: TestPoisonJobDoesNotStopLaterJobsInBatch (0.02s)
    annotation_repo_behavior_test.go:63: later valid job status = "running", want "succeeded"
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/worker	0.226s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

同批第一条不支持的 outbox 消息只更新自身失败与退避状态，后续合法执行事件仍在本轮被处理并确认；正常批次吞吐保持原行为。现有批次隔离测试不动，不能靠预先忽略坏消息绕过失败分支。

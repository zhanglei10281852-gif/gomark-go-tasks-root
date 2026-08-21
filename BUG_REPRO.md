# Bug Reproduction

## 包的性质

当前 tasks/0067/test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

滚动缩容时 worker 已 claim 一条策略事件，父 context 随后取消；处理函数没有完成，任务却被 ack 为 succeeded，新的 worker 无法接管。请修复子 context 的取消传播，让未处理任务留下可重试状态。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gomark-go-tasks-root
- 仓库地址：https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git
- parent SHA：9cfd0f521fda8aeb9f287034a0b43f806a818c12

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git bug-repro
cd bug-repro
git checkout --detach 9cfd0f521fda8aeb9f287034a0b43f806a818c12
go test ./internal/worker -run ^TestCancelledPassDoesNotCompleteClaimedJob$ -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/worker -run ^TestCancelledPassDoesNotCompleteClaimedJob$ -count=1
--- FAIL: TestCancelledPassDoesNotCompleteClaimedJob (0.00s)
    annotation_intake_behavior_test.go:70: cancelled worker error = <nil>, want context canceled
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
$ go test ./internal/worker -run ^TestCancelledPassDoesNotCompleteClaimedJob$ -count=1
--- FAIL: TestCancelledPassDoesNotCompleteClaimedJob (0.01s)
    annotation_intake_behavior_test.go:70: cancelled worker error = <nil>, want context canceled
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/worker	0.217s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

worker 单次处理继承父 context；缩容取消后不得把未处理任务确认成功，新实例可以重新领取，普通业务失败仍按原策略退避。取消回归及其状态断言保持不变并由红转绿。

# Bug Reproduction

## 包的性质

当前 tasks/0059/test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

投递任务配置 max_attempts=5，第一次 handler 错误后 attempts=1，监控却显示下一次 available_at 距离失败时刻超过 20 秒；第二次 claim 才暴露这个延迟。请先不要改代码，用任务行和退避计算结果判断实际采用的计数。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gomark-go-tasks-root
- 仓库地址：https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git
- parent SHA：cd1395a202905a4616e014b77857f187917423c6

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git bug-repro
cd bug-repro
git checkout --detach cd1395a202905a4616e014b77857f187917423c6
go test ./internal/worker -run ^TestTransientJobBackoffUsesCurrentAttempt$ -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/worker -run ^TestTransientJobBackoffUsesCurrentAttempt$ -count=1
--- FAIL: TestTransientJobBackoffUsesCurrentAttempt (0.15s)
    annotation_repo_behavior_test.go:35: jobs available after first retry interval = []
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/worker	0.163s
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
$ go test ./internal/worker -run ^TestTransientJobBackoffUsesCurrentAttempt$ -count=1
--- FAIL: TestTransientJobBackoffUsesCurrentAttempt (0.52s)
    annotation_repo_behavior_test.go:35: jobs available after first retry interval = []
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/worker	0.742s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

诊断要在 internal/domain/job.go 的 OutboxJob.RetryBackoff 和 Worker.RunOnce 中证明首次失败误把 MaxAttempts 当作当前 attempts 计算退避；记录失败后的 attempts、available_at 和两次领取时刻，且不修改任何实现或测试配置。；诊断结论需指出根因及失效机制，目标仓库代码、测试和配置零改动。

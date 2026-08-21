# Bug Reproduction

## 包的性质

当前 tasks/0053/test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

上海请求区以 06:00 为日界线，05:30 已有一次调用，06:30 提交的新请求却仍被限额拦住。先不要改代码，请核对传给计数查询的日期，确认系统实际按 UTC 日还是请求区业务日统计。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gomark-go-tasks-root
- 仓库地址：https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git
- parent SHA：0056fe87a3b0eaac1baac71325faebacb01b363c

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git bug-repro
cd bug-repro
git checkout --detach 0056fe87a3b0eaac1baac71325faebacb01b363c
go test ./internal/service -run ^TestDailyLimitUsesSourceZoneCutoffNotWorkspaceCalendar$ -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/service -run ^TestDailyLimitUsesSourceZoneCutoffNotWorkspaceCalendar$ -count=1
--- FAIL: TestDailyLimitUsesSourceZoneCutoffNotWorkspaceCalendar (0.48s)
    annotation_repo_behavior_test.go:63: plan in the next source-zone business day: trust_zone conflict: daily run limit reached
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/service	0.486s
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
$ go test ./internal/service -run ^TestDailyLimitUsesSourceZoneCutoffNotWorkspaceCalendar$ -count=1
--- FAIL: TestDailyLimitUsesSourceZoneCutoffNotWorkspaceCalendar (1.60s)
    annotation_repo_behavior_test.go:63: plan in the next source-zone business day: trust_zone conflict: daily run limit reached
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/service	1.802s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

需在 internal/domain/workspace.go 的 Workspace.BusinessDay 和 ExecutionService.PlanExecutionRequest 中确认额度计数误用 UTC 存储日期而非信任区 06:00 cutoff；以 05:30 与 06:30 的日期参数、查询结果和接口错误完成只读诊断。；诊断结论需指出根因及失效机制，目标仓库代码、测试和配置零改动。

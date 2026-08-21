# Bug Reproduction

## 包的性质

当前 tasks/0068/test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

网络延迟让两条 execution receipt 相隔 45 分钟才陆续到达，策略事件的 first/last 却只覆盖它们进入服务的几分钟；风险极值和 receipt_count 正常。请修复聚合采用的时间字段。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gomark-go-tasks-root
- 仓库地址：https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git
- parent SHA：0c2f9560049256c24ed0e4bc31587fb8d010cec0

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git bug-repro
cd bug-repro
git checkout --detach 0c2f9560049256c24ed0e4bc31587fb8d010cec0
go test ./internal/service -run ^TestPolicyIncidentKeepsTelemetryEventTimes$ -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/service -run ^TestPolicyIncidentKeepsTelemetryEventTimes$ -count=1
--- FAIL: TestPolicyIncidentKeepsTelemetryEventTimes (0.48s)
    annotation_intake_behavior_test.go:154: incident event window = 2026-08-18 08:00:00 +0000 UTC..2026-08-18 08:05:00 +0000 UTC, want 2026-08-18 06:00:00 +0000 UTC..2026-08-18 06:45:00 +0000 UTC
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/service	0.480s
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
$ go test ./internal/service -run ^TestPolicyIncidentKeepsTelemetryEventTimes$ -count=1
--- FAIL: TestPolicyIncidentKeepsTelemetryEventTimes (1.20s)
    annotation_intake_behavior_test.go:154: incident event window = 2026-08-18 08:00:00 +0000 UTC..2026-08-18 08:05:00 +0000 UTC, want 2026-08-18 06:00:00 +0000 UTC..2026-08-18 06:45:00 +0000 UTC
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/service	1.388s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

策略事件的 first/last 时间取执行回执自身 recorded_at，而不是进入服务的 received_at；延迟到达的两条回执仍形成 45 分钟跨度，风险值和计数保持正确。现有聚合测试与时间断言不可改动。

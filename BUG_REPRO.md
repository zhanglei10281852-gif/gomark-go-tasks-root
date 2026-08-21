# Bug Reproduction

## 包的性质

当前 tasks/0009/test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

推理计划写入的 outbox 事件带有完整运行对象，worker 执行一次后没有确认完成，十秒后的领取又返回同一任务。请修复合法 payload 的解码和确认路径。复现重新领取的测试文件与断言保持原样，不要跳过该用例，也不要放宽重复领取检查。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gomark-go-tasks-root
- 仓库地址：https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git
- parent SHA：d26947d1a47fb87349ef00d23f91f47aacac24fa

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git bug-repro
cd bug-repro
git checkout --detach d26947d1a47fb87349ef00d23f91f47aacac24fa
go test ./internal/worker -run ^TestRunOnceCompletesPlannedRunPayload$ -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/worker -run ^TestRunOnceCompletesPlannedRunPayload$ -count=1
--- FAIL: TestRunOnceCompletesPlannedRunPayload (0.07s)
    annotation_intake_behavior_test.go:38: completed planned event was reclaimed: [{ID:job_planned_payload Kind:inference_run_planned AggregateID:run_planned_payload Payload:[123 34 105 100 34 58 34 114 117 110 95 112 108 97 110 110 101 100 95 112 97 121 108 111 97 100 34 44 34 119 111 114 107 115 112 97 99 101 95 105 100 34 58 34 34 44 34 115 111 117 114 99 101 95 122 111 110 101 95 105 100 34 58 34 34 44 34 116 97 114 103 101 116 95 122 111 110 101 95 105 100 34 58 34 34 44 34 99 111 109 112 117 116 101 95 112 111 111 108 95 105 100 34 58 34 34 44 34 114 101 102 101 114 101 110 99 101 34 58 34 80 76 65 78 78 69 68 45 80 65 89 76 79 65 68 34 44 34 115 116 97 116 101 34 58 34 34 44 34 115 99 104 101 100 117 108 101 100 95 115 116 97 114 116 95 97 116 34 58 34 48 48 48 49 45 48 49 45 48 49 84 48 48 58 48 48 58 48 48 90 34 44 34 101 120 112 101 99 116 101 100 95 102 105 110 105 115 104 95 97 116 34 58 34 48 48 48 49 45 48 49 45 48 49 84 48 48 58 48 48 58 48 48 90 34 44 34 116 111 116 97 108 95 101 115 116 105 109 97 116 101 100 95 114 111 119 115 34 58 48 44 34 99 114 101 97 116 101 100 95 97 116 34 58 34 48 48 48 49 45 48 49 45 48 49 84 48 48 58 48 48 58 48 48 90 34 44 34 117 112 100 97 116 101 100 95 97 116 34 58 34 48 48 48 49 45 48 49 45 48 49 84 48 48 58 48 48 58 48 48 90 34 44 34 118 101 114 115 105 111 110 34 58 48 125] Status:running Attempts:2 MaxAttempts:5 AvailableAt:2026-08-18 08:00:01 +0000 UTC LockedAt:2026-08-18 08:00:10 +0000 UTC LastError:decode inference_run_planned job: json: cannot unmarshal object into Go value of type string CreatedAt:2026-08-18 08:00:00 +0000 UTC UpdatedAt:2026-08-18 08:00:10 +0000 UTC}]
FAIL
FAIL	github.com/zhanglei10281852-gif/ai/internal/worker	0.078s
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
$ go test ./internal/worker -run ^TestRunOnceCompletesPlannedRunPayload$ -count=1
--- FAIL: TestRunOnceCompletesPlannedRunPayload (0.32s)
    annotation_intake_behavior_test.go:38: completed planned event was reclaimed: [{ID:job_planned_payload Kind:inference_run_planned AggregateID:run_planned_payload Payload:[123 34 105 100 34 58 34 114 117 110 95 112 108 97 110 110 101 100 95 112 97 121 108 111 97 100 34 44 34 119 111 114 107 115 112 97 99 101 95 105 100 34 58 34 34 44 34 115 111 117 114 99 101 95 122 111 110 101 95 105 100 34 58 34 34 44 34 116 97 114 103 101 116 95 122 111 110 101 95 105 100 34 58 34 34 44 34 99 111 109 112 117 116 101 95 112 111 111 108 95 105 100 34 58 34 34 44 34 114 101 102 101 114 101 110 99 101 34 58 34 80 76 65 78 78 69 68 45 80 65 89 76 79 65 68 34 44 34 115 116 97 116 101 34 58 34 34 44 34 115 99 104 101 100 117 108 101 100 95 115 116 97 114 116 95 97 116 34 58 34 48 48 48 49 45 48 49 45 48 49 84 48 48 58 48 48 58 48 48 90 34 44 34 101 120 112 101 99 116 101 100 95 102 105 110 105 115 104 95 97 116 34 58 34 48 48 48 49 45 48 49 45 48 49 84 48 48 58 48 48 58 48 48 90 34 44 34 116 111 116 97 108 95 101 115 116 105 109 97 116 101 100 95 114 111 119 115 34 58 48 44 34 99 114 101 97 116 101 100 95 97 116 34 58 34 48 48 48 49 45 48 49 45 48 49 84 48 48 58 48 48 58 48 48 90 34 44 34 117 112 100 97 116 101 100 95 97 116 34 58 34 48 48 48 49 45 48 49 45 48 49 84 48 48 58 48 48 58 48 48 90 34 44 34 118 101 114 115 105 111 110 34 58 48 125] Status:running Attempts:2 MaxAttempts:5 AvailableAt:2026-08-18 08:00:01 +0000 UTC LockedAt:2026-08-18 08:00:10 +0000 UTC LastError:decode inference_run_planned job: json: cannot unmarshal object into Go value of type string CreatedAt:2026-08-18 08:00:00 +0000 UTC UpdatedAt:2026-08-18 08:00:10 +0000 UTC}]
FAIL
FAIL	github.com/zhanglei10281852-gif/ai/internal/worker	0.500s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

包含完整推理运行对象的合法 planned-run payload 必须成功解码并走到任务完成确认；一次 RunOnce 后任务不得在十秒后的领取中再次出现。定向 worker 用例及相关事件处理回归须通过，复现测试和重复领取断言不得修改、跳过或弱化。

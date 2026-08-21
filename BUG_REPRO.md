# Bug Reproduction

## 包的性质

当前 tasks/0069/test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

队列里的 execution_request_submitted 载荷是完整请求对象，worker 处理一轮后却没有确认，租约到期还能领取同一个 ID。请修复合法载荷的解码与完成路径。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gomark-go-tasks-root
- 仓库地址：https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git
- parent SHA：7ef5131e4c57dc33728e2b25ac9b1cd1ce7dd71d

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git bug-repro
cd bug-repro
git checkout --detach 7ef5131e4c57dc33728e2b25ac9b1cd1ce7dd71d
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
    annotation_intake_behavior_test.go:38: completed planned event was reclaimed: [{ID:job_planned_payload Kind:execution_request_submitted AggregateID:run_planned_payload Payload:[123 34 105 100 34 58 34 114 117 110 95 112 108 97 110 110 101 100 95 112 97 121 108 111 97 100 34 44 34 119 111 114 107 115 112 97 99 101 95 105 100 34 58 34 34 44 34 114 101 113 117 101 115 116 101 114 95 122 111 110 101 95 105 100 34 58 34 34 44 34 101 120 101 99 117 116 105 111 110 95 122 111 110 101 95 105 100 34 58 34 34 44 34 101 120 101 99 117 116 105 111 110 95 112 111 111 108 95 105 100 34 58 34 34 44 34 114 101 113 117 101 115 116 95 107 101 121 34 58 34 80 76 65 78 78 69 68 45 80 65 89 76 79 65 68 34 44 34 115 116 97 116 101 34 58 34 34 44 34 115 99 104 101 100 117 108 101 100 95 115 116 97 114 116 95 97 116 34 58 34 48 48 48 49 45 48 49 45 48 49 84 48 48 58 48 48 58 48 48 90 34 44 34 101 120 112 101 99 116 101 100 95 102 105 110 105 115 104 95 97 116 34 58 34 48 48 48 49 45 48 49 45 48 49 84 48 48 58 48 48 58 48 48 90 34 44 34 116 111 116 97 108 95 114 101 113 117 101 115 116 101 100 95 117 110 105 116 115 34 58 48 44 34 99 114 101 97 116 101 100 95 97 116 34 58 34 48 48 48 49 45 48 49 45 48 49 84 48 48 58 48 48 58 48 48 90 34 44 34 117 112 100 97 116 101 100 95 97 116 34 58 34 48 48 48 49 45 48 49 45 48 49 84 48 48 58 48 48 58 48 48 90 34 44 34 118 101 114 115 105 111 110 34 58 48 125] Status:running Attempts:2 MaxAttempts:5 AvailableAt:2026-08-18 08:00:01 +0000 UTC LockedAt:2026-08-18 08:00:10 +0000 UTC LastError:decode execution_request_submitted job: json: cannot unmarshal object into Go value of type string CreatedAt:2026-08-18 08:00:00 +0000 UTC UpdatedAt:2026-08-18 08:00:10 +0000 UTC}]
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/worker	0.074s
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
--- FAIL: TestRunOnceCompletesPlannedRunPayload (0.31s)
    annotation_intake_behavior_test.go:38: completed planned event was reclaimed: [{ID:job_planned_payload Kind:execution_request_submitted AggregateID:run_planned_payload Payload:[123 34 105 100 34 58 34 114 117 110 95 112 108 97 110 110 101 100 95 112 97 121 108 111 97 100 34 44 34 119 111 114 107 115 112 97 99 101 95 105 100 34 58 34 34 44 34 114 101 113 117 101 115 116 101 114 95 122 111 110 101 95 105 100 34 58 34 34 44 34 101 120 101 99 117 116 105 111 110 95 122 111 110 101 95 105 100 34 58 34 34 44 34 101 120 101 99 117 116 105 111 110 95 112 111 111 108 95 105 100 34 58 34 34 44 34 114 101 113 117 101 115 116 95 107 101 121 34 58 34 80 76 65 78 78 69 68 45 80 65 89 76 79 65 68 34 44 34 115 116 97 116 101 34 58 34 34 44 34 115 99 104 101 100 117 108 101 100 95 115 116 97 114 116 95 97 116 34 58 34 48 48 48 49 45 48 49 45 48 49 84 48 48 58 48 48 58 48 48 90 34 44 34 101 120 112 101 99 116 101 100 95 102 105 110 105 115 104 95 97 116 34 58 34 48 48 48 49 45 48 49 45 48 49 84 48 48 58 48 48 58 48 48 90 34 44 34 116 111 116 97 108 95 114 101 113 117 101 115 116 101 100 95 117 110 105 116 115 34 58 48 44 34 99 114 101 97 116 101 100 95 97 116 34 58 34 48 48 48 49 45 48 49 45 48 49 84 48 48 58 48 48 58 48 48 90 34 44 34 117 112 100 97 116 101 100 95 97 116 34 58 34 48 48 48 49 45 48 49 45 48 49 84 48 48 58 48 48 58 48 48 90 34 44 34 118 101 114 115 105 111 110 34 58 48 125] Status:running Attempts:2 MaxAttempts:5 AvailableAt:2026-08-18 08:00:01 +0000 UTC LockedAt:2026-08-18 08:00:10 +0000 UTC LastError:decode execution_request_submitted job: json: cannot unmarshal object into Go value of type string CreatedAt:2026-08-18 08:00:00 +0000 UTC UpdatedAt:2026-08-18 08:00:10 +0000 UTC}]
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/worker	0.486s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

合法执行请求事件按正确结构解码并完成确认，处理一轮后同一任务不再可领取；错误载荷仍走既有失败路径。重复领取定向用例需在不改测试和不绕过解码的条件下通过。

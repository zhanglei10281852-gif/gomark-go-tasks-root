# Bug Reproduction

## 包的性质

当前 tasks/0004/test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

一个 outbox 任务已经耗尽重试并进入 `dead`，较早启动的执行回调稍后返回成功，却又把状态覆盖为 `succeeded`，对应告警和补偿随之消失。请修复完成确认时的并发保护，迟到回调不得改写任何终态。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gomark-go-tasks-root
- 仓库地址：https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git
- parent SHA：c2867a236b7ceb2920998edba3d3295c80a0133f

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git bug-repro
cd bug-repro
git checkout --detach c2867a236b7ceb2920998edba3d3295c80a0133f
go test ./internal/storage/sqlite -run ^TestStaleCompletionCannotOverwriteDeadJob$ -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/storage/sqlite -run ^TestStaleCompletionCannotOverwriteDeadJob$ -count=1
--- FAIL: TestStaleCompletionCannotOverwriteDeadJob (0.08s)
    annotation_repo_behavior_test.go:124: late completion error = <nil>
FAIL
FAIL	github.com/zhanglei10281852-gif/ai/internal/storage/sqlite	0.084s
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
$ go test ./internal/storage/sqlite -run ^TestStaleCompletionCannotOverwriteDeadJob$ -count=1
--- FAIL: TestStaleCompletionCannotOverwriteDeadJob (0.30s)
    annotation_repo_behavior_test.go:124: late completion error = <nil>
FAIL
FAIL	github.com/zhanglei10281852-gif/ai/internal/storage/sqlite	0.477s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

任务进入 dead 等终态后，较早执行回调的迟到成功确认不得将其覆盖为 succeeded，也不得消除既有告警或补偿状态；完成确认在并发下必须保持终态不可逆。指定的 go test -race 用例及相关状态机回归须通过，不得修改测试或放宽单一终态检查。

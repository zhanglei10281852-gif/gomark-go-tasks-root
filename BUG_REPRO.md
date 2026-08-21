# Bug Reproduction

## 包的性质

当前 tasks/0061/test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

一个 policy outbox job 已达到最大次数并记录为 dead，之前发出的调用随后才回报成功，状态又被写成 succeeded，死信告警因此消失。请修复完成确认的终态保护，迟到回调不能改写 dead。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gomark-go-tasks-root
- 仓库地址：https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git
- parent SHA：62d16999e0089245afcc8019317136c07bf80752

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git bug-repro
cd bug-repro
git checkout --detach 62d16999e0089245afcc8019317136c07bf80752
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
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/storage/sqlite	0.089s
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
--- FAIL: TestStaleCompletionCannotOverwriteDeadJob (0.32s)
    annotation_repo_behavior_test.go:124: late completion error = <nil>
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/storage/sqlite	0.537s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

迟到的成功回调只能确认仍处于 running 且由当前执行持有的任务，已经 dead 的终态不可被覆盖；普通按时完成仍进入 succeeded。冻结的竞态用例继续带 race 运行并恢复绿色。

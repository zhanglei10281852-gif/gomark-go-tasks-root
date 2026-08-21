# Bug Reproduction

## 包的性质

当前 tasks/0056/test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

某次执行的 readiness 能看到已绑定版本，详情主体也正常，但 tool_revisions 总是空数组。请修复详情关联键，并确保不会带出同工作空间其它请求的工具。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gomark-go-tasks-root
- 仓库地址：https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git
- parent SHA：d524c47742aad345b099e5918912eab3c7ceb4a9

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git bug-repro
cd bug-repro
git checkout --detach d524c47742aad345b099e5918912eab3c7ceb4a9
go test ./internal/service -run ^TestExecutionRequestDetailLoadsOnlyItsOwnToolRevisions$ -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/service -run ^TestExecutionRequestDetailLoadsOnlyItsOwnToolRevisions$ -count=1
--- FAIL: TestExecutionRequestDetailLoadsOnlyItsOwnToolRevisions (0.46s)
    annotation_repo_behavior_test.go:130: detail revisions = []
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/service	0.459s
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
$ go test ./internal/service -run ^TestExecutionRequestDetailLoadsOnlyItsOwnToolRevisions$ -count=1
--- FAIL: TestExecutionRequestDetailLoadsOnlyItsOwnToolRevisions (1.20s)
    annotation_repo_behavior_test.go:130: detail revisions = []
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/service	1.394s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

执行详情返回当前 request 绑定的全部 tool_revisions，不能因关联键错误得到空数组，也不能混入同工作空间的其它版本；主体和 readiness 行为保持不变。既有详情隔离用例必须在原断言下通过。

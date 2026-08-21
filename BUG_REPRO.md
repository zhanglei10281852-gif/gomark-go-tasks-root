# Bug Reproduction

## 包的性质

当前 tasks/0057/test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

登录用户创建空间后，审计 actor 被写成 system，真正的后台事件也是 system，合规侧无法区分来源。请修复人工请求的身份归属，同时保留无 principal 场景的系统身份。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gomark-go-tasks-root
- 仓库地址：https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git
- parent SHA：6f7e8852beeff1cbd8fc52439f5f201edcc35c55

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git bug-repro
cd bug-repro
git checkout --detach 6f7e8852beeff1cbd8fc52439f5f201edcc35c55
go test ./internal/service -run ^TestAuditAttributesMutationToAuthenticatedPrincipal$ -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/service -run ^TestAuditAttributesMutationToAuthenticatedPrincipal$ -count=1
--- FAIL: TestAuditAttributesMutationToAuthenticatedPrincipal (0.48s)
    annotation_repo_behavior_test.go:157: workspace audit actor = "system", want "usr_dda333001cf07869287ea93b"
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/service	0.479s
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
$ go test ./internal/service -run ^TestAuditAttributesMutationToAuthenticatedPrincipal$ -count=1
--- FAIL: TestAuditAttributesMutationToAuthenticatedPrincipal (1.14s)
    annotation_repo_behavior_test.go:157: workspace audit actor = "system", want "usr_383b71e0b1128413773e334d"
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/service	1.317s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

人工认证请求产生的审计事件以真实 principal 为 actor，后台无身份上下文时仍记录 system；request_id 继续贯穿链路。身份归属用例应直接转绿，不允许通过修改测试或跳过 actor 检查达成。

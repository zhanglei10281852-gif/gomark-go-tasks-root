# Bug Reproduction

## 包的性质

当前 tasks/0052/test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

开发者和工具操作员拿到的 token 字符串各不相同，但长度完全一致；先请求开发者接口，再用操作员 token 请求同一资源，审计显示两次都是开发者。请先不要修改代码，检查认证缓存是否在查库前误用了相同键。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gomark-go-tasks-root
- 仓库地址：https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git
- parent SHA：c4f1b360ec33defef745a771fec2020143007324

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git bug-repro
cd bug-repro
git checkout --detach c4f1b360ec33defef745a771fec2020143007324
go test ./internal/service -run ^TestAuthenticationCacheIsScopedByToken$ -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/service -run ^TestAuthenticationCacheIsScopedByToken$ -count=1
--- FAIL: TestAuthenticationCacheIsScopedByToken (0.57s)
    annotation_core_behavior_test.go:254: data principal = {UserID:usr_8d62da76935dac2db9b3798a Email:ops@example.test DisplayName:Ops Role:agent_developer SessionID:ses_eb843b0dc83d0fdaa9258f57}
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/service	0.573s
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
$ go test ./internal/service -run ^TestAuthenticationCacheIsScopedByToken$ -count=1
--- FAIL: TestAuthenticationCacheIsScopedByToken (1.35s)
    annotation_core_behavior_test.go:254: data principal = {UserID:usr_29f3e96e0a33ed7e21911c3b Email:ops@example.test DisplayName:Ops Role:agent_developer SessionID:ses_b7209c77093c1ec99c822bde}
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/service	1.540s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

结论要落到 internal/service/auth.go 的 AuthService.Authenticate，说明以 token 长度作为缓存键如何让不同凭据命中同一 principal，并用查询是否被短路及两次认证结果证明身份串用；调查期间不得改生产代码、测试或配置。；诊断结论需指出根因及失效机制，目标仓库代码、测试和配置零改动。

# Bug Reproduction

## 包的性质

当前 tasks/0045/test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

创建治理空间的请求携带 X-Request-ID，响应头也回了同一个值，可审计列表里刚生成的记录没有这个编号；请求取消信号也传不到存储层。请修复认证后上下文的连续性。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gomark-go-tasks-root
- 仓库地址：https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git
- parent SHA：ecf7317cb3568adefa1f57564334137173633816

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git bug-repro
cd bug-repro
git checkout --detach ecf7317cb3568adefa1f57564334137173633816
go test ./internal/httpapi -run ^TestAuthenticatedAuditKeepsRequestID$ -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/httpapi -run ^TestAuthenticatedAuditKeepsRequestID$ -count=1
2026/08/21 20:06:11 INFO http request request_id="" method=POST path=/api/v1/auth/login status=200 duration_ms=83
2026/08/21 20:06:11 INFO http request request_id="" method=POST path=/api/v1/workspaces status=201 duration_ms=18
2026/08/21 20:06:11 INFO http request request_id="" method=GET path=/api/v1/audit status=200 duration_ms=0
--- FAIL: TestAuthenticatedAuditKeepsRequestID (0.30s)
    annotation_core_behavior_test.go:70: audit page = {Items:[] Total:0}
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/httpapi	0.304s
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
$ go test ./internal/httpapi -run ^TestAuthenticatedAuditKeepsRequestID$ -count=1
2026/08/21 20:12:05 INFO http request request_id="" method=POST path=/api/v1/auth/login status=200 duration_ms=149
2026/08/21 20:12:05 INFO http request request_id="" method=POST path=/api/v1/workspaces status=201 duration_ms=13
2026/08/21 20:12:05 INFO http request request_id="" method=GET path=/api/v1/audit status=200 duration_ms=12
--- FAIL: TestAuthenticatedAuditKeepsRequestID (0.73s)
    annotation_core_behavior_test.go:70: audit page = {Items:[] Total:0}
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/httpapi	0.912s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

认证中间件写入 principal 后仍须保留原 request ID、取消信号和 deadline，下游审计能按调用方编号查到成功事件。现有上下文传播测试不调整，定向执行恢复通过且取消路径仍被覆盖。

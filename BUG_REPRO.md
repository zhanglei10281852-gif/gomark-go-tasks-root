# Bug Reproduction

## 包的性质

当前 tasks/0055/test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

合规人员按 request_id=target 查询审计，limit=1 返回空 items，但 total 却包含另一个 request 的事件；改成 limit=10 才看见目标。请先不要修改代码，核对 repository 的过滤参数何时进入分页。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gomark-go-tasks-root
- 仓库地址：https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git
- parent SHA：4a79a4ab780abd6bf86f1a253b3e6fb89a719d0c

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git bug-repro
cd bug-repro
git checkout --detach 4a79a4ab780abd6bf86f1a253b3e6fb89a719d0c
go test ./internal/service -run ^TestAuditRequestFilterIsAppliedBeforePagination$ -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/service -run ^TestAuditRequestFilterIsAppliedBeforePagination$ -count=1
--- FAIL: TestAuditRequestFilterIsAppliedBeforePagination (0.47s)
    annotation_repo_behavior_test.go:105: filtered audit page = {Items:[] Total:15}
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/service	0.469s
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
$ go test ./internal/service -run ^TestAuditRequestFilterIsAppliedBeforePagination$ -count=1
--- FAIL: TestAuditRequestFilterIsAppliedBeforePagination (1.16s)
    annotation_repo_behavior_test.go:105: filtered audit page = {Items:[] Total:15}
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/service	1.343s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

报告必须关联 internal/repository/store.go 的 AuditFilter.BroadPage 与 QueryService.Audit，解释先分页再内存过滤为何造成空页和错误 total，并用 limit=1 与扩大 limit 的查询结果印证顺序问题；目标仓库维持零改动。；诊断结论需指出根因及失效机制，目标仓库代码、测试和配置零改动。

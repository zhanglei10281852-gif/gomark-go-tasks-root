# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

批量 API 同时接收 REV-A 和 REV-B，SQLite 中两行都存在且 ID 不同，JSON 响应却把两个成功元素都写成 REV-B 的 ID。请先不要修改代码，对照批量 service 的返回切片和两行持久化记录找出身份被覆盖的时机。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/agent-tool-governance-task-23
- 仓库地址：https://github.com/zhanglei10281852-gif/agent-tool-governance-task-23.git
- parent SHA：aaed9ba642f9535caf71f3d3f9c8aec3c24d0971

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/agent-tool-governance-task-23.git bug-repro
cd bug-repro
git checkout --detach aaed9ba642f9535caf71f3d3f9c8aec3c24d0971
go test ./internal/httpapi -run ^TestBulkToolRevisionResponseKeepsIndependentItems$ -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/httpapi -run ^TestBulkToolRevisionResponseKeepsIndependentItems$ -count=1
2026/08/21 09:33:19 INFO http request request_id="" method=POST path=/api/v1/tool-revisions/bulk status=201 duration_ms=10
--- FAIL: TestBulkToolRevisionResponseKeepsIndependentItems (0.22s)
    annotation_intake_behavior_test.go:157: bulk response revisions = map[created_at:2026-08-18T08:00:00Z expires_at:2026-08-20T08:00:00Z id:revision_185708fb2d136c9059fa8b73 operation_count:1 protocol_family:policy requested_units:30 requester_zone_id:trust_zone_bdb82dba5b6e69a178369164 state:registered updated_at:2026-08-18T08:00:00Z version:1 version_tag:BULK-REV-B workspace_id:workspace_54d840003976f69b123921e2] / map[created_at:2026-08-18T08:00:00Z expires_at:2026-08-20T08:00:00Z id:revision_185708fb2d136c9059fa8b73 operation_count:1 protocol_family:policy requested_units:30 requester_zone_id:trust_zone_bdb82dba5b6e69a178369164 state:registered updated_at:2026-08-18T08:00:00Z version:1 version_tag:BULK-REV-B workspace_id:workspace_54d840003976f69b123921e2]
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/httpapi	0.224s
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
$ go test ./internal/httpapi -run ^TestBulkToolRevisionResponseKeepsIndependentItems$ -count=1
2026/08/21 09:42:31 INFO http request request_id="" method=POST path=/api/v1/tool-revisions/bulk status=201 duration_ms=35
--- FAIL: TestBulkToolRevisionResponseKeepsIndependentItems (0.73s)
    annotation_intake_behavior_test.go:157: bulk response revisions = map[created_at:2026-08-18T08:00:00Z expires_at:2026-08-20T08:00:00Z id:revision_4d532f1cf3136e8d267c955f operation_count:1 protocol_family:policy requested_units:30 requester_zone_id:trust_zone_31b633246b969d79b5470627 state:registered updated_at:2026-08-18T08:00:00Z version:1 version_tag:BULK-REV-B workspace_id:workspace_b1dcb278d886b6d8bdb8c4db] / map[created_at:2026-08-18T08:00:00Z expires_at:2026-08-20T08:00:00Z id:revision_4d532f1cf3136e8d267c955f operation_count:1 protocol_family:policy requested_units:30 requester_zone_id:trust_zone_31b633246b969d79b5470627 state:registered updated_at:2026-08-18T08:00:00Z version:1 version_tag:BULK-REV-B workspace_id:workspace_b1dcb278d886b6d8bdb8c4db]
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/httpapi	0.956s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

诊断结论需命中 internal/domain/tool_revision.go 的 ToolRevision.CopyInto 与 CatalogService.BulkRegisterToolRevisions，说明共享地址如何让两个成功项最终指向第二条记录；以响应切片和数据库两行对照证明覆盖过程，仓库保持零修改。；诊断结论需指出根因及失效机制，目标仓库代码、测试和配置零改动。

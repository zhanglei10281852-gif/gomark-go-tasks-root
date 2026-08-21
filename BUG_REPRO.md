# Bug Reproduction

## 包的性质

当前 tasks/0007/test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

一次批量登记提交了两个不同 revision，接口显示两项成功，目录中也确实保存了两条独立快照；但响应里的两个 item 最后都成了第二条的 ID，客户端随后把第一条运行绑定到了错误对象。这里仅做诊断，不改代码，生产代码、测试和配置全部维持现状。请对照批量响应与目录结果，查清两个成功项为什么在返回阶段互相覆盖。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gomark-go-tasks-root
- 仓库地址：https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git
- parent SHA：c1f8950b4aa45c9dea517193996ae2127a91bce1

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git bug-repro
cd bug-repro
git checkout --detach c1f8950b4aa45c9dea517193996ae2127a91bce1
go test ./internal/httpapi -run ^TestBulkSnapshotResponseKeepsIndependentItems$ -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/httpapi -run ^TestBulkSnapshotResponseKeepsIndependentItems$ -count=1
2026/08/21 17:35:46 INFO http request request_id="" method=POST path=/api/v1/dataset-snapshots/bulk status=201 duration_ms=10
--- FAIL: TestBulkSnapshotResponseKeepsIndependentItems (0.21s)
    annotation_intake_behavior_test.go:157: bulk response snapshots = map[created_at:2026-08-18T08:00:00Z estimated_rows:30 expires_at:2026-08-20T08:00:00Z id:snapshot_dbc7879e9bdb4b5c3d1b0507 partition_count:1 schema_family:policy source_revision:BULK-REV-B source_zone_id:data_zone_ccd06ff476267b276e7ed7d4 state:registered updated_at:2026-08-18T08:00:00Z version:1 workspace_id:workspace_c6d8960dac14bf38c815f388] / map[created_at:2026-08-18T08:00:00Z estimated_rows:30 expires_at:2026-08-20T08:00:00Z id:snapshot_dbc7879e9bdb4b5c3d1b0507 partition_count:1 schema_family:policy source_revision:BULK-REV-B source_zone_id:data_zone_ccd06ff476267b276e7ed7d4 state:registered updated_at:2026-08-18T08:00:00Z version:1 workspace_id:workspace_c6d8960dac14bf38c815f388]
FAIL
FAIL	github.com/zhanglei10281852-gif/ai/internal/httpapi	0.209s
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
$ go test ./internal/httpapi -run ^TestBulkSnapshotResponseKeepsIndependentItems$ -count=1
2026/08/21 17:42:44 INFO http request request_id="" method=POST path=/api/v1/dataset-snapshots/bulk status=201 duration_ms=37
--- FAIL: TestBulkSnapshotResponseKeepsIndependentItems (0.76s)
    annotation_intake_behavior_test.go:157: bulk response snapshots = map[created_at:2026-08-18T08:00:00Z estimated_rows:30 expires_at:2026-08-20T08:00:00Z id:snapshot_573593781eb4e7b232a928af partition_count:1 schema_family:policy source_revision:BULK-REV-B source_zone_id:data_zone_bf9939195abb18dccd4d308a state:registered updated_at:2026-08-18T08:00:00Z version:1 workspace_id:workspace_4a586aa121f86abcd1931039] / map[created_at:2026-08-18T08:00:00Z estimated_rows:30 expires_at:2026-08-20T08:00:00Z id:snapshot_573593781eb4e7b232a928af partition_count:1 schema_family:policy source_revision:BULK-REV-B source_zone_id:data_zone_bf9939195abb18dccd4d308a state:registered updated_at:2026-08-18T08:00:00Z version:1 workspace_id:workspace_4a586aa121f86abcd1931039]
FAIL
FAIL	github.com/zhanglei10281852-gif/ai/internal/httpapi	0.968s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

诊断必须定位 internal/domain/dataset_snapshot.go 的 DatasetSnapshot.CopyInto 和 internal/service/bulk.go 的 CatalogService.BulkRegisterSnapshots，证明循环外复用 sharedSnapshot 指针使第二次 CopyInto 覆盖两个响应项，而两次登记事务已分别保存独立快照；需对照批量响应中的重复 ID 与目录中的两个 revision。定向复现完成且仓库零改动。

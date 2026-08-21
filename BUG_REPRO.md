# Bug Reproduction

## 包的性质

当前 tasks/0058/test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

灾备导入的一条 audit metadata 只有半段 JSON，查询接口却返回空对象而不是错误。先不要修改代码，请沿原始列值、解码结果和错误传播找出损坏证据被接受的位置。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gomark-go-tasks-root
- 仓库地址：https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git
- parent SHA：fab1ae8a6c53e1424c1f231e26ec87ad8712cf28

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git bug-repro
cd bug-repro
git checkout --detach fab1ae8a6c53e1424c1f231e26ec87ad8712cf28
go test ./internal/storage/sqlite -run ^TestAuditListRejectsCorruptMetadata$ -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/storage/sqlite -run ^TestAuditListRejectsCorruptMetadata$ -count=1
--- FAIL: TestAuditListRejectsCorruptMetadata (0.09s)
    annotation_repo_behavior_test.go:76: audit list accepted an event with unreadable metadata
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/storage/sqlite	0.099s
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
$ go test ./internal/storage/sqlite -run ^TestAuditListRejectsCorruptMetadata$ -count=1
--- FAIL: TestAuditListRejectsCorruptMetadata (0.29s)
    annotation_repo_behavior_test.go:76: audit list accepted an event with unreadable metadata
FAIL
FAIL	github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/storage/sqlite	0.465s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

只读调查需命中 internal/storage/sqlite/read_core.go 的 decodeMetadata 与 queries.ListAuditEvents，解释损坏 JSON 的解码错误怎样被丢弃并替换为空对象；以数据库原始 metadata、返回值和错误传播路径构成证据，仓库文件不发生变化。；诊断结论需指出根因及失效机制，目标仓库代码、测试和配置零改动。

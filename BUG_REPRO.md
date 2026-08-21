# Bug Reproduction

## 包的性质

当前 tasks/0028/test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

同一订单同一天已经有护理记录时，值班人员再次提交会收到 500，原记录其实仍然完好。本次只做诊断，不改代码；生产代码、测试和配置都维持原状。请复现重复提交并排查唯一约束错误从写库到 HTTP 响应的传播过程，解释它为何被当成服务故障。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gomark-go-tasks-root
- 仓库地址：https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git
- parent SHA：89b469beff9205df700e373a4eeb8ce2b0d997f6

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git bug-repro
cd bug-repro
git checkout --detach 89b469beff9205df700e373a4eeb8ce2b0d997f6
go test ./internal/pet -run ^TestAnnotationDuplicateRecordReturnsConflict$ -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/pet -run ^TestAnnotationDuplicateRecordReturnsConflict$ -count=1
--- FAIL: TestAnnotationDuplicateRecordReturnsConflict (0.29s)
    annotation_pet_behavior_test.go:556: duplicate record error=write daily record: constraint failed: UNIQUE constraint failed: daily_records.order_id, daily_records.record_date (2067)
FAIL
FAIL	github.com/zhanglei10281852-gif/pet-foster-go/internal/pet	0.291s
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
$ go test ./internal/pet -run ^TestAnnotationDuplicateRecordReturnsConflict$ -count=1
--- FAIL: TestAnnotationDuplicateRecordReturnsConflict (0.95s)
    annotation_pet_behavior_test.go:556: duplicate record error=write daily record: constraint failed: UNIQUE constraint failed: daily_records.order_id, daily_records.record_date (2067)
FAIL
FAIL	github.com/zhanglei10281852-gif/pet-foster-go/internal/pet	1.152s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

诊断必须命中 internal/pet/domain.go 的 dailyRecordWriteError，说明它用 %v 重建错误导致唯一约束链丢失，Service.AddRecord 无法经 translateServiceError 映射为冲突，HTTP 因而返回 500；证据需确认重复提交失败后原记录内容不变且没有第二行。复现和调查不得改变目标仓库的生产代码、测试或配置。

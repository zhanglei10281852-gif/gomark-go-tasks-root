# Bug Reproduction

## 包的性质

当前 tasks/0026/test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

寄养订单正在进行时，护理人员误选了入住前一天作为记录日期，系统仍保存成功，客户时间线出现一条寄养开始前的护理记录。请修复日期边界校验，越界输入应返回 400；测试用例保持原样，不要放宽日期断言，范围内记录仍须正常保存。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gomark-go-tasks-root
- 仓库地址：https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git
- parent SHA：e3aab7b77c871d4547937736a3d5c67f21b6ada8

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git bug-repro
cd bug-repro
git checkout --detach e3aab7b77c871d4547937736a3d5c67f21b6ada8
go test ./internal/pet -run ^TestAnnotationRecordDateInsideFosterPeriod$ -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/pet -run ^TestAnnotationRecordDateInsideFosterPeriod$ -count=1
--- FAIL: TestAnnotationRecordDateInsideFosterPeriod (0.34s)
    annotation_pet_behavior_test.go:501: record error=<nil>
FAIL
FAIL	github.com/zhanglei10281852-gif/pet-foster-go/internal/pet	0.340s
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
$ go test ./internal/pet -run ^TestAnnotationRecordDateInsideFosterPeriod$ -count=1
--- FAIL: TestAnnotationRecordDateInsideFosterPeriod (0.85s)
    annotation_pet_behavior_test.go:501: record error=<nil>
FAIL
FAIL	github.com/zhanglei10281852-gif/pet-foster-go/internal/pet	1.037s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

新增护理记录的日期早于入住日或晚于离店日时必须返回 400，且不得写入记录；位于寄养区间边界及区间内的日期仍可正常保存。TestAnnotationRecordDateInsideFosterPeriod 应由红转绿，internal/pet 和全量回归通过，禁止修改测试、放宽日期范围断言或绕过生产端校验。

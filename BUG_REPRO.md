# Bug Reproduction

## 包的性质

当前 tasks/0021/test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

移动端偶尔把同一个护理项目重复放进订单 `services` 数组，接口返回 500，订单没有创建。这个输入本应在写数据库前作为 400 参数错误拒绝。先不要修改代码，只诊断原因；生产代码、测试和配置保持原样。请查明重复项为何一路走到唯一约束，并用数据库状态确认事务是否完整回滚。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gomark-go-tasks-root
- 仓库地址：https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git
- parent SHA：d9f056b9af9c12d094475c503577c1e658d704e6

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git bug-repro
cd bug-repro
git checkout --detach d9f056b9af9c12d094475c503577c1e658d704e6
go test ./internal/pet -run ^TestAnnotationDuplicateServiceSelectionValidation$ -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/pet -run ^TestAnnotationDuplicateServiceSelectionValidation$ -count=1
--- FAIL: TestAnnotationDuplicateServiceSelectionValidation (0.24s)
    annotation_pet_behavior_test.go:423: duplicate service error=constraint failed: UNIQUE constraint failed: order_services.order_id, order_services.service_id (2067)
FAIL
FAIL	github.com/zhanglei10281852-gif/pet-foster-go/internal/pet	0.248s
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
$ go test ./internal/pet -run ^TestAnnotationDuplicateServiceSelectionValidation$ -count=1
--- FAIL: TestAnnotationDuplicateServiceSelectionValidation (0.72s)
    annotation_pet_behavior_test.go:423: duplicate service error=constraint failed: UNIQUE constraint failed: order_services.order_id, order_services.service_id (2067)
FAIL
FAIL	github.com/zhanglei10281852-gif/pet-foster-go/internal/pet	0.916s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

诊断必须指出 internal/pet/domain.go 的 normalizeOrderServices 未检查重复 service_id，以及 Service.CreateOrder 将重复行写到唯一约束后产生未分类错误和 500 的传播链；数据库证据应确认第二次 INSERT 失败后订单与关联项目完整回滚。目标仓库的生产代码、测试、配置在调查期间保持原状。

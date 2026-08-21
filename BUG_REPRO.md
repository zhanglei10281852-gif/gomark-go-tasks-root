# Bug Reproduction

## 包的性质

当前 tasks/0019/test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

客户提交寄养订单后立即关闭页面，网关已经取消请求，但后台仍生成了订单和操作日志，重试后出现重复预约。请修复 context 传播和事务处理；既有测试不要改，也不得绕过取消场景的验证，已经取消的调用不能继续写入业务记录。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gomark-go-tasks-root
- 仓库地址：https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git
- parent SHA：9c2792b51a7b55887c6b7d560bac248d1c9d47b9

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git bug-repro
cd bug-repro
git checkout --detach 9c2792b51a7b55887c6b7d560bac248d1c9d47b9
go test ./internal/pet -run ^TestAnnotationCancelledContextStopsOrderCreation$ -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/pet -run ^TestAnnotationCancelledContextStopsOrderCreation$ -count=1
--- FAIL: TestAnnotationCancelledContextStopsOrderCreation (0.24s)
    annotation_pet_behavior_test.go:323: cancelled request created an order
FAIL
FAIL	github.com/zhanglei10281852-gif/pet-foster-go/internal/pet	0.241s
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
$ go test ./internal/pet -run ^TestAnnotationCancelledContextStopsOrderCreation$ -count=1
--- FAIL: TestAnnotationCancelledContextStopsOrderCreation (0.72s)
    annotation_pet_behavior_test.go:323: cancelled request created an order
FAIL
FAIL	github.com/zhanglei10281852-gif/pet-foster-go/internal/pet	0.904s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

请求 context 在建单过程中被取消后，调用必须停止并且订单、订单服务及操作日志均不得提交；未取消的正常请求仍能以完整事务创建订单。TestAnnotationCancelledContextStopsOrderCreation 需实现修复前失败、修复后通过，context 相关包测试和全量回归成功；不能改测试、忽略取消信号或绕过持久化不变量。

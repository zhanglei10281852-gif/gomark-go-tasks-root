# Bug Reproduction

## 包的性质

当前 tasks/0013/test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

管理员因账号疑似泄露而重置客户密码，客户用新密码可以登录，但安全人员拿旧 token 复查时仍能读取原来的订单。当前只调查原因，不改代码，生产代码、测试与配置一律不作调整；请用实际复现和调用链说明后台重置为何没有切断既有访问，以及事务边界是否留下了不一致窗口。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gomark-go-tasks-root
- 仓库地址：https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git
- parent SHA：697bf88c4ea88516d7e8350bc8d15755128323ea

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git bug-repro
cd bug-repro
git checkout --detach 697bf88c4ea88516d7e8350bc8d15755128323ea
go test ./internal/pet -run ^TestAnnotationAdminResetRevokesSessions$ -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/pet -run ^TestAnnotationAdminResetRevokesSessions$ -count=1
--- FAIL: TestAnnotationAdminResetRevokesSessions (0.30s)
    annotation_pet_behavior_test.go:142: token after reset error=<nil>
FAIL
FAIL	github.com/zhanglei10281852-gif/pet-foster-go/internal/pet	0.306s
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
$ go test ./internal/pet -run ^TestAnnotationAdminResetRevokesSessions$ -count=1
--- FAIL: TestAnnotationAdminResetRevokesSessions (0.80s)
    annotation_pet_behavior_test.go:142: token after reset error=<nil>
FAIL
FAIL	github.com/zhanglei10281852-gif/pet-foster-go/internal/pet	0.979s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

结论必须命中 internal/pet/store.go 的 Store.resetPasswordOnly，追踪 Service.ResetPassword 只更新密码散列、未在同一事务撤销 pet_sessions，最终使旧 token 仍被 Authenticate 接受的过程；证据需同时显示新密码可登录、旧 token 可读订单及数据库会话仍未撤销，并明确不存在中间失败造成的不一致窗口保护。全程不得修改目标仓库的代码、测试或配置。

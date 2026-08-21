# Bug Reproduction

## 包的性质

当前 tasks/0012/test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

一个用户名已经注册成功后，页面重复提交同名注册会收到 500“服务内部错误”，客服无法判断是账号占用还是系统故障。请修复错误响应：这里应明确返回 409 冲突，同时不能覆盖原账号的密码和资料；已有测试文件和断言保持原样，不得绕过重复注册验证。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gomark-go-tasks-root
- 仓库地址：https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git
- parent SHA：25aea569a341d721e29e9c6d2cc49f80e3fb33bb

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git bug-repro
cd bug-repro
git checkout --detach 25aea569a341d721e29e9c6d2cc49f80e3fb33bb
go test ./internal/pet -run ^TestAnnotationDuplicateRegistrationConflict$ -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/pet -run ^TestAnnotationDuplicateRegistrationConflict$ -count=1
--- FAIL: TestAnnotationDuplicateRegistrationConflict (0.23s)
    annotation_pet_behavior_test.go:84: duplicate registration error=register user conflict: constraint failed: UNIQUE constraint failed: pet_users.username (2067)
FAIL
FAIL	github.com/zhanglei10281852-gif/pet-foster-go/internal/pet	0.231s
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
$ go test ./internal/pet -run ^TestAnnotationDuplicateRegistrationConflict$ -count=1
--- FAIL: TestAnnotationDuplicateRegistrationConflict (0.70s)
    annotation_pet_behavior_test.go:84: duplicate registration error=register user conflict: constraint failed: UNIQUE constraint failed: pet_users.username (2067)
FAIL
FAIL	github.com/zhanglei10281852-gif/pet-foster-go/internal/pet	0.891s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

对已存在用户名再次注册必须返回 409，原账号的密码、联系方式和登录能力均保持不变，未占用用户名仍可正常注册。TestAnnotationDuplicateRegistrationConflict 修复前失败、修复后通过，相关包与全量测试无回归；不得修改测试、放宽冲突断言或跳过真实注册入口。

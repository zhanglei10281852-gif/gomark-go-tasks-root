# Bug Reproduction

## 包的性质

当前 tasks/0015/test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

前端路由拼错后请求了 `/api/pet/not-a-number`，服务把它当成不存在的宠物返回 404，监控因此误判为数据被删除。非法或非正整数的资源 ID 应直接返回 400，不能静默转换成 0 再查库。请修正所有相关入口；现有测试文件和断言保持不变，不得跳过或削弱参数验证。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gomark-go-tasks-root
- 仓库地址：https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git
- parent SHA：a9eadbd52af8139d58e22310a8300a71568e8336

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git bug-repro
cd bug-repro
git checkout --detach a9eadbd52af8139d58e22310a8300a71568e8336
go test ./internal/pet -run ^TestAnnotationMalformedPathIDRejected$ -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/pet -run ^TestAnnotationMalformedPathIDRejected$ -count=1
2026/08/21 16:48:55 INFO pet http request request_id=req_ded4ee3223c95933101347c7 method=GET path=/api/pet/not-a-number status=404 duration_ms=0
--- FAIL: TestAnnotationMalformedPathIDRejected (0.17s)
    annotation_pet_behavior_test.go:203: status=404 body={"code":404,"data":null,"message":"资源不存在","requestId":"req_ded4ee3223c95933101347c7"}
FAIL
FAIL	github.com/zhanglei10281852-gif/pet-foster-go/internal/pet	0.170s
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
$ go test ./internal/pet -run ^TestAnnotationMalformedPathIDRejected$ -count=1
2026/08/21 16:56:59 INFO pet http request request_id=req_988767b489ef4829a135abf9 method=GET path=/api/pet/not-a-number status=404 duration_ms=15
--- FAIL: TestAnnotationMalformedPathIDRejected (0.56s)
    annotation_pet_behavior_test.go:203: status=404 body={"code":404,"data":null,"message":"资源不存在","requestId":"req_988767b489ef4829a135abf9"}
FAIL
FAIL	github.com/zhanglei10281852-gif/pet-foster-go/internal/pet	0.735s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

所有相关资源入口收到非数字、零或负数路径 ID 时都应直接返回 400，不得以 ID 0 查询数据库；合法正整数仍按存在性返回正常结果或 404。TestAnnotationMalformedPathIDRejected 必须从红变绿，internal/pet 和仓库全量测试通过，现有测试与参数断言不可修改、跳过或弱化。

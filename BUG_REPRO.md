# Bug Reproduction

## 包的性质

当前 tasks/0035/test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

一条 effective 走廊预约超过 deadline 后，调度引擎跑完周期，WindowsEscalated 仍为 0，运营监控因而漏报。这轮仅核查升级计数，生产代码保持不变；请拿预约服务返回的集合逐项对照引擎汇总值，已有统计测试照常执行，运行配置不要调整，并解释有效结果为何没有进入监控数字。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gomark-go-tasks-root
- 仓库地址：https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git
- parent SHA：8c258d75cedefbfdd47a10ba74b36808afeea453

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gomark-go-tasks-root.git bug-repro
cd bug-repro
git checkout --detach 8c258d75cedefbfdd47a10ba74b36808afeea453
go test ./internal/engine -run ^TestEngine_EscalateOverdueWindow$ -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/engine -run ^TestEngine_EscalateOverdueWindow$ -count=1
--- FAIL: TestEngine_EscalateOverdueWindow (0.21s)
    engine_test.go:112: expected at least 1 escalation
FAIL
FAIL	github.com/zhanglei10281852-gif/embodied-fleet-go/internal/engine	0.219s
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
$ go test ./internal/engine -run ^TestEngine_EscalateOverdueWindow$ -count=1
--- FAIL: TestEngine_EscalateOverdueWindow (0.43s)
    engine_test.go:112: expected at least 1 escalation
FAIL
FAIL	github.com/zhanglei10281852-gif/embodied-fleet-go/internal/engine	0.644s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

诊断须定位 internal/routing/service.go 的 Service.EscalateOverdue 与 internal/engine/engine.go 的 Engine.tick，说明有效升级集合返回后逐项调用 addEscalated(0) 如何使 WindowsEscalated 保持为零。应对照预约服务返回集合、升级后的预约状态和引擎统计值提供运行证据，目标仓库代码、测试和配置零改动。

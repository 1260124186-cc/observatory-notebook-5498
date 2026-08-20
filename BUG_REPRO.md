# 修复前故障复现（Docker）

## 项目与标准命令
项目为 `observatory-notebook`。复现命令：

```bash
go test -race ./internal/ingest -run TestRecordDoesNotDeadlockWhenSubscriberSubscribes -count=1
```

## 环境构建与编译

```bash
go build ./...
```

镜像构建、容器内 Go 版本检查和 `go build ./...` 均已通过；镜像使用当前机器平台验证。

## 故障触发步骤

1. 准备一条符合项目约束的观测工作流输入。
2. 执行上面的定向复现命令。
3. 观察记录、审核、简报或事件流程的返回结果。

## 实际错误输出

```text
--- FAIL: TestRecordDoesNotDeadlockWhenSubscriberSubscribes (0.70s)
    reentrant_bug_test.go:28: record workflow did not complete
FAIL
FAIL	example.com/observatory-notebook/internal/ingest	0.711s
```

## 期望行为

记录提交应在审计订阅动态变化时完成，事件发布不能使请求卡住。

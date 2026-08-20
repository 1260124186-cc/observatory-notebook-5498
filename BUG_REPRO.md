# 修复前故障复现（Docker）

## 项目与标准命令
项目为 `observatory-notebook`。复现命令：

```bash
go test ./internal/review -run TestExistingReviewConflictIsReturned -count=1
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
--- FAIL: TestExistingReviewConflictIsReturned (0.00s)
    duplicate_bug_test.go:24: expected persisted review conflict
FAIL
FAIL	example.com/observatory-notebook/internal/review	0.003s
```

## 期望行为

已有审核持久化结果时再次审核应返回冲突，观测仍保持待审核状态。

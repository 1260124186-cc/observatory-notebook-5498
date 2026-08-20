# 修复前故障复现（Docker）

## 项目与标准命令
项目为 `observatory-notebook`。复现命令：

```bash
go test ./internal/ingest -run TestDuplicateObservationReturnsConflict -count=1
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
--- FAIL: TestDuplicateObservationReturnsConflict (0.00s)
    duplicate_bug_test.go:20: expected duplicate observation error
FAIL
FAIL	example.com/observatory-notebook/internal/ingest	0.004s
```

## 期望行为

重复观测编号应向调用方返回冲突，存储中仍只保留第一次记录。

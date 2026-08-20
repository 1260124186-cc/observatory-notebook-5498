# 修复前故障复现（Docker）

## 项目与标准命令
项目为 `observatory-notebook`。复现命令：

```bash
go test ./internal/store -run TestGetObservationDoesNotExposeMutableState -count=1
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
--- FAIL: TestGetObservationDoesNotExposeMutableState (0.00s)
    alias_bug_test.go:23: repository state leaked through returned observation: domain.Observation{ID:"alias-1", Target:"Vega", ObservedAt:time.Date(2026, time.August, 20, 10, 0, 0, 0, time.UTC), Site:"ridge", Description:"steady observation", Tags:[]string{"forged"}, Status:"pending", CreatedAt:time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC), UpdatedAt:time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC)}
FAIL
FAIL	example.com/observatory-notebook/internal/store	0.001s
```

## 期望行为

读取结果应是与存储隔离的副本，修改副本不能污染标签或审核状态。

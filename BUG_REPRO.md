# Bug 复现说明

## 项目与标准命令

项目为 `observatory-notebook`。在该记录的 `env/` 目录中执行：

```bash
GOCACHE=/tmp/observatory-notebook-001-cache go test -race ./internal/ingest -run TestConcurrentCreateKeepsEventDeliverySafe -count=1
```

## 环境构建与编译

```bash
go build ./...
```

命令可完成编译。Docker 验证因当前机器的 Docker daemon socket 不可访问，未能启动容器；本地 Go 编译与复现命令已执行。

## 故障触发步骤

1. 进入 `env/` 目录。
2. 执行上面的并发安全验证命令。
3. 让多个并发提交同时创建观测记录并发布事件。

## 实际错误输出

```text
--- FAIL: TestConcurrentCreateKeepsEventDeliverySafe (0.00s)
    testing.go:1712: race detected during execution of test
FAIL
FAIL	example.com/observatory-notebook/internal/ingest	...
FAIL
```

## 期望行为

并发提交完成后，每条观测都应稳定生成一次事件通知，测试不应报告 race detector 错误，原有记录与审核流程也应继续通过。

# Bug 复现说明

## 项目与标准命令

项目为 `observatory-notebook`。在该记录的 `env/` 目录中执行：

```bash
GOCACHE=/tmp/observatory-notebook-002-cache go test ./internal/briefing -run TestRejectedObservationIsExcludedFromBriefing -count=1
```

## 环境构建与编译

```bash
go build ./...
```

命令可完成编译。Docker 验证因当前机器的 Docker daemon socket 不可访问，未能启动容器；本地 Go 编译与复现命令已执行。

## 故障触发步骤

1. 进入 `env/` 目录。
2. 准备一条审核通过和一条审核不通过、且位于同一简报时间范围内的观测。
3. 执行上面的简报验证命令。

## 实际错误输出

```text
--- FAIL: TestRejectedObservationIsExcludedFromBriefing (0.00s)
    state_bug_test.go:38: briefing ids=[accepted rejected]
FAIL
FAIL	example.com/observatory-notebook/internal/briefing	...
FAIL
```

## 期望行为

值班简报只能包含明确审核通过的观测。审核不通过的观测及其标签不应出现在简报记录或标签统计中，既有时间范围行为应保持不变。

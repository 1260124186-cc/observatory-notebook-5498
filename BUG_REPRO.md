# Bug 复现说明

## 项目与标准命令

项目为 `observatory-notebook`。在该记录的 `env/` 目录中执行：

```bash
GOCACHE=/tmp/observatory-notebook-004-cache go test ./internal/briefing -run TestEmptyTagSummaryIsSafe -count=1
```

## 环境构建与编译

```bash
go build ./...
```

命令可完成编译。Docker 验证因当前机器的 Docker daemon socket 不可访问，未能启动容器；本地 Go 编译与复现命令已执行。

## 故障触发步骤

1. 进入 `env/` 目录。
2. 生成一份不包含任何标签的观测摘要。
3. 执行上面的验证命令。

## 实际错误输出

```text
--- FAIL: TestEmptyTagSummaryIsSafe (0.00s)
    empty_tag_bug_test.go:8: empty tag summary panicked: runtime error: index out of range [0] with length 0
FAIL
FAIL	example.com/observatory-notebook/internal/briefing	...
FAIL
```

## 期望行为

没有标签的观测摘要应安全生成，并返回明确的空标签结果或其他稳定的空值表示，不应使程序崩溃。

# Bug 复现说明

## 项目与标准命令

项目为 `observatory-notebook`。在该记录的 `env/` 目录中执行：

```bash
GOCACHE=/tmp/observatory-notebook-003-cache go test ./internal/briefing -run TestDuplicateBriefingCreationReturnsConflict -count=1
```

## 环境构建与编译

```bash
go build ./...
```

命令可完成编译。Docker 验证因当前机器的 Docker daemon socket 不可访问，未能启动容器；本地 Go 编译与复现命令已执行。

## 故障触发步骤

1. 进入 `env/` 目录。
2. 针对同一时间窗口创建一份值班简报。
3. 使用完全相同的时间窗口再次创建简报。
4. 执行上面的验证命令。

## 实际错误输出

```text
--- FAIL: TestDuplicateBriefingCreationReturnsConflict (0.00s)
    error_bug_test.go:34: second briefing should report storage conflict
FAIL
FAIL	example.com/observatory-notebook/internal/briefing	...
FAIL
```

## 期望行为

第二次创建同一时间窗口的简报应向调用方返回明确的存储冲突错误，而不是返回成功结果；第一次创建的简报仍应保持可读取。

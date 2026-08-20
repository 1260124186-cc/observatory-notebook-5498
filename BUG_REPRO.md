# Bug 复现说明

## 项目与标准命令

项目为 `observatory-notebook`。在该记录的 `env/` 目录中执行：

```bash
GOCACHE=/tmp/observatory-notebook-005-cache go test ./internal/events -run TestDisabledOptionalSubscriberDoesNotPanic -count=1
```

## 环境构建与编译

```bash
go build ./...
```

命令可完成编译。Docker 验证因当前机器的 Docker daemon socket 不可访问，未能启动容器；本地 Go 编译与复现命令已执行。

## 故障触发步骤

1. 进入 `env/` 目录。
2. 关闭一个可选的事件通知订阅，不提供通知处理函数。
3. 完成一次观测提交，使提交流程发布事件。
4. 执行上面的验证命令。

## 实际错误输出

```text
--- FAIL: TestDisabledOptionalSubscriberDoesNotPanic (0.00s)
    nil_callback_bug_test.go:14: publishing with disabled subscriber panicked: runtime error: invalid memory address or nil pointer dereference
FAIL
FAIL	example.com/observatory-notebook/internal/events	...
FAIL
```

## 期望行为

关闭可选通知后，观测提交及事件发布仍应安全完成；禁用的通知不应触发崩溃，启用通知时的既有行为也应保持不变。

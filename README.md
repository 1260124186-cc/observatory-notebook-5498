# Observatory Notebook

本地观测记录、审核与简报服务。数据默认保存在内存中，适合离线演示与测试。

## 运行
```bash
go build ./...
go test ./...
go run ./cmd/server
```
服务监听 `127.0.0.1:18080`，健康检查为 `GET /healthz`。

# edgecache

本机分层缓存与回源服务。`docker compose up --build -d` 后访问 http://127.0.0.1:18108/ 。

时钟 Asia/Shanghai。L1 为内存，L2 落在 l2/ 段文件，状态记在 SQLite，回源用本机 origin 目录模拟。

## 构建 / 运行 / 测试

```bash
go build ./...
go test ./...
go vet ./...
```

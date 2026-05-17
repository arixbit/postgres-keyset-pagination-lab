# PostgreSQL Keyset Pagination Lab

这是一组配合文章阅读的 Go + PostgreSQL 分页实验代码。

它对比的是同一个列表在两种分页方式下的查询形状：

- `LIMIT ... OFFSET ...`
- 基于 `(created_at, id)` 复合游标的 keyset pagination

## 准备数据库

本项目不会自动读取 `.env` 文件。你可以直接导出环境变量：

```bash
export DATABASE_URL='postgres://postgres:root@127.0.0.1:5432/postgres?sslmode=disable'
```

如果不设置，代码默认使用上面的连接串。

初始化 30000 条测试数据：

```bash
go run ./cmd/setup
```

## 运行实验

OFFSET 深翻页：

```bash
go run ./cmd/offset
```

Keyset 连续翻两页：

```bash
go run ./cmd/keyset
```

同一深度下对比 OFFSET 和 keyset 查询耗时：

```bash
go run ./cmd/compare
```

## 验证

```bash
go test ./...
go vet ./...
go build ./...
go test -race ./...
```

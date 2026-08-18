# Go 后端

Go 1.26 + PostgreSQL 16 的养老机构照护协同后端。入口位于 `cmd/server`，领域、用例、持久化、HTTP、审计、幂等和 worker 分别位于 `internal` 下的独立 package。

```bash
docker compose up -d postgres
go test ./... -count=1
go run ./cmd/server
```

默认 DSN 为 `postgres://eldercare:eldercare@localhost:5432/eldercare_coordination?sslmode=disable`，可通过 `DATABASE_URL` 覆盖。`GET /healthz` 检查进程存活，`GET /readyz` 实际探测数据库。

迁移 `migrations/001_initial.sql` 创建照护人员、周期内入住老人、照护周期、人员分配、照护任务、护理交接、照护轮次、轮次任务、观察记录、异常干预、审计和幂等数据。迁移有版本记录和并发锁，应用重启后会从 PostgreSQL 恢复业务状态。

核心验证：

```bash
go test ./... -count=1
go test -race ./... -count=1
go vet ./...
go build ./...
```


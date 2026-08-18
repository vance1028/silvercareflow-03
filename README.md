# 智慧养老照护协同系统

面向养老机构入住照护的前后端一体化系统。前端保留原项目的登录页、侧栏布局、首页概览、老人管理、护工管理、服务管理、订单管理、健康管理和操作日志页面；数据接口和后端实现已替换为 Go 与 PostgreSQL。底层同时保留照护周期、人员分配、任务交接、照护轮次、观察复核、异常干预和全链路审计等复杂业务能力。

## 技术栈

- 后端：Go 1.26、`net/http`、PostgreSQL 16、`pgx/v5`
- 前端：Vue 3、JavaScript、Vite、Element Plus、Pinia
- 测试：Go 单元/集成/race 测试、Vitest、Vue Test Utils
- 部署：Docker、Docker Compose、Nginx

## 业务流程

第一条流程从照护周期开始：创建周期及入住老人，排期并启用周期，分配照护人员，创建照护任务，完成任务后进行护理交接和接收。周期、老人、任务与分配在数据库中保持关联，任务状态通过版本号执行乐观并发控制。

第二条流程从已接收任务开始：建立照护轮次，锁定轮次容量并推进任务，护理人员记录风险观察，质量复核员通过或驳回；驳回会在同一事务中创建异常干预。所有关键写操作都生成带请求编号、操作者、对象和结果的审计记录。

## 快速启动

```bash
docker compose up --build -d
```

启动后访问：

- 前端工作区：http://localhost:8081
- 后端存活检查：http://localhost:8080/healthz
- 后端就绪检查：http://localhost:8080/readyz

默认登录账号为 `admin`，密码为 `admin123`。

若本机端口冲突，可在 `.env` 中修改 `POSTGRES_PORT`、`BACKEND_PORT` 和 `FRONTEND_PORT`。容器间连接不依赖这些主机端口。

## 本地开发

后端要求 Go 1.26 和可用的 PostgreSQL 16：

```bash
docker compose up -d postgres
cd backend
go test ./... -count=1
go run ./cmd/server
```

前端保持 JavaScript，不使用 TypeScript：

```bash
cd frontend-admin
npm ci
npm test
npm run dev
```

## 验证命令

```bash
cd backend
go test ./... -count=1
go test -race ./... -count=1
go vet ./...
go build ./...

cd ../frontend-admin
npm ci
npm test
npm run build
```

## 数据库与恢复

`backend/migrations/001_initial.sql` 从空库创建核心照护业务表，`002_observation_contract.sql` 负责兼容历史观察字段，`003_original_console.sql` 创建原前端所需的数据表和演示数据。`schema_migrations` 记录已应用版本，迁移使用 PostgreSQL advisory transaction lock，重复启动不会重复执行；遇到历史冲突会返回错误，不会删除或覆盖数据。

主要关系为：照护周期包含周期内入住老人和照护任务；人员分配同时关联周期、老人和照护人员；任务通过护理交接关联人员；照护轮次以关联表绑定任务；观察记录关联轮次、任务和记录人员；异常干预关联任务；审计事件关联请求、操作者和业务对象。

PostgreSQL 数据保存在 Compose 命名卷 `eldercare-postgres`。应用重启后重新读取现有状态，worker 会继续处理到期任务、到期干预和应生效的人员分配。

## HTTP API

原前端使用 `/api`，提供认证、首页统计、老人、护工、服务、订单、健康记录和操作日志接口。核心照护流程使用 `/v1`，提供照护周期、人员分配、照护任务、护理交接、照护轮次、观察复核、异常干预和审计查询。

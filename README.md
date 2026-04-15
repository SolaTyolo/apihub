# apihub

源码仓库：[https://github.com/SolaTyolo/apihub](https://github.com/SolaTyolo/apihub)（Go 模块路径：`github.com/SolaTyolo/apihub`）。

用 Go 实现的 **API Hub**：统一入口、声明式流水线编排、OpenAPI 导入生成连接器与占位路由；存储层通过 **GORM** 支持 SQLite / PostgreSQL / MySQL。流水线中的 `transformCel` / `outputCel` 字段当前由 **[expr-lang](https://github.com/expr-lang/expr)** 求值（与字段名保持兼容，后续可换 CEL 等实现）。

## 功能概览

- **网关**：按 pipeline 的 `ingress`（方法 + 路径）匹配请求，执行编排后返回 JSON。
- **连接器（Connector）**：上游 Base URL、默认头、超时、可选健康检查路径。
- **流水线（Pipeline）**：多版本 revision；步骤类型包括 `http_call`、`transform`。
- **OpenAPI 导入**：解析 OpenAPI 3.x JSON，写入连接器；可选为每个 operation 生成占位 pipeline。
- **管理 API**：`/admin/v1` 下 connectors / pipelines / openapi 导入的 CRUD。
- **鉴权**：管理端支持 `X-API-Key` 或 HS256 JWT；可选的网关 `X-API-Key`（`HUB_GATEWAY_API_KEY`）。
- **可观测**：可选 OpenTelemetry（stdout trace）+ `otelhttp` 客户端探针。

## 架构简述

```
Client → Chi Router → [/admin/* 管理] 或 [NotFound → 网关鉴权 → Pipeline Handler]
                              ↓
                    Engine（顺序执行 steps，expr 映射）
                              ↓
                    Connector HTTP Client → Upstream
```

配置与流水线定义见 [`pkg/dsl`](pkg/dsl)；持久化见 [`internal/storage`](internal/storage)。

## 环境要求

- Go **1.22+**
- 任选其一：**SQLite**（默认，无额外服务）、**PostgreSQL 16+**、**MySQL 8+**（本地或 Docker）

## 快速开始

```bash
git clone https://github.com/SolaTyolo/apihub.git && cd apihub
cp .env.example .env   # 可选；默认 SQLite 写 ./hub.db
go run ./cmd/hub
```

- 健康检查：`GET http://localhost:8080/healthz`
- 管理 API 前缀：`http://localhost:8080/admin/v1`（若未设置 `HUB_ADMIN_API_KEY` 与 `HUB_JWT_SECRET`，管理端在本地为开放状态，**勿用于生产**）

## 配置说明

进程启动时会尝试加载当前工作目录下的 **`.env`**（[godotenv](https://github.com/joho/godotenv)）。完整变量说明见仓库根目录 **[`.env.example`](.env.example)**。

常用变量：

| 变量 | 说明 |
|------|------|
| `HUB_ADDR` | 监听地址，默认 `:8080` |
| `HUB_DB_DRIVER` | `sqlite`（默认）\|`postgres`\|`mysql` |
| `HUB_SQLITE_PATH` / `HUB_DB_DSN` | SQLite 文件路径或完整 DSN |
| `HUB_POSTGRES_*` / `HUB_MYSQL_*` | 分段连接信息；也可用 **`HUB_DB_DSN`** 一条覆盖 |
| `HUB_PUBLIC_BASE_PATH` | 对外路径前缀，拼在每条 pipeline 的 `ingress.path` 前 |
| `HUB_ADMIN_API_KEY` | 管理 API：`X-API-Key` |
| `HUB_JWT_SECRET` | 管理 API：`Authorization: Bearer <HS256 JWT>` |
| `HUB_GATEWAY_API_KEY` | 若设置，走 pipeline 的入口需携带相同 `X-API-Key` |
| `HUB_OTEL_ENABLED` | 是否启用 stdout tracing，默认 `true` |

## 数据库（GORM）

- **`storage.Open`** 使用 [`internal/config/database.go`](internal/config/database.go) 解析出的 `Database{Driver, DSN}`，并执行 `AutoMigrate`。
- **SQLite**：默认 `./hub.db`，可在 `.env` 中改 `HUB_SQLITE_PATH` 或 `HUB_DB_DSN`。
- **PostgreSQL / MySQL**：推荐先用 Docker Compose 起本地实例，再在本机 `go run` 时把 host 指向 `127.0.0.1` 与映射端口（见下一节）。

## Docker Compose（本地依赖）

根目录 [`docker-compose.yml`](docker-compose.yml) 提供：

- **postgres**：端口 `5432`，用户/库均为 `hub`，密码 `hub`。
- **hub**（可选）：构建当前仓库镜像，连 compose 内的 `postgres`，对外 `8080`。
- **mysql**（可选 profile）：`docker compose --profile mysql up -d mysql`，端口 `3306`。

示例：

```bash
# 仅启动 Postgres，本机 go run 连 127.0.0.1:5432
docker compose up -d postgres

# 或一键起 Hub 容器（内置 Postgres）
docker compose up --build hub
```

## HTTP API 摘要

### 管理 API ` /admin/v1`

| 方法 | 路径 | 说明 |
|------|------|------|
| GET/POST | `/connectors` | 列表 / 创建或更新（body 带 `id`） |
| GET/PUT/DELETE | `/connectors/{id}` | 查询 / 按路径 id 更新 / 删除 |
| GET | `/connectors/{id}/health` | 对连接器做 GET 健康探测 |
| GET/POST | `/pipelines` | 列表 / 新建 revision |
| GET | `/pipelines/{id}` | 最新或 `?revision=` |
| GET | `/pipelines/{id}/revisions` | 所有 revision |
| PUT | `/pipelines/{id}` | 新版本 revision |
| POST | `/openapi/import` | body：`connectorId`、`rawJson`、可选 `generatePlaceholderPipelines` |

### 业务入口

未匹配到 chi 显式路由的请求进入 **NotFound** 处理器：按 **HTTP 方法 + 完整路径** 查找已发布的 pipeline `ingress`，命中则执行编排。

DSL 字段与校验规则见 [`pkg/dsl/spec.go`](pkg/dsl/spec.go)、[`pkg/dsl/validate.go`](pkg/dsl/validate.go)。

## 构建

```bash
go build -o bin/hub ./cmd/hub
```

容器构建见 [`Dockerfile`](Dockerfile)（`CGO_ENABLED=0`，静态链接）。

---

## 测试说明

### 运行全部单元测试

在项目根目录执行：

```bash
go test ./...
```

带竞态检测（耗时更长，建议在 CI 或提交前使用）：

```bash
go test -race ./...
```

查看覆盖率汇总：

```bash
go test -cover ./...
```

生成 HTML 覆盖率报告（示例）：

```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

### 测试范围与文件对应关系

当前测试均为 **单元测试**，默认 **不依赖** 本机 Postgres/MySQL；存储层使用 **SQLite `:memory:`**。

| 包路径 | 测试文件 | 覆盖内容 |
|--------|----------|----------|
| `internal/config` | `database_test.go` | `HUB_DB_DRIVER` / DSN 拼装（sqlite、postgres DSN、mysql 分段、非法 driver） |
| `internal/storage` | `store_test.go` | GORM 迁移后连接器 CRUD、`ErrNotFound`；pipeline 多 revision、`ListPipelineHeads` / `ListPipelineRevisions` |
| `pkg/dsl` | `validate_test.go` | `ValidateConnector` / `ValidatePipeline` 合法与非法用例（含 ingress 约束） |
| `internal/openapi` | `import_test.go` | OpenAPI 3 JSON 解析、`BuildConnector`、`PlaceholderPipelines` |
| `internal/gateway` | `table_test.go` | `Reload` 后按 `PublicBasePath` + ingress 的 `Lookup` 行为 |
| `internal/auth` | `middleware_test.go` | 管理端 API Key / JWT；网关 API Key 中间件 |
| `internal/engine` | `runner_test.go`, `runner_http_test.go` | 纯 `transform` 步骤；`http_call` 对接 `httptest` 上游 |

### 注意事项

1. **`go test` 会读取当前环境变量**：`internal/config` 的测试通过 `t.Setenv` 隔离变量；若你在同一 shell 里 export 了冲突的 `HUB_DB_*`，一般仍会被测试内 `Setenv` 覆盖，但建议在无干扰终端运行。
2. **未包含集成测试**：未在 CI 中自动连 Docker 里的 Postgres/MySQL；若需验证多驱动，可在本地起数据库后设置 `HUB_DB_*` 并 **手动** `go run ./cmd/hub` 或编写带 `testing.Short()` 跳过的集成测试。
3. **`-short` 预留**：若日后加入较慢的集成测试，可用 `testing.Short()` 与 `go test -short ./...` 跳过。

### 与 Docker 数据库的手动联调（可选）

1. `docker compose up -d postgres`
2. `.env` 中设置 `HUB_DB_DRIVER=postgres` 及 `HUB_POSTGRES_*`（或 `HUB_DB_DSN`）
3. `go run ./cmd/hub`，用 curl 或 Postman 调用 `/admin/v1` 与业务路径验证。

---

## 目录结构（节选）

```
cmd/hub/           # 进程入口
internal/
  admin/           # 管理 HTTP handlers
  app/             # Hub 组装与 Reload
  auth/            # 鉴权中间件
  config/          # 配置与 .env、数据库 DSN
  connectors/      # 上游 HTTP 客户端工厂
  engine/          # 流水线执行与 expr
  gateway/         # 路由表与 pipeline HTTP 入口
  openapi/         # OpenAPI JSON 导入
  storage/         # GORM 存储实现
  telemetry/       # OTel 初始化
pkg/dsl/           # DSL 类型与校验
```

## 许可证

若仓库未包含 LICENSE 文件，请由项目所有者补充。

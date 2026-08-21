# TransitMesh 智慧交通协同与安全治理平台

TransitMesh 面向平台管理员、公路运行协调员、铁路安全控制员、邮政枢纽操作员、多式联运协调员和安全审计员，统一处理智能公路异常预警、交通设施隐患、无人配送与邮政交接、多式联运衔接及运行审计。平台将 AI 识别结果作为待核验事件纳入业务闭环，而不是直接替代人工安全决策。

## 业务流程

- 公路、铁路、港口和邮政设施接入后，可上报由视频、雷达、遥测或人工巡查发现的运行隐患。
- 安全事件依次经过登记、分派、现场处置和复核关闭；证据不足会退回重新处置，版本冲突不会覆盖在先结果。
- 邮政枢纽按路线建立运输交接批次，记录车辆、起讫站点、双端签收、异常改派和完整审计事件。
- 批处理、订阅和后台任务支持幂等、失败重试、永久失败登记、context 取消与优雅停止。
- 所有关键写入使用 SQLite WAL、真实 SQL 和事务，重启后可恢复设施、事件、交接、会话和审计状态。

安全事件状态为 `open -> assigned -> rectified -> verified`，复核未通过时回到 `rejected -> assigned`。交接和运输批次拥有独立状态机、乐观版本和跨实体约束。

## 身份与权限

内置演示账号为 `platform_admin/platform-admin-demo`、`highway_coordinator/highway-coordinator-demo`、`field_operator/field-operator-demo`、`safety_auditor/safety-auditor-demo`。登录返回服务端持久化的可撤销会话 Token；Token 到期或退出后立即失效。不同角色分别承担设施登记、事件分派、现场整改和安全复核职责。

## 目录

`cmd/transitmesh` 提供 HTTP 服务，`cmd/transitmeshctl` 提供维护入口。核心代码位于 `internal/operations`、`internal/domain`、`internal/service`、`internal/storage`、`internal/httpapi`、`internal/scheduler`、`internal/auth` 与 `internal/audit`，版本迁移保存在 `migrations` 及嵌入式迁移目录。

## 运行与验证

项目使用 Go 1.26 与 SQLite WAL：

```bash
export GOTOOLCHAIN=local
go test ./... -count=1
go test -race ./... -count=1
go vet ./...
go build ./...
go run ./cmd/transitmesh
```

默认监听 `:56058`，数据目录为 `./data`。可通过 `TRANSITMESH_PORT`、`TRANSITMESH_DATA_DIR`、`TRANSITMESH_LOG_LEVEL` 等环境变量覆盖配置；`/healthz` 提供存活检查，`/readyz` 校验迁移与数据库连接。

## 公开 API

`POST /api/v1/auth/login`、`POST /api/v1/auth/logout`、`POST /api/v1/operations/stations`、`GET /api/v1/operations/stations`、`POST /api/v1/operations/hazards`、`POST /api/v1/operations/hazards/{id}/assign`、`POST /api/v1/operations/hazards/{id}/rectify`、`POST /api/v1/operations/hazards/{id}/verify`，以及运输交接、异常处置、批次、订阅、审计和维护接口。

生产持久化不使用内存 map 代替主流程。数据库包含用户与会话、交通设施、安全事件、巡检记录、运输邮件、交接单、异常处置、批次、台账、事件订阅、审计和永久失败等关联表。

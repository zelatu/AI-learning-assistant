# 项目目录结构设计

## 1. 设计目标

项目目录结构需要同时满足：

- 多服务并行开发时职责清晰
- 符合 Go 微服务工程习惯
- 方便前端和后端独立运行
- 方便后续接入 `proto`、migration、脚本和部署文件

## 2. 推荐根目录结构

```text
AI-learning-assistant/
├── README.md
├── docs/
├── frontend/
├── gateway/
├── services/
│   ├── agent-service/
│   ├── knowledge-service/
│   ├── task-service/
│   └── user-service/
├── proto/
├── deploy/
├── scripts/
└── .env.example
```

## 3. 前端目录

```text
frontend/
├── public/
├── src/
│   ├── app/
│   ├── components/
│   ├── pages/
│   ├── layouts/
│   ├── services/
│   ├── hooks/
│   ├── store/
│   ├── types/
│   ├── utils/
│   └── styles/
├── package.json
├── tsconfig.json
└── vite.config.ts
```

说明：

- `app/` 放路由和全局 provider
- `pages/` 放页面级模块
- `services/` 放 HTTP 请求封装
- `types/` 放接口类型

## 4. Gateway 目录

```text
gateway/
├── cmd/
│   └── gateway/
│       └── main.go
├── internal/
│   ├── config/
│   ├── handler/
│   ├── middleware/
│   ├── service/
│   ├── client/
│   ├── model/
│   └── transport/
├── pkg/
│   ├── response/
│   └── logger/
├── go.mod
└── .env.example
```

说明：

- `handler/`：HTTP handler
- `service/`：网关聚合逻辑
- `client/`：调用下游服务的 gRPC client
- `middleware/`：JWT、request id、日志

## 5. User Service 目录

```text
services/user-service/
├── cmd/
│   └── user-service/
│       └── main.go
├── internal/
│   ├── config/
│   ├── handler/
│   ├── service/
│   ├── repository/
│   ├── model/
│   └── server/
├── migrations/
├── seed/
├── go.mod
└── .env.example
```

说明：

- `handler/`：如果需要 HTTP 管理接口可放这里
- `server/`：gRPC server 实现
- `repository/`：数据库访问层

## 6. Knowledge Service 目录

```text
services/knowledge-service/
├── cmd/
│   └── knowledge-service/
│       └── main.go
├── internal/
│   ├── config/
│   ├── ingestion/
│   ├── chunking/
│   ├── embedding/
│   ├── retrieval/
│   ├── repository/
│   ├── model/
│   └── server/
├── migrations/
├── testdata/
├── go.mod
└── .env.example
```

说明：

- `ingestion/`：导入文档
- `chunking/`：切片逻辑
- `embedding/`：向量生成
- `retrieval/`：检索和重排

## 7. Agent Service 目录

```text
services/agent-service/
├── cmd/
│   └── agent-service/
│       └── main.go
├── internal/
│   ├── config/
│   ├── workflow/
│   │   ├── router/
│   │   ├── qa/
│   │   ├── react/
│   │   └── plan/
│   ├── tools/
│   ├── prompts/
│   ├── runtime/
│   ├── client/
│   ├── model/
│   └── server/
├── testdata/
├── go.mod
└── .env.example
```

说明：

- `workflow/`：`eino` 工作流主目录
- `tools/`：可注册工具
- `prompts/`：Prompt 模板
- `client/`：访问 `user-service` 和 `knowledge-service`

## 8. Task Service 目录

```text
services/task-service/
├── cmd/
│   └── task-service/
│       └── main.go
├── internal/
│   ├── config/
│   ├── repository/
│   ├── service/
│   ├── model/
│   └── server/
├── migrations/
├── go.mod
└── .env.example
```

说明：

- MVP 阶段可不立即创建
- 如果先不独立，可先把计划持久化放到 `agent-service`

## 9. Proto 目录

```text
proto/
├── common/
│   └── common.proto
├── user/
│   └── user.proto
├── knowledge/
│   └── knowledge.proto
├── agent/
│   └── agent.proto
└── task/
    └── task.proto
```

## 10. Deploy 目录

```text
deploy/
├── migrations/
├── docker/
│   ├── gateway/
│   ├── user-service/
│   ├── knowledge-service/
│   └── agent-service/
├── compose/
│   └── docker-compose.yml
└── env/
    ├── dev.env
    └── prod.env
```

## 11. Scripts 目录

```text
scripts/
├── gen-proto.ps1
├── bootstrap-dev.ps1
├── import-sample-docs.ps1
└── seed-dev-data.ps1
```

## 12. MVP 收敛结构

MVP 阶段可先实际落地为：

```text
AI-learning-assistant/
├── docs/
├── frontend/
├── gateway/
├── services/
│   ├── knowledge-service/
│   └── agent-service/
├── proto/
├── deploy/
└── scripts/
```

`user-service` 可先并入 `gateway` 的最小登录实现，后续再独立拆出。

## 13. 开工建议

先建这些目录最值：

- `frontend`
- `gateway`
- `services/knowledge-service`
- `services/agent-service`
- `proto`
- `deploy/migrations`

## 14. 结论

目录结构的目标不是一步做满，而是先保证：

- 服务边界清楚
- `eino` 工作流有独立位置
- `proto`、migration、脚本后续都有落点

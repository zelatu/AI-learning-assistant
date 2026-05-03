# 系统架构设计

## 1. 设计目标

`AI学习助教` 的架构设计目标不是单纯把功能拆散，而是服务于以下几个核心诉求：

- 对外提供前后端分离的统一访问入口
- 对内体现微服务拆分与服务自治
- 支持 RAG、ReAct、Plan-and-Execute 三类 AI 能力
- 为后续 `eino` 工作流接入保留明确边界
- 保证项目在训练营时间范围内可以逐步落地

## 2. 总体架构

系统采用“前端 + 网关 + 业务服务 + AI 服务 + 存储层”的分层结构。

```text
+-------------------+
|      Frontend     |
| React + TS + Vite |
+---------+---------+
          |
          | HTTP/JSON
          v
+-------------------+
|      Gateway      |
| Gin / BFF / Auth  |
+----+---------+----+
     |         |
     |         |
     |         +------------------------+
     |                                  |
     v                                  v
+-----------+                  +------------------+
|UserService|                  |   AgentService   |
| 用户/画像  |<-----gRPC------->| eino Agent Orche |
+-----+-----+                  +----+--------+----+
      |                             |        |
      |                             |        |
      |                             |        +------------------+
      |                             |                           |
      v                             v                           v
+-----------+              +------------------+         +------------------+
|   MySQL   |              | KnowledgeService |         |  TaskService     |
| 用户/记录  |              | 文档/检索/RAG    |         | 计划/任务/进度    |
+-----------+              +--------+---------+         +---------+--------+
                                     |                             |
                                     |                             |
                                     v                             v
                            +------------------+         +------------------+
                            | Vector Store     |         | MySQL / Redis    |
                            | Embedding 索引   |         | 任务与缓存        |
                            +------------------+         +------------------+
```

## 3. 服务划分

## 3.1 Frontend

职责：

- 用户登录和身份态管理
- 聊天、规划、资料检索页面展示
- 引用来源、执行步骤、计划结果可视化
- 调用 Gateway 提供的统一 API

边界：

- 不直接访问内部微服务
- 不直接处理 Agent 工作流逻辑
- 不直接操作知识库和向量检索

## 3.2 Gateway

职责：

- 统一 API 入口
- JWT 鉴权
- 请求参数校验
- 聚合下游服务响应
- 根据场景路由到 UserService、KnowledgeService、AgentService、TaskService

为什么需要：

- 前端只需要面对一个服务
- 可以统一错误码、日志和权限控制
- 避免前端直接感知微服务拓扑

推荐技术：

- Go
- Gin
- JWT
- 结构化日志

## 3.3 UserService

职责：

- 用户注册、登录、资料维护
- 学习画像维护
- 用户历史提问记录管理
- 学习偏好和薄弱点记录

适合保存的数据：

- 用户基础信息
- 最近提问历史
- 学习阶段
- 目标方向
- 薄弱知识点标签

推荐技术：

- Go
- gRPC
- MySQL
- Redis

## 3.4 KnowledgeService

职责：

- 导入和管理课程资料
- 文档切片
- embedding 生成
- 向量检索
- 返回带来源的上下文结果

这是整个 RAG 链路的核心服务。

它不负责最终回答生成，职责应尽量聚焦在：

- 文档处理
- 检索能力
- 上下文构造

推荐技术：

- Go
- gRPC
- Qdrant
- 本地文件存储或对象存储

## 3.5 AgentService

职责：

- 管理 Agent 模式路由
- 基于 `eino` 编排工作流
- 封装 Prompt、工具调用、上下文组装
- 输出最终回答、分析结论或任务计划

建议内部包含三类执行链：

- `QAChain`：RAG 问答链
- `ReActChain`：工具调用分析链
- `PlanExecuteChain`：规划与执行链

AgentService 只处理“推理与编排”，不自己持有复杂业务数据。

它应通过工具调用访问：

- UserService
- KnowledgeService
- TaskService

## 3.6 TaskService

职责：

- 学习计划保存
- 冲刺计划保存
- 任务拆解与状态跟踪
- 里程碑和待办管理

是否必须：

- MVP 阶段不是必须
- 但如果想提升项目完整度，非常值得保留

## 4. 通信方式设计

## 4.1 外部通信

前端与 Gateway 之间统一使用：

- HTTP
- JSON
- SSE 或流式响应

适用原因：

- 浏览器接入简单
- 易于调试
- 易于演示

## 4.2 内部通信

服务间建议优先使用：

- gRPC

原因：

- 更符合微服务项目展示预期
- 接口定义清晰
- 便于体现 RPC 能力
- 对 `knowledge search`、`user profile` 这类内部调用很合适

建议 MVP 至少打通一条核心链路：

```text
Frontend -> Gateway -> AgentService -> KnowledgeService
```

其中：

- `Frontend -> Gateway` 使用 HTTP
- `Gateway -> AgentService` 可先用 HTTP 或 gRPC
- `AgentService -> KnowledgeService` 建议使用 gRPC

## 5. AI 能力架构

系统中的 AI 能力分三层：

### 第一层：模型调用层

职责：

- 封装模型 API
- 控制超时、重试、鉴权
- 屏蔽不同模型提供方差异

### 第二层：能力编排层

职责：

- RAG 上下文拼接
- 工具路由
- ReAct 推理循环
- Plan-and-Execute 计划执行

这一层建议由 `AgentService + eino` 负责。

### 第三层：业务落地层

职责：

- 学习问答
- 学习规划
- 项目拆解
- 作业分析

## 6. 请求链路示例

## 6.1 RAG 问答链路

```text
用户输入问题
  -> Frontend 调用 /api/chat
  -> Gateway 校验 token
  -> Gateway 转发给 AgentService
  -> AgentService 判断为 QA 模式
  -> AgentService 调用 KnowledgeService.Search
  -> KnowledgeService 返回相关 chunks
  -> AgentService 组装上下文并调用 LLM
  -> 返回答案 + 来源引用
  -> Frontend 渲染回答和引用
```

## 6.2 ReAct 分析链路

```text
用户输入分析问题
  -> Gateway
  -> AgentService 判断为 ReAct 模式
  -> 调用 UserService 获取学习画像
  -> 调用 KnowledgeService 检索课程资料
  -> Agent 结合 Observation 生成分析结论
  -> 返回建议结果
```

## 6.3 Plan-and-Execute 链路

```text
用户提出复杂目标
  -> Gateway
  -> AgentService 进入 Planner
  -> 生成任务步骤
  -> Executor 逐步执行
  -> 按需访问 KnowledgeService / UserService / TaskService
  -> 输出最终计划
  -> TaskService 可选择持久化计划结果
```

## 7. 部署结构建议

开发阶段建议采用单机多服务部署：

- `frontend`
- `gateway`
- `user-service`
- `knowledge-service`
- `agent-service`

如果时间允许，再增加：

- `task-service`
- `redis`
- `vector-store`

当前推荐本地部署方式：

- `Docker Compose`

推荐 Compose 服务集合：

- `frontend`
- `gateway`
- `agent-service`
- `knowledge-service`
- `mysql`
- `redis`
- `qdrant`

推荐目录：

```text
AI-learning-assistant/
├── frontend/
├── gateway/
├── services/
│   ├── user-service/
│   ├── knowledge-service/
│   ├── agent-service/
│   └── task-service/
├── proto/
├── docs/
└── deploy/
```

## 8. 非功能性设计

## 8.1 鉴权

- Gateway 统一鉴权
- 内部服务默认信任网关或使用内部 token

## 8.2 日志

建议每个服务输出：

- request_id
- user_id
- service_name
- latency
- error_message

## 8.3 可观测性

MVP 可以先做到：

- 请求日志
- 错误日志
- 关键链路耗时

## 8.4 配置管理

建议各服务使用：

- `.env`
- YAML 配置
- 本地开发和生产配置分离

## 9. MVP 架构收敛建议

为了避免项目起步过重，MVP 架构建议收敛成：

- Frontend
- Gateway
- KnowledgeService
- AgentService

UserService 可以先只做最小登录和用户信息。

TaskService 可以先不独立拆服务，而是在 AgentService 内做轻量持久化，后续再分离。

## 10. 演示重点

演示时建议重点强调以下结构价值：

- 为什么不是单体
- 为什么要有独立 KnowledgeService
- 为什么 AgentService 单独存在
- 为什么选 gRPC 作为内部通信
- 为什么用 `eino` 编排而不是把逻辑写死在 Controller 里

## 11. 结论

这套架构的目标不是一步到位做成大型生产系统，而是在可控工作量下，最大化体现：

- 微服务思维
- AI 系统设计能力
- Agent 编排能力
- 训练营最终项目相关技术储备

因此最推荐的落地路径是：

`先跑通 4 个核心模块，再逐步增强服务完整度。`

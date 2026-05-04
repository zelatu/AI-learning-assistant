# AI学习助教项目方案

## 1. 项目定位

`AI学习助教` 是一个面向训练营学习场景的智能辅助系统，目标不是做一个泛用聊天机器人，而是做一个真正服务于课程学习、作业拆解、知识检索、项目冲刺规划的垂直 AI 应用。

这个项目用于作为训练营最终大作业前的加分项目展示，核心目的是向导师体现以下能力：

- 能够完成前后端分离项目开发
- 能够设计并实现微服务架构
- 能够使用 AI 框架完成 Agent 编排
- 能够将 RAG、工具调用、任务规划落到真实业务场景
- 能够兼顾工程化、可扩展性和演示效果

## 2. 项目目标

项目围绕“训练营学生如何更高效完成学习和大作业”展开，提供 3 类核心能力：

1. 智能问答
   基于课程资料、学习总结、作业文档和历史记录进行检索增强问答。

2. 智能分析
   根据用户当前学习情况、已完成练习、薄弱点和目标，给出学习建议或问题定位。

3. 智能规划
   将“大作业准备”“7 天冲刺计划”“功能拆解”“技术补强”这类复杂任务拆成可执行步骤。

## 3. 核心亮点

### 3.1 RAG

本项目包含 RAG，且 RAG 是核心能力之一，而不是可有可无的附属功能。

知识源建议包括：

- 课程讲义
- 每周作业说明
- 学习总结 Markdown
- 论坛讨论内容
- 项目设计文档
- 学生个人历史提问记录

基础链路如下：

```text
用户问题
  -> Query Rewrite
  -> 检索知识库
  -> 召回相关片段
  -> 重排/筛选上下文
  -> 交给大模型生成回答
  -> 返回答案和引用来源
```

适合处理的问题：

- “这周课程里微服务的重点是什么？”
- “根据学习总结，帮我梳理 gin 和 koa 项目的差异”
- “课程后台作业里课程管理页用了哪些服务端排序能力？”

### 3.2 ReAct Agent

本项目建议支持 `ReAct` Agent，用于“边推理边调用工具”。

适合的业务场景：

- 分析用户当前适合补哪一块知识
- 对作业问题进行定位
- 结合用户学习记录、课程资料和系统工具进行综合回答

典型流程：

```text
用户提问
  -> Agent 理解意图
  -> 调用用户画像工具
  -> 调用知识检索工具
  -> 必要时调用课程服务或作业服务
  -> 综合生成答案
```

示例问题：

- “我现在应该先补 grpc 还是先补前端工程化？”
- “根据我的练习情况，哪里最容易拖最终大作业后腿？”

### 3.3 Plan-and-Execute Agent

本项目建议再支持 `Plan-and-Execute` 模式，用于解决复杂任务。

适合的业务场景：

- 制定 7 天冲刺计划
- 拆解大作业开发任务
- 生成阶段性学习路线

典型流程：

```text
用户目标
  -> Planner 生成步骤计划
  -> Executor 逐步执行
  -> 每一步按需检索知识或调用工具
  -> 汇总结果
```

示例问题：

- “帮我做一份最终大作业前 7 天准备计划”
- “把一个 AI 微服务项目拆成我能完成的开发步骤”

### 3.4 微服务架构

这个项目不是把单体项目包装成微服务，而是建议真实拆分服务。

至少拆成以下服务：

- `gateway`：统一入口，负责鉴权、聚合、转发
- `user-service`：用户信息、学习画像、历史记录
- `knowledge-service`：资料入库、切片、向量检索、RAG 查询
- `agent-service`：基于 `eino` 的 Agent 编排

如果时间允许，可以加：

- `task-service`：学习计划、待办、里程碑管理
- `analytics-service`：学习统计、薄弱点分析

### 3.5 服务通信

建议采用混合通信方式：

- 外部接口：HTTP/REST
- 内部服务：gRPC

推荐链路：

```text
Frontend -> Gateway(HTTP) -> Agent Service(HTTP/gRPC)
Agent Service -> Knowledge Service(gRPC)
Agent Service -> User Service(gRPC)
```

这样可以清晰体现：

- 前后端分离
- 微服务拆分
- RPC 通信
- AI 工作流编排

## 4. 为什么这个题目适合作为加分项目

这个题目的优势不在于“功能数量多”，而在于“方向高度贴合最终考核”。

它能同时展示：

- 你已经掌握的前后端分离能力
- 你在 Go/Node/React 项目中的工程化能力
- 你对微服务拆分和服务调用的理解
- 你对 AI Agent、RAG 和任务规划模式的理解

相比再做一个普通后台系统，这个题目更容易让导师看到你已经主动向“AI + 工程 + 架构”方向延伸。

## 5. 面向导师展示时的项目叙事

建议你把这个项目描述成：

> 我希望在最终大作业前，提前做一个和训练营方向高度相关的小型 AI 微服务项目。这个项目不是单纯聊天，而是围绕课程学习、资料检索、作业分析和冲刺规划，尝试把 RAG、ReAct、Plan-and-Execute 和微服务结合起来，验证我对最终考核相关技术的理解和落地能力。

这段话会让项目显得目标明确，不是为了炫技而炫技。

## 6. 建议的功能设计

### 6.1 用户端功能

- 登录/注册
- 助教对话页
- 学习资料检索页
- 学习计划页
- 学习分析页

### 6.2 助教能力

- 课程知识问答
- 作业要求解释
- 学习总结归纳
- 薄弱点分析
- 7 天冲刺计划生成
- 项目方案拆解

### 6.3 管理端能力

- 资料上传
- 知识库构建状态查看
- 用户提问记录查看
- 热门问题统计

## 7. RAG 设计

### 7.1 数据来源

- Markdown 文档
- PDF/课程讲义
- 作业 README
- 项目说明文档
- 论坛帖子文本

### 7.2 入库流程

```text
原始文档
  -> 文本提取
  -> 清洗
  -> 分块(chunk)
  -> 生成 embedding
  -> 写入向量库
  -> 保存元数据
```

元数据建议包含：

- 文档名称
- 文档类型
- 所属周次
- 主题标签
- 原始路径
- chunk 序号

### 7.3 检索流程

```text
用户问题
  -> 查询改写
  -> embedding 检索
  -> topK 召回
  -> 重排
  -> 上下文压缩
  -> LLM 回答
```

### 7.4 RAG 返回结果

建议返回：

- 最终答案
- 引用片段
- 来源文档

这样导师会看到你考虑了可解释性，而不只是“模型说了算”。

## 8. Agent 设计

### 8.1 Agent 模式划分

建议设计成 3 种模式：

#### 模式一：问答模式

- 实现方式：`RAG`
- 适用场景：课程知识问答、作业文档问答

#### 模式二：分析模式

- 实现方式：`ReAct`
- 适用场景：结合工具和知识做综合分析

#### 模式三：规划模式

- 实现方式：`Plan-and-Execute`
- 适用场景：学习计划、大作业拆解、冲刺路线安排

### 8.2 可用工具设计

Agent 可以挂接如下工具：

- `search_knowledge`
  搜索知识库

- `get_user_profile`
  获取用户学习画像

- `get_homework_progress`
  获取作业完成情况

- `list_weak_topics`
  获取薄弱知识点

- `generate_study_plan`
  生成学习计划

- `list_course_resources`
  获取课程资料列表

### 8.3 ReAct 示例

```text
问题：我现在更应该补 grpc 还是 RAG？

Thought: 需要先了解用户当前能力和最终目标
Action: get_user_profile
Observation: 已完成前后端分离项目，grpc 刚开始接触
Action: list_weak_topics
Observation: 微服务通信、服务拆分较弱
Action: search_knowledge
Observation: 最终项目方向与微服务更直接相关
Answer: 建议先补 grpc，再补 RAG 的工程化接入
```

### 8.4 Plan-and-Execute 示例

```text
目标：帮我做一份 7 天的大作业准备计划

Plan:
1. 梳理题目范围和技术栈
2. 补 grpc 基础
3. 设计微服务边界
4. 接入 RAG
5. 接入 Agent 工作流
6. 完成前端联调
7. 演示与答辩准备

Execute:
- 每一步分别调用知识检索、历史记录和计划生成能力
```

## 9. 微服务拆分方案

## 9.1 gateway

职责：

- 统一 API 入口
- JWT 鉴权
- 聚合多个下游服务结果
- 控制前端访问协议

建议接口：

- `POST /api/auth/login`
- `POST /api/chat`
- `POST /api/plan`
- `GET /api/profile`

## 9.2 user-service

职责：

- 用户管理
- 学习画像
- 历史问答记录
- 学习偏好

建议数据：

- users
- learning_profiles
- chat_histories

## 9.3 knowledge-service

职责：

- 文档导入
- chunk 生成
- embedding 生成
- 向量检索
- 资料引用返回

建议数据：

- documents
- document_chunks
- embeddings

## 9.4 agent-service

职责：

- `eino` 工作流编排
- Agent 模式路由
- 工具调用
- Prompt 管理

内部能力：

- 问答链
- ReAct 链
- Plan-and-Execute 链

## 10. 技术栈建议

### 10.1 前端

- React
- TypeScript
- Vite
- Ant Design 或 TailwindCSS

### 10.2 网关/服务

- Go
- Gin
- gRPC

### 10.3 AI 能力

- `eino`
- 阿里云百炼大模型 API
- `qwen3.6-plus` 作为主推理模型
- `text-embedding-v4` 作为 embedding 模型
- Embedding 调用方式使用 DashScope Native API
- 向量数据库使用 `Qdrant`

### 10.4 存储

- `MySQL 8`
- `Redis 7`
- `Qdrant`

### 10.5 部署方式

- 本地开发、联调和演示阶段使用 `Docker Compose`
- 前端、网关、AI 服务、知识库服务、MySQL、Redis、Qdrant 统一通过 Compose 编排
- 当前阶段不引入 Kubernetes，优先保证开发效率和演示稳定性

## 11. 最小可行版本 MVP

为了保证能在最终大作业前完成，建议 MVP 不要过大，只保留最能体现能力的部分。

### 11.1 MVP 必做功能

1. 用户登录
2. 助教聊天页面
3. 知识库导入和检索
4. RAG 问答
5. ReAct 分析模式
6. Plan-and-Execute 规划模式
7. 至少一个内部 gRPC 服务调用

### 11.2 MVP 推荐演示路径

演示时按这个顺序最顺：

1. 登录系统
2. 上传课程资料或展示已有知识库
3. 提一个课程知识问题，演示 RAG
4. 提一个“我该补什么”的问题，演示 ReAct
5. 提一个“给我 7 天计划”的问题，演示 Plan-and-Execute
6. 展示系统架构图和服务拆分

## 12. 开发阶段建议

### 第一阶段：系统骨架

- 建前端项目
- 建 gateway
- 建 knowledge-service
- 建 agent-service
- 打通基础登录和路由

### 第二阶段：RAG

- 文档入库
- chunk/embedding
- 检索接口
- 问答链打通

### 第三阶段：Agent

- ReAct 工具注册
- Plan-and-Execute 工作流
- 模式切换

### 第四阶段：微服务完善

- gRPC 通信
- 日志与错误处理
- 配置管理

### 第五阶段：展示优化

- 演示数据准备
- UI 优化
- 文档完善

## 13. 7 天冲刺计划

### Day 1

- 明确需求
- 画系统架构图
- 初始化前后端与服务目录

### Day 2

- 完成 gateway 和 user-service
- 完成登录鉴权

### Day 3

- 完成 knowledge-service 文档入库和检索接口

### Day 4

- 接入基础 RAG 问答链

### Day 5

- 接入 ReAct 工具调用链

### Day 6

- 接入 Plan-and-Execute 规划链
- 完成至少一条 gRPC 调用

### Day 7

- 联调
- 准备演示数据
- 补文档和答辩话术

## 14. 项目目录建议

```text
AI学习助教/
├── README.md
├── docs/
│   ├── architecture.md
│   ├── api-design.md
│   ├── rag-design.md
│   └── demo-script.md
├── gateway/
├── services/
│   ├── user-service/
│   ├── knowledge-service/
│   └── agent-service/
├── frontend/
└── deploy/
```

## 15. 预期答辩亮点

如果这个项目按 MVP 做完整，答辩时可以重点强调：

- 不是普通聊天，而是面向课程学习场景的垂直助教
- 不是纯模型调用，而是带 RAG 的知识增强系统
- 不是单体后端，而是做了微服务拆分
- 不是只做问答，还支持 ReAct 和 Plan-and-Execute 两种 Agent 模式
- 设计目标就是为最终大作业做技术预演

## 16. 结论

`AI学习助教` 是一个很适合作为训练营终期前加分项目的题目。

它工作量可控，但展示价值很高，原因在于它同时覆盖了：

- 前后端分离
- 微服务
- gRPC
- RAG
- AI Agent
- `eino` 工作流

如果时间有限，优先顺序建议是：

`RAG > ReAct > gRPC 打通 > Plan-and-Execute 全量完善`

因为只要 RAG、一个 Agent 模式和一条 gRPC 链路成型，这个项目就已经有很强的展示价值。

## 17. 当前定稿技术选型

为保证项目尽快进入实现阶段，当前技术选型正式定为：

- 前端：`React + TypeScript + Vite`
- 网关与后端服务：`Go + Gin + gRPC`
- 主数据库：`MySQL 8`
- 缓存：`Redis 7`
- 向量数据库：`Qdrant`
- 部署方式：`Docker Compose`
- 推理模型：阿里云百炼 `qwen3.6-plus`
- Embedding 模型：阿里云百炼 `text-embedding-v4`
- Embedding 调用方式：`DashScope Native API`

其中：

- 聊天、分析、规划能力由 `qwen3.6-plus` 承担
- 文档向量化和查询向量化由 `text-embedding-v4` 承担
- Embedding 不走 OpenAI compatible，统一由 `knowledge-service` 通过 DashScope 原生接口调用

## 18. 当前本地启动与测试方式

当前仓库已经可以测试两种模式：

- 前端单独启动，使用前端内置 mock 数据
- 前端 + Gateway + gRPC 服务联调，测试登录、QA、ReAct、Plan、知识检索和画像更新

注意：

- 当前已经完成并可直接测试的是：
  - `Feature 1 - User and Auth MVP`
  - `Feature 2 - Knowledge/RAG MVP`
  - `Feature 3 - Agent MVP`
  - `Feature 4 - Frontend MVP`
- `gateway` 已经通过 gRPC 接入 `knowledge-service` 和 `agent-service`
- 前端已经对齐当前真实接口：
  - `qa -> /api/chat`
  - `react -> /api/analyze`
  - `plan -> /api/plan`

### 18.1 环境要求

- Go `1.22+`
- Node.js `18+`
- npm
- Docker Desktop（可选，用于 `docker compose` 启动基础依赖）

建议先确认版本：

```powershell
go version
node -v
npm -v
```

### 18.2 方式一：只启动前端（Mock 模式）

这个模式最适合先看页面结构，不依赖后端。

终端 1：

```powershell
cd D:\Users\Gujiahao\Desktop\AI-learning-assistant\frontend
npm install
npm run dev
```

访问：

```text
http://localhost:5173
```

说明：

- 前端默认 `VITE_API_MOCK !== false` 时使用 mock client
- 也就是说，不额外设置环境变量时，前端会直接使用 mock 数据

### 18.3 方式二：启动完整后端链路 + 前端（联调模式）

这个模式可以测试：

- 登录
- `/api/chat`
- `/api/analyze`
- `/api/plan`
- `/api/knowledge/import`
- `/api/knowledge/search`
- `/api/profile`
- 更新画像

#### 第一步：启动 user-service

终端 1：

```powershell
cd D:\Users\Gujiahao\Desktop\AI-learning-assistant\services\user-service
go run .\cmd\user-service
```

默认监听：`localhost:9091`

#### 第二步：启动 knowledge-service

终端 2：

```powershell
cd D:\Users\Gujiahao\Desktop\AI-learning-assistant\services\knowledge-service
go run .\cmd\knowledge-service
```

默认监听：`localhost:9092`

#### 第三步：启动 agent-service

终端 3：

```powershell
cd D:\Users\Gujiahao\Desktop\AI-learning-assistant\services\agent-service
go run .\cmd\agent-service
```

默认监听：`localhost:9093`

#### 第四步：启动 Gateway

终端 4：

```powershell
cd D:\Users\Gujiahao\Desktop\AI-learning-assistant\gateway
go run .\cmd\gateway
```

默认监听：

```text
http://localhost:8080
```

健康检查：

```powershell
Invoke-RestMethod -Uri "http://localhost:8080/healthz" -Method GET
```

#### 第五步：启动前端并关闭 Mock

终端 5：

```powershell
cd D:\Users\Gujiahao\Desktop\AI-learning-assistant\frontend
npm install
$env:VITE_API_MOCK="false"
npm run dev
```

访问：

```text
http://localhost:5173
```

说明：

- 当前前端请求地址写死为相对路径 `/api`
- 当前仓库已经配置了 Vite dev proxy 和 Gateway CORS
- 也就是说，`http://localhost:5173` 可以直接走浏览器联调当前后端链路

### 18.4 方式三：使用 Docker Compose 启动基础依赖

当前仓库已经提供基础依赖的 compose 文件：

`deploy/compose/docker-compose.yml`

可启动：

- `MySQL 8`
- `Redis 7`
- `Qdrant`

启动命令：

```powershell
cd D:\Users\Gujiahao\Desktop\AI-learning-assistant
docker compose -f .\deploy\compose\docker-compose.yml up -d
```

查看状态：

```powershell
docker compose -f .\deploy\compose\docker-compose.yml ps
```

停止命令：

```powershell
docker compose -f .\deploy\compose\docker-compose.yml down
```

说明：

- 当前 compose 主要用于拉起基础依赖
- 业务服务仍建议先按上面的 `go run` 方式启动，便于本地调试
- 后续可以继续把 `gateway / user-service / knowledge-service / agent-service / frontend` 纳入 compose

### 18.5 方式四：直接用 HTTP 命令测试 Gateway

这是当前最稳定的联调验证方式。

先按上面的步骤启动 `user-service`、`knowledge-service`、`agent-service`、`gateway`。

#### 登录

```powershell
$loginBody = @{
  username = "gujiahao"
  password = "123456"
} | ConvertTo-Json

$login = Invoke-RestMethod `
  -Uri "http://localhost:8080/api/auth/login" `
  -Method POST `
  -ContentType "application/json" `
  -Body $loginBody

$token = $login.data.token
$token
```

#### QA 聊天

```powershell
$headers = @{
  Authorization = "Bearer $token"
}

Invoke-RestMethod `
  -Uri "http://localhost:8080/api/chat" `
  -Method POST `
  -Headers $headers `
  -ContentType "application/json" `
  -Body (@{
    mode = "qa"
    message = "grpc 和 RAG 哪个更该先做？"
    stream = $false
  } | ConvertTo-Json)
```

#### ReAct 分析

```powershell
Invoke-RestMethod `
  -Uri "http://localhost:8080/api/analyze" `
  -Method POST `
  -Headers $headers `
  -ContentType "application/json" `
  -Body (@{
    question = "我现在应该先补 grpc 还是先补 RAG？"
  } | ConvertTo-Json)
```

#### Plan 规划

```powershell
Invoke-RestMethod `
  -Uri "http://localhost:8080/api/plan" `
  -Method POST `
  -Headers $headers `
  -ContentType "application/json" `
  -Body (@{
    goal = "7 天内完成 AI 学习助手联调"
    duration_days = 5
  } | ConvertTo-Json)
```

#### 导入知识文档

```powershell
Invoke-RestMethod `
  -Uri "http://localhost:8080/api/knowledge/import" `
  -Method POST `
  -Headers $headers `
  -ContentType "application/json" `
  -Body (@{
    title = "frontend integration notes"
    source_type = "markdown"
    content = "# frontend`n`nwire chat analyze and plan to real gateway endpoints"
    tags = @("frontend", "integration")
    origin_path = "docs/frontend-integration-notes.md"
  } | ConvertTo-Json)
```

#### 检索知识

```powershell
Invoke-RestMethod `
  -Uri "http://localhost:8080/api/knowledge/search" `
  -Method POST `
  -Headers $headers `
  -ContentType "application/json" `
  -Body (@{
    query = "frontend gateway endpoints"
    top_k = 3
    tags = @("frontend")
  } | ConvertTo-Json)
```

#### 获取和更新学习画像

```powershell
Invoke-RestMethod `
  -Uri "http://localhost:8080/api/profile" `
  -Method GET `
  -Headers $headers
```

```powershell
$profileBody = @{
  current_stage = "feature-5-demo"
  strengths = @("Go", "React", "integration")
  weak_topics = @("demo polish", "compose")
  target = "Ship a stable end-to-end demo"
} | ConvertTo-Json

Invoke-RestMethod `
  -Uri "http://localhost:8080/api/profile" `
  -Method PUT `
  -Headers $headers `
  -ContentType "application/json" `
  -Body $profileBody
```

### 18.6 当前推荐的最小联调顺序

如果你想最快验证当前项目完整链路，建议顺序是：

1. 启动 `docker compose` 基础依赖（可选）
2. 启动 `user-service`
3. 启动 `knowledge-service`
4. 启动 `agent-service`
5. 启动 `gateway`
6. 启动前端并设置 `VITE_API_MOCK=false`
7. 登录后依次验证：
   - `Chat -> QA`
   - `Chat -> ReAct`
   - `Chat -> Plan`
   - `Knowledge -> Import + Search`
   - `Profile -> Update`

当前实现状态：

- 支持 Markdown / TXT 导入
- 支持按标题层级切片和 overlap
- 支持 stub embedding，以及 DashScope Native embedding 接入点
- 支持 `Qdrant` 可选持久化路径，未开启时回退到内存实现
- 如果本地没有运行 `Qdrant`，仍可用内存模式完成导入、检索和联调验证

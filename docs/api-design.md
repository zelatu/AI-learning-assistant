# 接口设计文档

## 1. 设计原则

本项目接口设计遵循以下原则：

- 前端只面向 Gateway
- 内部微服务尽量通过 gRPC 通信
- 对外接口统一风格
- 响应结构清晰，方便前端消费
- 为流式聊天和 Agent 执行过程预留扩展字段

## 2. 对外 HTTP API

Gateway 对前端暴露统一 HTTP 接口。

基础前缀建议：

```text
/api
```

## 2.1 通用响应格式

非流式接口统一格式：

```json
{
  "code": 0,
  "msg": "ok",
  "data": {}
}
```

字段说明：

- `code`: 0 表示成功，非 0 表示失败
- `msg`: 描述信息
- `data`: 实际数据

## 2.2 认证模块

### POST /api/auth/register

用途：

- 用户注册

请求体：

```json
{
  "username": "gujiahao",
  "password": "123456",
  "nickname": "顾佳豪"
}
```

响应体：

```json
{
  "code": 0,
  "msg": "ok",
  "data": {
    "user_id": "u_001"
  }
}
```

### POST /api/auth/login

用途：

- 用户登录并获取 token

请求体：

```json
{
  "username": "gujiahao",
  "password": "123456"
}
```

响应体：

```json
{
  "code": 0,
  "msg": "ok",
  "data": {
    "token": "jwt-token",
    "user": {
      "id": "u_001",
      "username": "gujiahao",
      "nickname": "顾佳豪"
    }
  }
}
```

### GET /api/auth/me

用途：

- 获取当前登录用户信息

请求头：

```text
Authorization: Bearer <token>
```

响应体：

```json
{
  "code": 0,
  "msg": "ok",
  "data": {
    "id": "u_001",
    "username": "gujiahao",
    "nickname": "顾佳豪"
  }
}
```

## 2.3 聊天与问答模块

### POST /api/chat

用途：

- 发起一次助教对话
- 可根据 mode 选择 QA、ReAct、Plan 模式

请求体：

```json
{
  "mode": "qa",
  "message": "课程后台作业里课程排序是怎么做的？",
  "conversation_id": "c_001",
  "stream": false
}
```

字段说明：

- `mode`: `qa`、`react`、`plan`
- `message`: 用户输入
- `conversation_id`: 会话 ID，可选
- `stream`: 是否流式返回

非流式响应：

```json
{
  "code": 0,
  "msg": "ok",
  "data": {
    "conversation_id": "c_001",
    "mode": "qa",
    "answer": "课程管理页面的排序采用服务端排序...",
    "citations": [
      {
        "document_title": "week07 在线学习后台作业说明",
        "snippet": "排序采用服务端排序...",
        "origin_path": "week07/homework/course/README.md"
      }
    ]
  }
}
```

### POST /api/chat/stream

用途：

- 流式对话输出

请求体与 `/api/chat` 基本一致。

返回方式建议：

- `text/event-stream`

事件示例：

```text
event: message
data: {"type":"token","content":"课程管理页面"}

event: message
data: {"type":"token","content":"采用了服务端排序"}

event: message
data: {"type":"citation","document_title":"week07 在线学习后台作业说明"}

event: done
data: {"conversation_id":"c_001"}
```

## 2.4 学习分析模块

### POST /api/analyze

用途：

- 对用户当前能力、薄弱点、学习方向做分析

请求体：

```json
{
  "question": "我现在应该先补 grpc 还是先补 RAG？"
}
```

响应体：

```json
{
  "code": 0,
  "msg": "ok",
  "data": {
    "mode": "react",
    "answer": "建议先补 grpc，因为最终大作业更依赖微服务通信能力...",
    "steps": [
      {
        "tool": "get_user_profile",
        "observation": "已完成多个前后端项目，grpc 经验较少"
      },
      {
        "tool": "search_knowledge",
        "observation": "课程最终方向涉及微服务"
      }
    ]
  }
}
```

## 2.5 学习计划模块

### POST /api/plan

用途：

- 生成学习计划或冲刺计划

请求体：

```json
{
  "goal": "帮我做一份最终大作业前 7 天冲刺计划",
  "duration_days": 7
}
```

响应体：

```json
{
  "code": 0,
  "msg": "ok",
  "data": {
    "mode": "plan",
    "summary": "以下是面向最终大作业的 7 天冲刺计划",
    "plan": [
      {
        "day": 1,
        "title": "梳理题目和服务边界",
        "tasks": [
          "明确最终项目功能范围",
          "画微服务架构图"
        ]
      },
      {
        "day": 2,
        "title": "补 grpc 基础",
        "tasks": [
          "完成一个基础 grpc demo",
          "梳理 proto 定义规范"
        ]
      }
    ]
  }
}
```

### GET /api/plans

用途：

- 获取当前用户保存的计划列表

响应体：

```json
{
  "code": 0,
  "msg": "ok",
  "data": {
    "items": [
      {
        "id": "p_001",
        "title": "7 天冲刺计划",
        "created_at": "2026-05-03T10:00:00Z"
      }
    ]
  }
}
```

## 2.6 知识库模块

### POST /api/knowledge/import

用途：

- 导入一个知识文档

请求体：

```json
{
  "title": "week07 在线学习后台作业说明",
  "source_type": "markdown",
  "content": "# 在线学习后台作业说明 ...",
  "tags": ["week07", "koa", "react"]
}
```

响应体：

```json
{
  "code": 0,
  "msg": "ok",
  "data": {
    "document_id": "doc_001"
  }
}
```

### GET /api/knowledge/documents

用途：

- 获取文档列表

响应体：

```json
{
  "code": 0,
  "msg": "ok",
  "data": {
    "items": [
      {
        "document_id": "doc_001",
        "title": "week07 在线学习后台作业说明",
        "source_type": "markdown"
      }
    ]
  }
}
```

### POST /api/knowledge/search

用途：

- 直接调试知识检索结果

请求体：

```json
{
  "query": "课程管理 服务端排序",
  "top_k": 5
}
```

响应体：

```json
{
  "code": 0,
  "msg": "ok",
  "data": {
    "items": [
      {
        "chunk_id": "chunk_001",
        "document_title": "week07 在线学习后台作业说明",
        "content": "排序采用服务端排序...",
        "score": 0.91
      }
    ]
  }
}
```

## 2.7 用户画像模块

### GET /api/profile

用途：

- 获取当前用户学习画像

响应体：

```json
{
  "code": 0,
  "msg": "ok",
  "data": {
    "current_stage": "final-project-prep",
    "strengths": ["前后端分离", "Go 后端", "工程化"],
    "weak_topics": ["grpc", "微服务拆分", "eino 实战"],
    "target": "训练营最终大作业"
  }
}
```

### PUT /api/profile

用途：

- 更新学习画像

请求体：

```json
{
  "strengths": ["Go", "React"],
  "weak_topics": ["grpc", "RAG"],
  "target": "最终大作业高分通过"
}
```

## 3. gRPC 接口设计

内部微服务建议使用 `proto` 定义接口。

## 3.1 UserService

### GetUserProfile

输入：

```proto
message GetUserProfileRequest {
  string user_id = 1;
}
```

输出：

```proto
message GetUserProfileResponse {
  string user_id = 1;
  string current_stage = 2;
  repeated string strengths = 3;
  repeated string weak_topics = 4;
  string target = 5;
}
```

### SaveChatHistory

输入：

```proto
message SaveChatHistoryRequest {
  string user_id = 1;
  string conversation_id = 2;
  string mode = 3;
  string question = 4;
  string answer = 5;
}
```

## 3.2 KnowledgeService

### ImportDocument

输入：

```proto
message ImportDocumentRequest {
  string title = 1;
  string source_type = 2;
  string content = 3;
  repeated string tags = 4;
}
```

输出：

```proto
message ImportDocumentResponse {
  string document_id = 1;
}
```

### SearchKnowledge

输入：

```proto
message SearchKnowledgeRequest {
  string query = 1;
  int32 top_k = 2;
  repeated string tags = 3;
}
```

输出：

```proto
message SearchKnowledgeResponse {
  repeated KnowledgeChunk chunks = 1;
}

message KnowledgeChunk {
  string chunk_id = 1;
  string document_id = 2;
  string document_title = 3;
  string content = 4;
  double score = 5;
  string origin_path = 6;
}
```

## 3.3 AgentService

### Chat

输入：

```proto
message ChatRequest {
  string user_id = 1;
  string conversation_id = 2;
  string mode = 3;
  string message = 4;
}
```

输出：

```proto
message ChatResponse {
  string conversation_id = 1;
  string mode = 2;
  string answer = 3;
  repeated Citation citations = 4;
}

message Citation {
  string document_title = 1;
  string snippet = 2;
  string origin_path = 3;
}
```

### GeneratePlan

输入：

```proto
message GeneratePlanRequest {
  string user_id = 1;
  string goal = 2;
  int32 duration_days = 3;
}
```

输出：

```proto
message GeneratePlanResponse {
  string summary = 1;
  repeated PlanItem items = 2;
}

message PlanItem {
  int32 day = 1;
  string title = 2;
  repeated string tasks = 3;
}
```

## 4. 错误码建议

建议统一错误码范围：

- `0`: 成功
- `4001`: 参数错误
- `4002`: 未登录
- `4003`: 权限不足
- `4041`: 资源不存在
- `5001`: 内部服务异常
- `5002`: 模型调用失败
- `5003`: 检索服务失败

示例：

```json
{
  "code": 5003,
  "msg": "knowledge search failed",
  "data": null
}
```

## 5. 鉴权设计

对外接口：

- 使用 JWT
- `Authorization: Bearer <token>`

内部服务：

- MVP 阶段可先走内网信任
- 后续可加 service token

## 6. 流式返回设计

聊天和计划生成都建议支持流式返回。

流式事件类型建议：

- `token`
- `tool_call`
- `tool_result`
- `citation`
- `plan_step`
- `done`
- `error`

示例：

```text
event: message
data: {"type":"tool_call","tool":"search_knowledge"}

event: message
data: {"type":"tool_result","tool":"search_knowledge","summary":"召回 5 条资料"}

event: message
data: {"type":"token","content":"建议你优先补 grpc"}

event: done
data: {"conversation_id":"c_001"}
```

## 7. 前端数据结构建议

## 7.1 ChatMessage

```ts
type ChatMessage = {
  id: string;
  role: 'user' | 'assistant' | 'system';
  mode?: 'qa' | 'react' | 'plan';
  content: string;
  citations?: Citation[];
  steps?: AgentStep[];
  createdAt: string;
};
```

## 7.2 Citation

```ts
type Citation = {
  documentTitle: string;
  snippet: string;
  originPath: string;
};
```

## 7.3 AgentStep

```ts
type AgentStep = {
  tool: string;
  observation: string;
};
```

## 8. MVP 推荐接口最小集

如果先做最小闭环，建议优先实现：

- `POST /api/auth/login`
- `GET /api/auth/me`
- `POST /api/chat`
- `POST /api/plan`
- `GET /api/profile`
- `POST /api/knowledge/import`
- `POST /api/knowledge/search`

对应 gRPC：

- `GetUserProfile`
- `SearchKnowledge`
- `Chat`
- `GeneratePlan`

## 9. 版本演进建议

### V1

- 登录
- RAG 问答
- 简单学习计划

### V2

- ReAct 工具调用步骤展示
- Plan-and-Execute 执行过程展示
- 历史会话保存

### V3

- 文档批量导入
- 更强的检索过滤和重排
- 任务状态持久化

## 10. 结论

这份接口设计的核心思路是：

- 对前端保持简单统一
- 对内部服务保持职责清晰
- 对 AI 模式保留足够扩展性

后续真正开始编码时，建议先定 `proto`，再反推 Gateway 的 HTTP 接口，这样整体结构会更稳。

# 实施计划文档

## 1. 目标

这份计划不是高层愿景，而是正式开工时的实现顺序。

## 2. 第一阶段：项目骨架

目标：

- 建目录
- 建 `proto`
- 建基础服务 main
- 建 `docker-compose.yml`

产出：

- `frontend`
- `gateway`
- `services/knowledge-service`
- `services/agent-service`
- `proto/common`
- `proto/knowledge`
- `proto/agent`
- `deploy/compose/docker-compose.yml`

## 3. 第二阶段：Knowledge Service MVP

目标：

- 文档导入
- 文本切片
- chunk 存储
- mock 检索或真实检索

产出：

- `ImportDocument`
- `SearchKnowledge`

## 4. 第三阶段：Agent Service MVP

目标：

- 跑通 QA Workflow
- 能调用 Knowledge Service

产出：

- `Chat`
- QA 模式回答 + citations

## 5. 第四阶段：Gateway MVP

目标：

- 登录
- `/api/chat`
- `/api/plan`

产出：

- 前端可调用网关

## 6. 第五阶段：前端 MVP

目标：

- 登录页
- 聊天页
- 计划页

## 7. 第六阶段：ReAct

目标：

- 增加工具注册
- 增加用户画像接口
- 增加分析模式

## 8. 第七阶段：Plan-and-Execute

目标：

- 增加 Planner
- 增加计划持久化

## 9. 阻塞项

开工前必须先定：

- `proto`
- 数据库 migration
- Prompt 模板
- 环境变量

## 10. Mock 策略

为了尽快出效果：

- 向量检索可先 mock
- 用户画像可先用固定数据
- 计划保存可先不持久化

## 11. 第一条最小演示链路

```text
Frontend
  -> Gateway /api/chat
  -> AgentService Chat
  -> KnowledgeService SearchKnowledge
  -> 返回 answer + citations
```

## 12. 结论

真正开工时优先顺序建议：

`proto -> knowledge-service -> agent-service -> gateway -> frontend -> react -> plan`

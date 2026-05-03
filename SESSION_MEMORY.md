# 当前对话续接备忘录

## 1. 项目背景

- 项目名称：`AI-learning-assistant`
- 项目中文定位：`AI学习助教`
- 目标：作为训练营最终大作业前的加分项目，重点体现：
  - 前后端分离
  - 微服务
  - gRPC
  - RAG
  - AI Agent
  - `eino` 工作流

这个项目不是做通用聊天机器人，而是做面向训练营学习场景的垂直助教，核心场景包括：

- 课程知识问答
- 作业理解与解释
- 学习薄弱点分析
- 大作业前冲刺计划生成
- 项目方案拆解

## 2. 已完成的设计结论

已经完成并写入文档的设计部分包括：

- 项目定位与功能规划
- 系统架构设计
- RAG 设计
- HTTP / gRPC 接口设计
- 数据库设计
- `eino` 工作流设计
- 项目目录结构设计
- proto 设计
- Prompt 设计
- 配置设计
- 实施计划
- 演示脚本

## 3. 当前定稿技术选型

已经正式定稿，不要再改动，除非后续明确重构：

- 前端：`React + TypeScript + Vite`
- 网关与后端服务：`Go + Gin + gRPC`
- 主数据库：`MySQL 8`
- 缓存：`Redis 7`
- 向量数据库：`Qdrant`
- 部署方式：`Docker Compose`
- 推理模型：阿里云百炼 `qwen3.6-plus`
- Embedding 模型：阿里云百炼 `text-embedding-v4`
- Embedding 调用方式：`DashScope Native API`

注意：

- 聊天、分析、规划走 `qwen3.6-plus`
- embedding 不走 OpenAI compatible，统一由 `knowledge-service` 通过 DashScope 原生接口调用

## 4. 部署结论

当前项目第一阶段明确按 `Docker Compose` 做本地开发、联调和演示部署。

推荐 Compose 服务：

- `frontend`
- `gateway`
- `agent-service`
- `knowledge-service`
- `mysql`
- `redis`
- `qdrant`

当前阶段不引入 Kubernetes。

## 5. Agent / RAG 结论

项目支持 3 种模式：

1. `QA`
- 基于 RAG 做知识问答

2. `ReAct`
- 用于学习分析、问题定位、工具调用推理

3. `Plan-and-Execute`
- 用于冲刺计划、任务拆解、学习规划

RAG 的定位不是附属功能，而是整个 Agent 系统的知识底座。

## 6. 当前推荐 MVP 范围

MVP 先收敛为：

- `frontend`
- `gateway`
- `knowledge-service`
- `agent-service`

可延后独立化：

- `user-service`
- `task-service`

第一条必须优先打通的链路：

```text
Frontend
  -> Gateway /api/chat
  -> AgentService Chat
  -> KnowledgeService SearchKnowledge
  -> 返回 answer + citations
```

## 7. 当前文档清单

项目根目录下已有：

- `README.md`
- `docs/architecture.md`
- `docs/rag-design.md`
- `docs/api-design.md`
- `docs/database-design.md`
- `docs/eino-workflow.md`
- `docs/project-structure.md`
- `docs/proto-design.md`
- `docs/prompt-design.md`
- `docs/config-design.md`
- `docs/implementation-plan.md`
- `docs/demo-script.md`

这些文档已经和当前技术选型同步过。

## 8. 当前对话里做过的重要文档同步

已确认并写回文档的关键点：

- `README.md` 中已加入正式技术选型章节
- `docs/config-design.md` 已改成：
  - `LLM` 走阿里云 compatible 风格
  - `Embedding` 走 DashScope Native API
- `docs/rag-design.md` 已明确：
  - embedding 模型：`text-embedding-v4`
  - 向量库：`Qdrant`
- `docs/architecture.md` 已明确：
  - 本地部署方式为 `Docker Compose`
- `docs/demo-script.md` 已加入 Compose 演示说明

## 9. 下一步开发顺序

下一步不要再补文档，直接开始搭代码骨架。

推荐顺序：

1. 创建项目目录骨架
2. 创建 `proto/common`、`proto/knowledge`、`proto/agent`
3. 编写 `docker-compose.yml`
4. 初始化 `gateway`
5. 初始化 `knowledge-service`
6. 初始化 `agent-service`
7. 打通最小 `SearchKnowledge -> Chat` 链路

## 10. 开工前最后保持不变的决策

以下决策已经明确，后续继续对话时默认沿用：

- 不再改技术栈
- 不再改 embedding 方案
- 当前先不引入 K8s
- 当前优先做 MVP，不追求一开始全部服务拆满
- 先实现 QA 链路，再做 ReAct，再做 Plan-and-Execute

## 11. 如果在另一台电脑继续对话，建议直接说明

可以直接把下面这段发给新的助手：

> 这是我正在进行的项目 `AI-learning-assistant`，项目定位是训练营加分项目，目标覆盖前后端分离、微服务、gRPC、RAG、AI Agent 和 eino。项目文档已经基本完成，请先阅读项目根目录的 `README.md` 和 `docs` 目录。当前定稿技术选型为：React + TypeScript + Vite、Go + Gin + gRPC、MySQL 8、Redis 7、Qdrant、Docker Compose、qwen3.6-plus、text-embedding-v4，其中 Embedding 统一使用 DashScope Native API。下一步请直接开始搭项目代码骨架和最小可运行链路。


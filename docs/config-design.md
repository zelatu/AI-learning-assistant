# 配置设计文档

## 1. 设计目标

配置设计需要满足：

- 各服务独立运行
- 本地开发方便
- 环境切换清晰
- AI 参数可调

## 2. 配置分类

按类型分为：

- 基础服务配置
- 数据库配置
- Redis 配置
- 向量库配置
- 模型配置
- Agent 参数配置

## 3. 通用环境变量

建议所有服务支持：

- `APP_ENV`
- `APP_NAME`
- `HTTP_PORT`
- `GRPC_PORT`
- `LOG_LEVEL`

## 4. 数据层配置

- `MYSQL_DSN`
- `REDIS_ADDR`
- `REDIS_PASSWORD`
- `VECTOR_STORE_TYPE`
- `VECTOR_STORE_ADDR`
- `QDRANT_COLLECTION`

## 5. 模型配置

- `LLM_PROVIDER`
- `LLM_BASE_URL`
- `LLM_API_KEY`
- `LLM_MODEL`
- `LLM_ENABLE_THINKING`
- `EMBEDDING_MODEL`
- `EMBEDDING_BASE_URL`
- `EMBEDDING_API_KEY`
- `EMBEDDING_REQUEST_PATH`

当前推荐定稿：

- `LLM_PROVIDER=dashscope`
- `LLM_BASE_URL=https://dashscope.aliyuncs.com/compatible-mode/v1`
- `LLM_MODEL=qwen3.6-plus`
- `EMBEDDING_MODEL=text-embedding-v4`
- `EMBEDDING_BASE_URL=https://dashscope.aliyuncs.com`
- `EMBEDDING_REQUEST_PATH=/api/v1/services/embeddings/text-embedding/text-embedding`

说明：

- 推理模型继续使用 OpenAI compatible 风格调用
- Embedding 明确使用 DashScope Native API
- 也就是说，`LLM` 和 `Embedding` 的接入方式是分开的

## 6. Agent 配置

- `AGENT_TOP_K`
- `AGENT_MAX_STEPS`
- `AGENT_PLAN_MAX_DAYS`
- `AGENT_ENABLE_QUERY_REWRITE`
- `AGENT_ENABLE_STREAM`

推荐默认值：

- `AGENT_TOP_K=5`
- `AGENT_MAX_STEPS=4`
- `AGENT_PLAN_MAX_DAYS=14`
- `AGENT_ENABLE_QUERY_REWRITE=true`
- `AGENT_ENABLE_STREAM=true`

## 7. 鉴权配置

- `JWT_SECRET`
- `JWT_EXPIRE_HOURS`

## 8. 服务发现配置

MVP 不做复杂服务发现，直接用静态地址：

- `USER_SERVICE_GRPC_ADDR`
- `KNOWLEDGE_SERVICE_GRPC_ADDR`
- `AGENT_SERVICE_GRPC_ADDR`
- `TASK_SERVICE_GRPC_ADDR`

## 9. 配置文件组织

建议：

- 本地 `.env`
- 示例 `.env.example`
- 部署环境使用 `deploy/env/*.env`

## 10. MVP 最小配置

最小必须项：

- `MYSQL_DSN`
- `REDIS_ADDR`
- `VECTOR_STORE_TYPE`
- `VECTOR_STORE_ADDR`
- `QDRANT_COLLECTION`
- `JWT_SECRET`
- `LLM_API_KEY`
- `LLM_MODEL`
- `EMBEDDING_API_KEY`
- `EMBEDDING_MODEL`
- `EMBEDDING_BASE_URL`
- `EMBEDDING_REQUEST_PATH`
- `KNOWLEDGE_SERVICE_GRPC_ADDR`
- `AGENT_TOP_K`

## 11. 结论

开工前先定配置字段，可以避免：

- 服务起来后再回头改参数命名
- AI 逻辑和配置耦合过深

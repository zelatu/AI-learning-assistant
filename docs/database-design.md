# 数据库设计文档

## 1. 设计目标

`AI学习助教` 的数据层设计要同时满足 4 个目标：

- 支撑前后端基础业务闭环
- 支撑 RAG 知识库构建与检索
- 支撑 Agent 会话、分析和计划结果沉淀
- 控制 MVP 实现复杂度，避免一开始把存储体系做得过重

因此本项目采用“关系型数据库 + Redis + 向量存储”的组合设计。

## 2. 存储分层

## 2.1 MySQL

用于存储强结构化业务数据：

- 用户
- 学习画像
- 会话
- 消息
- 文档元数据
- chunk 元数据
- 学习计划
- 执行步骤

## 2.2 Redis

用于存储短期高频数据：

- 登录态缓存
- 会话上下文缓存
- 查询结果缓存
- 限流信息
- 临时任务状态

## 2.3 向量存储

用于存储：

- chunk embedding
- 向量检索索引

当前推荐：

- 向量数据库使用 `Qdrant`

MVP 阶段可以选轻量方案，只要能支持：

- 写入 embedding
- 按 query vector 检索 topK
- 基于 metadata 过滤

## 3. 数据域划分

建议按数据域组织：

1. 用户域
2. 会话域
3. 知识库域
4. 计划域
5. 运行时缓存域

## 4. MySQL 表设计

## 4.1 users

用途：

- 保存系统用户基础信息

字段设计：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | bigint unsigned PK | 主键 |
| username | varchar(64) unique | 登录用户名 |
| password_hash | varchar(255) | 密码哈希 |
| nickname | varchar(64) | 昵称 |
| avatar_url | varchar(255) null | 头像 |
| status | tinyint | 1 启用，0 禁用 |
| last_login_at | datetime null | 最近登录时间 |
| last_login_ip | varchar(64) null | 最近登录 IP |
| created_at | datetime | 创建时间 |
| updated_at | datetime | 更新时间 |
| deleted_at | datetime null | 软删除时间 |

索引建议：

- `uk_username`
- `idx_status`
- `idx_created_at`

## 4.2 user_profiles

用途：

- 保存学习画像和学习目标

字段设计：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | bigint unsigned PK | 主键 |
| user_id | bigint unsigned unique | 关联用户 |
| current_stage | varchar(64) | 当前阶段，如 `final-project-prep` |
| target | varchar(255) | 学习目标 |
| strengths_json | json | 优势标签列表 |
| weak_topics_json | json | 薄弱点列表 |
| preferences_json | json | 学习偏好 |
| created_at | datetime | 创建时间 |
| updated_at | datetime | 更新时间 |

说明：

- `strengths_json` 示例：`["Go", "React", "Docker"]`
- `weak_topics_json` 示例：`["grpc", "microservice", "eino"]`

## 4.3 user_progress_records

用途：

- 保存用户阶段性学习记录

字段设计：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | bigint unsigned PK | 主键 |
| user_id | bigint unsigned | 用户 ID |
| record_type | varchar(32) | 记录类型，如 `practice`、`homework`、`manual_note` |
| title | varchar(128) | 标题 |
| content | text | 内容摘要 |
| tags_json | json | 标签 |
| score | int null | 可选评分 |
| recorded_at | datetime | 记录时间 |
| created_at | datetime | 创建时间 |
| updated_at | datetime | 更新时间 |

索引建议：

- `idx_user_record_type`
- `idx_user_recorded_at`

## 4.4 conversations

用途：

- 保存会话级信息

字段设计：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | bigint unsigned PK | 主键 |
| conversation_no | varchar(64) unique | 对外展示会话 ID |
| user_id | bigint unsigned | 用户 ID |
| title | varchar(128) null | 会话标题 |
| mode | varchar(16) | 默认模式：`qa` / `react` / `plan` |
| status | varchar(16) | `active` / `archived` |
| last_message_at | datetime null | 最近消息时间 |
| created_at | datetime | 创建时间 |
| updated_at | datetime | 更新时间 |

索引建议：

- `uk_conversation_no`
- `idx_user_last_message_at`

## 4.5 messages

用途：

- 保存会话消息明细

字段设计：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | bigint unsigned PK | 主键 |
| conversation_id | bigint unsigned | 会话主键 |
| message_no | varchar(64) unique | 对外消息 ID |
| role | varchar(16) | `user` / `assistant` / `system` |
| mode | varchar(16) | 本次消息采用的 Agent 模式 |
| content | longtext | 消息正文 |
| citations_json | json null | 引用来源 |
| tool_steps_json | json null | 工具调用步骤 |
| token_usage_json | json null | token 消耗信息 |
| created_at | datetime | 创建时间 |

索引建议：

- `idx_conversation_created_at`
- `uk_message_no`

说明：

- MVP 阶段将 `citations` 和 `tool_steps` 用 JSON 保存，减少拆表复杂度
- 如果后续需要精细分析，再拆子表

## 4.6 knowledge_documents

用途：

- 保存知识文档元数据

字段设计：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | bigint unsigned PK | 主键 |
| document_no | varchar(64) unique | 对外文档 ID |
| title | varchar(255) | 文档标题 |
| source_type | varchar(32) | `markdown` / `txt` / `pdf` |
| week | int null | 对应周次 |
| topic | varchar(64) null | 主题 |
| tags_json | json | 标签 |
| origin_path | varchar(512) null | 原始路径 |
| content_hash | varchar(64) | 内容 hash，用于去重 |
| status | varchar(16) | `imported` / `chunked` / `embedded` / `failed` |
| chunk_count | int default 0 | chunk 数量 |
| created_by | bigint unsigned null | 导入者 |
| created_at | datetime | 创建时间 |
| updated_at | datetime | 更新时间 |

索引建议：

- `uk_document_no`
- `uk_content_hash`
- `idx_week`
- `idx_status`

## 4.7 knowledge_document_contents

用途：

- 保存清洗后的原始正文

字段设计：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | bigint unsigned PK | 主键 |
| document_id | bigint unsigned unique | 关联文档 |
| raw_content | longtext | 原始文本 |
| cleaned_content | longtext | 清洗后文本 |
| created_at | datetime | 创建时间 |
| updated_at | datetime | 更新时间 |

说明：

- 如果文档规模较大，也可以后续迁移到对象存储
- MVP 阶段直接保存在 MySQL 里足够

## 4.8 knowledge_chunks

用途：

- 保存切片后的 chunk 元数据和文本

字段设计：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | bigint unsigned PK | 主键 |
| chunk_no | varchar(64) unique | 对外 chunk ID |
| document_id | bigint unsigned | 文档主键 |
| chunk_index | int | chunk 顺序 |
| title_path | varchar(512) null | 标题路径 |
| content | text | chunk 文本 |
| token_count | int | token 数量 |
| metadata_json | json null | 附加元数据 |
| created_at | datetime | 创建时间 |

索引建议：

- `uk_chunk_no`
- `idx_document_chunk_index`

## 4.9 study_plans

用途：

- 保存学习计划或冲刺计划

字段设计：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | bigint unsigned PK | 主键 |
| plan_no | varchar(64) unique | 对外计划 ID |
| user_id | bigint unsigned | 用户 ID |
| source_mode | varchar(16) | `plan` / `react` / `manual` |
| goal | varchar(255) | 计划目标 |
| duration_days | int | 计划天数 |
| summary | text | 计划摘要 |
| status | varchar(16) | `draft` / `active` / `done` |
| created_at | datetime | 创建时间 |
| updated_at | datetime | 更新时间 |

索引建议：

- `uk_plan_no`
- `idx_user_status_created_at`

## 4.10 study_plan_items

用途：

- 保存计划内具体步骤

字段设计：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | bigint unsigned PK | 主键 |
| plan_id | bigint unsigned | 计划主键 |
| day_no | int | 第几天 |
| step_order | int | 步骤顺序 |
| title | varchar(255) | 步骤标题 |
| description | text | 步骤说明 |
| status | varchar(16) | `pending` / `doing` / `done` |
| created_at | datetime | 创建时间 |
| updated_at | datetime | 更新时间 |

索引建议：

- `idx_plan_day_no`
- `idx_plan_status`

## 4.11 plan_execution_logs

用途：

- 保存 Plan-and-Execute 的执行记录

字段设计：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | bigint unsigned PK | 主键 |
| plan_id | bigint unsigned | 关联计划 |
| plan_item_id | bigint unsigned null | 关联步骤 |
| executor_round | int | 第几轮执行 |
| tool_name | varchar(64) null | 调用工具名 |
| input_json | json null | 输入参数 |
| output_json | json null | 输出结果 |
| status | varchar(16) | `success` / `failed` |
| error_message | text null | 错误信息 |
| created_at | datetime | 创建时间 |

说明：

- 这个表是项目展示价值很高的一张表
- 它可以把 Agent 执行痕迹真正沉淀下来

## 5. Redis Key 设计

## 5.1 登录与会话

- `auth:token:{user_id}:{token_id}`
- `session:conversation:{conversation_no}`

## 5.2 缓存

- `cache:knowledge_search:{hash(query+filters)}`
- `cache:user_profile:{user_id}`

## 5.3 限流

- `rate_limit:chat:{user_id}`

## 5.4 任务状态

- `task:import_document:{document_no}`
- `task:plan_execution:{plan_no}`

## 6. 向量存储设计

向量存储中的一条记录建议包括：

- `chunk_no`
- `document_no`
- `document_id`
- `week`
- `tags`
- `title_path`
- `embedding`

示例 metadata：

```json
{
  "chunk_no": "chunk_001",
  "document_no": "doc_001",
  "week": 7,
  "tags": ["koa", "react", "dashboard"],
  "title_path": "4.课程管理关键实现"
}
```

## 7. 表关系

核心关系如下：

```text
users 1 --- 1 user_profiles
users 1 --- n user_progress_records
users 1 --- n conversations
conversations 1 --- n messages

knowledge_documents 1 --- 1 knowledge_document_contents
knowledge_documents 1 --- n knowledge_chunks

users 1 --- n study_plans
study_plans 1 --- n study_plan_items
study_plans 1 --- n plan_execution_logs
study_plan_items 1 --- n plan_execution_logs
```

## 8. MVP 建表范围

为了控制复杂度，MVP 阶段建议只先建以下表：

- `users`
- `user_profiles`
- `conversations`
- `messages`
- `knowledge_documents`
- `knowledge_document_contents`
- `knowledge_chunks`
- `study_plans`
- `study_plan_items`

可延后：

- `user_progress_records`
- `plan_execution_logs`

## 9. 字段取舍建议

MVP 阶段优先遵循：

- 能用 JSON 承接的复杂字段先别过度拆表
- 需要频繁筛选或关联的字段单独列
- 先保证闭环，再做分析型字段优化

例如：

- `citations_json` 先不拆引用表
- `tool_steps_json` 先不拆工具步骤表
- `strengths_json` 和 `weak_topics_json` 先不做标签维表

## 10. 数据迁移建议

开工前建议同时规划：

- SQL migration 方案
- 初始化脚本
- 本地开发种子数据

推荐目录：

```text
deploy/
└── migrations/
    ├── 0001_init_users.sql
    ├── 0002_init_conversations.sql
    ├── 0003_init_knowledge.sql
    └── 0004_init_plans.sql
```

## 11. 示例建模片段

## 11.1 users

```sql
CREATE TABLE users (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  username VARCHAR(64) NOT NULL,
  password_hash VARCHAR(255) NOT NULL,
  nickname VARCHAR(64) NOT NULL,
  avatar_url VARCHAR(255) NULL,
  status TINYINT NOT NULL DEFAULT 1,
  last_login_at DATETIME NULL,
  last_login_ip VARCHAR(64) NULL,
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL,
  deleted_at DATETIME NULL,
  UNIQUE KEY uk_username (username)
);
```

## 11.2 knowledge_documents

```sql
CREATE TABLE knowledge_documents (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  document_no VARCHAR(64) NOT NULL,
  title VARCHAR(255) NOT NULL,
  source_type VARCHAR(32) NOT NULL,
  week INT NULL,
  topic VARCHAR(64) NULL,
  tags_json JSON NOT NULL,
  origin_path VARCHAR(512) NULL,
  content_hash VARCHAR(64) NOT NULL,
  status VARCHAR(16) NOT NULL,
  chunk_count INT NOT NULL DEFAULT 0,
  created_by BIGINT UNSIGNED NULL,
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL,
  UNIQUE KEY uk_document_no (document_no),
  UNIQUE KEY uk_content_hash (content_hash)
);
```

## 12. 风险与规避

### 风险一：表太多，MVP 起步过重

规避：

- 先收敛到 8 到 9 张核心表

### 风险二：把 Agent 中间状态全做成强结构

规避：

- 中间步骤先落 JSON

### 风险三：知识库文本和向量完全耦合

规避：

- MySQL 存文本与元数据
- 向量库存 embedding 与检索索引

## 13. 结论

这份数据设计的核心取向是：

- 关系型数据库承接业务闭环
- 向量存储承接语义检索
- Redis 承接运行时性能优化
- MVP 阶段优先保守建模，给后续扩展留空间

进入编码前，数据库层已经可以开始：

- 建 migration
- 建 model
- 建 seed 数据
- 定 proto 返回结构

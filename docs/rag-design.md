# RAG 设计文档

## 1. 设计目标

`AI学习助教` 的 RAG 不是为了给聊天加一点“知识味道”，而是整个系统的基础能力之一。

RAG 设计需要解决三个问题：

1. 如何让助教回答建立在课程资料和学习文档之上
2. 如何让回答尽量可解释、可追溯
3. 如何让 RAG 能被 ReAct 和 Plan-and-Execute 复用

## 2. RAG 在系统中的角色

在本项目中，RAG 不仅服务于问答模式，也服务于分析模式和规划模式。

### 2.1 问答模式

用于：

- 课程知识问答
- 作业要求解释
- 技术概念澄清

### 2.2 分析模式

用于：

- 在 ReAct 过程中给 Agent 提供课程资料依据
- 支撑“为什么建议先补某个知识点”的结论

### 2.3 规划模式

用于：

- 在 Plan-and-Execute 的每一步生成中引用学习资料
- 让学习计划与课程内容保持一致

## 3. 知识源设计

## 3.1 首批知识源

建议第一阶段只接入和训练营强相关的数据：

- 每周课程 README
- 作业说明
- 学习总结 Markdown
- 项目设计文档
- 个人整理笔记

这样知识范围聚焦，召回质量更容易控制。

## 3.2 后续扩展知识源

如果时间允许，可逐步加入：

- PDF 讲义
- 技术文章摘录
- 常见问答沉淀
- 论坛帖子
- 历史大作业材料

## 3.3 文档元数据

每个文档建议保存如下元数据：

- `document_id`
- `title`
- `source_type`
- `week`
- `topic`
- `tags`
- `origin_path`
- `created_at`
- `updated_at`

示例：

```json
{
  "document_id": "week07-course-readme",
  "title": "week07 在线学习后台作业说明",
  "source_type": "homework_readme",
  "week": 7,
  "topic": "fullstack",
  "tags": ["react", "koa", "dashboard"],
  "origin_path": "week07/homework/course/README.md"
}
```

## 4. 入库流程

RAG 入库建议采用异步流水线。

```text
原始文档
  -> 文本抽取
  -> 清洗
  -> 切片
  -> embedding 生成
  -> 向量入库
  -> 元数据持久化
```

## 4.1 文本抽取

按文档类型做不同解析：

- Markdown：直接读取正文
- TXT：直接读取
- PDF：提取文本
- HTML：去标签后抽取正文

MVP 阶段优先支持：

- Markdown
- TXT

## 4.2 文本清洗

清洗目标：

- 去掉重复空行
- 去掉无意义装饰字符
- 保留标题层级
- 保留列表和代码块的上下文

注意：

- 不要把标题完全删掉
- 不要粗暴按换行切片

因为课程文档的结构信息对召回质量很重要。

## 4.3 切片策略

推荐使用“标题感知 + 长度限制”的混合切片策略。

### 4.3.1 基础原则

- 优先按照标题块切分
- 单块过长时再做二次切分
- 保留相邻块重叠

### 4.3.2 建议参数

- chunk 长度：`400 ~ 800` 中文字符
- overlap：`80 ~ 150` 字符

### 4.3.3 chunk 结构

每个 chunk 建议保存：

- `chunk_id`
- `document_id`
- `chunk_index`
- `title_path`
- `content`
- `token_count`

示例：

```json
{
  "chunk_id": "week07-course-readme-12",
  "document_id": "week07-course-readme",
  "chunk_index": 12,
  "title_path": ["4. 课程管理关键实现"],
  "content": "列表支持分页、关键字搜索、状态筛选、分类筛选...",
  "token_count": 236
}
```

## 5. Embedding 设计

本项目 embedding 选型正式定为：

- 模型：阿里云百炼 `text-embedding-v4`
- 调用方式：`DashScope Native API`
- 向量库存储：`Qdrant`

## 5.1 Embedding 对象

建议只对 chunk 文本做 embedding，不直接对整篇文档做 embedding。

可选拼接格式：

```text
标题路径: 4.课程管理关键实现
标签: react, koa, dashboard
正文: 列表支持分页、关键字搜索、状态筛选...
```

这样比只 embedding 正文更容易召回语义相关内容。

## 5.2 Embedding 存储

每条向量记录至少包含：

- `chunk_id`
- `vector`
- `document_id`
- `week`
- `tags`

说明：

- `knowledge-service` 负责直接调用 DashScope 原生 embedding 接口
- 不通过 OpenAI compatible embeddings 接口统一封装
- 这样更方便后续扩展原生参数能力

## 6. 检索流程

推荐把检索拆成 5 步：

```text
用户问题
  -> 查询改写
  -> 向量召回
  -> 规则过滤
  -> 重排
  -> 上下文构造
```

## 6.1 查询改写

目的：

- 提升短问题召回效果
- 将口语化问题转成更适合检索的表达

示例：

原问题：

`这周那个后台排序是怎么做的？`

改写后：

`课程后台项目中课程管理页面的服务端排序实现方式`

## 6.2 向量召回

基础召回策略：

- topK = 8 或 10

召回时可加过滤条件：

- 文档类型
- 所属周次
- 标签

## 6.3 规则过滤

用于去掉明显不合适的结果：

- 内容过短
- 与问题主题弱相关
- 重复 chunk

## 6.4 重排

如果时间允许，建议在向量召回后做一层重排。

重排输入：

- 用户问题
- 候选 chunks

重排输出：

- 更精确的 topN chunks

MVP 阶段如果来不及，可先用简单打分：

- 标题命中
- 标签命中
- 关键词命中
- 召回相似度

## 6.5 上下文构造

建议不是简单把 topN 拼接，而是做轻量压缩。

推荐格式：

```text
[Source 1]
文档: week07 在线学习后台作业说明
标题: 4.课程管理关键实现
内容: ...

[Source 2]
文档: week05 docker-gin README
标题: 3.项目简介
内容: ...
```

## 7. 回答生成

RAG 最终回答建议包含三部分：

1. 直接回答
2. 支撑依据
3. 引用来源

建议输出结构：

```json
{
  "answer": "课程管理页的排序是服务端排序...",
  "citations": [
    {
      "document_title": "week07 在线学习后台作业说明",
      "snippet": "排序采用服务端排序...",
      "origin_path": "week07/homework/course/README.md"
    }
  ]
}
```

## 8. RAG 服务接口设计

KnowledgeService 至少提供以下能力：

- 文档导入
- 文档列表
- chunk 查询
- 检索
- 检索结果调试

推荐最小接口：

- `ImportDocument`
- `ListDocuments`
- `SearchKnowledge`
- `GetDocumentChunks`

## 9. 与 Agent 的协作方式

RAG 不是只暴露给前端，而是以工具形式提供给 Agent。

工具名建议统一为：

- `search_knowledge`

工具输入：

- `query`
- `top_k`
- `filters`

工具输出：

- `chunks`
- `citations`

这样：

- QA 模式可直接使用
- ReAct 可在中间步骤调用
- Plan-and-Execute 的执行器也能调用

## 10. 缓存与性能建议

## 10.1 缓存点

可缓存：

- 查询改写结果
- 检索结果
- 文档 chunk 结果

## 10.2 避免过度设计

MVP 阶段不要一开始就追求复杂缓存系统。

优先级建议：

- 先跑通正确链路
- 再看是否需要 Redis 缓存

## 11. 评估指标

为了让 RAG 不只是“做了”，建议至少关注以下指标：

- 召回相关性
- 回答准确性
- 引用可信度
- 平均响应时间

可以准备一组固定测试问题做人工评估，例如：

- “课程后台作业的课程排序是怎么实现的？”
- “论坛项目后端有哪些鉴权接口？”
- “监控工具项目体现了哪些 Go 并发能力？”

## 12. MVP 范围建议

MVP 阶段 RAG 只做：

- Markdown 文档导入
- 简单 chunk
- 通过 DashScope Native API 生成 embedding
- 向量召回
- 返回引用来源

先不做：

- 多模态检索
- OCR
- 复杂 rerank 模型
- 混合检索的精细调优

## 13. 风险与规避

### 风险一：知识源过杂

后果：

- 召回噪声高
- 回答容易跑偏

规避：

- 首批只接训练营相关资料

### 风险二：chunk 切得太碎

后果：

- 上下文丢失

规避：

- 标题感知切分
- 保留 overlap

### 风险三：回答没有引用

后果：

- 导师看不出你做了 RAG

规避：

- 强制返回 citations

## 14. 结论

本项目的 RAG 应该强调三点：

- 资料来自真实课程学习场景
- 回答基于检索而不是纯模型幻觉
- RAG 不只是问答功能，而是整个 Agent 系统的知识底座

因此最推荐的实现顺序是：

`文档导入 -> chunk -> embedding -> 检索 -> 引用返回 -> 接入 Agent`

# eino 工作流设计文档

## 1. 设计目标

`AI学习助教` 中引入 `eino` 的目的，不是为了“用了一个 AI 框架”，而是为了把系统中的推理链、工具调用链和任务执行链设计成可编排、可替换、可扩展的工作流。

这份文档要解决的问题是：

- `eino` 在系统中负责什么
- 需要设计哪些工作流
- 每条工作流的节点、输入、输出、路由条件是什么
- ReAct 和 Plan-and-Execute 如何真正落地

## 2. 工作流总体设计

系统内建议有一个统一的 Agent 入口，再按模式分流到不同工作流。

```text
User Input
  -> Request Normalizer
  -> Mode Router
     -> QA Workflow
     -> ReAct Workflow
     -> Plan-and-Execute Workflow
  -> Response Formatter
```

## 3. Agent 模式定义

## 3.1 QA 模式

目标：

- 基于 RAG 做知识增强问答

适用问题：

- “课程后台作业里课程排序是怎么做的？”
- “论坛项目的鉴权接口有哪些？”

核心特点：

- 工具调用少
- 重点是 RAG 检索 + 答案生成

## 3.2 ReAct 模式

目标：

- 边思考边调用工具，给出分析结论

适用问题：

- “我现在应该先补 grpc 还是 RAG？”
- “我目前最大的短板是什么？”

核心特点：

- 有多轮 Thought / Action / Observation
- 工具调用是工作流核心

## 3.3 Plan-and-Execute 模式

目标：

- 针对复杂目标先规划，再逐步执行

适用问题：

- “给我一份 7 天冲刺计划”
- “帮我拆一个 AI 微服务项目实施方案”

核心特点：

- 规划器和执行器分离
- 允许执行步骤中继续调用知识检索和画像工具

## 4. 统一输入输出设计

## 4.1 工作流输入

统一输入结构建议：

```json
{
  "user_id": "u_001",
  "conversation_id": "c_001",
  "mode": "qa",
  "message": "课程后台作业里课程排序是怎么做的？",
  "context": {
    "stream": false
  }
}
```

字段说明：

- `user_id`: 当前用户
- `conversation_id`: 会话 ID
- `mode`: 指定模式，可为空
- `message`: 用户输入
- `context`: 附加上下文

## 4.2 工作流输出

统一输出结构建议：

```json
{
  "mode": "qa",
  "answer": "课程管理页面的排序采用服务端排序...",
  "citations": [],
  "steps": [],
  "plan": []
}
```

## 5. Mode Router 设计

Mode Router 负责判断用户请求走哪条工作流。

### 5.1 显式模式

如果前端显式传入：

- `qa`
- `react`
- `plan`

则直接进入对应工作流。

### 5.2 自动模式

如果未指定模式，则由 Router 根据语义判断：

- 问“是什么、怎么做”类问题 -> `qa`
- 问“我该怎么选、我哪里弱”类问题 -> `react`
- 问“帮我制定计划、拆解任务”类问题 -> `plan`

### 5.3 Router 输出

Router 产出：

- `selected_mode`
- `routing_reason`

便于后续调试和展示。

## 6. QA Workflow 设计

## 6.1 适用目标

- 课程知识问答
- 作业说明问答
- 项目设计问答

## 6.2 节点设计

```text
Input
  -> Query Rewrite
  -> Search Knowledge
  -> Build Context
  -> Generate Answer
  -> Format Citations
  -> Output
```

## 6.3 节点说明

### Query Rewrite

输入：

- 用户问题

输出：

- 检索友好的 query

### Search Knowledge

工具：

- `search_knowledge`

输出：

- topK chunks

### Build Context

职责：

- 将 chunks 组装成模型上下文

### Generate Answer

职责：

- 基于检索结果生成回答

Prompt 核心要求：

- 优先依据提供资料回答
- 无依据时明确说明
- 尽量返回来源引用

### Format Citations

职责：

- 将引用结果结构化输出给前端

## 6.4 QA Workflow 输出

- `answer`
- `citations`

## 7. ReAct Workflow 设计

## 7.1 适用目标

- 学习路径分析
- 薄弱点分析
- 作业问题定位

## 7.2 ReAct 核心循环

```text
Input
  -> Thought
  -> Action
  -> Observation
  -> Thought
  -> Action
  -> Observation
  -> Final Answer
```

## 7.3 ReAct 可用工具

首批建议工具：

- `get_user_profile`
- `search_knowledge`
- `list_weak_topics`
- `get_homework_progress`
- `list_course_resources`

## 7.4 节点拆分

### Step 1: Analyze Intent

职责：

- 理解用户到底要“分析什么”

输出：

- analysis_goal
- candidate_tools

### Step 2: Planning Thought

职责：

- 给出下一步最合理的工具调用意图

### Step 3: Tool Execution

职责：

- 实际调用工具

### Step 4: Observation Aggregation

职责：

- 汇总工具结果

### Step 5: Continue or Stop

判断：

- 信息是否足够
- 是否需要继续调工具

### Step 6: Final Synthesis

职责：

- 输出最终结论

## 7.5 停止条件

ReAct 必须提前定义停止条件，避免无限循环。

建议停止条件：

- 工具调用轮数达到上限，例如 `max_steps = 4`
- 已经获得足够信息
- 下一步工具调用价值很低
- 出现重复调用趋势

## 7.6 ReAct 输出

- `answer`
- `steps`
- `citations`

步骤结构建议：

```json
[
  {
    "thought": "需要先了解用户当前能力结构",
    "action": "get_user_profile",
    "observation": "用户前后端分离经验较强，grpc 经验较弱"
  }
]
```

## 8. Plan-and-Execute Workflow 设计

## 8.1 适用目标

- 制定学习计划
- 拆解开发任务
- 生成阶段性行动方案

## 8.2 总体流程

```text
Input
  -> Goal Clarification
  -> Planner
  -> Plan Validation
  -> Executor Loop
  -> Final Summary
```

## 8.3 节点设计

### Goal Clarification

职责：

- 明确目标范围
- 推断时间限制
- 推断输出格式

### Planner

职责：

- 生成高层计划

输出示例：

```json
[
  { "day": 1, "title": "梳理题目与技术边界" },
  { "day": 2, "title": "补 grpc 基础" }
]
```

### Plan Validation

职责：

- 检查计划是否过大或过空
- 检查时间和步骤数量是否匹配

### Executor Loop

职责：

- 逐步补全计划细节
- 必要时调用工具获取资料支撑

可调用工具：

- `get_user_profile`
- `search_knowledge`
- `get_homework_progress`

### Final Summary

职责：

- 汇总最终计划
- 输出执行建议

## 8.4 Planner 与 Executor 边界

Planner 负责：

- 生成“做什么”

Executor 负责：

- 生成“怎么做”

这个边界一定要明确，否则容易变成单次大模型输出，失去 Plan-and-Execute 的意义。

## 8.5 Plan-and-Execute 输出

- `summary`
- `plan`
- `citations`

## 9. 工具设计

## 9.1 工具清单

建议首批工具如下：

### search_knowledge

用途：

- 从知识库召回相关资料

输入：

- `query`
- `top_k`
- `filters`

### get_user_profile

用途：

- 获取用户学习画像

输入：

- `user_id`

### list_weak_topics

用途：

- 获取用户当前薄弱知识点

输入：

- `user_id`

### get_homework_progress

用途：

- 获取作业完成情况

输入：

- `user_id`

### list_course_resources

用途：

- 获取某主题相关课程资料

输入：

- `topic`

## 9.2 工具返回格式

所有工具建议统一返回：

```json
{
  "success": true,
  "data": {},
  "error": ""
}
```

## 10. Prompt 分层

工作流不要只依赖一个总 Prompt，建议按层拆分：

## 10.1 System Prompt

用于定义：

- 助教身份
- 回答风格
- 安全边界

## 10.2 Workflow Prompt

针对不同工作流定义：

- QA Prompt
- ReAct Prompt
- Plan Prompt

## 10.3 Tool Prompt

用于规范工具调用时的输入输出表达。

## 11. 上下文注入设计

## 11.1 QA 模式

上下文来源：

- 检索 chunk

## 11.2 ReAct 模式

上下文来源：

- 用户画像
- 检索资料
- 历史记录

## 11.3 Plan 模式

上下文来源：

- 用户目标
- 时间约束
- 用户画像
- 相关课程资料

## 12. 失败与降级策略

## 12.1 检索失败

处理：

- 返回“暂无足够资料支撑”
- 允许模型做有限回答，但明确不确定性

## 12.2 工具失败

处理：

- ReAct 记录失败 observation
- 继续尝试其他工具或提前收敛

## 12.3 模型调用失败

处理：

- 返回友好错误
- 保留 request_id

## 12.4 计划过长

处理：

- 自动压缩步骤
- 优先输出高优先级版本

## 13. 流式输出设计

建议从以下节点开始向前端流式返回：

- QA：从答案生成阶段开始
- ReAct：从工具调用阶段开始
- Plan：从 Planner 阶段开始

推荐事件类型：

- `routing`
- `tool_call`
- `tool_result`
- `token`
- `citation`
- `plan_step`
- `done`

## 14. MVP 工作流收敛建议

为了尽快落地，MVP 阶段建议收敛为：

### MVP-QA

- Query Rewrite
- Search Knowledge
- Generate Answer

### MVP-ReAct

- Analyze Intent
- 最多 2 到 3 次工具调用
- Final Synthesis

### MVP-Plan

- Planner
- 不做复杂 Executor 嵌套
- 只做一步补全

## 15. 伪流程示例

## 15.1 QA

```text
if mode == qa:
  rewritten_query = rewrite(message)
  chunks = search_knowledge(rewritten_query)
  context = build_context(chunks)
  answer = llm(context, message)
  return answer, citations
```

## 15.2 ReAct

```text
if mode == react:
  steps = []
  for i in range(max_steps):
    thought = think(message, steps)
    action = choose_tool(thought)
    observation = call_tool(action)
    steps.append({thought, action, observation})
    if enough_information(steps):
      break
  answer = summarize(message, steps)
  return answer, steps
```

## 15.3 Plan-and-Execute

```text
if mode == plan:
  goal = clarify_goal(message)
  draft_plan = planner(goal)
  checked_plan = validate(draft_plan)
  enriched_plan = execute_plan(checked_plan)
  return enriched_plan
```

## 16. 开发落地建议

建议在代码中按以下层次组织：

- `workflow/router`
- `workflow/qa`
- `workflow/react`
- `workflow/plan`
- `tools`
- `prompts`
- `runtime`

建议每条工作流都具备：

- 独立输入结构
- 独立输出结构
- 独立测试

## 17. 开工前需要锁定的参数

真正开始写代码前，以下参数最好先锁定：

- `max_steps`
- 默认 `top_k`
- 是否启用 query rewrite
- 是否默认流式输出
- 工具白名单
- 计划最大天数

推荐默认值：

- `max_steps = 4`
- `top_k = 5`
- `plan_max_days = 14`

## 18. 结论

这套 `eino` 工作流设计的目标是：

- 让 QA、ReAct、Plan-and-Execute 都有清晰执行边界
- 让 AgentService 真正成为“编排层”而不是“大号 controller”
- 让项目在答辩时可以明确展示 AI Agent 的工程化实现

进入编码前，`eino` 设计层面已经可以开始：

- 定工具接口
- 定工作流输入输出
- 定 Prompt 模板
- 定流式事件协议

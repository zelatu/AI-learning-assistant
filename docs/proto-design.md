# Proto 设计文档

## 1. 设计目标

`proto` 层需要解决：

- 微服务间接口先于实现稳定下来
- 公共 message 不重复定义
- 不同服务的职责边界在协议层清晰可见

## 2. 文件拆分策略

推荐按服务拆分：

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

## 3. 包命名规范

建议使用：

- `aila.common.v1`
- `aila.user.v1`
- `aila.knowledge.v1`
- `aila.agent.v1`
- `aila.task.v1`

其中 `aila` 代表 `AI Learning Assistant`。

## 4. 公共协议

`common.proto` 统一定义：

- `Empty`
- `PageRequest`
- `PageResponse`
- `Citation`
- `ToolStep`
- `PlanItem`
- `Status`

这样避免在多个服务里重复维护。

## 5. User Proto

建议包含：

- `GetUserProfile`
- `UpdateUserProfile`
- `SaveChatHistory`
- `ListWeakTopics`
- `GetHomeworkProgress`

## 6. Knowledge Proto

建议包含：

- `ImportDocument`
- `ListDocuments`
- `SearchKnowledge`
- `GetDocumentChunks`

## 7. Agent Proto

建议包含：

- `Chat`
- `GeneratePlan`
- `AnalyzeLearning`

说明：

- `Chat` 负责 QA/React
- `GeneratePlan` 负责 Plan 模式
- `AnalyzeLearning` 让分析型接口语义更明确

## 8. Task Proto

建议包含：

- `SavePlan`
- `ListPlans`
- `GetPlanDetail`
- `UpdatePlanItemStatus`

## 9. 字段命名规则

- 使用 `snake_case`
- ID 外部统一使用字符串
- 时间统一使用字符串或 protobuf timestamp，第一版建议统一 timestamp

## 10. 版本策略

第一版统一使用 `v1`

后续只有在协议发生不兼容变更时再升级 `v2`。

## 11. MVP Proto 最小集

MVP 只需要先落：

- `knowledge.proto`
- `agent.proto`
- `common.proto`

并优先实现：

- `SearchKnowledge`
- `Chat`
- `GeneratePlan`

## 12. 代码生成约定

建议统一脚本生成：

- Go server/client stub

推荐脚本：

- `scripts/gen-proto.ps1`

## 13. 示例结构

```proto
syntax = "proto3";

package aila.knowledge.v1;

option go_package = "AI-learning-assistant/proto/gen/knowledge/v1;knowledgev1";
```

## 14. 结论

`proto` 设计开工前最重要的是先锁：

- 文件拆分
- 包名
- 公共 message
- MVP 的最小服务集合

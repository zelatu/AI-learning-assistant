import type { AgentStep, Citation, KnowledgeSearchItem, PlanData, ProfileData } from "../types/domain";

export const demoCitations: Citation[] = [
  {
    documentTitle: "week07 在线学习后台作业说明",
    snippet: "课程管理页面采用服务端排序，并结合筛选与分页进行列表查询。",
    originPath: "week07/homework/course/README.md",
  },
];

export const demoChatResult: {
  answer: string;
  citations: Citation[];
  steps: AgentStep[];
} = {
  answer:
    "课程管理页面的排序采用服务端排序，由后端根据排序字段和顺序返回结果，前端主要负责参数传递与结果展示。",
  citations: demoCitations,
  steps: [
    {
      tool: "get_user_profile",
      observation: "当前阶段偏向最终大作业准备，微服务与 grpc 仍是主要补强项。",
    },
    {
      tool: "search_knowledge",
      observation: "课程资料中课程管理模块强调服务端排序、筛选与分页配合。",
    },
  ],
};

export const demoPlan: PlanData = {
  summary: "7 天最终大作业冲刺计划",
  items: [
    {
      day: 1,
      title: "梳理范围与服务边界",
      tasks: ["确认 MVP 范围", "画出网关、用户、知识、Agent 服务边界"],
    },
    {
      day: 2,
      title: "补 grpc 与 proto",
      tasks: ["完成 proto 初稿", "打通至少一条 gRPC 调用链"],
    },
    {
      day: 3,
      title: "接入知识库",
      tasks: ["导入训练营文档", "完成 chunk 与 embedding 基础流程"],
    },
  ],
};

export const demoKnowledgeItems: KnowledgeSearchItem[] = [
  {
    chunkId: "chunk_001",
    documentTitle: "week07 在线学习后台作业说明",
    content: "排序采用服务端排序，并与筛选和分页联合实现。",
    score: 0.91,
  },
  {
    chunkId: "chunk_002",
    documentTitle: "课程后台项目总结",
    content: "课程管理列表通过请求参数控制排序字段和排序方向。",
    score: 0.87,
  },
];

export const demoProfile: ProfileData = {
  currentStage: "final-project-prep",
  strengths: ["前后端分离", "Go 后端", "工程化"],
  weakTopics: ["grpc", "微服务拆分", "eino 实战"],
  target: "训练营最终大作业高质量完成",
};


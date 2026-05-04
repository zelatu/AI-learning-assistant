import type { ApiClient } from "@/services/api/client";
import { getSessionSnapshot } from "@/store/sessionStore";
import type {
  AnalyzeRequest,
  AnalyzeResponse,
  ChatRequest,
  ChatResponse,
  ImportKnowledgeRequest,
  ImportKnowledgeResponse,
  KnowledgeDocument,
  KnowledgeDocumentsResponse,
  KnowledgeSearchRequest,
  KnowledgeSearchResponse,
  LoginRequest,
  LoginResponse,
  PlanRequest,
  PlanResponse,
  UserSummary,
  ProfileResponse
} from "@/types/api";

const defaultProfile: ProfileResponse = {
  current_stage: "训练营项目冲刺期",
  strengths: ["React", "Go", "推进执行力"],
  weak_topics: ["gRPC", "服务边界", "RAG 效果评估"],
  target: "做出一个结构清晰、链路可讲、可以现场演示的 AI 学习助手。"
};

const documents: KnowledgeDocument[] = [
  {
    document_id: "doc_001",
    title: "系统架构笔记",
    source_type: "markdown"
  },
  {
    document_id: "doc_002",
    title: "gRPC 实践指南",
    source_type: "markdown"
  },
  {
    document_id: "doc_003",
    title: "Prompt 模式整理",
    source_type: "markdown"
  }
] satisfies KnowledgeDocumentsResponse["items"];

let profileState = defaultProfile;

let documentsState = [...documents];

async function wait(duration = 240) {
  await new Promise((resolve) => {
    window.setTimeout(resolve, duration);
  });
}

export const mockApiClient: ApiClient = {
  async login(input: LoginRequest): Promise<LoginResponse> {
    await wait();

    return {
      token: `mock-token-${input.username}`,
      user: {
        id: "u_demo",
        username: input.username,
        nickname: input.username === "demo" ? "演示学习者" : input.username
      }
    };
  },

  async getCurrentUser(): Promise<UserSummary> {
    await wait();
    return {
      id: "u_demo",
      username: "demo",
      nickname: "演示学习者"
    };
  },

  async sendChat(input: ChatRequest): Promise<ChatResponse> {
    await wait(320);

    const responseByMode: Record<"qa", Omit<ChatResponse, "conversation_id" | "mode">> = {
      qa: {
        answer:
          "这是一个用于演示的问答结果。真实链路接通后，这里会融合知识检索、推理结果和引用片段，形成更贴近学习场景的回答。",
        citations: [
          {
            documentTitle: "系统架构笔记",
            snippet: "前端通过 HTTP 访问 gateway，内部服务之间优先使用 gRPC 做高内聚调用。",
            originPath: "docs/architecture.md"
          }
        ]
      }
    };

    return {
      conversation_id: getSessionSnapshot().token ? "conversation_demo" : "anonymous",
      mode: "qa",
      ...(responseByMode.qa)
    };
  },

  async analyzeLearning(input: AnalyzeRequest): Promise<AnalyzeResponse> {
    await wait(280);

    return {
      mode: "react",
      answer:
        "这是一个用于演示的分析结果。真实链路下，系统会先读取用户画像、检索知识库，再把关键观察整合成建议。",
      steps: [
        {
          tool: "get_user_profile",
          observation: `已加载学习目标：${profileState.target}`
        },
        {
          tool: "search_knowledge",
          observation: `已围绕问题“${input.question}”检索知识资料`
        }
      ]
    };
  },

  async generatePlan(input: PlanRequest): Promise<PlanResponse> {
    await wait(280);

    return {
      summary: `下面是一份围绕“${input.goal}”生成的 ${input.duration_days} 天执行计划。`,
      items: Array.from({ length: input.duration_days }, (_, index) => ({
        day: index + 1,
        title:
          index === 0
            ? "定义范围与验收标准"
            : index === input.duration_days - 1
              ? "彩排演示并补齐细节"
              : `推进阶段 ${index + 1}`,
        tasks: [
          "先确认当天最关键的一个产出目标。",
          "把目标转成可以提交和验证的一步实现。",
          "记录当天仍然模糊的问题，留给下一轮继续解决。"
        ]
      }))
    };
  },

  async importKnowledge(input: ImportKnowledgeRequest): Promise<ImportKnowledgeResponse> {
    await wait(220);

    const documentId = `doc_${crypto.randomUUID()}`;
    documentsState = [
      {
        document_id: documentId,
        title: input.title,
        source_type: input.source_type,
        tags: input.tags
      },
      ...documentsState
    ];

    return { document_id: documentId };
  },

  async searchKnowledge(input: KnowledgeSearchRequest): Promise<KnowledgeSearchResponse> {
    await wait(220);

    return {
      chunks: Array.from({ length: input.top_k }, (_, index) => ({
        chunk_id: `chunk_${index + 1}`,
        document_id: `doc_${index + 1}`,
        document_title: documentsState[index % documentsState.length].title,
        content: `这是与“${input.query}”相关的第 ${index + 1} 段召回内容，便于你检查排序分数、命中上下文以及来源是否合理。`,
        score: Number((0.94 - index * 0.07).toFixed(2)),
        origin_path: `docs/reference-${index + 1}.md`
      }))
    };
  },

  async listDocuments(): Promise<KnowledgeDocumentsResponse> {
    await wait(150);
    return {
      items: documentsState,
      page: {
        page: 1,
        page_size: documentsState.length,
        total: documentsState.length
      }
    };
  },

  async getProfile(): Promise<ProfileResponse> {
    await wait(180);
    return profileState;
  },

  async updateProfile(input: ProfileResponse): Promise<ProfileResponse> {
    await wait(240);
    profileState = input;
    return profileState;
  }
};

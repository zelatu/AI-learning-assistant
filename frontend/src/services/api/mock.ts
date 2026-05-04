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
  current_stage: "final-project-prep",
  strengths: ["React", "Go", "delivery"],
  weak_topics: ["grpc", "service boundaries", "rag evaluation"],
  target: "Ship a confident final project demo with clear system design."
};

const documents: KnowledgeDocument[] = [
  {
    document_id: "doc_001",
    title: "Architecture notes",
    source_type: "markdown"
  },
  {
    document_id: "doc_002",
    title: "gRPC practice guide",
    source_type: "markdown"
  },
  {
    document_id: "doc_003",
    title: "Prompt patterns",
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
        nickname: input.username === "demo" ? "Demo Learner" : input.username
      }
    };
  },

  async getCurrentUser(): Promise<UserSummary> {
    await wait();
    return {
      id: "u_demo",
      username: "demo",
      nickname: "Demo Learner"
    };
  },

  async sendChat(input: ChatRequest): Promise<ChatResponse> {
    await wait(320);

    const responseByMode: Record<"qa", Omit<ChatResponse, "conversation_id" | "mode">> = {
      qa: {
        answer:
          "A QA response can stitch together retrieved notes, concise reasoning, and source snippets for quick course support.",
        citations: [
          {
            documentTitle: "Architecture notes",
            snippet: "Frontend talks to the gateway over HTTP while internal services favor gRPC.",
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
        "A ReAct response can expose intermediate tool observations before it gives a final recommendation.",
      steps: [
        {
          tool: "get_user_profile",
          observation: `Loaded learner target: ${profileState.target}`
        },
        {
          tool: "search_knowledge",
          observation: `Searched indexed material for: "${input.question}"`
        }
      ]
    };
  },

  async generatePlan(input: PlanRequest): Promise<PlanResponse> {
    await wait(280);

    return {
      summary: `A ${input.duration_days}-day sprint shaped around "${input.goal}".`,
      items: Array.from({ length: input.duration_days }, (_, index) => ({
        day: index + 1,
        title:
          index === 0
            ? "Set scope and success criteria"
            : index === input.duration_days - 1
              ? "Dry run the demo and polish rough edges"
              : `Focus block ${index + 1}`,
        tasks: [
          "Review one core concept connected to the project.",
          "Translate the concept into one shippable implementation step.",
          "Capture what still feels fuzzy before moving on."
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
        content: `Relevant chunk ${index + 1} for "${input.query}" with enough room to inspect ranking quality and source context.`,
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

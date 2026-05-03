import type { ApiClient } from "@/services/api/client";
import { getSessionSnapshot } from "@/store/sessionStore";
import type {
  ChatRequest,
  ChatResponse,
  KnowledgeDocumentsResponse,
  KnowledgeSearchRequest,
  KnowledgeSearchResponse,
  LoginRequest,
  LoginResponse,
  PlanListResponse,
  PlanRequest,
  PlanResponse,
  ProfileResponse
} from "@/types/api";

const defaultProfile: ProfileResponse = {
  current_stage: "final-project-prep",
  strengths: ["React", "Go", "delivery"],
  weak_topics: ["grpc", "service boundaries", "rag evaluation"],
  target: "Ship a confident final project demo with clear system design."
};

const documents = [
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

  async getCurrentUser() {
    await wait();
    return profileState;
  },

  async sendChat(input: ChatRequest): Promise<ChatResponse> {
    await wait(320);

    const responseByMode: Record<ChatRequest["mode"], Omit<ChatResponse, "conversation_id" | "mode">> = {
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
      },
      react: {
        answer:
          "A ReAct response can expose the assistant's intermediate tool observations before it gives a final recommendation.",
        citations: [
          {
            documentTitle: "Prompt patterns",
            snippet: "Tool traces help users trust why the assistant chose a specific suggestion.",
            originPath: "docs/prompt-design.md"
          }
        ],
        steps: [
          {
            tool: "get_user_profile",
            observation: `Loaded learner target: ${profileState.target}`
          },
          {
            tool: "search_knowledge",
            observation: `Searched indexed material for: "${input.message}"`
          }
        ]
      },
      plan: {
        answer:
          "The planner can break large goals into sequenced study days, each with review, implementation, and verification tasks.",
        citations: [
          {
            documentTitle: "Implementation notes",
            snippet: "Plan-and-execute flows should expose progress and save checkpoints over time.",
            originPath: "docs/implementation-plan.md"
          }
        ],
        steps: [
          {
            tool: "planner",
            observation: "Drafted a short multi-day path based on the current goal."
          }
        ]
      }
    };

    return {
      conversation_id: getSessionSnapshot().token ? "conversation_demo" : "anonymous",
      mode: input.mode,
      ...responseByMode[input.mode]
    };
  },

  async generatePlan(input: PlanRequest): Promise<PlanResponse> {
    await wait(280);

    return {
      mode: "plan",
      summary: `A ${input.duration_days}-day sprint shaped around "${input.goal}".`,
      plan: Array.from({ length: input.duration_days }, (_, index) => ({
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

  async listPlans(): Promise<PlanListResponse> {
    await wait(180);

    return {
      items: [
        {
          id: "plan_001",
          title: "7 day final project sprint",
          created_at: "2026-05-03T10:00:00Z"
        },
        {
          id: "plan_002",
          title: "RAG revision week",
          created_at: "2026-05-01T08:30:00Z"
        }
      ]
    };
  },

  async searchKnowledge(input: KnowledgeSearchRequest): Promise<KnowledgeSearchResponse> {
    await wait(220);

    return {
      items: Array.from({ length: input.top_k }, (_, index) => ({
        chunk_id: `chunk_${index + 1}`,
        document_title: documents[index % documents.length].title,
        content: `Relevant chunk ${index + 1} for "${input.query}" with enough room to inspect ranking quality and source context.`,
        score: Number((0.94 - index * 0.07).toFixed(2)),
        origin_path: `docs/reference-${index + 1}.md`
      }))
    };
  },

  async listDocuments(): Promise<KnowledgeDocumentsResponse> {
    await wait(150);
    return { items: documents };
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

import { clearSession, getSessionSnapshot } from "@/store/sessionStore";
import type {
  AnalyzeRequest,
  AnalyzeResponse,
  ApiEnvelope,
  ChatRequest,
  ChatResponse,
  ImportKnowledgeRequest,
  ImportKnowledgeResponse,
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

export interface ApiClient {
  login(input: LoginRequest): Promise<LoginResponse>;
  getCurrentUser(): Promise<UserSummary>;
  sendChat(input: ChatRequest): Promise<ChatResponse>;
  analyzeLearning(input: AnalyzeRequest): Promise<AnalyzeResponse>;
  generatePlan(input: PlanRequest): Promise<PlanResponse>;
  importKnowledge(input: ImportKnowledgeRequest): Promise<ImportKnowledgeResponse>;
  searchKnowledge(input: KnowledgeSearchRequest): Promise<KnowledgeSearchResponse>;
  listDocuments(): Promise<KnowledgeDocumentsResponse>;
  getProfile(): Promise<ProfileResponse>;
  updateProfile(input: ProfileResponse): Promise<ProfileResponse>;
}

export class ApiError extends Error {
  constructor(
    message: string,
    public readonly code: number,
    public readonly status?: number
  ) {
    super(message);
  }
}

export class HttpApiClient implements ApiClient {
  constructor(private readonly baseUrl = "/api") {}

  async login(input: LoginRequest) {
    return this.request<LoginResponse>("/auth/login", {
      method: "POST",
      body: JSON.stringify(input)
    });
  }

  async getCurrentUser() {
    return this.request<UserSummary>("/auth/me", {
      method: "GET"
    });
  }

  async sendChat(input: ChatRequest) {
    return this.request<ChatResponse>("/chat", {
      method: "POST",
      body: JSON.stringify(input)
    });
  }

  async analyzeLearning(input: AnalyzeRequest) {
    return this.request<AnalyzeResponse>("/analyze", {
      method: "POST",
      body: JSON.stringify(input)
    });
  }

  async generatePlan(input: PlanRequest) {
    return this.request<PlanResponse>("/plan", {
      method: "POST",
      body: JSON.stringify(input)
    });
  }

  async importKnowledge(input: ImportKnowledgeRequest) {
    return this.request<ImportKnowledgeResponse>("/knowledge/import", {
      method: "POST",
      body: JSON.stringify(input)
    });
  }
  
  async searchKnowledge(input: KnowledgeSearchRequest) {
    return this.request<KnowledgeSearchResponse>("/knowledge/search", {
      method: "POST",
      body: JSON.stringify(input)
    });
  }

  async listDocuments() {
    return this.request<KnowledgeDocumentsResponse>("/knowledge/documents", {
      method: "GET"
    });
  }

  async getProfile() {
    return this.request<ProfileResponse>("/profile", {
      method: "GET"
    });
  }

  async updateProfile(input: ProfileResponse) {
    return this.request<ProfileResponse>("/profile", {
      method: "PUT",
      body: JSON.stringify(input)
    });
  }

  private async request<TData>(path: string, init: RequestInit): Promise<TData> {
    const token = getSessionSnapshot().token;
    const response = await fetch(`${this.baseUrl}${path}`, {
      ...init,
      headers: {
        Accept: "application/json",
        "Content-Type": "application/json",
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
        ...init.headers
      }
    });

    if (response.status === 401) {
      clearSession();
      throw new ApiError("Your session has expired. Please sign in again.", 4002, 401);
    }

    const payload = (await response.json()) as ApiEnvelope<TData>;

    if (!response.ok || payload.code !== 0) {
      throw new ApiError(payload.msg || "Request failed.", payload.code ?? response.status, response.status);
    }

    return payload.data;
  }
}

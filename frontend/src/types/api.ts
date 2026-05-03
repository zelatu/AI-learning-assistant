export type ApiEnvelope<TData> = {
  code: number;
  msg: string;
  data: TData;
};

export type UserSummary = {
  id: string;
  username: string;
  nickname: string;
};

export type LoginRequest = {
  username: string;
  password: string;
};

export type LoginResponse = {
  token: string;
  user: UserSummary;
};

export type ChatMode = "qa" | "react" | "plan";

export type ChatRequest = {
  mode: ChatMode;
  message: string;
  conversation_id?: string;
  stream: boolean;
};

export type Citation = {
  documentTitle: string;
  snippet: string;
  originPath: string;
};

export type AgentStep = {
  tool: string;
  observation: string;
};

export type ChatResponse = {
  conversation_id: string;
  mode: ChatMode;
  answer: string;
  citations: Citation[];
  steps?: AgentStep[];
};

export type PlanRequest = {
  goal: string;
  duration_days: number;
};

export type PlanItem = {
  day: number;
  title: string;
  tasks: string[];
};

export type PlanResponse = {
  mode: "plan";
  summary: string;
  plan: PlanItem[];
};

export type PlanListItem = {
  id: string;
  title: string;
  created_at: string;
};

export type PlanListResponse = {
  items: PlanListItem[];
};

export type KnowledgeSearchRequest = {
  query: string;
  top_k: number;
};

export type KnowledgeSearchResult = {
  chunk_id: string;
  document_title: string;
  content: string;
  score: number;
  origin_path: string;
};

export type KnowledgeSearchResponse = {
  items: KnowledgeSearchResult[];
};

export type KnowledgeDocument = {
  document_id: string;
  title: string;
  source_type: string;
};

export type KnowledgeDocumentsResponse = {
  items: KnowledgeDocument[];
};

export type ProfileResponse = {
  current_stage: string;
  strengths: string[];
  weak_topics: string[];
  target: string;
};

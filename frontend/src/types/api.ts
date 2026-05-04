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
  mode: "qa";
  answer: string;
  citations: Citation[];
};

export type AnalyzeRequest = {
  question: string;
};

export type AnalyzeResponse = {
  mode: "react";
  answer: string;
  steps: AgentStep[];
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
  summary: string;
  items: PlanItem[];
};

export type KnowledgeSearchRequest = {
  query: string;
  top_k: number;
  tags?: string[];
};

export type KnowledgeSearchResult = {
  chunk_id: string;
  document_id: string;
  document_title: string;
  content: string;
  score: number;
  origin_path: string;
};

export type KnowledgeSearchResponse = {
  chunks: KnowledgeSearchResult[];
};

export type KnowledgeDocument = {
  document_id: string;
  title: string;
  source_type: string;
  tags?: string[];
};

export type KnowledgeDocumentsResponse = {
  items: KnowledgeDocument[];
  page?: {
    page: number;
    page_size: number;
    total: number;
  };
};

export type ImportKnowledgeRequest = {
  title: string;
  source_type: string;
  content: string;
  tags: string[];
  origin_path: string;
};

export type ImportKnowledgeResponse = {
  document_id: string;
};

export type ProfileResponse = {
  current_stage: string;
  strengths: string[];
  weak_topics: string[];
  target: string;
};

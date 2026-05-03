export type Citation = {
  documentTitle: string;
  snippet: string;
  originPath: string;
};

export type AgentStep = {
  tool: string;
  observation: string;
};

export type PlanItem = {
  day: number;
  title: string;
  tasks: string[];
};

export type PlanData = {
  summary: string;
  items: PlanItem[];
};

export type KnowledgeSearchItem = {
  chunkId: string;
  documentTitle: string;
  content: string;
  score: number;
};

export type ProfileData = {
  currentStage: string;
  strengths: string[];
  weakTopics: string[];
  target: string;
};


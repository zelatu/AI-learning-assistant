import type { AgentStep, Citation, ChatMode, UserSummary } from "@/types/api";

export type MessageRole = "user" | "assistant" | "system";

export type ChatMessage = {
  id: string;
  role: MessageRole;
  mode?: ChatMode;
  content: string;
  citations?: Citation[];
  steps?: AgentStep[];
  createdAt: string;
};

export type SessionState = {
  token: string | null;
  user: UserSummary | null;
};

export type NavigationItem = {
  to: string;
  label: string;
  description: string;
};

export type ChatModeView = ChatMode;

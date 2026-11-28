export type ServiceConfig = {
  baseUrl: string;
  apiKey: string;
  selectedKnowledgeBaseId: string;
  lastConnectedAt?: string;
};

export type KnowledgeBase = {
  id: string;
  name: string;
  description?: string;
  updated_at?: string;
};

export type SessionSummary = {
  sessionId: string;
  title: string;
  knowledgeBaseId: string;
  updatedAt: string;
  lastMessage?: string;
};

export type ChatMessageRole = "user" | "assistant" | "system";
export type ChatMessageStatus = "pending" | "success" | "error";

export type ChatMessage = {
  id: string;
  role: ChatMessageRole;
  content: string;
  status: ChatMessageStatus;
  createdAt: string;
};

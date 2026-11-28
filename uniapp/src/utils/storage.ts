import type { ServiceConfig, SessionSummary, ChatMessage } from "../types";

const SERVICE_CONFIG_KEY = "service_config";
const SESSION_SUMMARIES_KEY = "session_summaries";

export function normalizeBaseUrl(baseUrl: string): string {
  return (baseUrl || "").trim().replace(/\/+$/, "");
}

export function getDefaultServiceConfig(): ServiceConfig {
  return {
    baseUrl: "",
    apiKey: "",
    selectedKnowledgeBaseId: ""
  };
}

export function getServiceConfig(): ServiceConfig {
  const stored = uni.getStorageSync(SERVICE_CONFIG_KEY) || {};

  return {
    ...getDefaultServiceConfig(),
    ...stored,
    baseUrl: normalizeBaseUrl(stored.baseUrl || "")
  };
}

export function saveServiceConfig(partial: Partial<ServiceConfig>): ServiceConfig {
  const current = getServiceConfig();
  const next: ServiceConfig = {
    ...current,
    ...partial,
    baseUrl: normalizeBaseUrl(partial.baseUrl ?? current.baseUrl)
  };

  uni.setStorageSync(SERVICE_CONFIG_KEY, next);
  return next;
}

export function clearServiceConfig(): void {
  uni.removeStorageSync(SERVICE_CONFIG_KEY);
}

export function getSessionSummaries(): SessionSummary[] {
  return uni.getStorageSync(SESSION_SUMMARIES_KEY) || [];
}

export function saveSessionSummaries(summaries: SessionSummary[]): void {
  uni.setStorageSync(SESSION_SUMMARIES_KEY, summaries);
}

export function getChatMessages(sessionId: string): ChatMessage[] {
  return uni.getStorageSync(`chat_messages_${sessionId}`) || [];
}

export function saveChatMessages(sessionId: string, messages: ChatMessage[]): void {
  uni.setStorageSync(`chat_messages_${sessionId}`, messages);
}

export function getChatDraft(sessionId: string): string {
  return uni.getStorageSync(`chat_draft_${sessionId}`) || "";
}

export function saveChatDraft(sessionId: string, draft: string): void {
  uni.setStorageSync(`chat_draft_${sessionId}`, draft);
}

export function clearChatDraft(sessionId: string): void {
  uni.removeStorageSync(`chat_draft_${sessionId}`);
}

import { request } from "./request";

export function knowledgeChat(
  sessionId: string,
  query: string,
  knowledgeBaseId?: string
): Promise<string> {
  const data: Record<string, unknown> = { query };

  if (knowledgeBaseId) {
    data.knowledge_base_ids = [knowledgeBaseId];
  }

  return request(`/api/v1/knowledge-chat/${sessionId}`, {
    method: "POST",
    data
  });
}

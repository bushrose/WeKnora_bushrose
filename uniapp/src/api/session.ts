import { request } from "./request";

export function createSession(knowledgeBaseId?: string): Promise<{ data: { id: string } }> {
  return request("/api/v1/sessions", {
    method: "POST",
    data: knowledgeBaseId ? { knowledge_base_id: knowledgeBaseId } : {}
  });
}

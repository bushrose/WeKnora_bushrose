import type { KnowledgeBase } from "../types";
import { request } from "./request";

export function getKnowledgeBases(): Promise<KnowledgeBase[] | { data?: KnowledgeBase[]; items?: KnowledgeBase[] }> {
  return request("/api/v1/knowledge-bases");
}

export function importUrlToKnowledgeBase(
  knowledgeBaseId: string,
  url: string,
  enableMultimodel = false
): Promise<unknown> {
  return request(`/api/v1/knowledge-bases/${knowledgeBaseId}/knowledge/url`, {
    method: "POST",
    data: {
      url,
      enable_multimodel: enableMultimodel
    }
  });
}

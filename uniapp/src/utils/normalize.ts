import type { KnowledgeBase } from "../types";

export function normalizeKnowledgeBases(payload: unknown): KnowledgeBase[] {
  if (Array.isArray(payload)) {
    return payload as KnowledgeBase[];
  }

  if (payload && typeof payload === "object") {
    const value = payload as Record<string, unknown>;

    if (Array.isArray(value.data)) {
      return value.data as KnowledgeBase[];
    }
    if (Array.isArray(value.items)) {
      return value.items as KnowledgeBase[];
    }
    if (Array.isArray(value.knowledge_bases)) {
      return value.knowledge_bases as KnowledgeBase[];
    }
  }

  return [];
}

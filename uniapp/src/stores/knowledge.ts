import { defineStore } from "pinia";
import { getKnowledgeBases, importUrlToKnowledgeBase } from "../api/knowledge";
import type { KnowledgeBase } from "../types";
import { normalizeKnowledgeBases } from "../utils/normalize";
import { getServiceConfig, saveServiceConfig } from "../utils/storage";

type KnowledgeState = {
  knowledgeBases: KnowledgeBase[];
  selectedKnowledgeBaseId: string;
  loading: boolean;
};

export const useKnowledgeStore = defineStore("knowledge", {
  state: (): KnowledgeState => ({
    knowledgeBases: [],
    selectedKnowledgeBaseId: "",
    loading: false
  }),
  getters: {
    selectedKnowledgeBase(state): KnowledgeBase | undefined {
      return state.knowledgeBases.find((item) => item.id === state.selectedKnowledgeBaseId);
    }
  },
  actions: {
    hydrate() {
      this.selectedKnowledgeBaseId = getServiceConfig().selectedKnowledgeBaseId;
    },
    setSelectedKnowledgeBase(id: string) {
      this.selectedKnowledgeBaseId = id;
      saveServiceConfig({
        selectedKnowledgeBaseId: id
      });
    },
    async fetchKnowledgeBases() {
      this.loading = true;
      try {
        const payload = await getKnowledgeBases();
        this.knowledgeBases = normalizeKnowledgeBases(payload);

        if (!this.selectedKnowledgeBaseId && this.knowledgeBases[0]) {
          this.setSelectedKnowledgeBase(this.knowledgeBases[0].id);
        }
      } finally {
        this.loading = false;
      }
    },
    async importUrl(url: string) {
      if (!this.selectedKnowledgeBaseId) {
        throw new Error("请先选择知识库");
      }

      return importUrlToKnowledgeBase(this.selectedKnowledgeBaseId, url);
    }
  }
});

import { defineStore } from "pinia";
import type { SessionSummary } from "../types";
import { getSessionSummaries, saveSessionSummaries } from "../utils/storage";

type SessionState = {
  currentSessionId: string;
  summaries: SessionSummary[];
};

export const useSessionStore = defineStore("session", {
  state: (): SessionState => ({
    currentSessionId: "",
    summaries: []
  }),
  getters: {
    currentSession(state): SessionSummary | undefined {
      return state.summaries.find((item) => item.sessionId === state.currentSessionId);
    }
  },
  actions: {
    hydrate() {
      this.summaries = getSessionSummaries();
    },
    setCurrentSession(sessionId: string) {
      this.currentSessionId = sessionId;
    },
    upsertSummary(summary: SessionSummary) {
      const existingIndex = this.summaries.findIndex((item) => item.sessionId === summary.sessionId);
      if (existingIndex >= 0) {
        this.summaries.splice(existingIndex, 1, summary);
      } else {
        this.summaries.unshift(summary);
      }

      this.summaries.sort((a, b) => (a.updatedAt < b.updatedAt ? 1 : -1));
      saveSessionSummaries(this.summaries);
    },
    removeSummary(sessionId: string) {
      this.summaries = this.summaries.filter((item) => item.sessionId !== sessionId);
      if (this.currentSessionId === sessionId) {
        this.currentSessionId = "";
      }
      saveSessionSummaries(this.summaries);
    }
  }
});

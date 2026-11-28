import { defineStore } from "pinia";
import { getKnowledgeBases } from "../api/knowledge";
import type { ServiceConfig } from "../types";
import {
  clearServiceConfig,
  getDefaultServiceConfig,
  getServiceConfig,
  saveServiceConfig
} from "../utils/storage";

type AppState = {
  serviceConfig: ServiceConfig;
  ready: boolean;
  testing: boolean;
};

export const useAppStore = defineStore("app", {
  state: (): AppState => ({
    serviceConfig: getDefaultServiceConfig(),
    ready: false,
    testing: false
  }),
  getters: {
    isConfigured: (state) => Boolean(state.serviceConfig.baseUrl && state.serviceConfig.apiKey)
  },
  actions: {
    hydrate() {
      this.serviceConfig = getServiceConfig();
      this.ready = true;
    },
    saveConfig(partial: Partial<ServiceConfig>) {
      this.serviceConfig = saveServiceConfig(partial);
    },
    clearConfig() {
      clearServiceConfig();
      this.serviceConfig = getDefaultServiceConfig();
    },
    async testConnection() {
      this.testing = true;
      try {
        await getKnowledgeBases();
        this.serviceConfig = saveServiceConfig({
          lastConnectedAt: new Date().toISOString()
        });
      } finally {
        this.testing = false;
      }
    }
  }
});

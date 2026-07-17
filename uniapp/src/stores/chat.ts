import { defineStore } from "pinia";
import { knowledgeChat } from "../api/chat";
import { createSession } from "../api/session";
import type { ChatMessage } from "../types";
import { useKnowledgeStore } from "./knowledge";
import { useSessionStore } from "./session";
import { collectAnswerFromSSE } from "../utils/sse";
import {
  clearChatDraft,
  getChatDraft,
  getChatMessages,
  saveChatDraft,
  saveChatMessages
} from "../utils/storage";

type ChatState = {
  currentSessionId: string;
  messages: ChatMessage[];
  draft: string;
  sending: boolean;
};

function createMessage(role: ChatMessage["role"], content: string, status: ChatMessage["status"]): ChatMessage {
  return {
    id: `${role}-${Date.now()}-${Math.random().toString(16).slice(2)}`,
    role,
    content,
    status,
    createdAt: new Date().toISOString()
  };
}

export const useChatStore = defineStore("chat", {
  state: (): ChatState => ({
    currentSessionId: "",
    messages: [],
    draft: "",
    sending: false
  }),
  actions: {
    loadSession(sessionId: string) {
      this.currentSessionId = sessionId;
      this.messages = getChatMessages(sessionId);
      this.draft = getChatDraft(sessionId);
    },
    reset() {
      this.currentSessionId = "";
      this.messages = [];
      this.draft = "";
    },
    setDraft(value: string) {
      this.draft = value;
      if (this.currentSessionId) {
        saveChatDraft(this.currentSessionId, value);
      }
    },
    persistMessages() {
      if (this.currentSessionId) {
        saveChatMessages(this.currentSessionId, this.messages);
      }
    },
    async ensureSession() {
      if (this.currentSessionId) {
        return this.currentSessionId;
      }

      const knowledgeStore = useKnowledgeStore();
      const sessionStore = useSessionStore();
      const result = await createSession(knowledgeStore.selectedKnowledgeBaseId || undefined);

      const sessionId = result.data?.id;
      if (!sessionId) {
        throw new Error("Failed to create session");
      }

      this.currentSessionId = sessionId;
      sessionStore.setCurrentSession(sessionId);
      this.messages = getChatMessages(sessionId);
      this.draft = getChatDraft(sessionId);
      return sessionId;
    },
    async sendMessage(content?: string) {
      const knowledgeStore = useKnowledgeStore();
      const sessionStore = useSessionStore();
      const query = (content ?? this.draft).trim();

      if (!query) {
        throw new Error("请输入问题");
      }

      this.sending = true;

      const userMessage = createMessage("user", query, "success");
      const assistantMessage = createMessage("assistant", "正在思考中...", "pending");
      this.messages.push(userMessage, assistantMessage);

      try {
        const sessionId = await this.ensureSession();
        const raw = await knowledgeChat(sessionId, query, knowledgeStore.selectedKnowledgeBaseId);
        const answer = collectAnswerFromSSE(raw) || "当前没有返回可解析的回答内容";

        assistantMessage.content = answer;
        assistantMessage.status = "success";
        this.draft = "";
        clearChatDraft(sessionId);
        this.persistMessages();

        sessionStore.upsertSummary({
          sessionId,
          title: query.slice(0, 20),
          knowledgeBaseId: knowledgeStore.selectedKnowledgeBaseId,
          updatedAt: new Date().toISOString(),
          lastMessage: answer.slice(0, 60)
        });
      } catch (error) {
        assistantMessage.content = error instanceof Error ? error.message : "发送失败";
        assistantMessage.status = "error";
        this.persistMessages();
        throw error;
      } finally {
        this.sending = false;
      }
    }
  }
});

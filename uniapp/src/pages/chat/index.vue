<script setup lang="ts">
import { computed, ref } from "vue";
import { onLoad } from "@dcloudio/uni-app";
import { useChatStore } from "../../stores/chat";
import { useKnowledgeStore } from "../../stores/knowledge";
import { useSessionStore } from "../../stores/session";

const chatStore = useChatStore();
const knowledgeStore = useKnowledgeStore();
const sessionStore = useSessionStore();
const localDraft = ref("");

const currentTitle = computed(() => {
  return sessionStore.currentSession?.title || "新会话";
});

const currentKnowledgeLabel = computed(() => {
  return knowledgeStore.selectedKnowledgeBase?.name || "未选择知识库";
});

async function send() {
  try {
    await chatStore.sendMessage(localDraft.value);
    localDraft.value = "";
  } catch (error) {
    uni.showToast({
      title: error instanceof Error ? error.message : "发送失败",
      icon: "none"
    });
  }
}

function goKnowledge() {
  uni.switchTab({
    url: "/pages/knowledge/index"
  });
}

onLoad((options) => {
  const sessionId = typeof options?.sessionId === "string" ? options.sessionId : "";

  if (sessionId) {
    sessionStore.setCurrentSession(sessionId);
    chatStore.loadSession(sessionId);
    const summary = sessionStore.summaries.find((item) => item.sessionId === sessionId);
    if (summary?.knowledgeBaseId) {
      knowledgeStore.setSelectedKnowledgeBase(summary.knowledgeBaseId);
    }
  } else {
    sessionStore.setCurrentSession("");
    chatStore.reset();
  }
});
</script>

<template>
  <view class="page-shell">
    <view class="card">
      <view class="page-title">多轮对话</view>
      <view class="page-desc">当前会话：{{ currentTitle }} | 知识库：{{ currentKnowledgeLabel }}</view>
    </view>

    <view class="card section-card message-card">
      <view v-if="chatStore.messages.length === 0" class="empty-text">请输入你的第一个问题，开始新的多轮会话。</view>
      <scroll-view scroll-y class="message-list">
        <view
          v-for="item in chatStore.messages"
          :key="item.id"
          class="message-item"
          :class="item.role === 'user' ? 'message-user' : 'message-assistant'"
        >
          <view class="message-role">{{ item.role === "user" ? "我" : "AI" }}</view>
          <view class="message-content">{{ item.content }}</view>
          <view class="message-status">{{ item.status }}</view>
        </view>
      </scroll-view>
    </view>

    <view class="card section-card">
      <textarea
        v-model="localDraft"
        class="composer-input"
        auto-height
        maxlength="-1"
        placeholder="请输入你的问题"
      />
      <button class="primary-btn action-btn" :loading="chatStore.sending" @click="send">发送</button>
    </view>
  </view>
</template>

<style scoped>
.section-card {
  margin-top: 24rpx;
}

.message-card {
  min-height: 560rpx;
}

.message-list {
  max-height: 640rpx;
}

.message-item {
  padding: 20rpx;
  border-radius: 20rpx;
  margin-top: 16rpx;
}

.message-user {
  background: #dcfce7;
}

.message-assistant {
  background: #f3f4f6;
}

.message-role {
  font-size: 24rpx;
  color: #6b7280;
}

.message-content {
  margin-top: 8rpx;
  white-space: pre-wrap;
  line-height: 1.6;
}

.message-status,
.empty-text {
  margin-top: 8rpx;
  font-size: 22rpx;
  color: #6b7280;
}

.composer-input {
  width: 100%;
  min-height: 180rpx;
  padding: 20rpx;
  border-radius: 16rpx;
  background: #f3f4f6;
  box-sizing: border-box;
}

.action-btn {
  margin-top: 20rpx;
}
</style>

<script setup lang="ts">
import { computed } from "vue";
import { onShow } from "@dcloudio/uni-app";
import { useSessionStore } from "../../stores/session";

const sessionStore = useSessionStore();

const summaries = computed(() => sessionStore.summaries);

function continueChat(sessionId: string) {
  sessionStore.setCurrentSession(sessionId);
  uni.navigateTo({
    url: `/pages/chat/index?sessionId=${sessionId}`
  });
}

function createNewChat() {
  sessionStore.setCurrentSession("");
  uni.navigateTo({
    url: "/pages/chat/index"
  });
}

function removeSession(sessionId: string) {
  sessionStore.removeSummary(sessionId);
  uni.showToast({ title: "已删除本地会话摘要", icon: "success" });
}

onShow(() => {
  sessionStore.hydrate();
});
</script>

<template>
  <view class="page-shell">
    <view class="card">
      <view class="page-title">会话</view>
      <view class="page-desc">查看最近会话并继续多轮对话。</view>
    </view>

    <view class="card section-card">
      <button class="primary-btn" @click="createNewChat">新建会话</button>
    </view>

    <view class="card section-card">
      <view v-if="summaries.length === 0" class="empty-text">当前还没有历史会话。</view>
      <view v-for="item in summaries" :key="item.sessionId" class="session-item">
        <view class="session-title">{{ item.title || "未命名会话" }}</view>
        <view class="session-meta">知识库：{{ item.knowledgeBaseId || "未绑定" }}</view>
        <view class="session-meta">更新时间：{{ new Date(item.updatedAt).toLocaleString() }}</view>
        <view class="session-meta">{{ item.lastMessage || "暂无摘要" }}</view>
        <view class="actions">
          <button size="mini" class="primary-btn" @click="continueChat(item.sessionId)">继续对话</button>
          <button size="mini" @click="removeSession(item.sessionId)">删除摘要</button>
        </view>
      </view>
    </view>
  </view>
</template>

<style scoped>
.section-card {
  margin-top: 24rpx;
}

.session-item {
  padding: 20rpx 0;
  border-bottom: 2rpx solid #f3f4f6;
}

.session-item:last-child {
  border-bottom: none;
}

.session-title {
  font-size: 30rpx;
  font-weight: 600;
}

.session-meta,
.empty-text {
  font-size: 24rpx;
  color: #6b7280;
  margin-top: 8rpx;
}

.actions {
  display: flex;
  gap: 16rpx;
  margin-top: 16rpx;
}
</style>

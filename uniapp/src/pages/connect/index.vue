<script setup lang="ts">
import { computed, ref } from "vue";
import { onShow } from "@dcloudio/uni-app";
import { useAppStore } from "../../stores/app";

const appStore = useAppStore();
const baseUrl = ref("");
const apiKey = ref("");

const lastConnectedText = computed(() =>
  appStore.serviceConfig.lastConnectedAt
    ? `最近连接成功：${new Date(appStore.serviceConfig.lastConnectedAt).toLocaleString()}`
    : "尚未验证连接"
);

function syncFromStore() {
  baseUrl.value = appStore.serviceConfig.baseUrl;
  apiKey.value = appStore.serviceConfig.apiKey;
}

function saveConfig() {
  appStore.saveConfig({
    baseUrl: baseUrl.value,
    apiKey: apiKey.value
  });
  uni.showToast({ title: "配置已保存", icon: "success" });
}

async function testConnection() {
  try {
    appStore.saveConfig({
      baseUrl: baseUrl.value,
      apiKey: apiKey.value
    });
    await appStore.testConnection();
    syncFromStore();
    uni.showToast({ title: "连接成功", icon: "success" });
  } catch (error) {
    uni.showToast({
      title: error instanceof Error ? error.message : "连接失败",
      icon: "none"
    });
  }
}

function goKnowledge() {
  uni.switchTab({
    url: "/pages/knowledge/index"
  });
}

onShow(() => {
  syncFromStore();
});
</script>

<template>
  <view class="page-shell">
    <view class="card">
      <view class="page-title">连接配置</view>
      <view class="page-desc">配置 WeKnora 服务地址和 API Key，完成后即可在移动端使用知识库和多轮对话。</view>
    </view>

    <view class="card form-card">
      <view class="field-label">服务地址</view>
      <input v-model="baseUrl" class="text-input" placeholder="http://your-weknora-host:8080" />

      <view class="field-label">API Key</view>
      <input v-model="apiKey" class="text-input" password placeholder="请输入 API Key" />

      <view class="status-text">{{ lastConnectedText }}</view>

      <button class="primary-btn action-btn" :loading="appStore.testing" @click="testConnection">测试连接</button>
      <button class="action-btn" @click="saveConfig">保存配置</button>
      <button class="action-btn" @click="goKnowledge">进入知识库</button>
    </view>
  </view>
</template>

<style scoped>
.form-card {
  margin-top: 24rpx;
}

.field-label {
  margin-top: 16rpx;
  margin-bottom: 12rpx;
  font-weight: 600;
}

.text-input {
  height: 88rpx;
  padding: 0 24rpx;
  border-radius: 16rpx;
  background: #f3f4f6;
}

.action-btn {
  margin-top: 20rpx;
}

.status-text {
  margin-top: 20rpx;
  font-size: 24rpx;
  color: #6b7280;
}
</style>

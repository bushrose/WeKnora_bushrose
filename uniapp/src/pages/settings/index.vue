<script setup lang="ts">
import { computed, ref } from "vue";
import { onShow } from "@dcloudio/uni-app";
import { useAppStore } from "../../stores/app";
import { useSessionStore } from "../../stores/session";

const appStore = useAppStore();
const sessionStore = useSessionStore();

const baseUrl = ref("");
const apiKey = ref("");

const cacheSummary = computed(() => `本地会话摘要：${sessionStore.summaries.length} 条`);

function syncFromStore() {
  baseUrl.value = appStore.serviceConfig.baseUrl;
  apiKey.value = appStore.serviceConfig.apiKey;
}

function save() {
  appStore.saveConfig({
    baseUrl: baseUrl.value,
    apiKey: apiKey.value
  });
  uni.showToast({ title: "设置已保存", icon: "success" });
}

function clearLocalCache() {
  appStore.clearConfig();
  sessionStore.$reset();
  uni.clearStorageSync();
  syncFromStore();
  uni.showToast({ title: "本地缓存已清空", icon: "success" });
}

function openConnect() {
  uni.navigateTo({
    url: "/pages/connect/index"
  });
}

function openLegal(type: "privacy" | "terms") {
  uni.navigateTo({
    url: `/pages/legal/index?type=${type}`
  });
}

onShow(() => {
  syncFromStore();
  sessionStore.hydrate();
});
</script>

<template>
  <view class="page-shell">
    <view class="card">
      <view class="page-title">设置</view>
      <view class="page-desc">管理连接信息、本地缓存和版本状态。</view>
    </view>

    <view class="card section-card">
      <view class="field-label">服务地址</view>
      <input v-model="baseUrl" class="text-input" placeholder="http://your-weknora-host:8080" />
      <view class="field-label">API Key</view>
      <input v-model="apiKey" class="text-input" password placeholder="请输入 API Key" />
      <button class="primary-btn action-btn" @click="save">保存设置</button>
      <button class="action-btn" @click="openConnect">打开连接配置页</button>
    </view>

    <view class="card section-card">
      <view class="field-label">缓存与诊断</view>
      <view class="desc-line">{{ cacheSummary }}</view>
      <view class="desc-line">版本：0.1.0</view>
      <button class="action-btn" @click="clearLocalCache">清空本地缓存</button>
    </view>

    <view class="card section-card">
      <view class="field-label">协议与合规</view>
      <view class="desc-line">应用内保留服务协议与隐私政策入口，便于审核和用户查阅。</view>
      <button class="action-btn" @click="openLegal('terms')">查看服务协议</button>
      <button class="action-btn" @click="openLegal('privacy')">查看隐私政策</button>
    </view>
  </view>
</template>

<style scoped>
.section-card {
  margin-top: 24rpx;
}

.field-label {
  margin-bottom: 12rpx;
  font-weight: 600;
}

.text-input {
  height: 88rpx;
  padding: 0 24rpx;
  border-radius: 16rpx;
  background: #f3f4f6;
  margin-bottom: 20rpx;
}

.desc-line {
  margin-top: 12rpx;
  color: #6b7280;
  font-size: 24rpx;
}

.action-btn {
  margin-top: 20rpx;
}
</style>

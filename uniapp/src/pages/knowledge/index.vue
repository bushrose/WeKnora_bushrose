<script setup lang="ts">
import { computed, ref } from "vue";
import { onShow } from "@dcloudio/uni-app";
import { useAppStore } from "../../stores/app";
import { useKnowledgeStore } from "../../stores/knowledge";

const appStore = useAppStore();
const knowledgeStore = useKnowledgeStore();
const urlInput = ref("");

const selectedId = computed(() => knowledgeStore.selectedKnowledgeBaseId);

async function loadKnowledgeBases() {
  if (!appStore.isConfigured) {
    return;
  }

  try {
    await knowledgeStore.fetchKnowledgeBases();
  } catch (error) {
    uni.showToast({
      title: error instanceof Error ? error.message : "加载知识库失败",
      icon: "none"
    });
  }
}

function selectKnowledgeBase(id: string) {
  knowledgeStore.setSelectedKnowledgeBase(id);
}

async function importUrl() {
  if (!urlInput.value.trim()) {
    uni.showToast({ title: "请输入 URL", icon: "none" });
    return;
  }

  try {
    await knowledgeStore.importUrl(urlInput.value.trim());
    urlInput.value = "";
    uni.showToast({ title: "导入任务已提交", icon: "success" });
  } catch (error) {
    uni.showToast({
      title: error instanceof Error ? error.message : "导入失败",
      icon: "none"
    });
  }
}

function goConnect() {
  uni.navigateTo({
    url: "/pages/connect/index"
  });
}

function startChat() {
  uni.navigateTo({
    url: "/pages/chat/index"
  });
}

onShow(() => {
  loadKnowledgeBases();
});
</script>

<template>
  <view class="page-shell">
    <view class="card">
      <view class="page-title">知识库</view>
      <view class="page-desc">
        {{ appStore.isConfigured ? "选择一个知识库作为当前会话上下文。" : "请先配置连接信息。" }}
      </view>
    </view>

    <view v-if="!appStore.isConfigured" class="card section-card">
      <view class="empty-text">当前还未配置服务地址和 API Key。</view>
      <button class="primary-btn action-btn" @click="goConnect">去配置连接</button>
    </view>

    <view v-else class="card section-card">
      <view class="section-title">知识库列表</view>
      <view v-if="knowledgeStore.loading" class="empty-text">正在加载知识库...</view>
      <view
        v-for="item in knowledgeStore.knowledgeBases"
        :key="item.id"
        class="kb-item"
        :class="{ selected: item.id === selectedId }"
        @click="selectKnowledgeBase(item.id)"
      >
        <view class="kb-title">{{ item.name }}</view>
        <view class="kb-desc">{{ item.description || "暂无描述" }}</view>
      </view>
      <view v-if="!knowledgeStore.loading && knowledgeStore.knowledgeBases.length === 0" class="empty-text">
        暂无知识库
      </view>
    </view>

    <view v-if="appStore.isConfigured" class="card section-card">
      <view class="section-title">URL 导入</view>
      <input v-model="urlInput" class="text-input" placeholder="https://example.com/article" />
      <button class="action-btn" @click="importUrl">导入到当前知识库</button>
      <button class="primary-btn action-btn" @click="startChat">开始对话</button>
    </view>
  </view>
</template>

<style scoped>
.section-card {
  margin-top: 24rpx;
}

.section-title {
  font-size: 30rpx;
  font-weight: 700;
  margin-bottom: 16rpx;
}

.kb-item {
  padding: 20rpx;
  border-radius: 18rpx;
  background: #f9fafb;
  margin-bottom: 16rpx;
  border: 2rpx solid transparent;
}

.kb-item.selected {
  border-color: #0f766e;
  background: #ecfdf5;
}

.kb-title {
  font-size: 30rpx;
  font-weight: 600;
}

.kb-desc,
.empty-text {
  font-size: 24rpx;
  color: #6b7280;
  margin-top: 8rpx;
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
</style>

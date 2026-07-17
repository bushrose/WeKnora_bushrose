<script setup lang="ts">
import { onLaunch } from "@dcloudio/uni-app";
import { useAppStore } from "./stores/app";
import { useKnowledgeStore } from "./stores/knowledge";
import { useSessionStore } from "./stores/session";

onLaunch(() => {
  const appStore = useAppStore();
  const knowledgeStore = useKnowledgeStore();
  const sessionStore = useSessionStore();

  appStore.hydrate();
  knowledgeStore.hydrate();
  sessionStore.hydrate();
});
</script>

<style>
page {
  background: #f5f7fb;
  color: #111827;
  font-size: 28rpx;
}

.page-shell {
  min-height: 100vh;
  padding: 24rpx;
  box-sizing: border-box;
}

.card {
  background: #ffffff;
  border-radius: 24rpx;
  padding: 24rpx;
  box-shadow: 0 8rpx 24rpx rgba(15, 23, 42, 0.06);
}

.page-title {
  font-size: 40rpx;
  font-weight: 700;
  margin-bottom: 12rpx;
}

.page-desc {
  font-size: 26rpx;
  color: #6b7280;
}

.primary-btn {
  background: #0f766e;
  color: #ffffff;
}
</style>

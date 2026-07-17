<script setup lang="ts">
import { computed } from "vue";

const pages = {
  privacy: {
    title: "隐私政策",
    url: "/static/legal/privacy-policy.html"
  },
  terms: {
    title: "服务协议",
    url: "/static/legal/terms-of-service.html"
  }
} as const;

type LegalPageType = keyof typeof pages;

const pageStack = getCurrentPages();
const route = pageStack[pageStack.length - 1]?.options ?? {};
const type = ((route.type as LegalPageType) || "privacy") in pages
  ? ((route.type as LegalPageType) || "privacy")
  : "privacy";

const pageTitle = computed(() => pages[type].title);
const pageUrl = computed(() => pages[type].url);

uni.setNavigationBarTitle({
  title: pageTitle.value
});
</script>

<template>
  <web-view :src="pageUrl" />
</template>

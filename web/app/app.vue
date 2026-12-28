<script setup lang="ts">
const { appName } = useRuntimeConfig().public;

useHead({
  titleTemplate: (pageTitle) =>
    pageTitle && pageTitle !== appName ? `${pageTitle} - ${appName}` : appName,
});
</script>

<template>
  <NuxtRouteAnnouncer />
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
  <div id="notices" class="fixed bottom-20 left-4 z-50 grid gap-1 md:bottom-4">
    <UnsavedNotice />
    <LiveNotice />
  </div>
</template>

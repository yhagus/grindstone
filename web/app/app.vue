<script setup lang="ts">
const { appName } = useRuntimeConfig().public;
const { locale } = useLocale();

useHead({
  htmlAttrs: { lang: locale },
  titleTemplate: (pageTitle) =>
    pageTitle && pageTitle !== appName ? `${pageTitle} - ${appName}` : appName,
});
</script>

<template>
  <NuxtRouteAnnouncer />
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
</template>

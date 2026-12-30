<script setup lang="ts">
/** A published board or other view, for everybody with its link. It asks the API for nothing but that view. */
definePageMeta({ isWide: true });

const { $api } = useNuxtApp();
const frame = useTemplateRef("frame");

const {
  answer: view,
  failure,
  token,
  reload,
} = usePublicReading("view", (openedToken) => readView(openedToken));

function readView(openedToken: string, page: { group?: string; cursor?: string } = {}) {
  const body = { token: openedToken, ...page };
  return unwrap($api.POST("/api/v1/public/views/read", { body, ...WITHOUT_SESSION }));
}
</script>

<template>
  <PublicFrame ref="frame" :title="view?.name" :failure="failure" @retry="reload">
    <!-- Another link can open in the same tab. -->
    <PublicViewReading
      v-if="view && token"
      :key="token"
      :view="view"
      :read-page="(page) => readView(token ?? '', page)"
      @outdated="frame?.readAgain()"
    />
  </PublicFrame>
</template>

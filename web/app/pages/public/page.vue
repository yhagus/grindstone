<script setup lang="ts">
import { publicationMessages } from "~/messages/publications";

/** A published page, for everybody with its link. It asks the API for nothing but that page and its files. */
const { $api } = useNuxtApp();
const messages = useMessages(publicationMessages);

const {
  answer: page,
  failure,
  token,
  reload,
} = usePublicReading("page", (openedToken) =>
  unwrap(
    $api.POST("/api/v1/public/pages/read", { body: { token: openedToken }, ...WITHOUT_SESSION }),
  ),
);

/** What a mention or link leads to is missing here, so the text shows it as not available. */
const references = computed(() =>
  (page.value?.attachments ?? []).map((attachment): PageReference => ({
    ...attachment,
    kind: "attachment",
    available: true,
  })),
);

/** A fresh link for each use, because the API checks each time whether the page is still public. */
function requestLink(attachmentId: string) {
  const body = { token: token.value ?? "", attachmentId };
  return unwrap($api.POST("/api/v1/public/pages/download-link", { body, ...WITHOUT_SESSION }));
}
const files = {
  requestLink,
  async download(attachmentId: string) {
    startDownload((await requestLink(attachmentId)).url);
  },
};
</script>

<template>
  <PublicFrame :title="page?.title" :failure="failure" @retry="reload">
    <!-- Another link can open in the same tab. -->
    <LazyPageReading
      v-if="page"
      :key="token"
      :content="page.content"
      :references="references"
      :files="files"
      :label="messages.reading.page.label"
      is-whole-page
      :empty="messages.reading.page.empty"
    />
  </PublicFrame>
</template>

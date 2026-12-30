<script setup lang="ts">
import type { RouteLocationNormalized } from "vue-router";

import { commonMessages } from "~/messages/common";

/** A published intake form, for everybody with its link. It asks the API for nothing but that form. */
const common = useMessages(commonMessages);
const { read } = usePublicIntakeRequests();
const hasUnsavedEdits = collectUnsavedEdits();
const {
  answer: form,
  failure,
  token,
  reload,
} = usePublicReading("form", (openedToken) => read(openedToken));

/** The link is all in the fragment, so another one has the same page. */
function isSameLink(to: RouteLocationNormalized, from: RouteLocationNormalized): boolean {
  return to.path === from.path && readPublicToken(to.hash) === readPublicToken(from.hash);
}
</script>

<template>
  <PublicFrame :title="form?.name" :failure="failure" @retry="reload">
    <p
      v-if="form?.description"
      class="max-w-3xl wrap-anywhere whitespace-pre-line text-muted-foreground"
    >
      {{ form.description }}
    </p>
    <PublicIntakeSubmission v-if="form && token" :key="token" :token="token" :opened-form="form" />
    <LeaveConfirmation
      :is-edited="hasUnsavedEdits"
      :detail="common.leave.unsaved"
      :is-still-shown="isSameLink"
    />
  </PublicFrame>
</template>

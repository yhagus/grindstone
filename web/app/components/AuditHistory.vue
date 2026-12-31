<script setup lang="ts">
import { CircleAlert, CircleCheck } from "@lucide/vue";

import { fileExportMessages } from "~/messages/fileExports";
import { jobMessages } from "~/messages/jobs";
import { systemHealthMessages } from "~/messages/systemHealth";

const { $api } = useNuxtApp();
const messages = useMessages(systemHealthMessages);
const jobs = useMessages(jobMessages);
const exportsText = useMessages(fileExportMessages);
const { formatDateTime } = useDates();
const { data, error, refresh } = useAsyncData("audit-events", () =>
  unwrap($api.GET("/api/v1/audit-events")),
);
useReadOnReturn(() => refresh());
</script>
<template>
  <section class="space-y-3 text-sm">
    <div class="flex flex-wrap items-center gap-3">
      <h2 class="mr-auto text-base font-semibold">{{ messages.history }}</h2>
      <NuxtLink to="/admin/audit-exports" class="inline-flex touch-target items-center underline">{{
        exportsText.audit
      }}</NuxtLink>
      <Button class="touch-target" variant="outline" @click="refresh()">{{ jobs.refresh }}</Button>
    </div>
    <LoadFailure v-if="error" :error="error.cause" @retry="refresh()" />
    <p v-else-if="!data" role="status">{{ messages.loading }}</p>
    <p v-else-if="!data.length">{{ messages.empty }}</p>
    <ol v-else class="divide-y border-y">
      <li v-for="(event, index) in data" :key="index" class="py-2">
        <div class="flex flex-wrap items-center gap-x-4 gap-y-1">
          <time :datetime="event.occurredAt" class="text-muted-foreground">{{
            formatDateTime(event.occurredAt)
          }}</time>
          <code class="mr-auto wrap-anywhere">{{ event.action }}</code>
          <span v-if="event.outcome === 'success'" class="flex items-center gap-1 text-success"
            ><CircleCheck aria-hidden="true" class="size-4" />{{ messages.success }}</span
          >
          <span v-else class="flex items-center gap-1 text-destructive"
            ><CircleAlert aria-hidden="true" class="size-4" />{{ messages.failure }}</span
          >
        </div>
        <div
          class="mt-1 flex flex-wrap gap-x-5 gap-y-1 text-xs wrap-anywhere text-muted-foreground"
        >
          <span>{{ messages.actor }} · <code>{{ event.actorId || "—" }}</code></span>
          <span>{{ messages.request }} · <code>{{ event.requestId || "—" }}</code></span>
        </div>
      </li>
    </ol>
  </section>
</template>

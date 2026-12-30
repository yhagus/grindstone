<script setup lang="ts">
import type { components } from "~/generated/api";
import { storageDiagnosticsMessages } from "~/messages/storageDiagnostics";

defineProps<{ usage: components["schemas"]["GetDiagnosticsResponseUsage"]; canRun: boolean }>();
const messages = useMessages(storageDiagnosticsMessages);
const text = computed(() => messages.value.controls);
const titleId = useId();
const { $api } = useNuxtApp();
const { locale } = useLocale();
const { formatSize } = useFileSizes();
const { describeApiError } = useApiErrorMessages();
const queued = ref(false);
const { isSubmitting, error, submit } = useFormSubmission(async () => {
  queued.value = false;
  await unwrap($api.POST("/api/v1/storage/cleanup"));
  queued.value = true;
});
const states = ["failed", "abandoned"] as const;
</script>
<template>
  <section :aria-labelledby="titleId" class="space-y-3 text-sm">
    <h2 :id="titleId" class="text-base font-semibold">{{ text.cleanup }}</h2>
    <dl class="divide-y border-y">
      <div
        v-for="state in states"
        :key="state"
        class="grid grid-cols-2 gap-2 py-2 sm:grid-cols-[1fr_6rem_10rem]"
      >
        <dt class="col-span-2 font-medium sm:col-span-1">{{ text[state] }}</dt>
        <dd class="tabular-nums">{{ formatSize(usage[state].bytes) }}</dd>
        <dd class="tabular-nums">
          {{ messages.usage.files(usage[state].files, usage[state].files.toLocaleString(locale)) }}
        </dd>
      </div>
      <div class="flex flex-wrap justify-between gap-2 py-2">
        <dt class="font-medium">{{ text.expired }}</dt>
        <dd class="tabular-nums sm:w-40">{{ usage.expiredExports.toLocaleString(locale) }}</dd>
      </div>
    </dl>
    <p class="text-muted-foreground">{{ text.delay }}</p>
    <form v-if="canRun" class="flex flex-wrap items-center gap-3" @submit.prevent="submit">
      <Button type="submit" variant="outline" class="touch-target" :disabled="isSubmitting">{{
        text.run
      }}</Button>
      <p v-if="queued" role="status">{{ text.queued }}</p>
      <p v-if="error" role="alert" class="text-destructive">{{ describeApiError(error) }}</p>
    </form>
  </section>
</template>

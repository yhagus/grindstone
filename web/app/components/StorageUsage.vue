<script setup lang="ts">
import type { components } from "~/generated/api";
import { storageDiagnosticsMessages } from "~/messages/storageDiagnostics";

/** How many files the storage holds and how large they are, in the three states of a file. */
defineProps<{ usage: components["schemas"]["GetDiagnosticsResponseUsage"] }>();

const STATES = ["complete", "pending", "reclaimable"] as const;

const messages = useMessages(storageDiagnosticsMessages);
const { locale } = useLocale();
const { formatSize } = useFileSizes();
const titleId = useId();
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.usage.title }}</h2>
    <dl class="divide-y border-y text-sm">
      <div
        v-for="state in STATES"
        :key="state"
        class="grid grid-cols-2 gap-x-4 gap-y-1 py-3 sm:grid-cols-[12rem_6rem_1fr]"
      >
        <dt class="col-span-2 font-medium sm:col-span-1">{{ messages.usage[state].label }}</dt>
        <dd class="tabular-nums">{{ formatSize(usage[state].bytes) }}</dd>
        <dd class="tabular-nums">
          {{ messages.usage.files(usage[state].files, usage[state].files.toLocaleString(locale)) }}
        </dd>
        <dd class="col-span-2 text-muted-foreground sm:col-start-2">
          {{ messages.usage[state].detail }}
        </dd>
      </div>
    </dl>
    <p class="max-w-prose text-sm text-muted-foreground">{{ messages.usage.detail }}</p>
  </section>
</template>

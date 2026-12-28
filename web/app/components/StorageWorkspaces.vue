<script setup lang="ts">
import type { components } from "~/generated/api";
import { storageDiagnosticsMessages } from "~/messages/storageDiagnostics";

/** The workspaces that use most of the storage, each with its share of the quota when there is one. */
const props = defineProps<{
  workspaces: components["schemas"]["GetDiagnosticsResponseWorkspaceUsage"][];
  quotaBytes?: number;
}>();

const messages = useMessages(storageDiagnosticsMessages);
const { locale } = useLocale();
const titleId = useId();

function describeShare(usedBytes: number, quotaBytes: number): string {
  const { share, smallShare } = messages.value.workspaces;
  // Rounded down, so that only a full workspace shows 100%.
  const percentage = Math.floor((usedBytes / quotaBytes) * 100);
  if (percentage === 0 && usedBytes > 0) return smallShare;
  return share((percentage / 100).toLocaleString(locale.value, { style: "percent" }));
}

const rows = computed(() =>
  props.workspaces.map(({ id, name, usedBytes }) => ({
    id,
    name,
    size: formatBytes(usedBytes, locale.value),
    share: props.quotaBytes ? describeShare(usedBytes, props.quotaBytes) : undefined,
  })),
);
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.workspaces.title }}</h2>
    <p v-if="rows.length === 0" class="text-sm text-muted-foreground">
      {{ messages.workspaces.empty }}
    </p>
    <template v-else>
      <p class="text-sm text-muted-foreground">{{ messages.workspaces.detail }}</p>
      <ol class="divide-y border-y text-sm">
        <li
          v-for="row in rows"
          :key="row.id"
          class="grid grid-cols-2 gap-x-4 gap-y-1 py-3 sm:grid-cols-[1fr_6rem_14rem]"
        >
          <span class="col-span-2 font-medium wrap-anywhere sm:col-span-1">{{ row.name }}</span>
          <span class="tabular-nums">{{ row.size }}</span>
          <span v-if="row.share" class="text-muted-foreground tabular-nums">{{ row.share }}</span>
        </li>
      </ol>
    </template>
  </section>
</template>

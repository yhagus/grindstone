<script setup lang="ts">
import { triageMessages } from "~/messages/triage";
import { workItemMessages } from "~/messages/workItems";

/** What was decided about an intake request, by whom and why, the newest first. */
const props = defineProps<{ workspaceId: string; requestId: string }>();

const messages = useMessages(triageMessages);
const itemTexts = useMessages(workItemMessages);
const { formatDateTime } = useDates();
const titleId = useId();
const { entries, failure, reload } = useIntakeHistory(props.workspaceId, props.requestId);
const { entries: statuses } = useTriageStatuses(props.workspaceId);

function describe(entry: IntakeHistoryEntry): string {
  const { history } = messages.value;
  const actor = entry.actor?.name ?? itemTexts.value.details.deletedUser;
  switch (entry.kind) {
    case "moved": {
      const status = statuses.value?.find(({ kind }) => kind === entry.statusAfter);
      return history.moved(actor, status?.name ?? "…");
    }
    case "snoozed":
      return history.snoozed(actor, entry.snoozedUntil ? formatDateTime(entry.snoozedUntil) : "…");
    case "expired":
      return history.expired;
    default:
      return history[entry.kind](actor);
  }
}
</script>

<template>
  <section :aria-labelledby="titleId" class="max-w-3xl space-y-4">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.history.title }}</h2>
    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!entries" role="status" class="text-sm text-muted-foreground">
      {{ messages.history.loading }}
    </p>
    <p v-else-if="entries.length === 0" class="text-sm text-muted-foreground">
      {{ messages.history.none }}
    </p>
    <ol v-else class="divide-y border-y text-sm">
      <li v-for="entry in entries" :key="entry.id" class="flex gap-2 py-3">
        <component
          :is="TRIAGE_ICONS[entry.statusAfter]"
          aria-hidden="true"
          class="mt-0.5 size-4 shrink-0 text-muted-foreground"
        />
        <div class="min-w-0 flex-1 space-y-1">
          <p class="flex flex-wrap justify-between gap-x-4">
            <span class="min-w-0 wrap-anywhere">{{ describe(entry) }}</span>
            <time :datetime="entry.createdAt" class="text-muted-foreground">
              {{ formatDateTime(entry.createdAt) }}
            </time>
          </p>
          <p v-if="entry.message" class="wrap-anywhere whitespace-pre-line text-muted-foreground">
            {{ entry.message }}
          </p>
        </div>
      </li>
    </ol>
  </section>
</template>

<script setup lang="ts">
import { workItemMessages } from "~/messages/workItems";

/** The history of a work item, as far as the user may view it, the newest entry first. */
const props = defineProps<{ workspaceId: string; item: WorkItem }>();

const messages = useMessages(workItemMessages);
const titleId = useId();
const { entries: customFields } = useCustomFields(props.workspaceId);
const { entries, failure, isLoading, hasEarlier, loadEarlier, reload } = useWorkItemHistory(
  props.workspaceId,
  () => props.item,
);
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.history.title }}</h2>
    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-if="!entries && !failure" role="status" class="text-sm text-muted-foreground">
      {{ messages.history.loading }}
    </p>
    <p v-else-if="entries?.length === 0" class="text-sm text-muted-foreground">
      {{ messages.history.none }}
    </p>
    <ol v-else-if="entries" class="divide-y border-y">
      <li v-for="entry in entries" :key="entry.id" class="py-3">
        <WorkItemActivityEntry
          :entry="entry"
          :workspace-id="workspaceId"
          :custom-fields="customFields ?? []"
        />
      </li>
    </ol>
    <Button
      v-if="hasEarlier"
      type="button"
      variant="outline"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isLoading"
      @click="loadEarlier"
    >
      {{ messages.history.earlier }}
    </Button>
  </section>
</template>

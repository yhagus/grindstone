<script setup lang="ts">
import { publicationMessages } from "~/messages/publications";
import { workItemViewMessages } from "~/messages/workItemViews";

/**
 * The work items of a published view, for reading alone: a board in columns, and every other layout as a table. Key it
 * by the answer. `outdated` says that the view has to be read again from the start.
 */
const props = defineProps<{
  view: PublicView;
  readPage: (page: { group?: string; cursor?: string }) => Promise<PublicView>;
}>();
const emit = defineEmits<{ outdated: [] }>();

const messages = useMessages(publicationMessages);
const viewTexts = useMessages(workItemViewMessages);
const { parts, loadMore } = usePublicViewParts(props.view, props.readPage, () => emit("outdated"));

const groupColumn = computed(() =>
  props.view.columns.find(({ key }) => key === props.view.groupBy),
);
</script>

<template>
  <p v-if="view.total === 0" class="text-muted-foreground">{{ messages.reading.view.empty }}</p>
  <div v-else class="space-y-3">
    <p class="text-sm text-muted-foreground">{{ viewTexts.groupBy.count(view.total) }}</p>
    <PublicViewBoard
      v-if="view.layout === 'board' && groupColumn"
      :columns="view.columns"
      :group-column="groupColumn"
      :parts="parts"
      @more="loadMore"
    />
    <PublicViewTable
      v-else
      :columns="view.columns"
      :group-column="groupColumn"
      :parts="parts"
      :widths="view.options.columnWidths"
      @more="loadMore"
    />
  </div>
</template>

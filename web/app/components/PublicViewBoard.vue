<script setup lang="ts">
import { publicationMessages } from "~/messages/publications";

/** A public view as a board to read: a column for each group, whose cards nobody can open or move. */
const props = defineProps<{
  columns: readonly PublicColumn[];
  groupColumn: PublicColumn;
  parts: readonly PublicViewPart[];
}>();
const emit = defineEmits<{ more: [value: string | undefined] }>();

const messages = useMessages(publicationMessages);
const { nameColumn, describeGroup } = usePublicViewTexts();
const id = useId();

const lists = computed(() =>
  props.parts.map((part) => ({ part, look: describeGroup(props.groupColumn, part) })),
);

/** What a card says below its title. The heading of its column says the group, unless there are more like it. */
function listValues({ values }: PublicItem): { column: PublicColumn; value: PublicValue }[] {
  return props.columns.flatMap((column) => {
    const value = values[column.key];
    const isInHeading = column.key === props.groupColumn.key && (value?.choices.length ?? 0) < 2;
    return value && !isInHeading ? [{ column, value }] : [];
  });
}
</script>

<template>
  <!-- Without `relative`, text for screen readers in the columns would widen the page itself. -->
  <div
    role="region"
    tabindex="0"
    :aria-label="messages.reading.view.board"
    class="relative flex items-start gap-2 overflow-x-auto overscroll-x-contain pb-3"
  >
    <section
      v-for="({ part, look }, index) in lists"
      :key="part.value"
      :aria-labelledby="`${id}-${index}`"
      :style="toColumnTone(look)"
      class="w-[264px] shrink-0 rounded-t-2xl rounded-b-lg bg-[color-mix(in_srgb,var(--status)_var(--tint),var(--background))]"
    >
      <h2 class="flex min-h-10 items-center gap-2 p-2 text-xs font-medium">
        <WorkItemGroupName :id="`${id}-${index}`" :group="look" />
        <WorkItemGroupCount :count="part.count" />
      </h2>
      <ul v-if="part.items.length > 0" class="space-y-2 px-2 pb-2">
        <!-- The work items have no IDs here, and more of them only follow the others. -->
        <li
          v-for="(item, position) in part.items"
          :key="position"
          class="min-h-10 space-y-2 rounded-xl bg-card p-3 shadow-rest"
        >
          <p class="text-sm leading-5 font-medium wrap-anywhere">{{ item.title }}</p>
          <dl v-if="listValues(item).length > 0" class="space-y-1 text-xs">
            <div
              v-for="{ column, value } in listValues(item)"
              :key="column.key"
              class="flex flex-wrap gap-x-1"
            >
              <dt class="text-muted-foreground">{{ nameColumn(column) }}:</dt>
              <dd class="min-w-0"><PublicViewValue :column="column" :value="value" /></dd>
            </div>
          </dl>
        </li>
      </ul>
      <PublicViewMore
        class="px-2 pb-2"
        :part="part"
        :name="look.name"
        @more="emit('more', part.value)"
      />
    </section>
  </div>
</template>

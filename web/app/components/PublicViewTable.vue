<script setup lang="ts">
import { publicationMessages } from "~/messages/publications";

/** A public view as a table to read, which stands for every layout but the board. */
const props = defineProps<{
  columns: readonly PublicColumn[];
  /** `undefined` for a view without groups. */
  groupColumn: PublicColumn | undefined;
  parts: readonly PublicViewPart[];
  /** Pixels by the key of a column. */
  widths: Readonly<Record<string, number>>;
}>();
const emit = defineEmits<{ more: [value: string | undefined] }>();

const messages = useMessages(publicationMessages);
const { nameColumn, describeGroup } = usePublicViewTexts();
/** The first column is the title, which names the row. */
const valueColumns = computed(() => props.columns.slice(1));
const sections = computed(() =>
  props.parts.map((part) => ({
    part,
    look: props.groupColumn && describeGroup(props.groupColumn, part),
  })),
);

function toWidth(key: string): { minWidth: string } | undefined {
  const width = props.widths[key];
  return width === undefined ? undefined : { minWidth: `${width}px` };
}
</script>

<template>
  <div
    role="region"
    tabindex="0"
    :aria-label="messages.reading.view.table"
    class="relative overflow-x-auto rounded-md border"
  >
    <table :aria-label="messages.reading.view.table" class="w-full text-sm">
      <thead>
        <tr class="border-b">
          <th
            v-for="(column, index) in columns"
            :key="column.key"
            scope="col"
            class="p-2 text-left text-xs font-medium whitespace-nowrap text-muted-foreground"
            :class="{ 'sticky left-0 z-10 bg-background': index === 0 }"
            :style="toWidth(column.key)"
          >
            {{ nameColumn(column) }}
          </th>
        </tr>
      </thead>
      <tbody v-for="{ part, look } in sections" :key="part.value" class="border-b last:border-b-0">
        <tr v-if="look" class="border-b bg-secondary">
          <th scope="rowgroup" :colspan="columns.length" class="p-2 text-left text-xs font-medium">
            <span class="sticky left-2 inline-flex items-center gap-2">
              <WorkItemGroupName :group="look" />
              <WorkItemGroupCount :count="part.count" />
            </span>
          </th>
        </tr>
        <!-- The work items have no IDs here, and more of them only follow the others. -->
        <tr v-for="(item, position) in part.items" :key="position" class="border-b last:border-b-0">
          <th
            scope="row"
            class="sticky left-0 z-10 max-w-40 min-w-32 bg-background p-2 text-left font-medium wrap-anywhere sm:max-w-md sm:min-w-64"
          >
            {{ item.title }}
          </th>
          <td v-for="column in valueColumns" :key="column.key" class="min-w-28 p-2">
            <PublicViewValue :column="column" :value="item.values[column.key]" />
          </td>
        </tr>
        <tr v-if="part.hasMore || part.isExtended">
          <td :colspan="columns.length" class="p-2">
            <PublicViewMore
              class="sticky left-2 inline-block"
              :part="part"
              :name="look?.name ?? ''"
              @more="emit('more', part.value)"
            />
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

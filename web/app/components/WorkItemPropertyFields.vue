<script setup lang="ts">
import { X } from "@lucide/vue";

import { workItemFilterMessages } from "~/messages/workItemFilters";
import { workItemViewMessages } from "~/messages/workItemViews";

/**
 * Chooses which properties of the work items are visible, and in which order. Each change counts at once.
 * `standard` are those that the layout shows without a choice, and `brokenKeys` those that the user cannot use.
 */
const props = defineProps<{
  workspaceId: string;
  standard: readonly string[];
  brokenKeys: readonly string[];
}>();
const properties = defineModel<readonly string[] | undefined>({ required: true });

const messages = useMessages(workItemViewMessages);
const filterTexts = useMessages(workItemFilterMessages);
const { fields, failure, reload } = useWorkItemQueryFields(props.workspaceId);
const frame = useTemplateRef("frame");

/** What the rows show at once, while the model may follow later, as an address does. */
const shown = shallowRef(properties.value);
watch(properties, (current) => {
  shown.value = current;
});

function show(changed: readonly string[] | undefined): void {
  shown.value = changed;
  properties.value = changed;
}

const names = computed(() => new Map(fields.value?.map(({ key, name }) => [key, name])));
const chosen = computed(() => shown.value ?? props.standard);
const items = computed(() => chosen.value.map((key) => ({ id: key, label: nameProperty(key) })));
const unused = computed(() => LISTED_PROPERTIES.filter((key) => !chosen.value.includes(key)));

function nameProperty(key: string): string {
  return names.value.get(key) ?? filterTexts.value.unavailableField(key);
}

function isBroken(key: string): boolean {
  return props.brokenKeys.includes(key) || !names.value.has(key);
}

function add(key: string): void {
  if (key) show([...chosen.value, key]);
}

async function reset(): Promise<void> {
  show(undefined);
  await nextTick();
  // The button is gone with the choice.
  frame.value?.querySelector<HTMLElement>("select, h3")?.focus();
}
</script>

<template>
  <LoadFailure v-if="failure" :error="failure" @retry="reload" />
  <p v-else-if="!fields" role="status" class="text-sm text-muted-foreground">
    {{ filterTexts.loading }}
  </p>
  <div v-else ref="frame" class="max-w-lg space-y-3">
    <ArrangeableList
      :title="messages.properties.list"
      :items="items"
      :empty="messages.properties.empty"
      @move="(key, step) => show(moveAmong([...chosen], [...chosen], key, step))"
    >
      <template #default="{ item }">
        <Button
          type="button"
          variant="ghost"
          size="icon-sm"
          class="touch-target"
          :aria-label="messages.properties.remove(item.label)"
          :title="messages.properties.remove(item.label)"
          @click="show(chosen.filter((key) => key !== item.id))"
        >
          <X aria-hidden="true" />
        </Button>
      </template>
      <template #below="{ item }">
        <p v-if="isBroken(item.id)" class="text-sm text-destructive">
          {{ messages.properties.unavailable }}
        </p>
        <p v-else-if="!isListedProperty(item.id)" class="text-sm text-muted-foreground">
          {{ messages.properties.notListed }}
        </p>
      </template>
    </ArrangeableList>
    <NativeSelect
      v-if="unused.length > 0"
      model-value=""
      class="w-full"
      :aria-label="messages.properties.add"
      @update:model-value="add"
    >
      <option value="">{{ messages.properties.add }}</option>
      <option v-for="key in unused" :key="key" :value="key">{{ nameProperty(key) }}</option>
    </NativeSelect>
    <Button
      v-if="shown"
      type="button"
      variant="outline"
      size="sm"
      class="touch-target"
      @click="reset"
    >
      {{ messages.properties.reset }}
    </Button>
    <p v-else class="text-sm text-muted-foreground">{{ messages.properties.standard }}</p>
  </div>
</template>

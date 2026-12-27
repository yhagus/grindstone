<script setup lang="ts">
import { projectMessages } from "~/messages/projects";

/**
 * Turns the features of a project on and off and puts them in order. `available` holds those that the
 * product has already. The others can be arranged in advance.
 */
const props = defineProps<{ available: ProjectFeatureKey[] }>();
const features = defineModel<ProjectSettings["features"]>({ required: true });

const { locale } = useLocale();
const messages = useMessages(projectMessages);
const idPrefix = useId();

const items = computed(() =>
  features.value.map(({ key, enabled }) => ({
    id: key,
    label: PROJECT_FEATURES[key].label[locale.value],
    isEnabled: enabled,
    isAvailable: props.available.includes(key),
  })),
);

function move(id: string, step: -1 | 1): void {
  const arranged = [...features.value];
  const from = arranged.findIndex(({ key }) => key === id);
  const moved = arranged.splice(from, 1);
  arranged.splice(from + step, 0, ...moved);
  features.value = arranged;
}

function setEnabled(id: ProjectFeatureKey, enabled: boolean): void {
  features.value = features.value.map((feature) =>
    feature.key === id ? { ...feature, enabled } : feature,
  );
}
</script>

<template>
  <ArrangeableList
    v-slot="{ item }"
    :title="messages.settings.featureOrder"
    :items="items"
    @move="move"
  >
    <span
      v-if="!item.isAvailable"
      class="rounded-md bg-secondary px-2 py-1 text-xs font-medium text-secondary-foreground"
    >
      {{ messages.settings.arrivesLater }}
    </span>
    <span class="flex items-center gap-2 pl-2">
      <Checkbox
        :id="`${idPrefix}-${item.id}`"
        :model-value="item.isEnabled"
        :aria-label="messages.settings.useFeature(item.label)"
        @update:model-value="setEnabled(item.id, $event)"
      />
      <Label :for="`${idPrefix}-${item.id}`" class="touch-target font-normal">
        {{ messages.settings.enabled }}
      </Label>
    </span>
  </ArrangeableList>
</template>

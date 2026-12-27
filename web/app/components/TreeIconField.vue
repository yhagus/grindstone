<script setup lang="ts">
import { RadioGroupItem } from "reka-ui";

import { treeMessages } from "~/messages/tree";

/**
 * Chooses the icon of what `kind` names, such as a project. The model is the name that the API stores, which is empty
 * for the default icon of `kind`. A name that the application does not know stays until the user chooses.
 */
const props = defineProps<{ kind: IconKind; hint?: string }>();
const icon = defineModel<string>({ required: true });

/** Stands for the empty name, which a radio button cannot have as its value. */
const DEFAULT = "default";

const { locale } = useLocale();
const messages = useMessages(treeMessages);
const titleId = useId();
const hintId = useId();

const chosen = computed({
  get: () => (isTreeIcon(icon.value) ? icon.value : DEFAULT),
  set: (name) => {
    icon.value = name === DEFAULT ? "" : name;
  },
});
const options = computed(() => [
  { name: DEFAULT, label: messages.value.icon.default, component: findTreeIcon(props.kind) },
  ...Object.entries(TREE_ICONS).map(([name, { label, icon: component }]) => ({
    name,
    label: label[locale.value],
    component,
  })),
]);
</script>

<template>
  <div class="space-y-2">
    <p :id="titleId" class="text-sm font-medium">{{ messages.icon.field }}</p>
    <p v-if="hint" :id="hintId" class="text-sm text-muted-foreground">{{ hint }}</p>
    <RadioGroup
      v-model="chosen"
      :aria-labelledby="titleId"
      :aria-describedby="hint ? hintId : undefined"
      class="flex flex-wrap gap-1"
    >
      <RadioGroupItem
        v-for="{ name, label, component } in options"
        :key="name"
        :value="name"
        :aria-label="label"
        :title="label"
        class="grid size-9 touch-target place-items-center rounded-md border border-transparent text-muted-foreground hover:bg-accent hover:text-accent-foreground data-[state=checked]:border-primary data-[state=checked]:text-primary"
      >
        <component :is="component" aria-hidden="true" class="size-4" />
      </RadioGroupItem>
    </RadioGroup>
  </div>
</template>

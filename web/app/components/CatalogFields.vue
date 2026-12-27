<script setup lang="ts">
import type { CatalogTexts } from "~/messages/catalogs";
import { treeMessages } from "~/messages/tree";

/**
 * The fields of a catalog entry, as far as `content` has them. `stored` holds what the API has now for each
 * edited field that somebody else changed too.
 */
const props = defineProps<{
  content: CatalogContent;
  texts: CatalogTexts;
  errors: Partial<Record<string, string>>;
  stored?: Partial<CatalogContent>;
  iconKind?: IconKind;
}>();
const emit = defineEmits<{ change: [edits: Partial<CatalogContent>] }>();

const { locale } = useLocale();
const treeTexts = useMessages(treeMessages);

const nameHint = computed(() => describeStored(props.stored?.name));
const colorHint = computed(
  () => describeStored(props.stored?.color) ?? props.texts.fields.colorHint,
);
const iconHint = computed(() => {
  const icon = props.stored?.icon;
  if (icon === undefined) return undefined;
  return describeStored(TREE_ICONS[icon]?.label[locale.value] ?? treeTexts.value.icon.default);
});
const descriptionHint = computed(() => describeStored(props.stored?.description));

function describeStored(value: string | undefined): string | undefined {
  return value === undefined ? undefined : props.texts.edit.storedNow(value);
}
</script>

<template>
  <div class="space-y-5">
    <TextField
      :model-value="content.name"
      :label="texts.fields.name"
      name="entry-name"
      autocomplete="off"
      :hint="nameHint"
      :error="errors.name"
      @update:model-value="emit('change', { name: $event })"
    />
    <ColorField
      v-if="content.color !== undefined"
      :model-value="content.color"
      :label="texts.fields.color"
      name="entry-color"
      :hint="colorHint"
      :error="errors.color"
      @update:model-value="emit('change', { color: $event })"
    />
    <TreeIconField
      v-if="iconKind && content.icon !== undefined"
      :model-value="content.icon"
      :kind="iconKind"
      :hint="iconHint"
      @update:model-value="emit('change', { icon: $event })"
    />
    <TextAreaField
      v-if="content.description !== undefined"
      :model-value="content.description"
      :label="texts.fields.description"
      name="entry-description"
      :hint="descriptionHint"
      :error="errors.description"
      @update:model-value="emit('change', { description: $event })"
    />
  </div>
</template>

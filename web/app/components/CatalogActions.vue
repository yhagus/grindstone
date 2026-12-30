<script setup lang="ts" generic="Entry extends CatalogEntry, Content extends CatalogContent">
import { buttonVariants } from "~/components/ui/button";
import type { CatalogTexts } from "~/messages/catalogs";

/** Edits one catalog entry and deletes it where users can, in the place of its buttons. */
const props = defineProps<{
  catalog: EditableCatalog<Entry, Content>;
  entry: Entry;
  texts: CatalogTexts;
  explain?: (error: unknown) => string | undefined;
}>();
const emit = defineEmits<{
  saved: [name: string];
  removed: [];
  /** Somebody else deleted it. */
  gone: [];
}>();
defineSlots<{ fields?(props: CatalogFieldsSlot<Content>): unknown }>();

const trigger = useTemplateRef("trigger");
const panel = useTemplateRef("panel");
const { isOpen, open, close } = useInlinePanel(panel, trigger, (opened) =>
  opened.querySelector("input")?.select(),
);

async function remove(): Promise<void> {
  try {
    await props.catalog.remove?.(props.entry.id);
  } catch (error) {
    // Somebody deleted it in the meantime, which is what the user wanted.
    if (!isRefusal(error, "NOT_FOUND")) throw error;
  }
  // The row is gone after this, and then says nothing any more.
  emit("removed");
  const { entries, show } = props.catalog;
  await show((entries.value ?? []).filter(({ id }) => id !== props.entry.id));
}

function explainRemoval(error: unknown): string | undefined {
  const { inUse } = props.catalog.refusals;
  return inUse && isRefusal(error, inUse) ? props.texts.remove.inUse : undefined;
}
</script>

<template>
  <div
    v-if="isOpen"
    ref="panel"
    role="group"
    :aria-label="texts.edit.title(entry.name)"
    class="max-w-lg rounded-md border p-3"
  >
    <CatalogForm
      :catalog="catalog"
      :entry="entry"
      :texts="texts"
      :explain="explain"
      @saved="emit('saved', $event)"
      @gone="emit('gone')"
      @close="close"
    >
      <template #fields="slot"><slot name="fields" v-bind="slot" /></template>
    </CatalogForm>
  </div>
  <div v-else class="flex flex-wrap items-start gap-2">
    <button
      ref="trigger"
      type="button"
      :aria-label="`${texts.edit.open}: ${entry.name}`"
      :class="buttonVariants({ variant: 'outline', size: 'sm', class: 'touch-target' })"
      @click="open"
    >
      {{ texts.edit.open }}
    </button>
    <RowAction
      v-if="catalog.remove"
      :label="texts.remove.submit"
      :subject="entry.name"
      :question="texts.remove.question(entry.name)"
      :run="remove"
      :explain="explainRemoval"
    />
  </div>
</template>

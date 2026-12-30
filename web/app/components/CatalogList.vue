<script setup lang="ts" generic="Entry extends CatalogEntry, Content extends CatalogContent">
import type { CatalogTexts } from "~/messages/catalogs";

/**
 * The entries of a catalog for those who manage them: each can be edited, deleted and, when the catalog
 * has an order of its own, moved. The slots replace what shows and what edits an entry.
 */
const props = defineProps<{
  catalog: EditableCatalog<Entry, Content>;
  texts: CatalogTexts;
  /** Explains what only this catalog refuses when an entry is changed. */
  explain?: (error: unknown) => string | undefined;
}>();
defineSlots<{
  label?(props: { entry: Entry }): unknown;
  fields?(props: CatalogFieldsSlot<Content>): unknown;
}>();

const { describeApiError } = useApiErrorMessages();
const { arranged, isEdited, isSaved, move, save, discard } = useCatalogOrder(props.catalog);
const { isSubmitting, error, submit } = useFormSubmission(save);
reportUnsavedEdits(isEdited);

/** What happened to an entry last, which is read out. */
const outcome = shallowRef<{ kind: "saved" | "removed" | "gone"; name: string }>();
const notice = computed(() => {
  if (!outcome.value) return "";
  const { kind, name } = outcome.value;
  return kind === "saved" ? props.texts.edit.saved(name) : props.texts.remove[kind](name);
});

const items = computed(() =>
  arranged.value.map((entry) => ({ id: entry.id, label: entry.name, entry })),
);
const problem = computed(() => {
  if (!error.value) return undefined;
  return isRefusal(error.value, props.catalog.refusals.changed)
    ? props.texts.list.changedMeanwhile
    : describeApiError(error.value);
});

function handleSaved(name: string): void {
  outcome.value = { kind: "saved", name };
}

function handleDeletion(kind: "removed" | "gone", { name }: Entry): void {
  outcome.value = { kind, name };
}

function handleDiscard(): void {
  discard();
  error.value = undefined;
}
</script>

<template>
  <div class="space-y-4">
    <p role="status" :class="notice ? 'text-sm wrap-anywhere' : 'sr-only'">{{ notice }}</p>
    <ArrangeableList
      :title="texts.list.order"
      :items="items"
      :empty="texts.list.empty"
      :is-fixed="!catalog.arrange"
      @move="move"
    >
      <template #label="{ item }">
        <slot name="label" :entry="item.entry">
          <CatalogLabel :entry="catalog.readContent(item.entry)" :icon-kind="catalog.iconKind" />
        </slot>
      </template>
      <template #below="{ item }">
        <CatalogActions
          class="mt-1 ml-5"
          :catalog="catalog"
          :entry="item.entry"
          :texts="texts"
          :explain="explain"
          @saved="handleSaved"
          @removed="handleDeletion('removed', item.entry)"
          @gone="handleDeletion('gone', item.entry)"
        >
          <template #fields="slot"><slot name="fields" v-bind="slot" /></template>
        </CatalogActions>
      </template>
    </ArrangeableList>

    <OrderControls
      v-if="catalog.arrange && items.length > 1"
      :is-edited="isEdited"
      :is-saved="isSaved"
      :is-submitting="isSubmitting"
      :problem="problem"
      @submit="submit"
      @discard="handleDiscard"
    />
  </div>
</template>

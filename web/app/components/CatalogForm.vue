<script setup lang="ts" generic="Entry extends CatalogEntry, Content extends CatalogContent">
import { CircleAlert } from "@lucide/vue";

import { accessManagementMessages } from "~/messages/accessManagement";
import type { CatalogTexts } from "~/messages/catalogs";

/**
 * Changes a catalog entry. The API refuses an edit that started before somebody else's change. The form
 * then shows the current entry with the edit on top, like `<WorkflowStatusForm>`. The slot takes other
 * fields.
 */
const props = defineProps<{
  catalog: EditableCatalog<Entry, Content>;
  entry: Entry;
  texts: CatalogTexts;
  /** Explains what only this catalog refuses. */
  explain?: (error: unknown) => string | undefined;
}>();
const emit = defineEmits<{
  saved: [name: string];
  /** The entry was deleted meanwhile. */
  gone: [];
  /** The user is done with the form. */
  close: [];
}>();
defineSlots<{ fields?(props: CatalogFieldsSlot<Content>): unknown }>();

const common = useMessages(accessManagementMessages);
const { entries, reload, show, load, refusals } = props.catalog;

const { content, isEdited, contested, isContested, save } = useRebasedEdit<Content>(
  () => props.catalog.readContent(props.entry),
  props.catalog.rebase,
);
reportUnsavedEdits(isEdited);

/** Sends the edits. Ends once the property of the form has the state after that, also after a refusal. */
async function send(edits: Partial<Content>): Promise<void> {
  try {
    const saved = await props.catalog.change(props.entry, edits);
    const current = entries.value ?? [];
    await show(current.map((entry) => (entry.id === saved.id ? saved : entry)));
  } catch (failure) {
    if (isRefusal(failure, refusals.changed)) await show(await load());
    throw failure;
  } finally {
    await nextTick();
  }
}

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (!isEdited.value) return;
  try {
    await save(send);
  } catch (failure) {
    if (!isRefusal(failure, "NOT_FOUND")) throw failure;
    // The form is gone after the reload, and then says nothing any more.
    emit("gone");
    await reload();
    return;
  }
  emit("saved", props.entry.name);
  // The user may have gone on while the request was on its way.
  if (!isEdited.value) emit("close");
});
const { fields: errors, problem: refusal } = useCatalogErrors(error, {
  refusals,
  readTexts: () => props.texts,
  explain: props.explain,
});
const problem = computed(
  () => refusal.value ?? (isContested.value ? props.texts.edit.changedMeanwhile : undefined),
);

function change(edits: Partial<Content> | Partial<CatalogContent>): void {
  content.value = { ...content.value, ...edits };
}
</script>

<template>
  <!-- The API validates the fields, so the browser's own messages are turned off. -->
  <form class="space-y-5" novalidate @submit.prevent="submit">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <slot
      name="fields"
      :content="content"
      :errors="errors"
      :refusal="error"
      :stored="contested"
      :change="change"
    >
      <CatalogFields
        :content="content"
        :texts="texts"
        :errors="errors"
        :stored="contested"
        :icon-kind="catalog.iconKind"
        @change="change"
      />
    </slot>
    <div class="flex flex-wrap gap-2">
      <Button
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting || !isEdited"
      >
        {{ isSubmitting ? texts.edit.submitting : texts.edit.submit }}
      </Button>
      <Button type="button" variant="outline" class="touch-target" @click="emit('close')">
        {{ common.cancel }}
      </Button>
    </div>
  </form>
</template>

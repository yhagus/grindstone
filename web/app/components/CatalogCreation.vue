<script setup lang="ts" generic="Entry extends CatalogEntry, Content extends CatalogContent">
import { CircleAlert } from "@lucide/vue";

import type { CatalogTexts } from "~/messages/catalogs";

/** Adds an entry to a catalog, as long as there is room for one. The slot takes other fields. */
const props = defineProps<{
  catalog: Catalog<Entry, Content>;
  texts: CatalogTexts;
  /** Explains what only this catalog refuses. */
  explain?: (error: unknown) => string | undefined;
}>();
defineSlots<{ fields?(props: CatalogFieldsSlot<Content>): unknown }>();

const { entries, blank, most, reload, create, refusals } = props.catalog;

const content: Ref<Content> = shallowRef(blank);
reportUnsavedEdits(computed(() => !isSameContent(blank, content.value)));
/** The name of the entry that was created last. */
const createdName = ref<string>();
const isFull = computed(() => (entries.value?.length ?? 0) >= most);

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (isFull.value) return;
  createdName.value = undefined;
  const sent = content.value;
  try {
    const created = await create(sent);
    createdName.value = created.name;
  } catch (failure) {
    // The API reports a full catalog on the name too. The current list tells which it is.
    if (rejectedFields(failure).includes("name")) await reload();
    if (isFull.value) return;
    throw failure;
  }
  // The user may have typed on while the request was on its way.
  if (content.value === sent) content.value = blank;
  await reload();
});
const { fields: errors, problem } = useCatalogErrors(error, {
  refusals,
  readTexts: () => props.texts,
  explain: props.explain,
});

function change(edits: Partial<Content> | Partial<CatalogContent>): void {
  content.value = { ...content.value, ...edits };
}
</script>

<template>
  <!-- The API validates the fields, so the browser's own messages are turned off. -->
  <form class="max-w-lg space-y-5" novalidate @submit.prevent="submit">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <slot name="fields" :content="content" :errors="errors" :refusal="error" :change="change">
      <CatalogFields
        :content="content"
        :texts="texts"
        :errors="errors"
        :icon-kind="catalog.iconKind"
        @change="change"
      />
    </slot>
    <p v-if="isFull" role="status" class="text-sm">{{ texts.create.full(most) }}</p>
    <div class="flex flex-wrap items-center gap-3">
      <Button
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting || isFull"
      >
        {{ isSubmitting ? texts.create.submitting : texts.create.submit }}
      </Button>
      <p v-if="createdName" role="status" class="text-sm wrap-anywhere">
        {{ texts.create.created(createdName) }}
      </p>
    </div>
  </form>
</template>

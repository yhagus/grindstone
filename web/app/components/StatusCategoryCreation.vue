<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { statusCategoryMessages } from "~/messages/statusCategories";

/** Adds a status category to the workspace, as long as there is room for one. */
const props = defineProps<{ workspaceId: string }>();

const messages = useMessages(statusCategoryMessages);
const { categories, reload } = useStatusCategories(props.workspaceId);
const { createCategory } = useStatusCategoryRequests(props.workspaceId);

const EMPTY: StatusCategoryContent = { name: "", color: FIRST_COLOR, effect: "not_started" };
const content = shallowRef(EMPTY);
reportUnsavedEdits(computed(() => !isSameContent(EMPTY, content.value)));
/** The name of the category that was created last. */
const createdName = ref<string>();
const isFull = computed(() => (categories.value?.length ?? 0) >= MOST_STATUS_CATEGORIES);

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (isFull.value) return;
  createdName.value = undefined;
  const sent = content.value;
  try {
    const created = await createCategory(sent);
    createdName.value = created.name;
  } catch (failure) {
    // The API reports a full workspace on the name too. The current list tells which it is.
    if (rejectedFields(failure).includes("name")) await reload();
    if (isFull.value) return;
    throw failure;
  }
  // The user may have typed on while the request was on its way.
  if (content.value === sent) content.value = EMPTY;
  await reload();
});
const { name: nameError, color: colorError, problem } = useStatusCategoryErrors(error);
</script>

<template>
  <!-- The API validates the fields, so the browser's own messages are turned off. -->
  <form class="max-w-lg space-y-5" novalidate @submit.prevent="submit">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <StatusCategoryFields v-model="content" :name-error="nameError" :color-error="colorError" />
    <p v-if="isFull" role="status" class="text-sm">
      {{ messages.create.full(MOST_STATUS_CATEGORIES) }}
    </p>
    <div class="flex flex-wrap items-center gap-3">
      <Button
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting || isFull"
      >
        {{ isSubmitting ? messages.create.submitting : messages.create.submit }}
      </Button>
      <p v-if="createdName" role="status" class="text-sm wrap-anywhere">
        {{ messages.create.created(createdName) }}
      </p>
    </div>
  </form>
</template>

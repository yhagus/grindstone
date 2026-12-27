<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { accessManagementMessages } from "~/messages/accessManagement";
import { statusCategoryMessages } from "~/messages/statusCategories";

/**
 * Changes a status category. The API refuses an edit that started before somebody else's change. The
 * form then shows the current category with the edit on top, like `<WorkspaceRoleForm>`.
 */
const props = defineProps<{ workspaceId: string; category: StatusCategory }>();
const emit = defineEmits<{
  saved: [category: StatusCategory];
  /** The category was deleted meanwhile. */
  gone: [];
  /** The user is done with the form. */
  close: [];
}>();

const messages = useMessages(statusCategoryMessages);
const common = useMessages(accessManagementMessages);
const { categories, reload } = useStatusCategories(props.workspaceId);
const { loadCategories, changeCategory } = useStatusCategoryRequests(props.workspaceId);

/** The state that the edit started from, which can be older than `props.category`. */
const original = shallowRef(props.category);
const content = shallowRef(toContent(props.category));
/** Whether the edit now stands on somebody else's change that the user has not saved over yet. */
const hasConflict = ref(false);

const edits = computed(() => findCategoryEdits(original.value, content.value));
const isEdited = computed(() => Object.values(edits.value).some((edit) => edit !== undefined));
reportUnsavedEdits(isEdited);

// An edit in progress keeps its own start, so that the API can tell when it is out of date.
watch(
  () => props.category,
  (category) => {
    if (isEdited.value) return;
    original.value = category;
    content.value = toContent(category);
    hasConflict.value = false;
  },
);

function toContent({ name, color, effect }: StatusCategory): StatusCategoryContent {
  return { name, color, effect };
}

/** Shows `category`, with what the user changed since `before` on top. */
function continueFrom(category: StatusCategory, before: StatusCategoryContent): void {
  content.value = repeatCategoryEdits(before, content.value, category);
  original.value = category;
}

async function showCurrent(): Promise<void> {
  const current = await loadCategories();
  const category = current.find(({ id }) => id === original.value.id);
  if (category) continueFrom(category, original.value);
  hasConflict.value = true;
  categories.value = current;
}

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (!isEdited.value) return;
  const sent = content.value;
  try {
    const saved = await changeCategory(original.value, edits.value);
    // The user may have gone on while the request was on its way.
    continueFrom(saved, sent);
    hasConflict.value = false;
    emit("saved", saved);
    if (!isEdited.value) emit("close");
  } catch (failure) {
    if (isRefusal(failure, "NOT_FOUND")) {
      // The form is gone after the reload, and then says nothing any more.
      emit("gone");
      await reload();
      return;
    }
    if (isRefusal(failure, "STATUS_CATEGORY_CHANGED")) await showCurrent();
    throw failure;
  }
});
const { name: nameError, color: colorError, problem } = useStatusCategoryErrors(error);

/** What the API has now where the edit differs from it. */
const stored = computed<Partial<StatusCategoryContent>>(() => {
  if (!hasConflict.value) return {};
  return findCategoryEdits(content.value, original.value);
});
</script>

<template>
  <!-- The API validates the fields, so the browser's own messages are turned off. -->
  <form class="space-y-5" novalidate @submit.prevent="submit">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <StatusCategoryFields
      v-model="content"
      :name-error="nameError"
      :color-error="colorError"
      :stored="stored"
    />
    <div class="flex flex-wrap gap-2">
      <Button
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting || !isEdited"
      >
        {{ isSubmitting ? messages.edit.submitting : messages.edit.submit }}
      </Button>
      <Button type="button" variant="outline" class="touch-target" @click="emit('close')">
        {{ common.cancel }}
      </Button>
    </div>
  </form>
</template>

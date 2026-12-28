<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { moduleMessages } from "~/messages/modules";

/**
 * Changes a module. The API refuses an edit that started before somebody else's change. The form then shows
 * the current module with the edit on top.
 */
const props = defineProps<{
  workspaceId: string;
  module: Module;
  members: readonly WorkspaceMember[];
  change: (updatedAt: string, edits: Partial<ModuleContent>) => Promise<Module>;
  load: () => Promise<Module>;
  show: (current: Module) => Promise<void>;
}>();
const emit = defineEmits<{
  saved: [];
  /** The user is done with the form. */
  close: [];
}>();

const messages = useMessages(moduleMessages);
const { content, isEdited, contested, isContested, save } = useRebasedEdit(() =>
  readModuleContent(props.module),
);
reportUnsavedEdits(isEdited);

/** Ends once the property has the state after that, also after a refusal. */
async function send(edits: Partial<ModuleContent>): Promise<void> {
  try {
    await props.show(await props.change(props.module.updatedAt, edits));
  } catch (failure) {
    if (isRefusal(failure, "MODULE_CHANGED") || isRefusal(failure, "MODULE_ARCHIVED")) {
      await props.show(await props.load());
    }
    throw failure;
  } finally {
    await nextTick();
  }
}

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (!isEdited.value) return;
  await save(send);
  emit("saved");
  // The user may have gone on while the request was on its way.
  if (!isEdited.value) emit("close");
});
const { fields: errors, problem } = useModuleErrors(error);
const warning = computed(
  () => problem.value ?? (isContested.value ? messages.value.refused.changedMeanwhile : undefined),
);
</script>

<template>
  <!-- The API validates the fields, so the browser's own messages are turned off. -->
  <form class="space-y-5" novalidate @submit.prevent="submit">
    <ModuleFields
      :workspace-id="workspaceId"
      :content="content"
      :members="members"
      :known="module.members"
      :errors="errors"
      :refusal="error"
      :stored="contested"
      @change="content = { ...content, ...$event }"
    />
    <Alert v-if="warning" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ warning }}</AlertDescription>
    </Alert>
    <div class="flex flex-wrap gap-2">
      <Button
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting || !isEdited"
      >
        {{ isSubmitting ? messages.page.submitting : messages.page.submit }}
      </Button>
      <Button type="button" variant="outline" class="touch-target" @click="emit('close')">
        {{ messages.page.cancel }}
      </Button>
    </div>
  </form>
</template>

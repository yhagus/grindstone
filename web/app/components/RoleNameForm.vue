<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

/**
 * Asks for the name of a new role and opens that role, where its permissions are chosen. `create` sends
 * the name to the API. The slot follows the button.
 */
const props = defineProps<{
  workspace: { slug: string };
  label: string;
  hint?: string;
  suggestion?: string;
  submitLabel: string;
  submittingLabel: string;
  create: (name: string) => Promise<WorkspaceRole>;
}>();
defineSlots<{ default?(): unknown }>();

const openFromHere = useNavigationFromHere();
const name = ref(props.suggestion ?? "");

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const role = await props.create(name.value);
  await openFromHere(`/${props.workspace.slug}/roles/${role.id}`);
});
const { name: nameError, problem } = useWorkspaceRoleErrors(error);
</script>

<template>
  <!-- The API validates the field, so the browser's own messages are turned off. -->
  <form class="max-w-sm space-y-5" novalidate @submit.prevent="submit">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <TextField
      v-model="name"
      :label="label"
      name="role-name"
      autocomplete="off"
      :hint="hint"
      :error="nameError"
    />
    <div class="flex flex-wrap gap-2">
      <Button
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting"
      >
        {{ isSubmitting ? submittingLabel : submitLabel }}
      </Button>
      <slot />
    </div>
  </form>
</template>

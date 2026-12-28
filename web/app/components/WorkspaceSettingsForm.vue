<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import type { components } from "~/generated/api";
import { workspaceMessages } from "~/messages/workspaces";

type Workspace = components["schemas"]["v1WorkspaceView"];

/**
 * Changes the name and address of a workspace. The API asks for `workspace.update` and
 * refuses an edit that started before somebody else's change.
 */
const props = defineProps<{ workspace: Workspace }>();
/** The API reported a state of the workspace that the page may not show yet. */
const emit = defineEmits<{ changed: [workspace: Workspace] }>();

const { $api } = useNuxtApp();
const messages = useMessages(workspaceMessages);
const titleId = useId();

/** The state that the edit started from, which can be older than `props.workspace`. */
const original = shallowRef(props.workspace);
const name = ref(props.workspace.name);
const slug = ref(props.workspace.slug);
const isSaved = ref(false);

const isEdited = computed(
  () => name.value !== original.value.name || slug.value !== original.value.slug,
);

// The page loads the workspace again from time to time. An edit in progress keeps its own start, so
// that the API can tell when it is out of date.
watch(
  () => props.workspace,
  (workspace) => {
    if (isEdited.value || workspace.updatedAt === original.value.updatedAt) return;
    isSaved.value = false;
    startFrom(workspace);
  },
);

function startFrom(workspace: Workspace): void {
  original.value = workspace;
  name.value = workspace.name;
  slug.value = workspace.slug;
}

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  isSaved.value = false;
  const params = { path: { workspaceId: props.workspace.id } };
  const sent = { name: name.value, slug: slug.value };
  const body = { ...sent, updatedAt: original.value.updatedAt };
  try {
    const saved = await unwrap($api.PATCH("/api/v1/workspaces/{workspaceId}", { params, body }));
    original.value = saved;
    // The user may have typed on while the request was on its way.
    if (name.value === sent.name) name.value = saved.name;
    if (slug.value === sent.slug) slug.value = saved.slug;
    isSaved.value = true;
    emit("changed", saved);
  } catch (failure) {
    if (!isRefusal(failure, "WORKSPACE_CHANGED")) throw failure;
    const current = await unwrap($api.GET("/api/v1/workspaces/{workspaceId}", { params }));
    startFrom(current);
    emit("changed", current);
    throw failure;
  }
});
const { name: nameError, address: addressError, problem } = useWorkspaceFormErrors(error);
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <div class="space-y-1">
      <h2 :id="titleId" class="text-xl font-semibold">{{ messages.settings.formTitle }}</h2>
      <p class="text-sm text-muted-foreground">{{ messages.settings.detail }}</p>
    </div>

    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>

    <!-- The API validates the fields, so the browser's own messages are turned off. -->
    <form class="max-w-sm space-y-5" novalidate @submit.prevent="submit">
      <WorkspaceFields
        v-model:name="name"
        v-model:slug="slug"
        :name-error="nameError"
        :address-error="addressError"
      />
      <Button
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting"
      >
        {{ isSubmitting ? messages.settings.submitting : messages.settings.submit }}
      </Button>
      <p v-if="isSaved" role="status" class="text-sm text-success">{{ messages.settings.saved }}</p>
    </form>
  </section>
</template>

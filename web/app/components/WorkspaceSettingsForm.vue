<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import type { components } from "~/generated/api";
import { workspaceMessages } from "~/messages/workspaces";

type Workspace = components["schemas"]["v1WorkspaceView"];

/** Changes the name and address of a workspace. The API permits it to the owner only. */
const props = defineProps<{ workspace: Workspace }>();
const emit = defineEmits<{ saved: [workspace: Workspace] }>();

const { $api } = useNuxtApp();
const messages = useMessages(workspaceMessages);
const titleId = useId();

const name = ref(props.workspace.name);
const slug = ref(props.workspace.slug);
const isSaved = ref(false);

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  isSaved.value = false;
  const request = $api.PATCH("/api/v1/workspaces/{workspaceId}", {
    params: { path: { workspaceId: props.workspace.id } },
    body: { name: name.value, slug: slug.value },
  });
  const workspace = await unwrap(request);

  name.value = workspace.name;
  slug.value = workspace.slug;
  isSaved.value = true;
  emit("saved", workspace);
});
const { name: nameError, address: addressError, problem } = useWorkspaceFormErrors(error);
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <div class="space-y-1">
      <h2 :id="titleId" class="text-xl font-semibold">{{ messages.settings.title }}</h2>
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
      <Button type="submit" class="aria-disabled:opacity-50" :aria-disabled="isSubmitting">
        {{ isSubmitting ? messages.settings.submitting : messages.settings.submit }}
      </Button>
      <p v-if="isSaved" role="status" class="text-sm">{{ messages.settings.saved }}</p>
    </form>
  </section>
</template>

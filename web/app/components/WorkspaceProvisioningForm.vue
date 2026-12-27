<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import type { components } from "~/generated/api";
import { apiErrorMessages } from "~/messages/apiErrors";
import { workspaceMessages } from "~/messages/workspaces";

/** Creates a workspace for a Staff user in the name of an Administrator, who gets no access to it. */
const emit = defineEmits<{ created: [] }>();

const { $api } = useNuxtApp();
const messages = useMessages(workspaceMessages);
const apiErrors = useMessages(apiErrorMessages);
const titleId = useId();
const formId = useId();

const name = ref("");
const slug = ref("");
const owner = shallowRef<components["schemas"]["v1UserView"]>();
/** Whether the Administrator types the address of the owner instead of searching for the user. */
const isSearchForbidden = ref(false);
const typedEmail = ref("");
const form = useTemplateRef("form");
const created = shallowRef<{ name: string; ownerEmail: string }>();

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  created.value = undefined;
  const ownerEmail = isSearchForbidden.value ? typedEmail.value.trim() : owner.value?.email;
  const body = { name: name.value, slug: slug.value, ownerEmail };
  const workspace = await unwrap($api.POST("/api/v1/workspaces", { body }));

  // The API requires an owner here, so the address is never missing.
  created.value = { name: workspace.name, ownerEmail: ownerEmail ?? "" };
  name.value = "";
  slug.value = "";
  owner.value = undefined;
  typedEmail.value = "";
  emit("created");
});
const errors = useWorkspaceFormErrors(error, () =>
  isSearchForbidden.value ? apiErrors.value.invalidEmail : messages.value.owner.required,
);
const { name: nameError, address: addressError, owner: ownerError, problem } = errors;

async function handleSearchForbidden(): Promise<void> {
  isSearchForbidden.value = true;
  // The search field had the focus and is gone.
  await nextTick();
  form.value?.querySelector<HTMLElement>("[name='ownerEmail']")?.focus();
}
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-5">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.administration.createTitle }}</h2>

    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <p v-if="created" role="status" class="wrap-anywhere">
      {{ messages.create.createdFor(created.name, created.ownerEmail) }}
    </p>

    <!-- The API validates the fields, so the browser's own messages are turned off. -->
    <form :id="formId" ref="form" class="max-w-sm space-y-5" novalidate @submit.prevent="submit">
      <WorkspaceFields
        v-model:name="name"
        v-model:slug="slug"
        :name-error="nameError"
        :address-error="addressError"
      />
      <TextField
        v-if="isSearchForbidden"
        v-model="typedEmail"
        type="email"
        :label="messages.owner.email"
        name="ownerEmail"
        autocomplete="off"
        :hint="messages.owner.searchForbidden"
        :error="ownerError"
      />
    </form>
    <WorkspaceOwnerPicker
      v-if="!isSearchForbidden"
      v-model="owner"
      :error="ownerError"
      @search-forbidden="handleSearchForbidden"
    />
    <Button
      type="submit"
      :form="formId"
      class="aria-disabled:opacity-50"
      :aria-disabled="isSubmitting"
    >
      {{ isSubmitting ? messages.create.submitting : messages.create.submit }}
    </Button>
  </section>
</template>

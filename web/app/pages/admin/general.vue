<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { generalSettingsMessages } from "~/messages/generalSettings";

definePageMeta({ layout: "administrator", dashboard: "administrator" });

const messages = useMessages(generalSettingsMessages);
useHead({ title: () => messages.value.title });
const { $api } = useNuxtApp();
const profile = useLoadedProfile();
const canChange = computed(() => profile.value?.permissions.includes("settings:update"));
const { describeApiError } = useApiErrorMessages();
const {
  data: settings,
  error: failure,
  refresh,
} = useAsyncData("general-settings", () => unwrap($api.GET("/api/v1/settings/general")));
const saved = ref(false);
const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (!settings.value || !canChange.value) return;
  saved.value = false;
  settings.value = await unwrap($api.PUT("/api/v1/settings/general", { body: settings.value }));
  saved.value = true;
});
</script>

<template>
  <div class="space-y-8">
    <PageHeading :title="messages.title" :detail="messages.detail" />
    <LoadFailure v-if="failure" :error="failure.cause" @retry="refresh()" />
    <form
      v-else-if="settings"
      class="max-w-2xl space-y-6"
      @input="saved = false"
      @submit.prevent="submit"
    >
      <fieldset :disabled="!canChange || isSubmitting" class="space-y-3">
        <legend class="text-base font-semibold">{{ messages.channels }}</legend>
        <p class="text-sm text-muted-foreground">{{ messages.hint }}</p>
        <label class="flex min-h-8 items-center gap-3 text-sm font-medium">
          <input
            v-model="settings.emailNotifications"
            type="checkbox"
            class="size-4 accent-primary"
          />
          {{ messages.email }}
        </label>
        <label class="flex min-h-8 items-center gap-3 text-sm font-medium">
          <input
            v-model="settings.pushNotifications"
            type="checkbox"
            class="size-4 accent-primary"
          />
          {{ messages.push }}
        </label>
      </fieldset>
      <hr />
      <fieldset :disabled="!canChange || isSubmitting" class="space-y-3">
        <legend class="text-base font-semibold">{{ messages.workspace }}</legend>
        <p class="text-sm text-muted-foreground">{{ messages.retention }}</p>
        <div class="grid gap-4 sm:grid-cols-2">
          <label class="grid gap-2 text-sm font-medium"
            ><span>{{ messages.trash }}</span>
            <Input v-model="settings.trashDays" type="number" min="1" max="3650" required />
          </label>
          <label class="grid gap-2 text-sm font-medium"
            ><span>{{ messages.versions }}</span>
            <Input v-model="settings.versionDays" type="number" min="1" max="3650" required />
          </label>
        </div>
      </fieldset>
      <Alert v-if="error" variant="destructive">
        <CircleAlert aria-hidden="true" /><AlertDescription>{{
          describeApiError(error)
        }}</AlertDescription>
      </Alert>
      <div v-if="canChange" class="flex flex-wrap items-center gap-4">
        <Button type="submit" class="touch-target" :disabled="isSubmitting">{{
          isSubmitting ? messages.saving : messages.save
        }}</Button>
        <ActionFeedback :success="saved ? messages.saved : undefined" />
      </div>
    </form>
    <p v-else role="status" class="text-muted-foreground">{{ messages.loading }}</p>
  </div>
</template>

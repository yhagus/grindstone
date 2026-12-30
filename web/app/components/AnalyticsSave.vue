<script setup lang="ts">
import { analyticsMessages } from "~/messages/analytics";

const props = defineProps<{
  workspaceId: string;
  query: AnalyticsQuery;
  presentation: ReportPresentation;
}>();
const messages = useMessages(analyticsMessages);
const { describeApiError } = useApiErrorMessages();
const { save } = useSavedReports(props.workspaceId);
const name = ref("");
const saving = ref(false);
const saved = ref("");
const problem = shallowRef<unknown>();

async function submit(): Promise<void> {
  if (saving.value || !name.value.trim()) return;
  problem.value = undefined;
  saving.value = true;
  const title = name.value.trim();
  try {
    await save({
      name: title,
      presentation: props.presentation,
      query: { ...props.query, timeZone: readDeviceTimeZone() },
    });
    saved.value = title;
    name.value = "";
  } catch (error) {
    problem.value = error;
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <form class="flex flex-wrap items-end gap-2" @submit.prevent="submit">
    <TextField
      v-model="name"
      maxlength="100"
      required
      :label="messages.name"
      class="w-full sm:w-56"
      :disabled="saving"
    />
    <Button type="submit" class="touch-target" :disabled="saving || !name.trim()">{{
      messages.save
    }}</Button>
    <p v-if="problem" role="alert" class="text-sm text-destructive">
      {{ describeApiError(problem) }}
    </p>
    <p v-else-if="saved && !name" role="status" class="text-sm text-muted-foreground">
      {{ messages.saved(saved) }}
    </p>
  </form>
</template>

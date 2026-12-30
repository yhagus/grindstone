<script setup lang="ts">
import { analyticsMessages } from "~/messages/analytics";

const props = defineProps<{ workspaceId: string }>();
const reportId = defineModel<string>({ required: true });
const messages = useMessages(analyticsMessages);
const { reports, failure, reload, remove } = useSavedReports(props.workspaceId);
const { describeApiError } = useApiErrorMessages();
const options = computed(() =>
  Object.fromEntries([
    ["", messages.value.newReport],
    ...(reports.value ?? []).map(({ id, name }) => [id, name]),
  ]),
);
const confirming = ref(false);
const removing = ref(false);
const problem = shallowRef<unknown>();
watch(reportId, () => {
  confirming.value = false;
  problem.value = undefined;
});
useLiveReload(props.workspaceId, reload, { isReadAtStart: true, isReadOnReturn: true });

async function discard(): Promise<void> {
  const id = reportId.value;
  removing.value = true;
  try {
    await remove(id);
    if (reportId.value === id) reportId.value = "";
  } catch (error) {
    problem.value = error;
  } finally {
    removing.value = false;
  }
}
</script>
<template>
  <LoadFailure v-if="failure" :error="failure" @retry="reload" />
  <div v-else class="flex flex-wrap items-end gap-2">
    <SelectField
      v-model="reportId"
      class="w-full min-w-0 sm:w-64"
      :name="messages.savedReports"
      :options="options"
    />
    <template v-if="reportId">
      <template v-if="confirming">
        <Button
          type="button"
          variant="destructive"
          class="touch-target"
          :disabled="removing"
          @click="discard"
          >{{ messages.confirmRemove }}</Button
        >
        <Button
          type="button"
          variant="outline"
          class="touch-target"
          :disabled="removing"
          @click="confirming = false"
          >{{ messages.cancel }}</Button
        >
      </template>
      <Button
        v-else
        class="touch-target"
        type="button"
        variant="outline"
        @click="confirming = true"
        >{{ messages.remove }}</Button
      >
    </template>
    <p v-if="problem" role="alert" class="text-sm text-destructive">
      {{ describeApiError(problem) }}
    </p>
  </div>
</template>

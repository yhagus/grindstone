<script setup lang="ts">
import type { components } from "~/generated/api";
import { storageDiagnosticsMessages } from "~/messages/storageDiagnostics";

type Limits = components["schemas"]["GetDiagnosticsResponseStorageLimits"];
const props = defineProps<{ limits: Limits }>();
const emit = defineEmits<{ saved: [] }>();
const messages = useMessages(storageDiagnosticsMessages);
const text = computed(() => messages.value.controls);
const { $api } = useNuxtApp();
const { describeApiError } = useApiErrorMessages();
const id = useId();
const MB = 1_048_576;
const size = ref(props.limits.maxFileBytes / MB);
const quota = ref(props.limits.workspaceQuotaBytes / MB);
const types = ref(props.limits.allowedTypes.join(", "));
const saved = ref(false);
watch(
  () => props.limits,
  (next, previous) => {
    if (next.maxFileBytes !== previous.maxFileBytes) size.value = next.maxFileBytes / MB;
    if (next.workspaceQuotaBytes !== previous.workspaceQuotaBytes)
      quota.value = next.workspaceQuotaBytes / MB;
    if (next.allowedTypes.join(",") !== previous.allowedTypes.join(","))
      types.value = next.allowedTypes.join(", ");
  },
);

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  saved.value = false;
  await unwrap(
    $api.PUT("/api/v1/storage/policy", {
      body: {
        maxFileMb: Number(size.value),
        workspaceQuotaMb: Number(quota.value),
        allowedTypes: types.value.split(",").map((type) => type.trim().toLowerCase()),
      },
    }),
  );
  saved.value = true;
  emit("saved");
});
</script>

<template>
  <form class="space-y-3 text-sm" @submit.prevent="submit" @input="saved = false">
    <h3 class="font-semibold">{{ text.policy }}</h3>
    <p class="text-muted-foreground">{{ text.applies }}</p>
    <fieldset :disabled="isSubmitting" class="grid gap-3 sm:grid-cols-2">
      <div class="space-y-1">
        <Label :for="id + '-size'">{{ text.size }}</Label>
        <Input :id="id + '-size'" v-model="size" type="number" min="1" max="5000" required />
      </div>
      <div class="space-y-1">
        <Label :for="id + '-quota'">{{ text.quota }}</Label>
        <Input
          :id="id + '-quota'"
          v-model="quota"
          type="number"
          min="1"
          max="1000000000"
          required
        />
      </div>
      <div class="space-y-1 sm:col-span-2">
        <Label :for="id + '-types'">{{ text.types }}</Label>
        <Textarea
          :id="id + '-types'"
          v-model="types"
          class="max-h-32"
          required
          :aria-describedby="id + '-hint'"
        />
        <p :id="id + '-hint'" class="text-muted-foreground">{{ text.hint }}</p>
      </div>
    </fieldset>
    <div class="flex flex-wrap items-center gap-3">
      <Button class="touch-target" type="submit" :disabled="isSubmitting">{{ text.save }}</Button>
      <ActionFeedback
        :success="saved ? text.saved : undefined"
        :error="
          error
            ? isRefusal(error, 'VALIDATION_FAILED')
              ? text.invalid
              : describeApiError(error)
            : undefined
        "
      />
    </div>
  </form>
</template>

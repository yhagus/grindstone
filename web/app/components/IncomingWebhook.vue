<script setup lang="ts">
import { incomingMessages } from "~/messages/incoming";

const props = defineProps<{ workspaceId: string; rule: AutomationRule }>();
const emit = defineEmits<{ changed: [rule: AutomationRule] }>();
const messages = useMessages(incomingMessages);
const { $api } = useNuxtApp();
const { describeApiError } = useApiErrorMessages();
const path = "/api/v1/workspaces/{workspaceId}/automation-rules/{ruleId}/incoming";
const { workspaceId } = props;
const ruleId = props.rule.id;
const params = { path: { workspaceId, ruleId } };
const address = new URL(
  `${useRuntimeConfig().public.apiBaseUrl}/api/v1/workspaces/${workspaceId}/automation-rules/${ruleId}/incoming/events`,
  window.location.origin,
).href;
const key = ref("");
const secret = ref("");
const input = useTemplateRef("input");
const { submit, error, isSubmitting } = useFormSubmission(async () => {
  const item = await unwrap(
    $api.GET("/api/v1/workspaces/{workspaceId}/work-item-addresses/{key}", {
      params: { path: { workspaceId, key: key.value.trim() } },
    }),
  );
  const result = await unwrap($api.POST(path, { params, body: { itemId: item.id } }));
  secret.value = result.secret;
  emit("changed", { ...props.rule, incomingBound: true });
  await nextTick();
  input.value?.select();
});
async function revoke() {
  await unwrap($api.DELETE(path, { params }));
  secret.value = "";
  emit("changed", { ...props.rule, incomingBound: false });
}
</script>
<template>
  <section class="max-w-3xl space-y-3 border-t pt-4 text-sm">
    <h2 class="text-base font-semibold">{{ messages.title }}</h2>
    <p>{{ messages.detail }}</p>
    <p v-if="!rule.enabled" role="status">{{ messages.paused }}</p>
    <div v-if="secret" class="space-y-3">
      <p role="status">{{ messages.warning }}</p>
      <label class="grid gap-1"
        >{{ messages.secret }}
        <input
          ref="input"
          readonly
          autocomplete="off"
          spellcheck="false"
          :value="secret"
          class="touch-target rounded-md border border-input bg-background px-2 py-1 font-mono"
          @focus="input?.select()"
        />
      </label>
      <Button @click="secret = ''">{{ messages.save }}</Button>
    </div>
    <template v-else-if="rule.incomingBound">
      <p role="status">{{ messages.active }}</p>
      <RowAction
        :label="messages.revoke"
        :subject="rule.name"
        :question="messages.question"
        :run="revoke"
      />
    </template>
    <form v-else-if="rule.enabled" class="space-y-2" @submit.prevent="submit">
      <TextField
        v-model="key"
        :label="messages.key"
        placeholder="ATL-1"
        required
        autocomplete="off"
      />
      <p v-if="error" role="alert" class="text-destructive">{{ describeApiError(error) }}</p>
      <Button type="submit" :disabled="isSubmitting">{{ messages.issue }}</Button>
    </form>
    <template v-if="rule.incomingBound">
      <p>{{ messages.instructions }}</p>
      <code class="block wrap-anywhere">{{ address }}</code>
      <code class="block wrap-anywhere">{"eventId":"e6dd45eb-da68-4363-914e-7973e0193165"}</code>
    </template>
  </section>
</template>

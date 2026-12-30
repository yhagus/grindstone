<script setup lang="ts">
import { CircleCheck, CircleOff, CircleX, Clock } from "@lucide/vue";

import type { components } from "~/generated/api";
import { personalTokenMessages, serviceAccountMessages } from "~/messages/personalTokens";

const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  assignments?: components["schemas"]["ServiceAccountServiceIssueServiceAccountBody"]["assignments"];
}>();
const emit = defineEmits<{ issued: [] }>();
const serviceAccount = props.assignments !== undefined;
const incomplete = computed(
  () =>
    props.assignments !== undefined &&
    (!props.assignments.length || props.assignments.some((a) => !a.roleIds.length)),
);
const { $api } = useNuxtApp();
const messages = useMessages(serviceAccount ? serviceAccountMessages : personalTokenMessages);
const { formatDateTime } = useDates();
const { describeApiError } = useApiErrorMessages();
const route = useRoute();
useHead({ title: () => messages.value.title });
announceBreadcrumbs(() => [{ label: messages.value.title, path: route.path }]);

const workspaceId = props.workspace.id;
const personalPath = "/api/v1/workspaces/{workspaceId}/personal-tokens";
const servicePath = "/api/v1/workspaces/{workspaceId}/service-accounts";
const path = serviceAccount ? servicePath : personalPath;
const list = useTemplateRef("list");
const name = ref("");
const days = ref(30);
const actions = ref<string[]>([]);
// Keep the only copy outside the list cache and discard it when the page closes.
const secret = ref("");

function load(page: number) {
  return unwrap($api.GET(path, { params: { path: { workspaceId }, query: { page } } }));
}

const { submit, error, isSubmitting } = useFormSubmission(async () => {
  if (incomplete.value || !actions.value.length || !name.value.trim()) return;
  const expiresAt = new Date(Date.now() + days.value * 86400000).toISOString();
  const body = { name: name.value.trim(), expiresAt, actions: actions.value };
  const params = { path: { workspaceId } };
  const response = props.assignments
    ? await unwrap(
        $api.POST(servicePath, { params, body: { ...body, assignments: props.assignments } }),
      )
    : await unwrap($api.POST(personalPath, { params, body }));
  secret.value = response.secret;
  name.value = "";
  actions.value = [];
  emit("issued");
  await list.value?.showFirstPage();
});

async function revoke(id: string, reload: () => Promise<void>) {
  try {
    await unwrap($api.DELETE(`${path}/{id}`, { params: { path: { workspaceId, id } } }));
  } catch (failure) {
    if (!isRefusal(failure, "NOT_FOUND")) throw failure;
  }
  await reload();
}

function actionLabel(action: string): string {
  const labels: Record<string, string> = messages.value.choices;
  return labels[action] ?? action;
}
</script>

<template>
  <div class="max-w-3xl space-y-6 text-sm">
    <header class="space-y-1">
      <h1 class="text-base font-semibold">{{ messages.title }}</h1>
      <p class="text-muted-foreground">{{ messages.detail(workspace.name) }}</p>
      <p class="text-xs text-muted-foreground">
        {{ messages.workspaceId }} <code class="wrap-anywhere">{{ workspace.id }}</code>
      </p>
    </header>
    <OneTimeSecret
      v-if="secret"
      class="rounded-lg border p-4"
      :secret="secret"
      :warning="messages.warning"
      :label="messages.secret"
      :dismiss-label="messages.hide"
      @dismiss="secret = ''"
    />
    <form v-else class="space-y-4" @submit.prevent="submit">
      <div class="grid items-end gap-4 sm:grid-cols-[2fr_1fr]">
        <TextField
          v-model="name"
          :label="messages.name"
          required
          maxlength="100"
          autocomplete="off"
        />
        <label class="grid gap-2 font-medium"
          >{{ messages.duration }}
          <select
            v-model="days"
            class="h-7 touch-target rounded-md border border-input bg-background px-2 font-normal"
          >
            <option v-for="n in [7, 30, 90, 365]" :key="n" :value="n">
              {{ messages.days(n) }}
            </option>
          </select>
        </label>
      </div>
      <fieldset>
        <legend class="mb-1 font-medium">{{ messages.actions }}</legend>
        <div class="grid sm:grid-cols-2">
          <label
            v-for="(label, key) in messages.choices"
            :key="key"
            class="flex touch-target min-h-7 items-center gap-2"
          >
            <input v-model="actions" type="checkbox" :value="key" class="size-4 accent-primary" />{{
              label
            }}
          </label>
        </div>
      </fieldset>
      <slot />
      <p v-if="error" role="alert" class="text-destructive">{{ describeApiError(error) }}</p>
      <Button
        type="submit"
        :disabled="isSubmitting || incomplete || !actions.length || !name.trim()"
        >{{ messages.issue }}</Button
      >
    </form>
    <section class="space-y-2">
      <h2 class="font-semibold">{{ messages.list }}</h2>
      <PagedList
        ref="list"
        v-slot="{ item: token, reload }"
        :name="`${path}:${workspaceId}`"
        :load="load"
        :empty="messages.empty"
        refresh-on-return
      >
        <div class="flex flex-wrap items-start justify-between gap-2">
          <div class="min-w-0">
            <h3 class="font-medium wrap-anywhere">{{ token.name }}</h3>
            <code class="text-xs wrap-anywhere text-muted-foreground">{{ token.id }}</code>
          </div>
          <span
            v-if="token.revokedAt"
            class="inline-flex items-center gap-1 rounded-md bg-secondary px-2 py-1 text-xs font-medium"
          >
            <CircleOff aria-hidden="true" class="size-4" />
            {{ messages.revoked }}
          </span>
          <span
            v-else-if="Date.parse(token.expiresAt) <= Date.now()"
            class="inline-flex items-center gap-1 text-muted-foreground"
          >
            <Clock aria-hidden="true" class="size-4" />
            {{ messages.expired }}
          </span>
          <RowAction
            v-else-if="!secret"
            :label="messages.revoke"
            :subject="token.name"
            :question="messages.question(token.name)"
            :run="() => revoke(token.id, reload)"
          />
        </div>
        <p>{{ token.actions.map(actionLabel).join(" · ") }}</p>
        <dl class="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1">
          <dt class="text-muted-foreground">{{ messages.expires }}</dt>
          <dd>{{ formatDateTime(token.expiresAt) }}</dd>
          <dt class="text-muted-foreground">{{ messages.lastUsed }}</dt>
          <dd>{{ token.lastUsedAt ? formatDateTime(token.lastUsedAt) : messages.never }}</dd>
        </dl>
        <div v-if="token.activity.length" class="space-y-1">
          <h4 class="font-medium">{{ messages.activity }}</h4>
          <ul>
            <li
              v-for="event in token.activity"
              :key="event.occurredAt"
              class="flex flex-wrap gap-x-3 py-1"
            >
              <time class="text-muted-foreground" :datetime="event.occurredAt">{{
                formatDateTime(event.occurredAt)
              }}</time>
              <code class="wrap-anywhere">{{ event.operation.split("/").at(-1) }}</code>
              <span v-if="event.outcome === 'success'" class="inline-flex items-center gap-1">
                <CircleCheck aria-hidden="true" class="size-4" />
                {{ messages.success }}
              </span>
              <span v-else class="inline-flex items-center gap-1 text-destructive">
                <CircleX aria-hidden="true" class="size-4" />
                {{ messages.failure }}
              </span>
            </li>
          </ul>
        </div>
      </PagedList>
    </section>
  </div>
</template>

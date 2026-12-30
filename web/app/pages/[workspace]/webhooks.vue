<script setup lang="ts">
import { CircleCheck, CircleOff, Clock } from "@lucide/vue";

import type { components } from "~/generated/api";
import { webhookMessages } from "~/messages/webhooks";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();
const { can, isLoaded, failure, reload } = useWorkspacePermissions(() => props.workspace);
const messages = useMessages(webhookMessages);
const route = useRoute();
useHead({ title: () => messages.value.title });
announceBreadcrumbs(() => [{ label: messages.value.title, path: route.path }]);
const { formatDateTime } = useDates();
const { describeApiError } = useApiErrorMessages();
const { $api } = useNuxtApp();
const workspaceId = props.workspace.id;
const path = "/api/v1/workspaces/{workspaceId}/webhooks";
const { tree } = useWorkspaceTree();
const projects = computed(() => tree.value?.projects.filter((p) => !p.isPathOnly) ?? []);
const {
  choices: statuses,
  failure: statusFailure,
  reload: reloadStatuses,
} = useQueryFieldChoices(workspaceId, {}, STANDARD_QUERY_FIELDS[0]);
const list = useTemplateRef("list");
const history = useTemplateRef("history");
const secretInput = useTemplateRef("secretInput");
const url = ref("");
const projectId = ref("");
const statusId = ref("");
const groups = ref<string[]>([]);
const selected = ref("");
const secret = ref("");
const transitions = computed(() => groups.value.includes("transition"));

function load(page: number) {
  return unwrap($api.GET(path, { params: { path: { workspaceId }, query: { page } } }));
}
function events(page: number) {
  return unwrap(
    $api.GET(`${path}/{id}/events`, {
      params: { path: { workspaceId, id: selected.value }, query: { page } },
    }),
  );
}
function label(key: string) {
  const labels: Record<string, string> = { ...messages.value.choices, ...messages.value.states };
  return labels[key] ?? key;
}
async function reveal(value: string) {
  secret.value = value;
  await nextTick();
  secretInput.value?.select();
}
const { submit, isSubmitting, error } = useFormSubmission(async () => {
  const body = {
    url: url.value,
    groups: groups.value,
    projectId: projectId.value || undefined,
    statusId: (transitions.value && statusId.value) || undefined,
  };
  const result = await unwrap($api.POST(path, { params: { path: { workspaceId } }, body }));
  url.value = "";
  groups.value = [];
  projectId.value = "";
  statusId.value = "";
  selected.value = "";
  await reveal(result.secret);
  await list.value?.showFirstPage();
});
async function rotate(id: string) {
  const result = await unwrap(
    $api.POST(`${path}/{id}/rotate`, { params: { path: { workspaceId, id } } }),
  );
  await reveal(result.secret);
}
async function disable(id: string, refresh: () => Promise<void>) {
  await unwrap($api.DELETE(`${path}/{id}`, { params: { path: { workspaceId, id } } }));
  await refresh();
  await history.value?.showFirstPage();
}
async function redeliver(id: string, eventId: string, reloadEvents: () => Promise<void>) {
  await unwrap(
    $api.POST(`${path}/{id}/events/{eventId}/redeliver`, {
      params: { path: { workspaceId, id, eventId } },
    }),
  );
  await reloadEvents();
}
</script>

<template>
  <LoadFailure v-if="failure" :error="failure" @retry="reload" />
  <div v-else-if="can('workspace.update')" class="max-w-3xl space-y-6 text-sm">
    <PageHeading :title="messages.title" :detail="messages.detail" />
    <section v-if="secret" class="space-y-3 rounded-lg border p-4">
      <p role="status">{{ messages.warning }}</p>
      <label class="grid gap-1"
        >{{ messages.secret
        }}<input
          ref="secretInput"
          readonly
          autocomplete="off"
          spellcheck="false"
          :value="secret"
          class="touch-target rounded-md border border-input bg-background px-2 py-1 font-mono"
          @focus="secretInput?.select()"
      /></label>
      <Button @click="secret = ''">{{ messages.save }}</Button>
    </section>
    <form v-else class="space-y-4" @submit.prevent="submit">
      <TextField
        v-model="url"
        :label="messages.url"
        :hint="messages.hint"
        type="url"
        required
        autocomplete="off"
        maxlength="2048"
      />
      <fieldset>
        <legend class="mb-1 font-medium">{{ messages.groups }}</legend>
        <div class="grid sm:grid-cols-2">
          <label
            v-for="(name, key) in messages.choices"
            :key="key"
            class="flex touch-target min-h-7 items-center gap-2"
          >
            <input v-model="groups" type="checkbox" :value="key" class="size-4 accent-primary" />{{
              name
            }}</label
          >
        </div>
      </fieldset>
      <div class="grid gap-4 sm:grid-cols-2">
        <label class="grid gap-1"
          >{{ messages.project }}
          <select
            v-model="projectId"
            class="h-7 touch-target rounded-md border border-input bg-background px-2"
          >
            <option value="">{{ messages.all }}</option>
            <option v-for="p in projects" :key="p.id" :value="p.id">{{ p.name }}</option>
          </select></label
        >
        <label v-if="transitions" class="grid gap-1"
          >{{ messages.status }}
          <select
            v-model="statusId"
            class="h-7 touch-target rounded-md border border-input bg-background px-2"
          >
            <option value="">{{ messages.any }}</option>
            <option v-for="s in statuses" :key="s.value" :value="s.value">
              {{ s.place ? s.name + " · " + s.place : s.name }}
            </option>
          </select></label
        >
      </div>
      <LoadFailure
        v-if="transitions && statusFailure"
        :error="statusFailure"
        @retry="reloadStatuses"
      />
      <p v-if="error" role="alert" class="text-destructive">{{ describeApiError(error) }}</p>
      <Button type="submit" :disabled="isSubmitting || !groups.length || !url.trim()">{{
        messages.add
      }}</Button>
    </form>
    <section class="space-y-2">
      <h2 class="font-semibold">{{ messages.list }}</h2>
      <PagedList
        ref="list"
        v-slot="{ item: hook, reload: refresh }"
        :name="`${path}:${workspaceId}`"
        :load="load"
        :empty="messages.empty"
        refresh-on-return
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <h3 class="font-medium wrap-anywhere">{{ hook.origin }}</h3>
          <span class="inline-flex items-center gap-1 text-xs"
            ><component
              :is="hook.enabled ? CircleCheck : CircleOff"
              aria-hidden="true"
              class="size-4"
            />{{ hook.enabled ? messages.states.enabled : messages.states.disabled }}</span
          >
        </div>
        <code class="text-xs wrap-anywhere text-muted-foreground">{{ hook.id }}</code>
        <p>{{ hook.groups.map(label).join(" · ") }}</p>
        <p class="wrap-anywhere text-muted-foreground">
          {{ projects.find((p) => p.id === hook.projectId)?.name || hook.projectId || messages.all
          }}<template v-if="hook.statusId">
            ·
            {{ statuses?.find((s) => s.value === hook.statusId)?.name || hook.statusId }}</template
          >
        </p>
        <div class="flex flex-wrap gap-2">
          <Button
            variant="outline"
            size="sm"
            :aria-expanded="selected === hook.id"
            @click="selected = selected === hook.id ? '' : hook.id"
            >{{ messages.history }}</Button
          >
          <template v-if="hook.enabled && !secret">
            <RowAction
              v-if="hook.owned"
              :label="messages.rotate"
              :subject="hook.origin"
              :question="messages.rotateAsk"
              :run="() => rotate(hook.id)"
            />
            <RowAction
              :label="messages.disable"
              :subject="hook.origin"
              :question="messages.disableAsk"
              :run="() => disable(hook.id, refresh)"
            />
          </template>
        </div>
        <div v-if="selected === hook.id" class="mt-3 space-y-2 border-s ps-3">
          <div class="flex items-center justify-between">
            <h4 class="font-medium">{{ messages.history }}</h4>
            <Button size="sm" variant="outline" @click="history?.checkAgain()">{{
              messages.refresh
            }}</Button>
          </div>
          <PagedList
            ref="history"
            :key="selected"
            v-slot="{ item: event, reload: reloadEvents }"
            :name="`events:${selected}`"
            :load="events"
            :empty="messages.noEvents"
            refresh-on-return
          >
            <div class="flex flex-wrap items-center justify-between gap-1">
              <span>{{ label(event.group) }} · {{ event.action }}</span>
              <span class="inline-flex items-center gap-1"
                ><component
                  :is="
                    event.state === 'pending'
                      ? Clock
                      : event.state === 'delivered'
                        ? CircleCheck
                        : CircleOff
                  "
                  class="size-4"
                  aria-hidden="true"
                />{{ label(event.state) }}</span
              >
            </div>
            <p>{{ formatDateTime(event.createdAt) }}</p>
            <p class="text-xs wrap-anywhere text-muted-foreground">
              {{ messages.event }} <code>{{ event.id }}</code>
            </p>
            <p class="text-xs wrap-anywhere text-muted-foreground">
              {{ messages.resource }} <code>{{ event.resourceId }}</code>
            </p>
            <ol
              v-if="event.attempts.length"
              :aria-label="messages.attempts"
              class="my-2 divide-y rounded-md border px-3 text-xs"
            >
              <li
                v-for="(attempt, index) in event.attempts"
                :key="attempt.id"
                class="flex flex-wrap items-center gap-x-3 gap-y-1 py-2"
              >
                <span class="font-medium">#{{ index + 1 }}</span>
                <span>{{ attempt.manual ? messages.manual : messages.automatic }}</span>
                <time :datetime="attempt.startedAt" class="text-muted-foreground">{{
                  formatDateTime(attempt.startedAt)
                }}</time>
                <span class="inline-flex items-center gap-1">
                  <component
                    :is="
                      attempt.outcome === 'delivered'
                        ? CircleCheck
                        : attempt.outcome === 'sending'
                          ? Clock
                          : CircleOff
                    "
                    class="size-4"
                    aria-hidden="true"
                  />
                  {{ label(attempt.outcome) }}</span
                >
                <code v-if="attempt.statusCode">HTTP {{ attempt.statusCode }}</code>
              </li>
            </ol>
            <RowAction
              v-if="hook.enabled && event.state !== 'pending' && !secret"
              :label="messages.redeliver"
              :subject="event.id"
              :question="messages.redeliverAsk"
              :run="() => redeliver(hook.id, event.id, reloadEvents)"
            />
          </PagedList>
        </div>
      </PagedList>
    </section>
  </div>
  <p v-else-if="isLoaded" role="alert">{{ messages.denied }}</p>
</template>

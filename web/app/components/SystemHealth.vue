<script setup lang="ts">
import { ArrowRight, CircleAlert, CircleCheck, RefreshCw } from "@lucide/vue";

import { jobMessages } from "~/messages/jobs";
import { storageDiagnosticsMessages } from "~/messages/storageDiagnostics";
import { systemHealthMessages } from "~/messages/systemHealth";

defineProps<{ overview?: boolean }>();
const { $api } = useNuxtApp();
const profile = useLoadedProfile();
const messages = useMessages(systemHealthMessages);
const storage = useMessages(storageDiagnosticsMessages);
const jobs = useMessages(jobMessages);
const { formatSize } = useFileSizes();
const { formatDateTime } = useDates();
const canReadStorage = computed(() => profile.value?.permissions.includes("storage:read"));
const {
  data: health,
  error,
  status,
  refresh,
} = useAsyncData("system-health", async () => {
  const [system, store] = await Promise.all([
    unwrap($api.GET("/api/v1/system-health")),
    canReadStorage.value ? unwrap($api.GET("/api/v1/storage/diagnostics")) : undefined,
  ]);
  return { system, store };
});
useReadOnReturn(() => refresh(), 2);
const system = computed(() => health.value?.system);
const store = computed(() => (canReadStorage.value ? health.value?.store : undefined));
const dependencies = computed(() => {
  const result = [
    { name: "PostgreSQL", ready: system.value?.database },
    { name: "Redis", ready: system.value?.redis },
  ];
  if (canReadStorage.value) result.push({ name: "RustFS", ready: store.value?.status === "ready" });
  return result;
});
const activity = computed(() => {
  const value = system.value;
  if (value?.consumers == null) return messages.value.unknown;
  if (value.consumers === 0) return messages.value.missing;
  return value.pending || value.processing ? messages.value.busy : messages.value.idle;
});
const states = ["pending", "processing", "scheduled", "failed"] as const;
</script>

<template>
  <div class="space-y-3 text-sm">
    <div
      class="flex flex-wrap items-center justify-between gap-2"
      :class="{ 'max-sm:flex-col max-sm:items-start': overview }"
    >
      <h2 v-if="overview" class="text-base font-semibold">
        <NuxtLink
          to="/admin/health"
          class="inline-flex touch-target items-center gap-2 hover:underline"
          >{{ messages.title }}<ArrowRight aria-hidden="true" class="size-4"
        /></NuxtLink>
      </h2>
      <p v-if="system" class="text-muted-foreground">
        {{ storage.status.checked(formatDateTime(system.checkedAt)) }}
      </p>
      <p v-else-if="!error" role="status" class="text-muted-foreground">{{ messages.loading }}</p>
      <Button
        v-if="!overview"
        variant="outline"
        class="touch-target"
        :disabled="status === 'pending'"
        @click="refresh()"
        ><RefreshCw aria-hidden="true" />{{ storage.status.checkAgain }}</Button
      >
    </div>
    <LoadFailure v-if="error" :error="error.cause" @retry="refresh()" />
    <template v-else>
      <!-- Reserve the rows while the checks run so the profile stays in place. -->
      <dl :aria-busy="!system" class="grid gap-x-6 border-y sm:grid-cols-2">
        <div class="flex justify-between gap-3 py-2">
          <dt>{{ messages.version }}</dt>
          <dd class="font-mono">{{ system?.version ?? "…" }}</dd>
        </div>
        <div v-for="item in dependencies" :key="item.name" class="flex justify-between gap-3 py-2">
          <dt>{{ item.name }}</dt>
          <dd v-if="!system">…</dd>
          <dd
            v-else
            class="flex items-center gap-1 font-medium"
            :class="item.ready ? 'text-success' : 'text-destructive'"
          >
            <component
              :is="item.ready ? CircleCheck : CircleAlert"
              aria-hidden="true"
              class="size-4"
            />
            {{
              item.name === "RustFS" && store
                ? storage.status[store.status].label
                : item.ready
                  ? storage.status.ready.label
                  : messages.unavailable
            }}
          </dd>
        </div>
        <div v-if="canReadStorage" class="flex justify-between gap-3 py-2">
          <dt>{{ messages.files }}</dt>
          <dd>{{ store ? formatSize(store.usage.complete.bytes) : "…" }}</dd>
        </div>
        <div v-if="canReadStorage" class="flex justify-between gap-3 py-2">
          <dt>{{ messages.reserved }}</dt>
          <dd>{{ store ? formatSize(store.usage.pending.bytes) : "…" }}</dd>
        </div>
      </dl>
      <div class="flex flex-wrap items-center gap-x-5 gap-y-2">
        <h2 class="font-semibold">{{ messages.activity }}</h2>
        <span v-if="system">{{ messages.active }} · {{ system.consumers ?? "—" }}</span>
        <span
          v-if="system"
          role="status"
          class="flex items-center gap-1 font-medium"
          :class="system.consumers ? 'text-success' : 'text-destructive'"
        >
          <component
            :is="system.consumers ? CircleCheck : CircleAlert"
            class="size-4 shrink-0"
            aria-hidden="true"
          />{{ activity }}
        </span>
      </div>
      <dl
        v-if="system && !overview"
        class="grid grid-cols-2 gap-3 rounded-lg bg-muted p-3 sm:grid-cols-4"
      >
        <div v-for="state in states" :key="state">
          <dt class="text-muted-foreground">{{ jobs.states[state] }}</dt>
          <dd class="mt-1 text-base font-semibold tabular-nums">{{ system[state] }}</dd>
        </div>
      </dl>
    </template>
  </div>
</template>

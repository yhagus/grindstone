<script setup lang="ts">
import { storageDiagnosticsMessages } from "~/messages/storageDiagnostics";

definePageMeta({ layout: "administrator", dashboard: "administrator" });

const messages = useMessages(storageDiagnosticsMessages);
useHead({ title: () => messages.value.title });

const { $api } = useNuxtApp();
const { formatSize } = useFileSizes();
const limitsTitleId = useId();
const projectsTitleId = useId();
const profile = useLoadedProfile();
const canChange = computed(() => profile.value?.permissions.includes("settings:update"));

const {
  data: diagnostics,
  error,
  refresh,
} = useAsyncData("storage-diagnostics", requestDiagnostics);

const isChecking = ref(false);
/** Why the last check brought no answer, while the page still shows the one before it. */
const checkFailure = shallowRef<unknown>();

function requestDiagnostics() {
  return unwrap($api.GET("/api/v1/storage/diagnostics"));
}

/** Unlike `refresh`, this leaves the numbers on the page until there are new ones. */
async function checkAgain(): Promise<void> {
  if (isChecking.value) return;
  isChecking.value = true;
  checkFailure.value = undefined;
  try {
    diagnostics.value = await requestDiagnostics();
  } catch (failure) {
    // Without the permission, the user may no longer see the numbers either.
    if (isVerdict(failure)) await refresh();
    else checkFailure.value = failure;
  } finally {
    isChecking.value = false;
  }
}
</script>

<template>
  <div class="max-w-3xl space-y-10">
    <PageHeading :title="messages.title" :detail="messages.detail" />

    <LoadFailure v-if="error" :error="error.cause" @retry="refresh()" />
    <p v-else-if="!diagnostics" role="status" class="text-muted-foreground">
      {{ messages.loading }}
    </p>
    <template v-else>
      <StorageStatus
        :status="diagnostics.status"
        :checked-at="diagnostics.checkedAt"
        :is-checking="isChecking"
        :failure="checkFailure"
        @check="checkAgain"
      />
      <StorageUsage :usage="diagnostics.usage" />
      <StorageCleanup
        :usage="diagnostics.usage"
        :can-run="!!canChange && diagnostics.status === 'ready'"
      />
      <section v-if="diagnostics.limits" :aria-labelledby="limitsTitleId" class="space-y-4">
        <h2 :id="limitsTitleId" class="text-xl font-semibold">{{ messages.limits.title }}</h2>
        <dl class="divide-y border-y text-sm">
          <div class="grid grid-cols-2 gap-x-4 py-3 sm:grid-cols-[12rem_1fr]">
            <dt class="font-medium">{{ messages.limits.maxFile }}</dt>
            <dd class="tabular-nums">
              {{ formatSize(diagnostics.limits.maxFileBytes) }}
            </dd>
          </div>
          <div class="grid grid-cols-2 gap-x-4 py-3 sm:grid-cols-[12rem_1fr]">
            <dt class="font-medium">{{ messages.limits.workspaceQuota }}</dt>
            <dd class="tabular-nums">
              {{ formatSize(diagnostics.limits.workspaceQuotaBytes) }}
            </dd>
          </div>
        </dl>
        <StoragePolicy v-if="canChange" :limits="diagnostics.limits" @saved="checkAgain" />
        <p v-else class="text-sm wrap-anywhere">
          {{ messages.controls.types }} · {{ diagnostics.limits.allowedTypes.join(", ") }}
        </p>
      </section>
      <StorageWorkspaces
        :workspaces="diagnostics.workspaces"
        :quota-bytes="diagnostics.limits?.workspaceQuotaBytes"
      />
      <section :aria-labelledby="projectsTitleId" class="space-y-3 text-sm">
        <h2 :id="projectsTitleId" class="text-base font-semibold">
          {{ messages.controls.projects }}
        </h2>
        <p class="text-muted-foreground">
          {{ diagnostics.projects.length ? messages.controls.shared : messages.controls.empty }}
        </p>
        <ol v-if="diagnostics.projects.length" class="divide-y border-y">
          <li
            v-for="project in diagnostics.projects"
            :key="project.workspaceId + project.identifier"
            class="grid grid-cols-2 gap-2 py-2 sm:grid-cols-[1fr_8rem_10rem]"
          >
            <span class="col-span-2 wrap-anywhere sm:col-span-1">{{ project.workspaceName }}</span>
            <span class="font-medium wrap-anywhere">{{ project.identifier }}</span>
            <span class="tabular-nums">{{ formatSize(project.usedBytes) }}</span>
          </li>
        </ol>
      </section>
    </template>
  </div>
</template>

<script setup lang="ts">
import { storageDiagnosticsMessages } from "~/messages/storageDiagnostics";

definePageMeta({ layout: "administrator", dashboard: "administrator" });

const messages = useMessages(storageDiagnosticsMessages);
useHead({ title: () => messages.value.title });

const { $api } = useNuxtApp();
const { locale } = useLocale();
const limitsTitleId = useId();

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
      <section v-if="diagnostics.limits" :aria-labelledby="limitsTitleId" class="space-y-4">
        <h2 :id="limitsTitleId" class="text-xl font-semibold">{{ messages.limits.title }}</h2>
        <dl class="divide-y border-y text-sm">
          <div class="grid grid-cols-2 gap-x-4 py-3 sm:grid-cols-[12rem_1fr]">
            <dt class="font-medium">{{ messages.limits.maxFile }}</dt>
            <dd class="tabular-nums">
              {{ formatBytes(diagnostics.limits.maxFileBytes, locale) }}
            </dd>
          </div>
          <div class="grid grid-cols-2 gap-x-4 py-3 sm:grid-cols-[12rem_1fr]">
            <dt class="font-medium">{{ messages.limits.workspaceQuota }}</dt>
            <dd class="tabular-nums">
              {{ formatBytes(diagnostics.limits.workspaceQuotaBytes, locale) }}
            </dd>
          </div>
        </dl>
      </section>
      <StorageWorkspaces
        :workspaces="diagnostics.workspaces"
        :quota-bytes="diagnostics.limits?.workspaceQuotaBytes"
      />
    </template>
  </div>
</template>

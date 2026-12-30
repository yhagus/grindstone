<script setup lang="ts">
import { ChevronRight, Plus } from "@lucide/vue";

import { buttonVariants } from "~/components/ui/button";
import { reportingDashboardMessages } from "~/messages/reportingDashboards";

const props = defineProps<{ workspaceId: string; projects: Record<string, string> }>();
const messages = useMessages(reportingDashboardMessages);
const { $api } = useNuxtApp();
const { result, failure, reload } = useAnalyticsReading(
  props.workspaceId,
  () => props.workspaceId,
  () =>
    unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/reporting-dashboards", {
        params: { path: { workspaceId: props.workspaceId } },
      }),
    ),
);
</script>

<template>
  <div class="space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <p class="text-sm text-muted-foreground">{{ messages.intro }}</p>
      <NuxtLink
        :to="{ query: { dashboard: 'new' } }"
        :class="buttonVariants({ class: 'touch-target' })"
        ><Plus aria-hidden="true" />{{ messages.create }}</NuxtLink
      >
    </div>
    <LoadFailure v-if="failure" :error="failure" @retry="reload()" />
    <p v-else-if="!result" role="status" class="text-sm text-muted-foreground">
      {{ messages.loading }}
    </p>
    <p v-else-if="!result.dashboards.length" class="text-sm text-muted-foreground">
      {{ messages.empty }}
    </p>
    <ul v-else class="divide-y">
      <li v-for="dashboard in result.dashboards" :key="dashboard.id">
        <NuxtLink
          :to="{ query: { dashboard: dashboard.id } }"
          class="flex touch-target items-center gap-3 rounded-md px-2 py-3 hover:bg-muted"
        >
          <span class="flex min-w-0 flex-1 flex-wrap items-center justify-between gap-2">
            <span class="text-sm font-medium wrap-anywhere">{{ dashboard.name }}</span>
            <span class="text-xs wrap-anywhere text-muted-foreground"
              >{{ messages.scopes[dashboard.scope]
              }}<template v-if="dashboard.projectId && projects[dashboard.projectId]">
                · {{ projects[dashboard.projectId] }}</template
              ></span
            >
          </span>
          <ChevronRight class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
        </NuxtLink>
      </li>
    </ul>
  </div>
</template>

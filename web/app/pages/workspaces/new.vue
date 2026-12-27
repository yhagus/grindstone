<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { dashboardMessages } from "~/messages/dashboards";
import { workspaceMessages } from "~/messages/workspaces";

definePageMeta({ layout: "staff", dashboard: "staff" });

const messages = useMessages(workspaceMessages);
const dashboards = useMessages(dashboardMessages);
useHead({ title: () => messages.value.create.title });

const { data: profile, error, refresh } = useProfile();
const canCreate = computed(() => profile.value?.permissions.includes("workspaces:create"));
</script>

<template>
  <div class="space-y-8">
    <PageHeading :title="messages.create.title" :detail="messages.create.detail" />

    <LoadFailure v-if="error" :error="error.cause" @retry="refresh()" />
    <p v-else-if="!profile" role="status" class="text-muted-foreground">
      {{ dashboards.profile.loading }}
    </p>
    <StaffWorkspaceForm v-else-if="canCreate" :user-id="profile.id" />
    <Alert v-else variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ messages.create.notPermitted }}</AlertDescription>
    </Alert>
  </div>
</template>

<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import type { components } from "~/generated/api";
import { workspaceMemberMessages } from "~/messages/workspaceMembers";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const messages = useMessages(workspaceMemberMessages);
useHead({ title: () => props.workspace.name });

const { replaceWorkspace } = useWorkspaceAddress();
const { data: profile, error, refresh } = useProfile();

const isOwner = computed(() => profile.value?.id === props.workspace.ownerId);
</script>

<template>
  <div class="space-y-8">
    <div class="space-y-2">
      <h1 class="text-3xl font-semibold tracking-tight wrap-anywhere">{{ workspace.name }}</h1>
      <p class="wrap-anywhere text-muted-foreground">/{{ workspace.slug }}</p>
    </div>
    <NuxtLink :to="`/${workspace.slug}/members`" :class="buttonVariants({ variant: 'outline' })">
      {{ messages.title }}
    </NuxtLink>
    <OwnershipNotice :workspace-id="workspace.id" :is-owner="isOwner" />
    <LoadFailure v-if="error" :error="error.cause" @retry="refresh()" />
    <WorkspaceSettingsForm v-else-if="isOwner" :workspace="workspace" @changed="replaceWorkspace" />
  </div>
</template>

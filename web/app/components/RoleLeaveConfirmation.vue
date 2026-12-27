<script setup lang="ts">
import { useEventListener } from "@vueuse/core";
import type { RouteLocationNormalized } from "vue-router";

import { workspaceRoleMessages } from "~/messages/workspaceRoles";

/**
 * Asks before the user leaves a role whose edits are not saved, for another page and when the tab
 * closes. It asks nobody whom the session no longer lets see the page.
 */
const props = defineProps<{ isEdited: boolean }>();

const { isSignedIn, activeIdentity, isReloading } = useNuxtApp().$session;
const messages = useMessages(workspaceRoleMessages);
const isAsking = ref(false);
/** Continues or cancels the navigation that waits for the user. */
let answerPending: ((mayLeave: boolean) => void) | undefined;

function answer(mayLeave: boolean): void {
  isAsking.value = false;
  answerPending?.(mayLeave);
  answerPending = undefined;
}

function confirmLeaving(from: RouteLocationNormalized): boolean | Promise<boolean> {
  // The route guard closes the page then.
  const isIdentityChanged =
    activeIdentity.value !== undefined && activeIdentity.value !== from.meta.dashboard;
  if (!props.isEdited || !isSignedIn.value || isIdentityChanged) return true;

  // A second navigation takes the place of the one that waits.
  answer(false);
  isAsking.value = true;
  return new Promise((resolve) => {
    answerPending = resolve;
  });
}

onBeforeRouteLeave((_to, from) => confirmLeaving(from));
// The page also stays open when its workspace moves to another address, which loses nothing.
onBeforeRouteUpdate((to, from) => to.params.role === from.params.role || confirmLeaving(from));
// Without the form, there is nothing left to lose.
onBeforeUnmount(() => answer(true));

// A page that listens to this opens more slowly on Back, so it does so only while there are edits.
useEventListener(
  () => (props.isEdited ? window : undefined),
  "beforeunload",
  (event) => {
    if (!isReloading.value) event.preventDefault();
  },
);
</script>

<template>
  <Dialog :open="isAsking" @update:open="answer(false)">
    <DialogContent>
      <div class="space-y-2 pr-8">
        <DialogTitle>{{ messages.role.leave.question }}</DialogTitle>
        <DialogDescription>{{ messages.role.leave.detail }}</DialogDescription>
      </div>
      <div class="flex flex-wrap gap-2">
        <Button class="touch-target" @click="answer(false)">{{ messages.role.leave.stay }}</Button>
        <Button variant="outline" class="touch-target" @click="answer(true)">
          {{ messages.role.leave.submit }}
        </Button>
      </div>
    </DialogContent>
  </Dialog>
</template>

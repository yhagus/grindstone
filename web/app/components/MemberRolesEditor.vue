<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import type { components } from "~/generated/api";
import { workspaceMemberMessages } from "~/messages/workspaceMembers";

/** A button that opens the roles of one member for editing, in its place in the row. */
defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  user: { id: string; name: string; email: string };
  /** The roles of the member in the whole workspace. */
  held: { id: string; name: string }[];
  /** Loads `held` again. */
  reload: () => Promise<void>;
}>();
const emit = defineEmits<{ saved: [] }>();

const messages = useMessages(workspaceMemberMessages);
const trigger = useTemplateRef("trigger");
const panel = useTemplateRef("panel");
const isOpen = ref(false);

async function open(): Promise<void> {
  isOpen.value = true;
  await nextTick();
  panel.value?.focus();
}

async function close(): Promise<void> {
  isOpen.value = false;
  await nextTick();
  trigger.value?.focus();
}

function handleSaved(): void {
  isOpen.value = false;
  emit("saved");
}
</script>

<template>
  <div
    v-if="isOpen"
    ref="panel"
    role="group"
    tabindex="-1"
    :aria-label="messages.roles.title(user.email)"
    class="w-full rounded-md border p-3 outline-none"
    @keydown.esc="close"
  >
    <MemberRolesForm
      :workspace="workspace"
      :user="user"
      :held="held"
      :reload="reload"
      @saved="handleSaved"
      @cancelled="close"
    />
  </div>
  <button
    v-else
    ref="trigger"
    type="button"
    :aria-label="`${messages.roles.change}: ${user.email}`"
    :class="buttonVariants({ variant: 'outline', size: 'sm' })"
    @click="open"
  >
    {{ messages.roles.change }}
  </button>
</template>

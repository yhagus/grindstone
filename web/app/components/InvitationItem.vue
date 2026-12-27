<script setup lang="ts">
import type { components } from "~/generated/api";
import { invitationMessages } from "~/messages/invitations";

/**
 * One invitation in a list, to the installation or to a workspace, with the way to revoke it while it
 * is open. `question` asks for confirmation.
 */
const props = defineProps<{
  invitation: components["schemas"]["v1InvitationView" | "v1WorkspaceInvitationView"];
  question: string;
  revoke: () => Promise<void>;
  /** Loads the list again after a change. */
  reload: () => Promise<void>;
}>();
/** The invitation is no longer open, so its link is of no use. */
const emit = defineEmits<{ closed: [] }>();
/** More about the invitation. */
defineSlots<{ default?(): unknown }>();

const { locale } = useLocale();
const messages = useMessages(invitationMessages);

const summary = useTemplateRef("summary");
/** Whether somebody used or revoked the invitation before this page could revoke it. */
const wasClosedBefore = ref(false);

/** When the invitation stopped being open, or will. */
const timing = computed(() => {
  const { status, expiresAt, acceptedAt, revokedAt } = props.invitation;
  const { expiresAt: expires, expiredAt, happenedAt } = messages.value.list;
  if (status === "open") return expires(formatDate(expiresAt));
  if (status === "expired") return expiredAt(formatDate(expiresAt));

  const closedAt = status === "accepted" ? acceptedAt : revokedAt;
  return closedAt ? happenedAt(formatDate(closedAt)) : undefined;
});

function formatDate(date: string): string {
  return new Date(date).toLocaleString(locale.value, { dateStyle: "medium", timeStyle: "short" });
}

async function handleRevoke(): Promise<void> {
  try {
    await props.revoke();
  } catch (error) {
    if (!isRefusal(error, "NOT_FOUND")) throw error;
    wasClosedBefore.value = true;
  }
  emit("closed");
  await props.reload();
  // The button had the focus and is gone.
  await nextTick();
  summary.value?.focus();
}
</script>

<template>
  <div ref="summary" tabindex="-1" class="space-y-1 outline-none">
    <p class="font-medium wrap-anywhere">{{ invitation.email }}</p>
    <p class="text-sm text-muted-foreground">
      <span class="font-medium text-foreground">{{
        messages.list.statuses[invitation.status]
      }}</span>
      · {{ timing }}
    </p>
    <slot />
  </div>
  <RowAction
    v-if="invitation.status === 'open'"
    :label="messages.revoke.submit"
    :subject="invitation.email"
    :question="question"
    :run="handleRevoke"
  />
  <p v-if="wasClosedBefore" role="alert" class="text-sm text-destructive">
    {{ messages.revoke.noLongerOpen }}
  </p>
</template>

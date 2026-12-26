<script setup lang="ts">
import type { components } from "~/generated/api";
import { invitationMessages } from "~/messages/invitations";

/** One invitation in the list, with the way to revoke it while it is open. */
const props = defineProps<{ invitation: components["schemas"]["v1InvitationView"] }>();
/** The invitation is no longer open, so `invitation` is out of date. */
const emit = defineEmits<{ closed: [] }>();

const { $api } = useNuxtApp();
const { locale } = useLocale();
const messages = useMessages(invitationMessages);
const { describeApiError } = useApiErrorMessages();

const isConfirming = ref(false);
const questionId = useId();
const item = useTemplateRef("item");
const confirmation = useTemplateRef("confirmation");

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const path = { id: props.invitation.id };
  try {
    await unwrap($api.DELETE("/api/v1/invitations/{id}", { params: { path } }));
  } catch (failure) {
    if (isRefusal(failure, "NOT_FOUND")) emit("closed");
    throw failure;
  }
  emit("closed");
});

const problem = computed(() => {
  if (!error.value) return undefined;
  if (isRefusal(error.value, "NOT_FOUND")) return messages.value.revoke.noLongerOpen;
  return describeApiError(error.value);
});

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

async function handleStart(): Promise<void> {
  isConfirming.value = true;
  await nextTick();
  confirmation.value?.focus();
}

/** The control that had the focus is gone, so the item takes it. */
async function closeConfirmation(): Promise<void> {
  if (!isConfirming.value) return;
  isConfirming.value = false;
  await nextTick();
  item.value?.focus();
}

async function handleCancel(): Promise<void> {
  error.value = undefined;
  await closeConfirmation();
}

watch(() => props.invitation.status, closeConfirmation);
</script>

<template>
  <li ref="item" tabindex="-1" class="space-y-3 py-4 outline-none">
    <div class="flex flex-wrap items-center justify-between gap-x-6 gap-y-3">
      <div class="min-w-0 space-y-1">
        <p class="font-medium wrap-anywhere">{{ invitation.email }}</p>
        <p class="text-sm text-muted-foreground">
          <span class="font-medium text-foreground">{{
            messages.list.statuses[invitation.status]
          }}</span>
          · {{ timing }}
        </p>
      </div>
      <Button
        v-if="invitation.status === 'open' && !isConfirming"
        variant="outline"
        size="sm"
        :aria-label="messages.revoke.startFor(invitation.email)"
        @click="handleStart"
      >
        {{ messages.revoke.start }}
      </Button>
    </div>

    <form
      v-if="isConfirming"
      ref="confirmation"
      tabindex="-1"
      :aria-labelledby="questionId"
      class="space-y-3 outline-none"
      @submit.prevent="submit"
    >
      <p :id="questionId" class="text-sm wrap-anywhere">
        {{ messages.revoke.question(invitation.email) }}
      </p>
      <div class="flex flex-wrap gap-3">
        <Button
          type="submit"
          variant="destructive"
          size="sm"
          class="aria-disabled:opacity-50"
          :aria-disabled="isSubmitting"
        >
          {{ isSubmitting ? messages.revoke.submitting : messages.revoke.confirm }}
        </Button>
        <Button type="button" variant="outline" size="sm" @click="handleCancel">
          {{ messages.revoke.cancel }}
        </Button>
      </div>
    </form>
    <p v-if="problem" role="alert" class="text-sm text-destructive">{{ problem }}</p>
  </li>
</template>

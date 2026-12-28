<script setup lang="ts">
import { X } from "@lucide/vue";

import { commonMessages } from "~/messages/common";
import { reminderMessages } from "~/messages/reminders";

/** Says over the page when the reminder that the user just saved arrives. A clock change can have moved it. */
defineProps<{ reminder: Reminder | undefined; workspaceSlug: string }>();
const emit = defineEmits<{ dismiss: [] }>();

const common = useMessages(commonMessages);
const messages = useMessages(reminderMessages);
const { formatDateTime } = useDates();
</script>

<template>
  <!-- An open work item can cover the page. -->
  <Teleport v-if="reminder" to="#notices">
    <div role="status">
      <div
        class="flex items-center gap-3 rounded-2xl bg-success-subtle p-3 text-sm text-success shadow-menu"
      >
        <p class="min-w-0 flex-1 wrap-anywhere">
          {{ messages.saved(formatDateTime(reminder.remindAt)) }}
          <NuxtLink
            :to="{ path: `/${workspaceSlug}/inbox`, query: { view: 'reminders' } }"
            class="inline-flex touch-target items-center rounded-sm font-medium underline underline-offset-4"
            @click="emit('dismiss')"
          >
            {{ messages.showScheduled }}
          </NuxtLink>
        </p>
        <Button
          variant="ghost"
          size="icon-sm"
          class="touch-target"
          :aria-label="common.close"
          @click="emit('dismiss')"
        >
          <X aria-hidden="true" />
        </Button>
      </div>
    </div>
  </Teleport>
</template>

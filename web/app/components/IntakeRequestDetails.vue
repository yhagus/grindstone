<script setup lang="ts">
import { intakeMessages } from "~/messages/intake";

/**
 * Who made an intake request, when, and for what. With `isReview`, it also says that the user cannot open the
 * place to which the request leads.
 */
const props = defineProps<{
  workspaceSlug: string;
  request: IntakeRequest;
  isReview: boolean;
}>();

const messages = useMessages(intakeMessages);
const { formatDateTime } = useDates();

const destination = computed(() => {
  const { destination: list } = props.request;
  const { closedDestination, deletedDestination } = messages.value.request;
  if (!list) return props.isReview ? { text: closedDestination } : undefined;
  if (!list.id) return { text: deletedDestination(list.name) };
  return { text: list.name, path: `/${props.workspaceSlug}/lists/${list.id}` };
});
</script>

<template>
  <dl class="grid max-w-xl gap-x-6 gap-y-3 text-sm sm:grid-cols-[auto_1fr]">
    <dt class="text-muted-foreground max-sm:-mb-2">{{ messages.request.author }}</dt>
    <dd class="wrap-anywhere">{{ request.submittedBy?.name ?? messages.deletedPerson }}</dd>
    <template v-if="request.submittedAt">
      <dt class="text-muted-foreground max-sm:-mb-2">{{ messages.request.submittedAt }}</dt>
      <dd>
        <time :datetime="request.submittedAt">{{ formatDateTime(request.submittedAt) }}</time>
      </dd>
    </template>
    <dt class="text-muted-foreground max-sm:-mb-2">{{ messages.request.form }}</dt>
    <dd class="wrap-anywhere">{{ request.form.name }}</dd>
    <template v-if="destination">
      <dt class="text-muted-foreground max-sm:-mb-2">{{ messages.request.destination }}</dt>
      <dd class="wrap-anywhere">
        <NuxtLink
          v-if="destination.path"
          :to="destination.path"
          class="inline-flex touch-target items-center rounded-sm font-medium underline underline-offset-4"
        >
          {{ destination.text }}
        </NuxtLink>
        <template v-else>{{ destination.text }}</template>
      </dd>
    </template>
  </dl>
</template>

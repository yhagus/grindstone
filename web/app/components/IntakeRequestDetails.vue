<script setup lang="ts">
import { intakeMessages } from "~/messages/intake";
import { triageMessages } from "~/messages/triage";

/**
 * Who made an intake request, when, for what, and what became of it. With `isReview`, it also says that the
 * user cannot open the place to which the request leads, what it repeats or its work item.
 */
const props = defineProps<{
  workspaceSlug: string;
  request: IntakeRequest;
  isReview: boolean;
}>();

const messages = useMessages(intakeMessages);
const triageTexts = useMessages(triageMessages);
const { formatDateTime } = useDates();

const author = computed(() => {
  const { anonymous, deletedPerson } = messages.value;
  return props.request.isAnonymous
    ? anonymous
    : (props.request.submittedBy?.name ?? deletedPerson);
});
const destination = computed(() => {
  const { destination: list } = props.request;
  const { closedDestination, deletedDestination } = messages.value.request;
  if (!list) return props.isReview ? { text: closedDestination } : undefined;
  if (!list.id) return { text: deletedDestination(list.name) };
  return { text: list.name, path: `/${props.workspaceSlug}/lists/${list.id}` };
});

function linkItem(item: { key: string; title: string }): { text: string; path: string } {
  return { text: nameWorkItem(item), path: toWorkItemPath(props.workspaceSlug, item.key) };
}
/** What stands in the place of something that is gone or that the user may not see. Only reviewers hear of it. */
const closed = computed(() =>
  props.isReview ? { text: triageTexts.value.details.closed, path: undefined } : undefined,
);
const original = computed(() => {
  const { duplicateOf, status } = props.request;
  if (status.kind !== "duplicate") return undefined;
  if (duplicateOf?.item) return linkItem(duplicateOf.item);
  const { request } = duplicateOf ?? {};
  if (!request) return closed.value;
  return { text: request.title, path: toIntakeRequestPath(props.workspaceSlug, request) };
});
const workItem = computed(() => {
  const { workItem: item, status } = props.request;
  if (status.kind !== "accepted") return undefined;
  return item ? linkItem(item) : closed.value;
});

const rows = computed(() => {
  const { destination: intendedFor } = messages.value.request;
  const { duplicateOf, workItem: becameItem } = triageTexts.value.details;
  return [
    { label: intendedFor, value: destination.value },
    { label: duplicateOf, value: original.value },
    { label: becameItem, value: workItem.value },
  ].flatMap(({ label, value }) => (value ? { label, ...value } : []));
});
</script>

<template>
  <dl class="grid max-w-xl gap-x-6 gap-y-3 text-sm sm:grid-cols-[auto_1fr]">
    <dt class="text-muted-foreground max-sm:-mb-2">{{ messages.request.author }}</dt>
    <dd class="wrap-anywhere">{{ author }}</dd>
    <template v-if="request.submittedAt">
      <dt class="text-muted-foreground max-sm:-mb-2">{{ messages.request.submittedAt }}</dt>
      <dd>
        <time :datetime="request.submittedAt">{{ formatDateTime(request.submittedAt) }}</time>
      </dd>
    </template>
    <dt class="text-muted-foreground max-sm:-mb-2">{{ messages.request.form }}</dt>
    <dd class="wrap-anywhere">{{ request.form.name }}</dd>
    <template v-if="request.snoozedUntil">
      <dt class="text-muted-foreground max-sm:-mb-2">{{ triageTexts.details.snoozedUntil }}</dt>
      <dd>
        <time :datetime="request.snoozedUntil">{{ formatDateTime(request.snoozedUntil) }}</time>
      </dd>
    </template>
    <template v-for="{ label, text, path } in rows" :key="label">
      <dt class="text-muted-foreground max-sm:-mb-2">{{ label }}</dt>
      <dd class="wrap-anywhere">
        <NuxtLink
          v-if="path"
          :to="path"
          class="inline-flex touch-target items-center rounded-sm font-medium underline underline-offset-4"
        >
          {{ text }}
        </NuxtLink>
        <template v-else>{{ text }}</template>
      </dd>
    </template>
  </dl>
</template>

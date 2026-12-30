<script setup lang="ts">
import { intakeMessages } from "~/messages/intake";
import { triageMessages } from "~/messages/triage";

/** Pages of submitted intake requests. Another `load` starts at the first page again. */
const props = defineProps<{
  /** The key of the loaded data. */
  name: string;
  workspace: { id: string; slug: string };
  project: AddressedProject;
  load: (page: number) => Promise<IntakeRequestPage>;
  empty: string;
  /** Whether the author is named, which helps nobody in a list of their own requests. */
  hasAuthor?: boolean;
}>();

const messages = useMessages(intakeMessages);
const triageTexts = useMessages(triageMessages);
const { formatDateTime } = useDates();
const list = useTemplateRef("list");
useLiveReload(props.workspace.id, async () => list.value?.checkAgain());

const intakePath = computed(() => toIntakePath(props.workspace.slug, props.project));

function describe({
  form,
  submittedBy,
  isAnonymous,
  destination,
}: IntakeRequestSummary): string {
  const { anonymous, deletedPerson, queue } = messages.value;
  const author = isAnonymous ? anonymous : queue.by(submittedBy?.name ?? deletedPerson);
  const parts = [form.name, props.hasAuthor && author, destination?.name];
  return parts.filter(Boolean).join(" · ");
}
</script>

<template>
  <PagedList ref="list" :name="name" :load="load" :empty="empty" refresh-on-return>
    <template #summary="{ total }">
      <p v-if="total > 0" class="text-sm text-muted-foreground">
        {{ messages.queue.count(total) }}
      </p>
    </template>
    <template #default="{ item }">
      <div class="flex flex-wrap items-start justify-between gap-x-4 gap-y-1 text-sm">
        <div class="min-w-0 flex-1 basis-56 space-y-1">
          <NuxtLink
            :to="`${intakePath}/requests/${item.id}`"
            class="inline-flex touch-target items-center rounded-sm font-medium wrap-anywhere underline-offset-4 hover:underline"
          >
            {{ item.title }}
          </NuxtLink>
          <p class="wrap-anywhere text-muted-foreground">{{ describe(item) }}</p>
          <div class="flex flex-wrap items-center gap-x-2 gap-y-1">
            <TriageStatusMark :status="item.status" />
            <span v-if="item.snoozedUntil" class="text-muted-foreground">
              {{ triageTexts.filter.snoozedUntil(formatDateTime(item.snoozedUntil)) }}
            </span>
          </div>
        </div>
        <time v-if="item.submittedAt" :datetime="item.submittedAt" class="text-muted-foreground">
          {{ formatDateTime(item.submittedAt) }}
        </time>
      </div>
    </template>
  </PagedList>
</template>

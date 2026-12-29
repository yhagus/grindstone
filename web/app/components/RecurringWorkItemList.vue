<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import type { components } from "~/generated/api";
import { recurringWorkItemMessages } from "~/messages/recurringWorkItems";

/** The schedules of the list `listId`, or without one of every list where the user manages them, by name. */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  tree: WorkspaceTree;
  listId?: string;
}>();

const messages = useMessages(recurringWorkItemMessages);
const { nameList, describeSchedule, describeNext } = useRecurringWorkItemTexts();
const { loadAll } = useRecurringWorkItemRequests(props.workspace.id);
const {
  answer: schedules,
  failure,
  reload,
} = useSharedAnswer(
  `workspace:${props.workspace.id}:recurring-work-items:${props.listId ?? ""}`,
  () => loadAll(props.listId),
);
useReadOnReturn(reload);

const newLists = computed(() =>
  listSchedulableLists(props.tree).filter(({ id }) => !props.listId || id === props.listId),
);
const creationPath = computed(() => {
  const path = `${toRecurringWorkItemsPath(props.workspace.slug)}/new`;
  return props.listId ? { path, query: { list: props.listId } } : { path };
});

const rows = computed(() =>
  schedules.value?.map((schedule) => ({
    schedule,
    list: nameList(props.tree, schedule.list),
    obstacle: findScheduleObstacle(props.tree, schedule),
  })),
);

/** What the user did last, to be read out. */
const notice = ref("");
const noticeElement = useTemplateRef("noticeElement");
const removedNotice = useRemovedScheduleNotice();

onMounted(() => {
  // Not before the element is there, because a screen reader reads out only what changes in it.
  notice.value = removedNotice.value;
  removedNotice.value = "";
});

async function handleChange(done: string): Promise<void> {
  notice.value = done;
  await reload();
}

async function handleRemoval(done: string): Promise<void> {
  await handleChange(done);
  await nextTick();
  // The row with the button that had the focus is gone.
  noticeElement.value?.focus();
}
</script>

<template>
  <div class="space-y-4">
    <NuxtLink
      v-if="newLists.length > 0"
      :to="creationPath"
      :class="buttonVariants({ class: 'touch-target' })"
    >
      {{ messages.create.title }}
    </NuxtLink>
    <p v-else-if="!listId" class="text-sm text-muted-foreground">{{ messages.noList }}</p>
    <p
      ref="noticeElement"
      role="status"
      tabindex="-1"
      :class="notice ? 'text-sm wrap-anywhere outline-none' : 'sr-only'"
    >
      {{ notice }}
    </p>

    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!rows" role="status" class="text-muted-foreground">
      {{ messages.loading }}
    </p>
    <p v-else-if="rows.length === 0" class="text-muted-foreground">{{ messages.empty }}</p>
    <ul v-else class="max-w-4xl divide-y border-y text-sm">
      <li
        v-for="{ schedule, list, obstacle } in rows"
        :key="schedule.id"
        class="grid gap-x-8 gap-y-3 py-3 md:grid-cols-[1fr_auto]"
      >
        <div class="min-w-0 space-y-1">
          <div class="flex flex-wrap items-center gap-2">
            <NuxtLink
              :to="toRecurringWorkItemPath(workspace.slug, schedule.id)"
              class="inline-flex touch-target items-center rounded-sm font-medium wrap-anywhere underline-offset-4 hover:underline"
            >
              {{ schedule.name }}
            </NuxtLink>
            <ScheduleStateMark :schedule="schedule" />
            <ScheduleFailureLink :workspace-slug="workspace.slug" :schedule="schedule" />
          </div>
          <p v-if="!listId" class="wrap-anywhere text-muted-foreground">{{ list }}</p>
          <p class="wrap-anywhere">
            {{ describeSchedule(schedule) }} · {{ nameTimeZone(schedule.timeZone) }}
          </p>
          <p v-if="schedule.next">{{ messages.next(describeNext(schedule)) }}</p>
          <p class="wrap-anywhere text-muted-foreground">
            {{
              schedule.responsible
                ? messages.responsible(schedule.responsible.name)
                : messages.withoutResponsible
            }}
          </p>
          <p v-if="obstacle" class="wrap-anywhere">
            {{ messages.obstacles[obstacle] }}
          </p>
        </div>
        <RecurringWorkItemActions
          :workspace="workspace"
          :schedule="schedule"
          :obstacle="obstacle"
          @changed="(_current, done) => handleChange(done)"
          @removed="handleRemoval"
          @outdated="reload"
        />
      </li>
    </ul>
  </div>
</template>

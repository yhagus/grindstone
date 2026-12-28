<script setup lang="ts">
import { cycleMessages } from "~/messages/cycles";

/** The cycles of a project by state, each with its dates, its owner and how far it is. */
const props = defineProps<{
  workspaceSlug: string;
  project: PlanningProject;
  cycles: readonly Cycle[];
}>();

const messages = useMessages(cycleMessages);
const { formatCalendarDate } = useDates();
const listId = useId();

const groups = computed(() => groupCycles(props.cycles));

function describePeriod({ startDate, endDate }: Cycle): string {
  return messages.value.period(formatCalendarDate(startDate), formatCalendarDate(endDate));
}

function describeProgress({ progress }: Cycle): string {
  if (progress.total === 0) return messages.value.noItems;
  return messages.value.completedOf(progress.completed, countWantedItems(progress));
}
</script>

<template>
  <section
    v-for="{ state, cycles: found } in groups"
    :key="state"
    :aria-labelledby="`${listId}-${state}`"
    class="space-y-3"
  >
    <h2 :id="`${listId}-${state}`" class="text-xl font-semibold">{{ messages.states[state] }}</h2>
    <ul class="max-w-3xl divide-y border-y text-sm">
      <li
        v-for="cycle in found"
        :key="cycle.id"
        class="grid gap-x-8 gap-y-2 py-3 sm:grid-cols-[1fr_14rem]"
      >
        <div class="min-w-0 space-y-1">
          <NuxtLink
            :to="toCyclePath(workspaceSlug, project, cycle.id)"
            class="inline-flex touch-target items-center rounded-sm font-medium wrap-anywhere underline-offset-4 hover:underline"
          >
            {{ cycle.name }}
          </NuxtLink>
          <p class="wrap-anywhere text-muted-foreground">
            {{ describePeriod(cycle) }} ·
            {{ messages.ownedBy(cycle.owner?.name ?? messages.nobody) }}
          </p>
        </div>
        <div class="space-y-2 self-center">
          <p class="text-muted-foreground">{{ describeProgress(cycle) }}</p>
          <ItemProgressBar :progress="cycle.progress" />
        </div>
      </li>
    </ul>
  </section>
</template>

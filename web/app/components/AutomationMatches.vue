<script setup lang="ts">
import { automationMessages } from "~/messages/automations";

/**
 * Shows on request which work items a rule would act on now, without running anything. `load` asks the API about
 * the saved rule or the draft. Once `basis`, what the answer depends on, is another one, the answer goes.
 */
const props = defineProps<{
  workspaceSlug: string;
  basis: unknown;
  load: () => Promise<AutomationMatches>;
}>();

const messages = useMessages(automationMessages);
const { describeApiError } = useApiErrorMessages();
const linkToItem = useWorkItemLink(props.workspaceSlug);
const titleId = useId();
const isLoading = ref(false);
const matches = shallowRef<AutomationMatches>();
const error = shallowRef<unknown>();

watch(
  () => props.basis,
  (basis, former) => {
    if (isSame(basis, former)) return;
    matches.value = undefined;
    error.value = undefined;
  },
);

async function show(): Promise<void> {
  if (isLoading.value) return;
  const { basis } = props;
  isLoading.value = true;
  matches.value = undefined;
  error.value = undefined;
  try {
    const answer = await props.load();
    // The user may have gone on with the rule while the request was on its way.
    if (isSame(basis, props.basis)) matches.value = answer;
  } catch (failure) {
    if (isSame(basis, props.basis)) error.value = failure;
  } finally {
    isLoading.value = false;
  }
}

const problem = computed(() => {
  if (!error.value) return undefined;
  return isRefusal(error.value, "VALIDATION_FAILED")
    ? messages.value.matches.invalid
    : describeApiError(error.value);
});
const summary = computed(() => {
  if (!matches.value) return isLoading.value ? messages.value.matches.showing : "";
  const { items, total, problems, withheld } = matches.value;
  const { broken, withheld: withheldText, none, count, first } = messages.value.matches;
  if (withheld.includes("definition.filter")) return withheldText;
  if (problems.length > 0) return broken;
  if (total === 0) return none;
  return total > items.length ? first(items.length, total) : count(total);
});
</script>

<template>
  <section :aria-labelledby="titleId" class="max-w-3xl space-y-4">
    <div class="space-y-1">
      <h2 :id="titleId" class="text-xl font-semibold">{{ messages.matches.title }}</h2>
      <p class="text-sm text-muted-foreground">{{ messages.matches.detail }}</p>
    </div>
    <Button
      type="button"
      variant="outline"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isLoading"
      @click="show"
    >
      {{ messages.matches.show }}
    </Button>
    <p v-if="problem" role="alert" class="text-sm text-destructive">{{ problem }}</p>
    <p role="status" class="text-sm font-medium">{{ summary }}</p>
    <template v-if="matches">
      <ul v-if="matches.items.length > 0" class="divide-y border-y text-sm">
        <li v-for="item in matches.items" :key="item.id">
          <NuxtLink
            :to="linkToItem(item.key)"
            class="flex touch-target items-baseline gap-3 rounded-sm py-2 hover:underline"
          >
            <span class="shrink-0 text-muted-foreground">{{ item.key }}</span>
            <span class="min-w-0 wrap-anywhere">{{ item.title }}</span>
          </NuxtLink>
        </li>
      </ul>
      <p class="text-sm text-muted-foreground">
        {{ messages.matches.limits }} {{ messages.matches.nothingRun }}
      </p>
    </template>
  </section>
</template>

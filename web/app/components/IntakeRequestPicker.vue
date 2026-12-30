<script setup lang="ts">
import { triageMessages } from "~/messages/triage";

/** Chooses a submitted request of the project other than `leftOutId`. The model is its ID, and empty for none. */
const props = defineProps<{
  workspaceId: string;
  projectId: string;
  leftOutId: string;
  error?: string;
}>();
const model = defineModel<string>({ required: true });

const messages = useMessages(triageMessages);
const { formatDate } = useDates();
const { text, matches, total, failure, reload } = useIntakeRequestSearch(
  props.workspaceId,
  props.projectId,
  props.leftOutId,
);
const chosenTitle = ref("");

const outcome = computed(() => {
  const { requests } = messages.value;
  if (!matches.value) return requests.loading;
  if (matches.value.length === 0) return requests.none;
  return total.value > matches.value.length ? requests.more(matches.value.length, total.value) : "";
});

function choose({ id, title }: IntakeRequestSummary): void {
  model.value = id;
  chosenTitle.value = title;
}
</script>

<template>
  <fieldset class="min-w-0 space-y-3 text-sm">
    <legend class="font-medium">{{ messages.requests.title }}</legend>
    <p role="status" :class="model ? 'wrap-anywhere' : 'sr-only'">
      {{ model ? messages.requests.chosen(chosenTitle) : "" }}
    </p>
    <TextField
      v-model="text"
      type="search"
      :label="messages.requests.search"
      :error="error"
      autocomplete="off"
      spellcheck="false"
      @keydown.enter.prevent
    />
    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <template v-else>
      <p role="status" class="text-muted-foreground">{{ outcome }}</p>
      <ul v-if="matches?.length" :aria-label="messages.requests.results" class="space-y-1">
        <li v-for="match in matches" :key="match.id">
          <Button
            type="button"
            variant="outline"
            class="h-auto touch-target min-h-9 w-full flex-wrap justify-between gap-x-3 text-left font-normal whitespace-normal aria-pressed:border-theme-border aria-pressed:bg-theme-subtle aria-pressed:text-theme-text"
            :aria-pressed="model === match.id"
            @click="choose(match)"
          >
            <span class="min-w-0 wrap-anywhere">{{ match.title }}</span>
            <span v-if="match.submittedAt" class="text-xs">{{
              formatDate(match.submittedAt)
            }}</span>
          </Button>
        </li>
      </ul>
    </template>
  </fieldset>
</template>

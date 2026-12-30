<script setup lang="ts">
import { triageMessages } from "~/messages/triage";

/**
 * Chooses a submitted request other than `leftOutId`, from the project or another one whose intake the user may view.
 * The model is its ID, and empty for none.
 */
const props = defineProps<{
  workspaceId: string;
  projectId: string;
  leftOutId: string;
  error?: string;
}>();
const model = defineModel<string>({ required: true });

const messages = useMessages(triageMessages);
const { formatDate } = useDates();
const { tree } = useWorkspaceTree();
const { nameEntry } = useTreeNames();

const searchedId = ref(props.projectId);
const projectNames = computed(() => {
  const projects = tree.value?.projects ?? [];
  const viewable = projects.filter(({ permissions }) => permissions.includes("intake.view"));
  return Object.fromEntries(viewable.map((project) => [project.id, nameEntry(project)]));
});
// The user can lose the right in the other project meanwhile.
watch(projectNames, (names) => {
  if (!(searchedId.value in names)) searchedId.value = props.projectId;
});

const { text, matches, total, failure, reload } = useIntakeRequestSearch(
  props.workspaceId,
  searchedId,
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
    <SelectField
      v-if="Object.keys(projectNames).length > 1"
      v-model="searchedId"
      :name="messages.requests.project"
      :options="projectNames"
    />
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

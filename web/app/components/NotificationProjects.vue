<script setup lang="ts">
import { notificationSettingsMessages } from "~/messages/notificationSettings";

/** The projects for which the user chooses differently. The user can add any other one that is open to them. */
const props = defineProps<{
  settings: NotificationSettings;
  /** Both end once `settings` has the state after the change. */
  save: (projectId: string, edit: AppliedEdit<ProjectDeliveries>) => Promise<void>;
  remove: (projectId: string) => Promise<void>;
}>();

const messages = useMessages(notificationSettingsMessages);
const { tree, failure, reload } = useWorkspaceTree();
const titleId = useId();
const title = useTemplateRef("title");
const list = useTemplateRef("list");

/** A project whose choices are only in this page. The API knows a project only once it has a choice. */
interface ProjectDraft {
  id: string;
  name: string;
  /** Whether its choices were removed elsewhere while the user edited them. */
  isRemoved: boolean;
}
const drafts = shallowRef<readonly ProjectDraft[]>([]);
/** The projects with unsaved edits. */
const editedIds = new Set<string>();
/** The projects that the user is removing here. */
const removingIds = new Set<string>();
const chosenId = ref("");
const outcome = ref("");

const shown = computed(() => {
  const stored = props.settings.projects.map(({ projectId, name, events }) => ({
    id: projectId,
    name,
    events,
    isRemoved: false,
  }));
  const unstored = drafts.value.filter(({ id }) => !isStored(id));
  return [...stored, ...unstored.map((draft) => ({ ...draft, events: [] }))];
});

function isStored(id: string): boolean {
  return props.settings.projects.some(({ projectId }) => projectId === id);
}

function dropDraft(id: string): void {
  drafts.value = drafts.value.filter((draft) => draft.id !== id);
}

// This runs before the list renders, so a form with unsaved edits stays when its project leaves the settings.
watch(
  () => props.settings.projects,
  (_projects, previous) => {
    for (const { projectId: id, name } of previous) {
      if (isStored(id) || !editedIds.has(id) || removingIds.has(id)) continue;
      dropDraft(id);
      drafts.value = [...drafts.value, { id, name, isRemoved: true }];
    }
  },
);

/** A project whose choices were removed elsewhere is there only for its edits, and leaves with them. */
async function handleEdited({ id, name, isRemoved }: ProjectDraft, isNow: boolean): Promise<void> {
  if (isNow) {
    editedIds.add(id);
    return;
  }
  editedIds.delete(id);
  if (!isRemoved) return;
  dropDraft(id);
  await showInherited(name);
}
const addable = computed(() =>
  (tree.value?.projects ?? []).flatMap((project) => {
    if (project.isPathOnly || project.archivedAt) return [];
    return shown.value.some(({ id }) => id === project.id) ? [] : [project];
  }),
);
const options = computed(() => ({
  "": messages.value.projects.choose,
  ...Object.fromEntries(addable.value.map(({ id, name }) => [id, name])),
}));

async function handleAdd(): Promise<void> {
  const project = addable.value.find(({ id }) => id === chosenId.value);
  if (!project) return;
  drafts.value = [...drafts.value, { id: project.id, name: project.name, isRemoved: false }];
  chosenId.value = "";
  outcome.value = "";
  await nextTick();
  list.value?.querySelector<HTMLElement>(`[data-project="${project.id}"]`)?.focus();
}

/** Without a choice of its own, a project leaves the list. The focus goes to the heading above it. */
async function showInherited(name: string): Promise<void> {
  outcome.value = messages.value.projects.removed(name);
  await nextTick();
  title.value?.focus();
}

async function saveProject(
  id: string,
  name: string,
  edit: AppliedEdit<ProjectDeliveries>,
): Promise<void> {
  outcome.value = "";
  await props.save(id, edit);
  dropDraft(id);
  if (!isStored(id)) await showInherited(name);
}

async function removeProject(id: string, name: string): Promise<void> {
  removingIds.add(id);
  try {
    if (isStored(id)) await props.remove(id);
  } finally {
    removingIds.delete(id);
  }
  dropDraft(id);
  await showInherited(name);
}
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <div class="space-y-1">
      <h2 :id="titleId" ref="title" tabindex="-1" class="text-base font-semibold outline-none">
        {{ messages.projects.title }}
      </h2>
      <p class="text-sm text-muted-foreground">{{ messages.projects.detail }}</p>
    </div>
    <p role="status" class="text-sm empty:hidden">{{ outcome }}</p>

    <p v-if="shown.length === 0" class="text-sm text-muted-foreground">
      {{ messages.projects.none }}
    </p>
    <ul v-else ref="list" class="space-y-4">
      <li
        v-for="project in shown"
        :key="project.id"
        :data-project="project.id"
        tabindex="-1"
        class="outline-none"
      >
        <NotificationProjectForm
          :name="project.name"
          :events="project.events"
          :is-removed="project.isRemoved"
          :settings="settings"
          :save="(edit) => saveProject(project.id, project.name, edit)"
          :remove="() => removeProject(project.id, project.name)"
          @edited="handleEdited(project, $event)"
        />
      </li>
    </ul>

    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <form
      v-else-if="addable.length > 0"
      class="flex flex-wrap items-end gap-2"
      @submit.prevent="handleAdd"
    >
      <SelectField
        v-model="chosenId"
        class="w-64 max-w-full"
        :name="messages.projects.add"
        :options="options"
      />
      <Button
        type="submit"
        variant="outline"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="!chosenId"
      >
        {{ messages.projects.submitAdd }}
      </Button>
    </form>
  </section>
</template>

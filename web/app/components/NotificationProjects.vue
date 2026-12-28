<script setup lang="ts">
import { notificationSettingsMessages } from "~/messages/notificationSettings";

/** The projects for which the user chooses differently. The user can add any other one that is open to them. */
const props = defineProps<{
  settings: NotificationSettings;
  /** Both end once `settings` has the state after the change. */
  save: (projectId: string, edits: Partial<ProjectDeliveries>) => Promise<void>;
  remove: (projectId: string) => Promise<void>;
}>();

const messages = useMessages(notificationSettingsMessages);
const { tree, failure, reload } = useWorkspaceTree();
const titleId = useId();
const title = useTemplateRef("title");
const list = useTemplateRef("list");

/** Added here and not saved yet, by name. The API knows a project only once it has a choice. */
const added = shallowRef<readonly { id: string; name: string }[]>([]);
const chosenId = ref("");
const outcome = ref("");

const shown = computed(() => {
  const stored = props.settings.projects.map(({ projectId, name, events }) => ({
    id: projectId,
    name,
    events,
  }));
  const isStored = (id: string): boolean => stored.some((project) => project.id === id);
  const drafts = added.value.filter(({ id }) => !isStored(id));
  return [...stored, ...drafts.map((draft) => ({ ...draft, events: [] }))];
});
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
  added.value = [...added.value, { id: project.id, name: project.name }];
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
  edits: Partial<ProjectDeliveries>,
): Promise<void> {
  outcome.value = "";
  await props.save(id, edits);
  added.value = added.value.filter((draft) => draft.id !== id);
  if (!props.settings.projects.some(({ projectId }) => projectId === id)) await showInherited(name);
}

async function removeProject(id: string, name: string): Promise<void> {
  const isStored = props.settings.projects.some(({ projectId }) => projectId === id);
  if (isStored) await props.remove(id);
  added.value = added.value.filter((draft) => draft.id !== id);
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
          :settings="settings"
          :save="(edits) => saveProject(project.id, project.name, edits)"
          :remove="() => removeProject(project.id, project.name)"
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

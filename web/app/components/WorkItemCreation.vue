<script setup lang="ts">
import type { components } from "~/generated/api";
import { workItemMessages } from "~/messages/workItems";
import { workspaceMemberMessages } from "~/messages/workspaceMembers";

/** Opens the form for a new work item on the page of a list, or says why nothing can be created there. */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  tree: WorkspaceTree;
  list: ReachedNode;
}>();
const emit = defineEmits<{ created: [] }>();

const route = useRoute();
const messages = useMessages(workItemMessages);
const memberTexts = useMessages(workspaceMemberMessages);
const titleId = useId();
const { effective } = useListWorkflow(props.workspace.id, () => props.list);

const isAllowed = computed(() => props.list.permissions.includes("work_item.create"));
const canCreate = computed(() => isPermitted(props.tree, props.list, "work_item.create"));
const isArchived = computed(() => findArchivedProject(props.tree, props.list) !== undefined);

const isOpen = ref(false);
const isEdited = ref(false);
const created = shallowRef<WorkItem>();
const isPermissionLost = ref(false);
const section = useTemplateRef("section");
const notice = useTemplateRef("notice");
const opener = useTemplateRef("opener");

/** The tree says so soon after the API refused a creation for that reason. The form is gone then. */
watch(isAllowed, async (isStillAllowed) => {
  isPermissionLost.value = !isStillAllowed;
  isOpen.value = false;
  await nextTick();
  notice.value?.focus();
});

async function open(): Promise<void> {
  created.value = undefined;
  isOpen.value = true;
  await nextTick();
  section.value?.focus();
}

function hideForm(): void {
  isOpen.value = false;
  isEdited.value = false;
}

async function close(): Promise<void> {
  hideForm();
  await nextTick();
  opener.value?.querySelector("button")?.focus();
}

async function handleCreated(item: WorkItem): Promise<void> {
  hideForm();
  created.value = item;
  emit("created");
  await nextTick();
  notice.value?.focus();
}
</script>

<template>
  <ListWithoutWorkflow
    v-if="effective?.source === 'none' && !isArchived && !isOpen"
    :list-id="list.id"
  />
  <div v-else class="space-y-4">
    <p
      v-if="isPermissionLost"
      ref="notice"
      role="alert"
      tabindex="-1"
      class="text-sm text-destructive outline-none"
    >
      {{ memberTexts.permissionLost }}
    </p>
    <p v-else-if="created" ref="notice" role="status" tabindex="-1" class="text-sm outline-none">
      {{ messages.create.created(created.key) }}
      <NuxtLink
        :to="toOpenWorkItem(route.query, created.key)"
        :replace="Boolean(route.query.item)"
        class="inline-flex touch-target items-center rounded-sm font-medium underline underline-offset-4"
      >
        {{ messages.create.open(created.key) }}
      </NuxtLink>
    </p>
    <template v-if="canCreate">
      <section
        v-if="isOpen"
        ref="section"
        :aria-labelledby="titleId"
        tabindex="-1"
        class="max-w-2xl space-y-5 rounded-lg border p-5 outline-none"
      >
        <h2 :id="titleId" class="text-xl font-semibold">{{ messages.create.title }}</h2>
        <WorkItemForm
          :workspace-id="workspace.id"
          :list-id="list.id"
          @created="handleCreated"
          @edited="isEdited = $event"
        />
        <RowAction
          :label="isEdited ? messages.create.cancel : messages.create.close"
          :subject="messages.create.title"
          :question="isEdited ? messages.create.cancelQuestion : undefined"
          :run="close"
        />
      </section>
      <div v-else ref="opener">
        <Button type="button" class="touch-target" @click="open">
          {{ messages.create.title }}
        </Button>
      </div>
    </template>
  </div>
</template>

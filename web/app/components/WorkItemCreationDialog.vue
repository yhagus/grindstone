<script setup lang="ts">
import type { RouteLocationNormalized, RouteLocationRaw } from "vue-router";

import type { components } from "~/generated/api";
import { workItemCreationMessages } from "~/messages/workItemCreation";
import { workItemMessages } from "~/messages/workItems";

/**
 * Creates work items over any page of a workspace. Open it with `openCreation()` of
 * `useWorkItemCreation()`. It holds the input also while another dialog, such as the commands, is open in
 * its place, and asks before that is lost.
 */
const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const router = useRouter();
const messages = useMessages(workItemCreationMessages);
const itemTexts = useMessages(workItemMessages);
const explainDraftRefusal = useDraftRefusals();
const { openDialog, showDialog, closeDialog, returnFocus } = useFrameDialogs();
const request = useCreationRequest();
const creation = useWorkItemCreationSession(props.workspace.id);
const { session, isActive, hasInput, isCreating, isSavingDraft, outcome } = creation;
const leaving = useTemplateRef("leaving");

const isShown = computed(() => isActive.value && openDialog.value === "create-work-item");
const title = computed(() =>
  session.value?.draft || creation.openingDraft.value
    ? messages.value.resume.title
    : itemTexts.value.create.title,
);
const savingDraft = computed(() =>
  // The answer decides whether there is anything left to save.
  isCreating.value
    ? undefined
    : {
        label: messages.value.draft.save,
        run: creation.saveDraft,
        explain: explainDraftRefusal,
      },
);

watch(
  request,
  (asked) => {
    if (!asked) return;
    request.value = undefined;
    void creation.begin(asked);
  },
  { flush: "sync", immediate: true },
);

watch(openDialog, (current) => {
  // What took the place of this dialog is closed.
  if (!current && isActive.value) showDialog("create-work-item");
});
watch(isActive, (isStillActive) => {
  if (!isStillActive && openDialog.value === "create-work-item") closeDialog();
});

/** Returns whether nothing is left that the user would lose. */
async function close(): Promise<boolean> {
  // Without the answer, nobody knows whether the input is still needed.
  if (isCreating.value || isSavingDraft.value) return false;
  if (hasInput.value) return (await leaving.value?.ask()) ?? false;
  creation.end();
  return true;
}

/** Opens the created work item in place of the form. */
async function openCreated(target: RouteLocationRaw): Promise<void> {
  if (await close()) await navigateTo(target);
}

/** The dialog stays over the same page. */
function isStillShown(to: RouteLocationNormalized, from: RouteLocationNormalized): boolean {
  const isSamePage = to.name === from.name && to.params.workspace === props.workspace.slug;
  return isSamePage && isSamePlace(to, from);
}

// It opened over a page that is gone now. With input, the user has decided about that already.
onScopeDispose(
  router.afterEach((to, from, failure) => {
    if (!failure && to.path !== from.path && !hasInput.value && !isCreating.value) creation.end();
  }),
);
onBeforeUnmount(() => {
  if (openDialog.value === "create-work-item") closeDialog();
});
</script>

<template>
  <div>
    <Dialog :open="isShown" @update:open="close">
      <DialogContent class="max-w-2xl" @close-auto-focus="returnFocus">
        <div class="space-y-2 pr-8">
          <DialogTitle>{{ title }}</DialogTitle>
          <DialogDescription>{{ messages.detail }}</DialogDescription>
        </div>
        <WorkItemCreationForm
          v-if="session"
          :workspace="workspace"
          :creation="creation"
          @open="openCreated"
        />
        <LoadFailure
          v-else-if="creation.openingDraft.value?.failure"
          :error="creation.openingDraft.value.failure"
          @retry="creation.begin({ draftId: creation.openingDraft.value.draftId })"
        />
        <p v-else role="status" class="text-sm text-muted-foreground">
          {{ messages.resume.loading }}
        </p>
      </DialogContent>
    </Dialog>
    <WorkItemCreationNotice
      :outcome="isActive ? undefined : outcome"
      :workspace-slug="workspace.slug"
      @dismiss="outcome = undefined"
    />
    <LeaveConfirmation
      ref="leaving"
      :is-edited="hasInput"
      :detail="messages.unsaved"
      :submit="messages.discard"
      :is-still-shown="isStillShown"
      :save="savingDraft"
      @left="creation.end"
    />
  </div>
</template>

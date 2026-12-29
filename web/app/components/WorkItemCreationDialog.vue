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
const { session, opening, isActive, hasInput, isCreating, isSavingDraft, outcome } = creation;
const leaving = useTemplateRef("leaving");

const isShown = computed(() => isActive.value && openDialog.value === "create-work-item");
const source = computed(() => session.value?.conversion?.source ?? opening.value?.request.source);
const conversionTexts = computed(() => {
  const { conversion } = messages.value;
  return source.value && isPassageSource(source.value)
    ? { ...conversion, ...conversion.passage }
    : conversion;
});
const title = computed(() => {
  if (source.value) return conversionTexts.value.title;
  return session.value?.draft || opening.value
    ? messages.value.resume.title
    : itemTexts.value.create.title;
});
const savingDraft = computed(() =>
  // The answer decides whether there is anything left to save. A draft would lose the link to the source.
  isCreating.value || source.value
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
          <DialogDescription>
            {{ source ? conversionTexts.detail : messages.detail }}
          </DialogDescription>
        </div>
        <WorkItemCreationForm
          v-if="session"
          :workspace="workspace"
          :creation="creation"
          @open="openCreated"
        />
        <p v-else-if="opening?.conversionRefusal" role="alert" class="text-sm">
          {{ conversionTexts.unavailable[opening.conversionRefusal] }}
        </p>
        <LoadFailure
          v-else-if="opening?.failure"
          :error="opening.failure"
          @retry="creation.begin(opening.request)"
        />
        <p v-else role="status" class="text-sm text-muted-foreground">
          {{ source ? conversionTexts.loading : messages.resume.loading }}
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

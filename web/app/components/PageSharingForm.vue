<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { pageMessages } from "~/messages/pages";
import { treeMessages } from "~/messages/tree";

/**
 * Chooses who can open the page. Whoever else changes that meanwhile keeps what they saved, and the edit of
 * the user moves on top of it.
 */
const props = defineProps<{
  tree: WorkspaceTree;
  page: ReachedNode;
  sharing: PageSharingState;
  members: readonly WorkspaceMember[];
  /** Asks the API for `sharing` again. */
  reload: () => Promise<void>;
}>();
const emit = defineEmits<{ saved: [] }>();

const { $api } = useNuxtApp();
const messages = useMessages(pageMessages);
const treeTexts = useMessages(treeMessages);
const { describeApiError } = useApiErrorMessages();
const { nameEntry, namePlace } = useTreeNames();
const profile = useLoadedProfile();

const { content, save } = useRebasedEdit(() => readPageAudience(props.sharing), rebasePageAudience);
const visibility = computed({
  get: () => content.value.visibility,
  set: (chosen) => {
    content.value = { ...content.value, visibility: chosen };
  },
});
const people = computed({
  get: () => content.value.people,
  set: (chosen) => {
    content.value = { ...content.value, people: chosen };
  },
});

const isOwner = computed(
  () => props.sharing.owner !== undefined && props.sharing.owner.id === profile.value?.id,
);
/** Only the owner can make a page private. */
const visibilities = computed(() => {
  const { inherited, private: ownerOnly, restricted } = messages.value.sharing.visibilities;
  return isOwner.value ? { inherited, private: ownerOnly, restricted } : { inherited, restricted };
});

/** Who can open the page with the choice on the screen. */
const explanation = computed(() => {
  const { follows, ownerOnly, selected } = messages.value.sharing;
  if (visibility.value === "private") return ownerOnly;
  if (visibility.value === "restricted") return selected;
  const { tree, page } = props;
  const audiencePage = findAudiencePage(tree, tree.find(page.containerId));
  if (audiencePage) {
    return audiencePage.isPathOnly ? follows.closedPage : follows.page(nameEntry(audiencePage));
  }
  const scope = tree.ancestorsOf(page.id).findLast(({ kind }) => kind !== "page");
  return follows.roles(scope ? namePlace(tree, scope) : "");
});

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  await save(async (_, applyEdit) => {
    const { updatedAt } = props.sharing;
    const audience = applyEdit(readPageAudience(props.sharing));
    const selected = Object.entries(audience.people).map(([id, permissions]) => ({
      id,
      permissions: [...permissions],
    }));
    const params = { path: { workspaceId: props.tree.workspaceId, pageId: props.page.id } };
    const body = {
      updatedAt,
      visibility: audience.visibility,
      people: audience.visibility === "restricted" ? selected : [],
    };
    try {
      await unwrap(
        $api.PUT("/api/v1/workspaces/{workspaceId}/pages/{pageId}/sharing", { params, body }),
      );
    } catch (failure) {
      if (isRefusal(failure, "PAGE_CHANGED")) await props.reload();
      throw failure;
    }
  });
  emit("saved");
});

const peopleError = computed(() =>
  rejectedFields(error.value).some((field) => field.startsWith("people"))
    ? messages.value.sharing.people.rejected
    : undefined,
);
const problem = computed(() => {
  if (!error.value || peopleError.value) return undefined;
  const { changedMeanwhile, exceeds } = messages.value.sharing;
  if (isRefusal(error.value, "PAGE_CHANGED")) return changedMeanwhile;
  if (isRefusal(error.value, "DELEGATION_EXCEEDED")) return exceeds;
  if (isRefusal(error.value, "AUTH_FORBIDDEN")) return treeTexts.value.errors.forbidden;
  return describeApiError(error.value);
});
</script>

<template>
  <form class="min-w-0 space-y-5" novalidate @submit.prevent="submit">
    <p class="text-sm wrap-anywhere">
      {{ sharing.owner ? messages.sharing.owner(sharing.owner.name) : messages.sharing.noOwner }}
    </p>
    <ChoiceGroup v-model="visibility" :name="messages.sharing.visibility" :options="visibilities" />
    <div class="space-y-2 text-sm">
      <p role="status" class="wrap-anywhere">{{ explanation }}</p>
      <p class="text-muted-foreground">{{ messages.sharing.below }}</p>
    </div>
    <PageSharingPeople
      v-if="visibility === 'restricted'"
      v-model="people"
      :sharing="sharing"
      :members="members"
      :own-permissions="page.permissions"
      :is-owner="isOwner"
      :error="peopleError"
    />
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <Button
      type="submit"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isSubmitting"
    >
      {{ isSubmitting ? messages.sharing.submitting : messages.sharing.submit }}
    </Button>
  </form>
</template>

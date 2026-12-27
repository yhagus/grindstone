<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import type { components } from "~/generated/api";
import { accessManagementMessages } from "~/messages/accessManagement";
import { workspaceMemberMessages } from "~/messages/workspaceMembers";

/**
 * Chooses the roles of one member at `scope` and shows what these would permit before they
 * are saved. The API refuses an edit that started before somebody else's change. The form then shows the
 * current roles with the edit on top, and the user decides whether to save that.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  scope: AssignmentScope;
  user: { id: string; name: string; email: string };
  held: { id: string; name: string }[];
  /** Loads `held` again. */
  reload: () => Promise<void>;
}>();
const emit = defineEmits<{ saved: []; cancelled: [] }>();

const { $api } = useNuxtApp();
const messages = useMessages(workspaceMemberMessages);
const common = useMessages(accessManagementMessages);
const { describeApiError } = useApiErrorMessages();
const effectTitleId = useId();
const effectRegion = useTemplateRef("effectRegion");

const {
  items: roles,
  failure: rolesFailure,
  reload: reloadRoles,
  dropDeleted,
} = useWorkspaceRoles(
  () => props.workspace,
  () => props.scope.ownPermissions,
);
const {
  data: catalog,
  error: catalogError,
  refresh: refreshCatalog,
} = useWorkspaceCatalog(props.workspace.id);

const heldIds = computed(() => props.held.map(({ id }) => id));
/** The roles that the edit started from, which can be older than `held`. */
const originalIds = shallowRef(heldIds.value);
const selectedIds = shallowRef(heldIds.value);
const isEdited = computed(() => !areSameRoles(selectedIds.value, originalIds.value));

// The page loads the roles again from time to time. An edit in progress keeps its own start, so that
// the API can tell when it is out of date.
watch(heldIds, (ids) => {
  if (isEdited.value) return;
  originalIds.value = ids;
  selectedIds.value = ids;
});

const { places } = useAccessPlaces(() => props.workspace);
const { tree } = useWorkspaceTree();
/** What the effect can be shown for: where the roles are assigned, and what is below that. */
const resourceNames = computed<Record<string, string>>(() =>
  Object.fromEntries(
    places.value
      .filter(({ id, canAssign }) => canAssign && isInScope(id))
      .map(({ id, label }) => [id, label]),
  ),
);
const chosenResourceId = ref(props.scope.id);
const resource = computed(
  () =>
    places.value.find(({ id }) => id === chosenResourceId.value && id in resourceNames.value) ??
    props.scope,
);
const resourceId = computed({
  get: () => resource.value.id,
  set: (id) => {
    chosenResourceId.value = id;
  },
});

function isInScope(id: string): boolean {
  const { kind, id: scopeId } = props.scope;
  if (kind === "workspace" || id === scopeId) return true;
  return tree.value?.ancestorsOf(id).some((ancestor) => ancestor.id === scopeId) ?? false;
}

const effect = shallowRef<EffectiveAccess>();
const isPreviewing = ref(false);

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (!isEdited.value) return;
  const { workspace, scope, user } = props;
  const request = $api.PUT(
    "/api/v1/workspaces/{workspaceId}/scopes/{scopeId}/assignments/{userId}",
    {
      params: { path: { workspaceId: workspace.id, scopeId: scope.id, userId: user.id } },
      body: { roleIds: selectedIds.value, expectedRoleIds: originalIds.value },
    },
  );
  try {
    await unwrap(request);
  } catch (failure) {
    if (isRefusal(failure, "ASSIGNMENTS_CHANGED")) await continueFromCurrent();
    if (isRoleRejection(failure)) await dropDeleted(selectedIds);
    throw failure;
  }
  emit("saved");
});

// What was worked out or refused is about the previous selection. `dropDeleted` waits for this, so that
// the explanation of a refusal can follow.
watch(selectedIds, () => {
  effect.value = undefined;
  if (!isSubmitting.value) error.value = undefined;
});

const problem = computed(() => {
  if (!error.value) return undefined;
  if (isRefusal(error.value, "ASSIGNMENTS_CHANGED")) return messages.value.roles.changedMeanwhile;
  if (isRoleRejection(error.value)) return messages.value.roles.rejected;
  return describeApiError(error.value);
});

watch(resourceId, () => {
  effect.value = undefined;
});

/** Shows the current roles of the member, with what the user changed on top. */
async function continueFromCurrent(): Promise<void> {
  await props.reload();
  await nextTick();
  const edited = repeatRoleEdits(originalIds.value, selectedIds.value, heldIds.value);
  originalIds.value = heldIds.value;
  selectedIds.value = edited;
}

async function preview(): Promise<void> {
  if (isPreviewing.value) return;
  const roleIds = selectedIds.value;
  const { workspace, scope, user } = props;
  const { kind, id } = resource.value;
  isPreviewing.value = true;
  error.value = undefined;
  try {
    const answer = await unwrap(
      $api.POST("/api/v1/workspaces/{workspaceId}/members/{userId}/effective-permissions", {
        params: { path: { workspaceId: workspace.id, userId: user.id } },
        body: {
          resourceKind: kind,
          resourceId: id,
          proposed: { scopeId: scope.id, roleIds },
        },
      }),
    );
    if (selectedIds.value !== roleIds || resourceId.value !== id) return;
    effect.value = answer;
    await nextTick();
    effectRegion.value?.focus();
  } catch (failure) {
    if (isRoleRejection(failure)) await dropDeleted(selectedIds);
    error.value = failure;
  } finally {
    isPreviewing.value = false;
  }
}

async function retry(): Promise<void> {
  await Promise.all([reloadRoles(), refreshCatalog()]);
}
</script>

<template>
  <LoadFailure
    v-if="rolesFailure || catalogError"
    :error="rolesFailure ?? catalogError?.cause"
    @retry="retry"
  />
  <p v-else-if="!roles || !catalog" role="status" class="text-sm text-muted-foreground">
    {{ messages.roles.loading }}
  </p>
  <form v-else class="space-y-4" novalidate @submit.prevent="submit">
    <RoleChecklist
      v-model="selectedIds"
      :legend="messages.roles.title(user.email)"
      :roles="roles"
    />

    <SelectField
      v-if="Object.keys(resourceNames).length > 1"
      v-model="resourceId"
      class="max-w-md"
      :name="messages.roles.previewIn"
      :options="resourceNames"
    />
    <Button
      type="button"
      variant="outline"
      size="sm"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isPreviewing"
      @click="preview"
    >
      {{ isPreviewing ? messages.roles.previewing : messages.roles.preview }}
    </Button>
    <section
      v-if="effect"
      ref="effectRegion"
      tabindex="-1"
      :aria-labelledby="effectTitleId"
      class="space-y-4"
    >
      <h3 :id="effectTitleId" class="font-semibold">{{ messages.roles.effect }}</h3>
      <EffectiveAccessSummary :access="effect" :catalog="catalog" />
    </section>

    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <div class="flex flex-wrap gap-2">
      <Button
        type="submit"
        size="sm"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting || !isEdited"
      >
        {{ isSubmitting ? messages.roles.submitting : messages.roles.submit }}
      </Button>
      <Button
        type="button"
        variant="outline"
        size="sm"
        class="touch-target"
        @click="emit('cancelled')"
      >
        {{ common.cancel }}
      </Button>
    </div>
  </form>
</template>

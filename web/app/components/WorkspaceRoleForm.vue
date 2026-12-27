<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { workspaceRoleMessages } from "~/messages/workspaceRoles";

/**
 * Changes the name, description and permissions of a role. The API asks for `workspace.manage_roles` and
 * refuses an edit that started before somebody else's change. The form then shows the current role with
 * the edit on top, and the user decides whether to save that.
 */
const props = defineProps<{
  workspaceId: string;
  role: WorkspaceRole;
  catalog: CatalogPermission[];
}>();
/** The API reported a state of the role that the page may not show yet. */
const emit = defineEmits<{ changed: [role: WorkspaceRole] }>();

/** What the form edits. */
type RoleContent = Pick<WorkspaceRole, "name" | "description" | "grants">;

const { $api } = useNuxtApp();
const messages = useMessages(workspaceRoleMessages);
const permissionsId = useId();
const descriptionId = useId();
const descriptionNoteId = useId();

/** The state that the edit started from, which can be older than `props.role`. */
const original = shallowRef(props.role);
const name = ref(props.role.name);
const description = ref(props.role.description);
const grants = shallowRef(props.role.grants);
const isSaved = ref(false);
/** Whether the edit now stands on somebody else's change that the user has not saved over yet. */
const hasConflict = ref(false);

const edits = computed(() => ({
  name: name.value === original.value.name ? undefined : name.value,
  description: description.value === original.value.description ? undefined : description.value,
  grants: areSameGrants(grants.value, original.value.grants) ? undefined : grants.value,
}));
const isEdited = computed(() => Object.values(edits.value).some((edit) => edit !== undefined));

// The page loads the role again from time to time. An edit in progress keeps its own start, so that
// the API can tell when it is out of date.
watch(
  () => props.role,
  (role) => {
    if (isEdited.value || role.updatedAt === original.value.updatedAt) return;
    isSaved.value = false;
    startFrom(role);
  },
);

function startFrom(role: WorkspaceRole): void {
  original.value = role;
  name.value = role.name;
  description.value = role.description;
  grants.value = role.grants;
  hasConflict.value = false;
}

/** Shows `role`, with what the user changed since `before` on top. */
function continueFrom(role: WorkspaceRole, before: RoleContent): void {
  original.value = role;
  if (name.value === before.name) name.value = role.name;
  if (description.value === before.description) description.value = role.description;
  grants.value = repeatGrantEdits(before.grants, grants.value, role.grants);
}

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (!isEdited.value) return;
  isSaved.value = false;
  const params = { path: { workspaceId: props.workspaceId, roleId: props.role.id } };
  const sent = { name: name.value, description: description.value, grants: grants.value };
  const body = { ...edits.value, updatedAt: original.value.updatedAt };
  try {
    const saved = await unwrap(
      $api.PATCH("/api/v1/workspaces/{workspaceId}/roles/{roleId}", { params, body }),
    );
    // The user may have gone on while the request was on its way.
    continueFrom(saved, sent);
    hasConflict.value = false;
    isSaved.value = true;
    emit("changed", saved);
  } catch (failure) {
    if (!isRefusal(failure, "ROLE_CHANGED")) throw failure;
    const current = await unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/roles/{roleId}", { params }),
    );
    continueFrom(current, original.value);
    hasConflict.value = true;
    emit("changed", current);
    throw failure;
  }
});
const { name: nameError, description: descriptionError, problem } = useWorkspaceRoleErrors(error);

const nameHint = computed(() =>
  hasConflict.value && edits.value.name !== undefined
    ? messages.value.role.storedNow(original.value.name)
    : undefined,
);
const descriptionHint = computed(() =>
  hasConflict.value && edits.value.description !== undefined
    ? messages.value.role.storedNow(original.value.description)
    : undefined,
);

function discard(): void {
  startFrom(original.value);
  error.value = undefined;
}
</script>

<template>
  <!-- The API validates the fields, so the browser's own messages are turned off. -->
  <form class="max-w-3xl space-y-8" novalidate @submit.prevent="submit">
    <div class="max-w-sm space-y-5">
      <TextField
        v-model="name"
        :label="messages.fields.name"
        name="role-name"
        autocomplete="off"
        :hint="nameHint"
        :error="nameError"
      />
      <div class="space-y-2">
        <Label :for="descriptionId">{{ messages.fields.description }}</Label>
        <Textarea
          :id="descriptionId"
          v-model="description"
          :aria-invalid="Boolean(descriptionError)"
          :aria-describedby="descriptionError || descriptionHint ? descriptionNoteId : undefined"
        />
        <p
          v-if="descriptionError || descriptionHint"
          :id="descriptionNoteId"
          class="text-sm wrap-anywhere"
          :class="descriptionError ? 'text-destructive' : 'text-muted-foreground'"
        >
          {{ descriptionError ?? descriptionHint }}
        </p>
      </div>
    </div>

    <section :aria-labelledby="permissionsId" class="space-y-4">
      <h2 :id="permissionsId" class="text-xl font-semibold">{{ messages.role.permissions }}</h2>
      <RoleGrantEditor v-model="grants" :catalog="catalog" :stored="original.grants" />
    </section>

    <div class="space-y-4">
      <Alert v-if="problem" variant="destructive">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>{{ problem }}</AlertDescription>
      </Alert>
      <div class="flex flex-wrap items-center gap-3">
        <Button
          type="submit"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="isSubmitting || !isEdited"
        >
          {{ isSubmitting ? messages.role.submitting : messages.role.submit }}
        </Button>
        <Button
          v-if="isEdited"
          type="button"
          variant="outline"
          class="touch-target"
          @click="discard"
        >
          {{ messages.role.discard }}
        </Button>
        <p v-if="isEdited" class="text-sm">{{ messages.role.unsaved }}</p>
        <p v-else-if="isSaved" role="status" class="text-sm">{{ messages.role.saved }}</p>
      </div>
    </div>
    <LeaveConfirmation :is-edited="isEdited" :detail="messages.role.leaveUnsaved" />
  </form>
</template>

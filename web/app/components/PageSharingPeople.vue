<script setup lang="ts">
import { UserPlus } from "@lucide/vue";

import { pageMessages } from "~/messages/pages";

/** Selects the people who can open a restricted page, and what else each of them may do. */
const props = defineProps<{
  /** The saved state. */
  sharing: PageSharingState;
  members: readonly WorkspaceMember[];
  /** What the user may do with the page. Nobody hands out more than that. */
  ownPermissions: readonly WorkspacePermission[];
  isOwner: boolean;
  error?: string;
}>();
const people = defineModel<PageAudience["people"]>({ required: true });

const messages = useMessages(pageMessages);
const profile = useLoadedProfile();
const titleId = useId();
const picker = useTemplateRef("picker");

/** Everybody who can be named: the members, and those selected who may have left meanwhile. */
const users = computed(() => {
  const selected = props.sharing.people.map(({ id, name, email }) => ({ id, name, email }));
  const known = [...selected, ...props.members.map(({ user }) => user)];
  return new Map(known.map((user) => [user.id, user]));
});
const rows = computed(() =>
  Object.entries(people.value)
    .flatMap(([id, permissions]) => {
      const user = users.value.get(id);
      return user ? [{ user, permissions }] : [];
    })
    .toSorted((one, other) => one.user.name.localeCompare(other.user.name)),
);
const isFull = computed(() => Object.keys(people.value).length >= MOST_PAGE_PEOPLE);

const candidates = computed<Record<string, string>>(() => ({
  "": messages.value.sharing.people.choose,
  ...Object.fromEntries(
    props.members
      .filter(({ user }) => user.id !== props.sharing.owner?.id && !(user.id in people.value))
      .map(({ user }) => [user.id, `${user.name} (${user.email})`]),
  ),
}));
const wantedId = ref("");
const candidateId = computed({
  get: () => (wantedId.value in candidates.value ? wantedId.value : ""),
  set: (id) => {
    wantedId.value = id;
  },
});

/** What the last change of the list did, read out for users of a screen reader. */
const outcome = ref("");
const isSelfMissing = computed(() => {
  const ownId = profile.value?.id;
  return !props.isOwner && ownId !== undefined && !(ownId in people.value);
});

/** What the user may hand out, and what the person has already. */
function listOptions(userId: string): Record<string, string> {
  const saved = props.sharing.people.find(({ id }) => id === userId)?.permissions ?? [];
  const names = messages.value.sharing.permissions;
  return Object.fromEntries(
    SHARED_PERMISSIONS.filter(
      (permission) => props.ownPermissions.includes(permission) || saved.includes(permission),
    ).map((permission) => [permission, names[permission]]),
  );
}

function setPermissions(userId: string, chosen: readonly string[]): void {
  const permissions = SHARED_PERMISSIONS.filter((permission) => chosen.includes(permission));
  people.value = { ...people.value, [userId]: permissions };
}

/** The button that was pressed can be gone. */
async function focusPicker(): Promise<void> {
  await nextTick();
  picker.value?.querySelector("select")?.focus();
}

async function add(): Promise<void> {
  const user = users.value.get(candidateId.value);
  if (user && !isFull.value) {
    people.value = { ...people.value, [user.id]: [] };
    outcome.value = messages.value.sharing.people.added(user.name);
    wantedId.value = "";
  }
  await focusPicker();
}

async function remove(user: { id: string; name: string }): Promise<void> {
  people.value = Object.fromEntries(Object.entries(people.value).filter(([id]) => id !== user.id));
  outcome.value = messages.value.sharing.people.removed(user.name);
  await focusPicker();
}
</script>

<template>
  <div role="group" :aria-labelledby="titleId" class="space-y-3 text-sm">
    <div class="space-y-1">
      <p :id="titleId" class="font-medium">{{ messages.sharing.people.title }}</p>
      <p class="text-muted-foreground">{{ messages.sharing.people.detail }}</p>
      <p v-if="isSelfMissing">{{ messages.sharing.people.self }}</p>
    </div>
    <p role="status" class="sr-only">{{ outcome }}</p>

    <p v-if="rows.length === 0">{{ messages.sharing.people.empty }}</p>
    <ul v-else class="divide-y border-y">
      <li v-for="{ user, permissions } in rows" :key="user.id" class="space-y-3 py-3">
        <div class="flex items-start justify-between gap-3">
          <UserCell :user="user" class="min-w-0" />
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="touch-target"
            :aria-label="messages.sharing.people.removeNamed(user.name)"
            @click="remove(user)"
          >
            {{ messages.sharing.people.remove }}
          </Button>
        </div>
        <CheckboxGroup
          v-if="Object.keys(listOptions(user.id)).length > 0"
          :model-value="permissions"
          :name="messages.sharing.people.permissions(user.name)"
          :options="listOptions(user.id)"
          @update:model-value="setPermissions(user.id, $event)"
        />
      </li>
    </ul>

    <p v-if="isFull">{{ messages.sharing.people.full(MOST_PAGE_PEOPLE) }}</p>
    <div ref="picker" class="flex flex-wrap items-end gap-2">
      <SelectField
        v-model="candidateId"
        class="min-w-0 flex-1 basis-60"
        :name="messages.sharing.people.person"
        :options="candidates"
        :error="error"
      />
      <Button
        type="button"
        variant="outline"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isFull || !candidateId"
        @click="add"
      >
        <UserPlus aria-hidden="true" />
        {{ messages.sharing.people.add }}
      </Button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { X } from "@lucide/vue";

import { transitionCheckMessages } from "~/messages/transitionChecks";
import { transitionMessages } from "~/messages/transitions";

/**
 * The selected transition: who may use it, and its deletion. The slot holds each further part of a
 * transition, as a `<section>` of its own between the two. Give it the ID of the transition as its `key`.
 */
const props = defineProps<{
  transition: NamedTransition;
  /** Who has the transition. Absent until it is known. */
  roles: TransitionRole[] | undefined;
  /** Why `roles` is not loaded. */
  rolesFailure: unknown;
  canReadGrants: boolean;
  canGrant: boolean;
  canManage: boolean;
  /** The address of the matrix. */
  permissionsPath: string;
  /** The address of the page that checks a transition. */
  checkPath: string;
  remove: () => Promise<void>;
}>();
const emit = defineEmits<{ close: []; retry: [] }>();

defineSlots<{ default?(): unknown }>();

const messages = useMessages(transitionMessages);
const checkTexts = useMessages(transitionCheckMessages);
const { describeConditions } = useTransitionTexts();
const titleId = useId();
const heading = useTemplateRef("heading");

const query = computed(() => ({ from: props.transition.from.id, to: props.transition.to.id }));
/** The matrix with nothing but this transition. */
const permissionsLink = computed(() => ({ path: props.permissionsPath, query: query.value }));
const checkLink = computed(() => ({ path: props.checkPath, query: query.value }));
const question = computed(() => {
  const { name } = props.transition;
  const { question: ask, questionUnused, questionUnknown } = messages.value.remove;
  if (!props.roles) return questionUnknown(name);
  if (props.roles.length === 0) return questionUnused(name);
  return ask(name, props.roles.map((role) => role.name).join(", "));
});

defineExpose({
  focus: () => heading.value?.focus(),
  /** Brings the panel into sight without moving the focus. */
  reveal: () => heading.value?.scrollIntoView({ block: "nearest" }),
});
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-6 rounded-md border p-4">
    <div class="flex items-start justify-between gap-4">
      <h3
        :id="titleId"
        ref="heading"
        tabindex="-1"
        class="min-w-0 text-lg font-semibold wrap-anywhere"
      >
        {{ transition.name }}
      </h3>
      <Button
        type="button"
        variant="ghost"
        size="icon-sm"
        class="touch-target"
        :aria-label="messages.selected.close"
        @click="emit('close')"
      >
        <X aria-hidden="true" />
      </Button>
    </div>

    <section class="space-y-3 text-sm">
      <h4 class="font-medium">{{ messages.selected.roles }}</h4>
      <p v-if="!canReadGrants">{{ messages.selected.notPermitted }}</p>
      <LoadFailure v-else-if="rolesFailure" :error="rolesFailure" @retry="emit('retry')" />
      <p v-else-if="!roles" role="status" class="text-muted-foreground">
        {{ messages.selected.loading }}
      </p>
      <template v-else>
        <ul v-if="roles.length > 0" class="divide-y border-y">
          <li
            v-for="role in roles"
            :key="role.id"
            class="flex flex-wrap justify-between gap-x-4 py-2"
          >
            <span class="font-medium wrap-anywhere">{{ role.name }}</span>
            <span class="text-muted-foreground">{{ describeConditions(role.conditions) }}</span>
          </li>
        </ul>
        <p v-else>
          {{ messages.selected.nobody }}
          <template v-if="!canGrant">{{ messages.selected.askManager }}</template>
        </p>
        <NuxtLink
          :to="permissionsLink"
          class="inline-flex touch-target items-center rounded-sm font-medium underline underline-offset-4"
        >
          {{ canGrant ? messages.selected.openPermissions : messages.selected.seePermissions }}
        </NuxtLink>
      </template>
    </section>

    <slot />
    <NuxtLink
      :to="checkLink"
      class="inline-flex touch-target items-center rounded-sm text-sm font-medium underline underline-offset-4"
    >
      {{ checkTexts.open }}
    </NuxtLink>

    <RowAction
      v-if="canManage"
      :label="messages.remove.submit"
      :subject="transition.name"
      :question="question"
      :run="remove"
    />
  </section>
</template>

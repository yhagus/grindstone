<script setup lang="ts">
import { intakeMessages } from "~/messages/intake";

/** The open forms of a project, each with a link to fill it in. */
const props = defineProps<{ workspace: { id: string; slug: string }; project: PlanningProject }>();

const messages = useMessages(intakeMessages);
const { forms, failure, reload } = useIntakeForms(props.workspace.id, props.project.id);
useLiveReload(props.workspace.id, reload, { isReadOnReturn: true });

const openForms = computed(() => forms.value?.filter(({ isOpen }) => isOpen));
const intakePath = computed(() => toIntakePath(props.workspace.slug, props.project));
</script>

<template>
  <LoadFailure v-if="failure" :error="failure" @retry="reload" />
  <p v-else-if="!openForms" role="status" class="text-muted-foreground">
    {{ messages.forms.loading }}
  </p>
  <p v-else-if="openForms.length === 0" class="text-muted-foreground">
    {{ messages.start.noForms }}
  </p>
  <ul v-else :aria-label="messages.start.forms" class="max-w-3xl divide-y border-y text-sm">
    <li v-for="form in openForms" :key="form.id" class="space-y-1 py-3">
      <NuxtLink
        :to="`${intakePath}/submit/${form.id}`"
        class="inline-flex touch-target items-center rounded-sm font-medium wrap-anywhere underline-offset-4 hover:underline"
      >
        {{ form.name }}
      </NuxtLink>
      <p
        v-if="form.description"
        class="line-clamp-3 wrap-anywhere whitespace-pre-line text-muted-foreground"
      >
        {{ form.description }}
      </p>
    </li>
  </ul>
</template>

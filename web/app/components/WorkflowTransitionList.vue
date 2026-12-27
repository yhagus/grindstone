<script setup lang="ts">
import { transitionRequirementMessages } from "~/messages/transitionRequirements";
import { transitionMessages } from "~/messages/transitions";

/**
 * Every transition of a workflow, to select one. It says the same as the drawing. `roles` holds who has each
 * transition, and is absent while the user cannot know.
 */
const props = defineProps<{
  transitions: readonly NamedTransition[];
  selectedId: string | undefined;
  roles: ReadonlyMap<string, TransitionRole[]> | undefined;
  /** The transitions whose requirements the user changed without saving. */
  editedIds: ReadonlySet<string>;
}>();
const emit = defineEmits<{ select: [transitionId: string] }>();

const messages = useMessages(transitionMessages);
const requirementTexts = useMessages(transitionRequirementMessages);
const frame = useTemplateRef("frame");

function findButton(transitionId: string): HTMLElement | null | undefined {
  return frame.value?.querySelector<HTMLElement>(`[data-transition="${transitionId}"]`);
}

function describeRoles(transitionId: string): string | undefined {
  if (!props.roles) return undefined;
  const names = props.roles.get(transitionId)?.map(({ name }) => name);
  return names ? messages.value.list.roles(names.join(", ")) : messages.value.list.nobody;
}

watch(
  () => props.selectedId,
  async (transitionId) => {
    if (!transitionId) return;
    await nextTick();
    const button = findButton(transitionId);
    if (frame.value && button) revealInFrame(frame.value, button);
  },
);

defineExpose({
  /** Moves the focus to the button of the transition. */
  focus: (transitionId: string) => findButton(transitionId)?.focus(),
});
</script>

<template>
  <p v-if="transitions.length === 0" class="text-sm">{{ messages.list.empty }}</p>
  <div v-else ref="frame" class="max-h-[60dvh] overflow-y-auto rounded-md border p-1">
    <ul class="divide-y">
      <li v-for="{ id, name, transition } in transitions" :key="id">
        <button
          type="button"
          :data-transition="id"
          :aria-pressed="id === selectedId"
          class="flex touch-target w-full flex-wrap items-baseline justify-between gap-x-4 rounded-sm border-l-4 border-transparent px-3 py-2 text-left text-sm hover:bg-accent aria-pressed:border-primary aria-pressed:bg-accent"
          @click="emit('select', id)"
        >
          <span class="min-w-0">
            <span class="font-medium wrap-anywhere">{{ name }}</span>
            <span v-if="roles" class="block wrap-anywhere text-muted-foreground">{{
              describeRoles(id)
            }}</span>
            <span
              v-if="transition.requirements.length > 0 || editedIds.has(id)"
              class="block text-muted-foreground"
            >
              {{ requirementTexts.count(transition.requirements.length) }}
              <span v-if="editedIds.has(id)" class="font-medium text-foreground">
                · {{ messages.list.unsaved }}
              </span>
            </span>
          </span>
          <!-- aria-pressed says the same to readers of screens. -->
          <span v-if="id === selectedId" aria-hidden="true" class="text-xs font-medium">{{
            messages.list.selected
          }}</span>
        </button>
      </li>
    </ul>
  </div>
</template>

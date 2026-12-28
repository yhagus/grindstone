<script setup lang="ts">
import { workItemGanttMessages } from "~/messages/workItemGantt";
import type { DrawnLink } from "~/utils/savedViews";

/**
 * Chooses which kinds of relationships a Gantt draws, and which end of each comes first. Each change counts at
 * once. A kind that is gone stays until the user removes it.
 */
const props = defineProps<{ workspaceId: string }>();
const links = defineModel<readonly DrawnLink[] | undefined>({ required: true });

type Choice = "" | DrawnLink["first"];

const messages = useMessages(workItemGanttMessages);
const { entries, failure, reload } = useRelationshipKinds(props.workspaceId);
const frame = useTemplateRef("frame");

const kinds = computed(() => entries.value?.filter(({ isDirectional }) => isDirectional) ?? []);
const chosen = computed(() => links.value ?? listStandardLinks(kinds.value));
const goneIds = computed(() =>
  chosen.value.flatMap(({ kindId }) =>
    kinds.value.some(({ id }) => id === kindId) ? [] : [kindId],
  ),
);

function readChoice(kindId: string): Choice {
  return chosen.value.find((link) => link.kindId === kindId)?.first ?? "";
}

function choose(kindId: string, first: Choice): void {
  const others = chosen.value.filter((link) => link.kindId !== kindId);
  links.value = first ? [...others, { kindId, first }] : others;
}

function listChoices({ name, inverseName }: RelationshipKind): Record<Choice, string> {
  const { hidden, first } = messages.value.links;
  return { "": hidden, outward: first(name), inward: first(inverseName) };
}

async function leave(change: () => void): Promise<void> {
  change();
  await nextTick();
  // The button is gone with what it was about.
  frame.value?.querySelector<HTMLElement>("select")?.focus();
}
</script>

<template>
  <LoadFailure v-if="failure" :error="failure" @retry="reload" />
  <div v-else-if="entries" ref="frame" class="max-w-lg space-y-3">
    <p class="text-sm text-muted-foreground">
      {{ kinds.length > 0 ? messages.links.hint : messages.links.none }}
    </p>
    <SelectField
      v-for="kind in kinds"
      :key="kind.id"
      :model-value="readChoice(kind.id)"
      :name="messages.links.kind(kind.name, kind.inverseName)"
      :options="listChoices(kind)"
      @update:model-value="choose(kind.id, $event)"
    />
    <div v-for="kindId in goneIds" :key="kindId" class="flex flex-wrap items-center gap-2 text-sm">
      <p class="text-destructive">{{ messages.links.gone }}</p>
      <Button
        type="button"
        variant="outline"
        size="sm"
        class="touch-target"
        @click="leave(() => choose(kindId, ''))"
      >
        {{ messages.links.remove }}
      </Button>
    </div>
    <Button
      v-if="links"
      type="button"
      variant="outline"
      size="sm"
      class="touch-target"
      @click="leave(() => (links = undefined))"
    >
      {{ messages.links.reset }}
    </Button>
    <p v-else class="text-sm text-muted-foreground">{{ messages.links.standard }}</p>
  </div>
</template>

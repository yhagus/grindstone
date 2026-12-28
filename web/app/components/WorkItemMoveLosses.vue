<script setup lang="ts">
import { workItemMoveMessages } from "~/messages/workItemMoves";

/**
 * Lists what the work items lose in a move, and lets the user accept that. What they may not view is only
 * a number.
 */
const props = defineProps<{
  impact: WorkItemMoveImpact;
  /** Whether to mark that the losses are not accepted yet. */
  wasTried: boolean;
}>();
const isAccepted = defineModel<boolean>({ required: true });

const messages = useMessages(workItemMoveMessages);
const titleId = useId();
const acceptId = useId();
const errorId = useId();

const losses = computed(() =>
  props.impact.discarded.map(({ key, name, items }) => ({
    // The API names what is lost, and two people can have the same name.
    name: `${nameKind(key)}: ${name}`,
    items: messages.value.items(items),
  })),
);
const isMissing = computed(() => props.wasTried && !isAccepted.value);

function nameKind(key: string): string {
  const { label, estimate, cycle, module, assignee, field } = messages.value.losses;
  if (key === "labels") return label;
  if (key === "estimate") return estimate;
  if (key === "cycles") return cycle;
  if (key === "modules") return module;
  return key === "assignees" ? assignee : field;
}
</script>

<template>
  <div role="group" :aria-labelledby="titleId" class="space-y-3 text-sm">
    <div class="space-y-1">
      <h3 :id="titleId" class="font-semibold">{{ messages.losses.title }}</h3>
      <p class="text-muted-foreground">{{ messages.losses.detail }}</p>
    </div>
    <ul class="divide-y border-y">
      <li
        v-for="({ name, items }, index) in losses"
        :key="index"
        class="flex flex-wrap justify-between gap-x-4 py-2"
      >
        <span class="min-w-0 wrap-anywhere">{{ name }}</span>
        <span class="text-muted-foreground">{{ items }}</span>
      </li>
      <li v-if="impact.hiddenDiscarded > 0" class="py-2 text-muted-foreground">
        {{ messages.losses.hidden(impact.hiddenDiscarded) }}
      </li>
    </ul>
    <div class="flex items-center gap-2">
      <Checkbox
        :id="acceptId"
        v-model="isAccepted"
        :aria-invalid="isMissing ? true : undefined"
        :aria-describedby="isMissing ? errorId : undefined"
      />
      <Label :for="acceptId" class="touch-target min-w-0 font-normal wrap-anywhere">
        {{ messages.losses.accept }}
      </Label>
    </div>
    <p v-if="isMissing" :id="errorId" class="text-destructive">{{ messages.losses.missing }}</p>
  </div>
</template>

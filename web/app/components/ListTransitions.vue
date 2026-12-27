<script setup lang="ts">
import { transitionMessages } from "~/messages/transitions";

/** Which transitions the user may make in a list, from their own grants there. */
const props = defineProps<{ workflow: NonNullable<ListWorkflow["workflow"]> }>();

const messages = useMessages(transitionMessages);
const { describeConditions } = useTransitionTexts();
const titleId = useId();

const permitted = computed(() =>
  listTransitions(props.workflow).filter(({ transition }) => transition.conditions.length > 0),
);
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-2">
    <h3 :id="titleId" class="font-semibold">{{ messages.ofList.title }}</h3>
    <p v-if="workflow.transitions.length === 0" class="text-sm">
      {{ messages.ofList.noTransitions }}
    </p>
    <p v-else-if="permitted.length === 0" class="text-sm">{{ messages.ofList.none }}</p>
    <ul v-else class="divide-y border-y text-sm">
      <li
        v-for="{ id, name, transition } in permitted"
        :key="id"
        class="flex flex-wrap justify-between gap-x-4 py-2"
      >
        <span class="font-medium wrap-anywhere">{{ name }}</span>
        <span class="text-muted-foreground">{{ describeConditions(transition.conditions) }}</span>
      </li>
    </ul>
  </section>
</template>

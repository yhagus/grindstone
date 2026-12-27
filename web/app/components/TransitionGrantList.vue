<script setup lang="ts">
import { commonMessages } from "~/messages/common";
import { transitionMessages } from "~/messages/transitions";

/**
 * The transitions that `grants` give, by workflow and with the names of their statuses. Who may not read the
 * workflows sees how many there are. The same stands there until the names are loaded.
 */
const props = defineProps<{ grants: WorkspaceGrant[] }>();

const messages = useMessages(transitionMessages);
const common = useMessages(commonMessages);
const { describeConditions } = useTransitionTexts();
const { find, failure, reload } = useTransitionNames();

const transitions = computed(() =>
  [...Map.groupBy(props.grants, ({ target }) => target)].map(([target, grants]) => ({
    target,
    known: find(target),
    conditions: describeConditions(
      readConditionChoice(toConditionChoice(grants.map(({ condition }) => condition))),
    ),
  })),
);
const workflows = computed(() => {
  const named = transitions.value.flatMap(({ target, known, conditions }) =>
    known ? [{ target, conditions, ...known }] : [],
  );
  return [...Map.groupBy(named, ({ workflowName }) => workflowName)];
});
const unnamed = computed(() => {
  const unknown = transitions.value.filter(({ known }) => !known);
  return [...Map.groupBy(unknown, ({ conditions }) => conditions)];
});
</script>

<template>
  <div class="space-y-2 text-sm text-muted-foreground">
    <div v-for="[workflow, named] in workflows" :key="workflow" class="space-y-1">
      <p class="font-medium wrap-anywhere">{{ workflow }}</p>
      <ul class="ms-4 space-y-1">
        <li v-for="{ target, name, conditions } in named" :key="target" class="wrap-anywhere">
          {{ name }}: {{ conditions }}
        </li>
      </ul>
    </div>
    <ul v-if="unnamed.length > 0" class="space-y-1">
      <li v-for="[conditions, unknown] in unnamed" :key="conditions">
        {{ messages.unnamed(unknown.length) }}: {{ conditions }}
      </li>
    </ul>
    <div v-if="failure" class="flex flex-wrap items-center gap-2">
      <p role="status">{{ messages.ofRole.namesFailed }}</p>
      <Button type="button" variant="outline" size="sm" class="touch-target" @click="reload">
        {{ common.tryAgain }}
      </Button>
    </div>
  </div>
</template>

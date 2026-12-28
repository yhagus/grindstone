<script setup lang="ts">
import { workItemViewMessages } from "~/messages/workItemViews";

/** Puts the tabs in order without a drag. Each move is saved at once, because it concerns nobody else. */
const props = defineProps<{ view: OpenView }>();
/** The user goes to one of the tabs. */
const emit = defineEmits<{ opened: [] }>();

const messages = useMessages(workItemViewMessages);
const { describeViewError } = useViewErrors();
const { views } = props.view;
const problem = ref<string>();

const items = computed(() => (views.value ?? []).map(({ id, name }) => ({ id, label: name })));

async function move(viewId: string, step: -1 | 1): Promise<void> {
  const ids = items.value.map(({ id }) => id);
  problem.value = undefined;
  try {
    await props.view.arrange(moveAmong(ids, ids, viewId, step));
  } catch (failure) {
    problem.value = `${messages.value.arrange.failed} ${describeViewError(failure)}`;
  }
}
</script>

<template>
  <div class="space-y-3">
    <p v-if="problem" role="alert" class="text-sm text-destructive">{{ problem }}</p>
    <ArrangeableList :title="messages.arrange.list" :items="items" @move="move">
      <template #label="{ item }">
        <NuxtLink
          :to="view.linkTo(item.id)"
          class="inline-flex touch-target items-center rounded-sm underline-offset-4 hover:underline"
          @click="emit('opened')"
          >{{ item.label }}</NuxtLink
        >
      </template>
    </ArrangeableList>
  </div>
</template>

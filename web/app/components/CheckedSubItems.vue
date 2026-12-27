<script setup lang="ts">
import { Plus } from "@lucide/vue";

import { transitionCheckMessages } from "~/messages/transitionChecks";

/** The sub-items of a work item that exists only on the page, each with a status. */
const props = defineProps<{ statuses: readonly WorkflowStatus[] }>();
const children = defineModel<readonly SubItemDraft[]>({ required: true });

const messages = useMessages(transitionCheckMessages);
const titleId = useId();
const list = useTemplateRef("list");
const heading = useTemplateRef("heading");
const idPrefix = useId();
let addedCount = 0;
const isFull = computed(() => children.value.length >= MOST_CHECKED_CHILDREN);
const statusOptions = computed<Record<string, string>>(() =>
  Object.fromEntries(props.statuses.map(({ id, name }) => [id, name])),
);

async function add(): Promise<void> {
  if (isFull.value) return;
  addedCount += 1;
  const id = `${idPrefix}-${addedCount}`;
  const child = { id, title: "", statusId: props.statuses[0]?.id ?? "" };
  children.value = [...children.value, child];
  await nextTick();
  const titles = list.value?.querySelectorAll<HTMLInputElement>("input[name='sub-item-title']");
  titles?.item(titles.length - 1).focus();
}

function change(id: string, edits: Partial<Omit<SubItemDraft, "id">>): void {
  children.value = children.value.map((child) =>
    child.id === id ? { ...child, ...edits } : child,
  );
}

function remove(id: string): void {
  children.value = children.value.filter((child) => child.id !== id);
  // The button that has the focus goes.
  heading.value?.focus();
}
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-3">
    <h3 :id="titleId" ref="heading" tabindex="-1" class="text-sm font-medium">
      {{ messages.children.title }}
    </h3>
    <p v-if="children.length === 0" class="text-sm">{{ messages.children.none }}</p>
    <ul v-else ref="list" class="divide-y border-y">
      <li v-for="(child, index) in children" :key="child.id" class="py-3">
        <div
          role="group"
          :aria-label="messages.children.item(index + 1)"
          class="grid items-start gap-3 sm:grid-cols-[1fr_1fr_auto]"
        >
          <TextField
            :model-value="child.title"
            :label="messages.children.name"
            name="sub-item-title"
            autocomplete="off"
            maxlength="255"
            :placeholder="messages.children.item(index + 1)"
            @update:model-value="change(child.id, { title: $event })"
          />
          <SelectField
            :model-value="child.statusId"
            :name="messages.children.status"
            :options="statusOptions"
            @update:model-value="change(child.id, { statusId: $event })"
          />
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="touch-target justify-self-start sm:mt-6"
            :aria-label="`${messages.children.remove}: ${messages.children.item(index + 1)}`"
            @click="remove(child.id)"
          >
            {{ messages.children.remove }}
          </Button>
        </div>
      </li>
    </ul>
    <p v-if="isFull" class="text-sm">{{ messages.children.full(MOST_CHECKED_CHILDREN) }}</p>
    <Button v-else type="button" variant="outline" size="sm" class="touch-target" @click="add">
      <Plus aria-hidden="true" />
      {{ messages.children.add }}
    </Button>
  </section>
</template>

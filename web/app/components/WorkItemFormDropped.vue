<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { workItemCreationMessages } from "~/messages/workItemCreation";

/** Says what the draft or template of a form has that the user cannot set in the list now. */
const props = defineProps<{ form: WorkItemForm }>();

const messages = useMessages(workItemCreationMessages);
const { nameField } = useWorkItemFieldNames();

const dropped = computed(() =>
  props.form.dropped.map(({ key, name }) => {
    const field = nameField(key);
    // The name of a custom field is all there is to say about its value.
    if (field === undefined) return name || key;
    return name ? `${field}: ${name}` : field;
  }),
);
</script>

<template>
  <Alert v-if="dropped.length > 0 || form.hasHiddenDropped">
    <CircleAlert aria-hidden="true" />
    <AlertDescription>
      <template v-if="dropped.length > 0">
        <p>{{ messages.dropped.title }}</p>
        <ul class="list-disc pl-5 text-foreground">
          <li v-for="(text, index) in dropped" :key="index" class="wrap-anywhere">{{ text }}</li>
        </ul>
      </template>
      <p v-if="form.hasHiddenDropped">{{ messages.dropped.hidden }}</p>
    </AlertDescription>
  </Alert>
</template>

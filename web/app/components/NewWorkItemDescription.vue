<script setup lang="ts">
import { workItemMessages } from "~/messages/workItems";

/**
 * The description of a work item that does not exist yet. It can mention people but no files, which only an
 * existing work item has. The people of a draft get their names from those who can be mentioned.
 */
const props = defineProps<{
  workspaceId: string;
  listId: string;
  error?: string;
  isDisabled?: boolean;
}>();
const model = defineModel<string>({ required: true });

const messages = useMessages(workItemMessages);
const { people, hasStaleReferences } = useNewDescription(props.workspaceId, () => props.listId);
</script>

<template>
  <RichTextField
    v-model="model"
    :label="messages.fields.description"
    name="description"
    surface="description"
    :most-characters="MOST_DESCRIPTION_CHARACTERS"
    :error="error"
    :is-disabled="isDisabled"
    :mentions="people"
    :mention-place="{ workspaceId, listId }"
  />
  <p v-if="hasStaleReferences(model)" role="status" class="text-sm text-muted-foreground">
    {{ messages.create.staleReferences }}
  </p>
</template>

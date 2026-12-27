<script setup lang="ts">
import { projectMessages } from "~/messages/projects";

/** What a project is called, for the forms that create or change one. */
defineProps<{
  identifierHint: string;
  nameError?: string;
  identifierError?: string;
  descriptionError?: string;
}>();
const name = defineModel<string>("name", { required: true });
/** As the user typed it. Only its looks are in capitals, so that the cursor stays in its place. */
const identifier = defineModel<string>("identifier", { required: true });
const description = defineModel<string>("description", { required: true });
const icon = defineModel<string>("icon", { required: true });

const messages = useMessages(projectMessages);
const descriptionId = useId();
const descriptionErrorId = useId();
</script>

<template>
  <TextField
    v-model="name"
    :label="messages.fields.name"
    name="name"
    autocomplete="off"
    :error="nameError"
  />
  <TextField
    v-model="identifier"
    :label="messages.fields.identifier"
    name="identifier"
    autocomplete="off"
    autocapitalize="characters"
    spellcheck="false"
    maxlength="10"
    class="uppercase"
    :hint="identifierHint"
    :error="identifierError"
  />
  <div class="space-y-2">
    <Label :for="descriptionId">{{ messages.fields.description }}</Label>
    <Textarea
      :id="descriptionId"
      v-model="description"
      name="description"
      :aria-invalid="Boolean(descriptionError)"
      :aria-describedby="descriptionError ? descriptionErrorId : undefined"
    />
    <p v-if="descriptionError" :id="descriptionErrorId" class="text-sm text-destructive">
      {{ descriptionError }}
    </p>
  </div>
  <TreeIconField v-model="icon" kind="project" />
</template>

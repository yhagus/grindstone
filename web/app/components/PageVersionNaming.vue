<script setup lang="ts">
import { pageVersionMessages } from "~/messages/pageVersions";

/** Keeps what is on the page now as a version with a name. */
const props = defineProps<{ workspaceId: string; pageId: string }>();
const emit = defineEmits<{ named: [name: string] }>();

const messages = useMessages(pageVersionMessages);
const titleId = useId();
const { nameCurrent } = usePageVersions(props.workspaceId, props.pageId);

async function send(name: string): Promise<void> {
  await nameCurrent(name);
  emit("named", name);
}
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-3 border-y py-4">
    <div class="space-y-1">
      <h3 :id="titleId" class="font-semibold">{{ messages.naming.title }}</h3>
      <p class="text-sm text-muted-foreground">{{ messages.naming.detail }}</p>
    </div>
    <PageVersionNameForm
      :label="messages.naming.label"
      :hint="messages.naming.hint"
      :submit-text="messages.naming.submit"
      :send="send"
    />
  </section>
</template>

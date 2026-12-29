<script setup lang="ts">
import { Collaboration } from "@tiptap/extension-collaboration";
import { CollaborationCaret } from "@tiptap/extension-collaboration-caret";
import { StarterKit } from "@tiptap/starter-kit";
import { EditorContent, useEditor } from "@tiptap/vue-3";

const props = defineProps<{
  serverUrl: string;
  documentId: string;
  token: string;
  userName: string;
}>();
const emit = defineEmits<{ leave: [] }>();

const {
  doc,
  awareness,
  participants,
  connection,
  connectionText,
  editsText,
  hasUnsavedEdits,
  isReadOnly,
  canEdit,
  connect,
  disconnect,
} = useSharedDocument(props);

const editor = useEditor({
  editable: false,
  editorProps: {
    attributes: { role: "textbox", "aria-multiline": "true", "aria-label": "Document text" },
  },
  extensions: [
    // Yjs brings its own history, and a trailing node added by every participant would pile up.
    StarterKit.configure({ undoRedo: false, trailingNode: false }),
    Collaboration.configure({ document: doc }),
    // Others see the name and color that the server knows, not these.
    CollaborationCaret.configure({
      provider: { awareness },
      user: { name: props.userName, color: "#475467" },
    }),
  ],
});

watchEffect(() => editor.value?.setEditable(canEdit.value, false));

onMounted(connect);
</script>

<template>
  <section :aria-label="`Document ${documentId}`">
    <p class="status" role="status">
      <span class="badge" :data-connection="connection">{{ connectionText }}</span>
      <span class="badge" :data-unsaved="hasUnsavedEdits">{{ editsText }}</span>
      <span v-if="isReadOnly" class="badge">Read-only</span>
    </p>

    <ul class="participants" aria-label="Participants">
      <li v-for="participant in participants" :key="participant.clientId">
        <span class="dot" :style="{ backgroundColor: participant.color }" aria-hidden="true" />
        {{ participant.name }}<template v-if="participant.isThisWindow"> (this window)</template>
      </li>
    </ul>

    <EditorContent :editor="editor" class="text" />

    <div class="actions">
      <button v-if="connection === 'connected'" type="button" @click="disconnect">
        Disconnect
      </button>
      <button v-else type="button" @click="connect">Connect now</button>
      <button type="button" @click="emit('leave')">
        {{ hasUnsavedEdits ? "Leave and discard unsaved edits" : "Leave" }}
      </button>
    </div>
  </section>
</template>

<script setup lang="ts">
import { attachmentMessages } from "~/messages/attachments";

/** Lets the user choose files for an open work item, page or request, and says first which ones fit. */
defineProps<{
  limits: FileLimits;
  /** Whether the user holds files over the section. */
  isDropTarget: boolean;
}>();
const emit = defineEmits<{ choose: [files: readonly File[]] }>();

const messages = useMessages(attachmentMessages);
const { formatSize } = useFileSizes();
const rulesId = useId();
const input = useTemplateRef("input");

function handleChoice(): void {
  if (!input.value) return;
  emit("choose", [...(input.value.files ?? [])]);
  // Otherwise the same file could not be chosen again.
  input.value.value = "";
}
</script>

<template>
  <div
    class="space-y-3 rounded-md border border-dashed p-3 transition-colors"
    :class="isDropTarget ? 'border-theme bg-theme-subtle' : 'border-border-high'"
  >
    <div class="flex flex-wrap items-center gap-2">
      <Button
        type="button"
        variant="outline"
        size="sm"
        class="touch-target"
        :aria-describedby="rulesId"
        @click="input?.click()"
      >
        {{ messages.add.choose }}
      </Button>
      <p
        class="pointer-coarse:hidden"
        :class="isDropTarget ? 'text-theme-text' : 'text-muted-foreground'"
      >
        {{ isDropTarget ? messages.add.dropNow : messages.add.drop }}
      </p>
      <input
        ref="input"
        type="file"
        multiple
        hidden
        :accept="toAcceptedFiles(limits.allowedTypes)"
        @change="handleChoice"
      />
    </div>
    <ul :id="rulesId" class="space-y-1 text-xs text-muted-foreground">
      <li>{{ messages.add.largest(formatSize(limits.maxFileBytes)) }}</li>
      <li v-if="limits.availableBytes !== undefined">
        {{ messages.add.room(formatSize(limits.availableBytes)) }}
      </li>
      <li class="wrap-anywhere">{{ messages.add.types(nameFileTypes(limits.allowedTypes)) }}</li>
    </ul>
  </div>
</template>

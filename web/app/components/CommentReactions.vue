<script setup lang="ts">
import { SmilePlus } from "@lucide/vue";
import { PopoverContent, PopoverPortal, PopoverRoot, PopoverTrigger } from "reka-ui";

import { commentMessages } from "~/messages/comments";

/** The reactions to a comment, each with its count, and the choice of another one. */
const props = defineProps<{ comment: WorkItemComment; isLocked: boolean }>();
const emit = defineEmits<{ react: [reaction: ReactionName, isOn: boolean] }>();

const messages = useMessages(commentMessages);
const isChoosing = ref(false);

const counted = computed(() =>
  REACTIONS.flatMap(({ name, sign }) => {
    const found = props.comment.reactions.find(({ reaction }) => reaction === name);
    if (!found) return [];
    const { names, count: describeCount } = messages.value.reactions;
    const label = describeCount(names[name], found.count);
    return { name, sign, label, count: found.count, isMine: found.isMine };
  }),
);

function isMine(name: ReactionName): boolean {
  return props.comment.reactions.some(({ reaction, isMine: isOwn }) => reaction === name && isOwn);
}

function toggle(name: ReactionName): void {
  isChoosing.value = false;
  if (!props.isLocked) emit("react", name, !isMine(name));
}
</script>

<template>
  <template v-for="{ name, sign, label, count, isMine: isOn } in counted" :key="name">
    <Button
      v-if="comment.canReact"
      type="button"
      variant="outline"
      size="sm"
      class="touch-target tabular-nums aria-disabled:opacity-50 aria-pressed:border-theme aria-pressed:bg-theme-subtle aria-pressed:text-theme-text"
      :aria-label="label"
      :aria-pressed="isOn"
      :aria-disabled="isLocked"
      @click="toggle(name)"
    >
      <span aria-hidden="true">{{ sign }}</span> {{ count }}
    </Button>
    <span
      v-else
      role="img"
      :aria-label="label"
      class="inline-flex h-6 items-center gap-1 rounded-sm border px-[5px] text-xs tabular-nums"
    >
      <span aria-hidden="true">{{ sign }}</span> {{ count }}
    </span>
  </template>
  <PopoverRoot v-if="comment.canReact" v-model:open="isChoosing">
    <PopoverTrigger as-child>
      <Button
        type="button"
        variant="ghost"
        size="icon-xs"
        class="touch-target"
        :aria-label="messages.reactions.add"
        :title="messages.reactions.add"
      >
        <SmilePlus aria-hidden="true" />
      </Button>
    </PopoverTrigger>
    <PopoverPortal>
      <PopoverContent
        :aria-label="messages.reactions.add"
        align="start"
        :side-offset="4"
        :collision-padding="8"
        class="workspace menu-surface z-50 flex max-w-[calc(100vw-1rem)] flex-wrap gap-1 rounded-2xl bg-popover p-2 text-popover-foreground shadow-menu outline-none"
      >
        <Button
          v-for="{ name, sign } in REACTIONS"
          :key="name"
          type="button"
          variant="ghost"
          size="icon"
          class="touch-target text-base aria-pressed:bg-theme-subtle"
          :aria-label="messages.reactions.names[name]"
          :title="messages.reactions.names[name]"
          :aria-pressed="isMine(name)"
          @click="toggle(name)"
        >
          <span aria-hidden="true">{{ sign }}</span>
        </Button>
      </PopoverContent>
    </PopoverPortal>
  </PopoverRoot>
</template>

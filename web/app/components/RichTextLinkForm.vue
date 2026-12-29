<script setup lang="ts">
import { ExternalLink } from "@lucide/vue";

import { buttonVariants } from "~/components/ui/button";
import { richTextMessages } from "~/messages/richText";

/** Asks for the address of a link in the editor. It is no `<form>`, because it can stand inside one. */
const props = defineProps<{
  /** The address of the link at the cursor, if there is one. */
  address: string | undefined;
}>();
const emit = defineEmits<{ apply: [address: string]; remove: []; close: [] }>();

const messages = useMessages(richTextMessages);
const frame = useTemplateRef("frame");
const typed = ref(props.address ?? "");
const isInvalid = ref(false);

onMounted(() => frame.value?.querySelector("input")?.focus());

/** The whole address, of which the user can leave out the start. */
function complete(address: string): string {
  if (/^(?:mailto|\w+:\/\/)/i.test(address)) return address;
  return /^[^\s/@]+@[^\s/@]+$/.test(address) ? `mailto:${address}` : `https://${address}`;
}

function apply(): void {
  const address = complete(typed.value.trim());
  isInvalid.value = !isLinkAddress(address) || !URL.canParse(address);
  if (!isInvalid.value) emit("apply", address);
}
</script>

<template>
  <div
    ref="frame"
    role="group"
    :aria-label="messages.link.title"
    class="flex flex-wrap items-end gap-2 border-b p-2"
    @keydown.esc.prevent="emit('close')"
  >
    <TextField
      v-model="typed"
      :label="messages.link.address"
      :error="isInvalid ? messages.link.invalid : undefined"
      inputmode="url"
      autocomplete="off"
      @keydown.enter.prevent="apply"
    />
    <Button type="button" variant="outline" class="touch-target" @click="apply">
      {{ messages.link.apply }}
    </Button>
    <template v-if="address">
      <a
        :href="address"
        target="_blank"
        rel="noopener noreferrer"
        :class="buttonVariants({ variant: 'outline', class: 'touch-target' })"
      >
        <ExternalLink aria-hidden="true" />{{ messages.link.open }}
      </a>
      <Button type="button" variant="outline" class="touch-target" @click="emit('remove')">
        {{ messages.link.remove }}
      </Button>
    </template>
    <Button type="button" variant="ghost" class="touch-target" @click="emit('close')">
      {{ messages.link.close }}
    </Button>
  </div>
</template>

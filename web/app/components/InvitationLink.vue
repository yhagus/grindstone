<script setup lang="ts">
import { invitationMessages } from "~/messages/invitations";

/** Shows the link of a new invitation for `email`, to copy and hand over. */
const props = defineProps<{ email: string; token: string }>();

const messages = useMessages(invitationMessages);
const link = computed(() => buildInvitationLink(props.token));
const copyResult = ref<"copied" | "notCopied">();

const id = useId();
const heading = useTemplateRef("heading");
const container = useTemplateRef("container");

async function handleCopy(): Promise<void> {
  copyResult.value = undefined;
  try {
    // Browsers leave `clipboard` out on plain HTTP, except on localhost. That throws here too.
    await navigator.clipboard.writeText(link.value);
    copyResult.value = "copied";
  } catch {
    // Focusing the field selects the whole link.
    container.value?.querySelector("input")?.focus();
    copyResult.value = "notCopied";
  }
}

function selectAll(event: FocusEvent): void {
  if (event.target instanceof HTMLInputElement) event.target.select();
}

// The form stays above, so a keyboard or screen reader continues at what it just created.
onMounted(() => heading.value?.focus());
</script>

<template>
  <section ref="container" class="space-y-4 rounded-lg border bg-card p-4">
    <h2 ref="heading" tabindex="-1" class="font-semibold wrap-anywhere outline-none">
      {{ messages.link.titleFor(email) }}
    </h2>
    <p :id="`${id}-warning`" class="text-sm">{{ messages.link.warning }}</p>
    <div class="space-y-2">
      <Label :for="id">{{ messages.link.label }}</Label>
      <Input
        :id="id"
        :model-value="link"
        readonly
        :aria-describedby="`${id}-warning`"
        @focus="selectAll"
      />
    </div>
    <div class="flex flex-wrap items-center gap-4">
      <Button variant="outline" @click="handleCopy">{{ messages.link.copy }}</Button>
      <p role="status" class="text-sm">{{ copyResult && messages.link[copyResult] }}</p>
    </div>
  </section>
</template>

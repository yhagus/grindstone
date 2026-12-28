<script setup lang="ts">
import { Plus } from "@lucide/vue";

import { buttonVariants } from "~/components/ui/button";
import { moduleMessages } from "~/messages/modules";

/**
 * Edits the links of a module. `refusal` is why the API refused the module last, `error` is what is wrong
 * with the links as a whole, and `hint` says which ones are saved now after somebody else changed them too.
 */
const props = defineProps<{ refusal: unknown; error?: string; hint?: string }>();
const links = defineModel<readonly ModuleLinkContent[]>({ required: true });

const messages = useMessages(moduleMessages);
const titleId = useId();
const list = useTemplateRef("list");
const addTrigger = useTemplateRef("addTrigger");
const isFull = computed(() => links.value.length >= MOST_MODULE_LINKS);

const rejected = computed(() => rejectedFields(props.refusal));
/** The IDs of the links in the order that the API refused, because the user can remove some since. */
const refusedIds = shallowRef<string[]>([]);
watch(
  () => props.refusal,
  () => {
    refusedIds.value = links.value.map(({ id }) => id);
  },
  // Before the errors show, and with the links that were sent.
  { immediate: true, flush: "sync" },
);

function explainUrl(linkId: string): string | undefined {
  const isRejected = rejected.value.includes(`links.${refusedIds.value.indexOf(linkId)}.url`);
  return isRejected ? messages.value.links.urlInvalid : undefined;
}

function nameLink({ title }: ModuleLinkContent, index: number): string {
  return title.trim() || messages.value.links.unnamed(index + 1);
}

function change(linkId: string, edits: Partial<ModuleLinkContent>): void {
  links.value = links.value.map((link) => (link.id === linkId ? { ...link, ...edits } : link));
}

async function add(): Promise<void> {
  if (isFull.value) return;
  links.value = [...links.value, startModuleLink()];
  await nextTick();
  const titles = list.value?.querySelectorAll<HTMLInputElement>("input[name='link-title']");
  titles?.item(titles.length - 1).focus();
}

async function remove(linkId: string): Promise<void> {
  links.value = links.value.filter(({ id }) => id !== linkId);
  await nextTick();
  addTrigger.value?.focus();
}
</script>

<template>
  <div role="group" :aria-labelledby="titleId" class="space-y-3 text-sm">
    <div class="space-y-1">
      <p :id="titleId" class="font-medium">{{ messages.links.title }}</p>
      <p class="text-muted-foreground">{{ messages.links.detail }}</p>
    </div>
    <ul v-if="links.length > 0" ref="list" class="divide-y border-y">
      <li v-for="(link, index) in links" :key="link.id" class="py-3">
        <div role="group" :aria-label="nameLink(link, index)" class="space-y-3">
          <div class="grid items-start gap-4 sm:grid-cols-2">
            <TextField
              :model-value="link.title"
              name="link-title"
              autocomplete="off"
              :label="messages.links.name"
              @update:model-value="change(link.id, { title: $event })"
            />
            <TextField
              :model-value="link.url"
              type="url"
              name="link-url"
              autocomplete="off"
              :label="messages.links.url"
              :error="explainUrl(link.id)"
              @update:model-value="change(link.id, { url: $event })"
            />
          </div>
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="touch-target"
            :aria-label="messages.links.removeNamed(nameLink(link, index))"
            @click="remove(link.id)"
          >
            {{ messages.links.remove }}
          </Button>
        </div>
      </li>
    </ul>
    <p v-if="hint" class="wrap-anywhere text-muted-foreground">{{ hint }}</p>
    <p v-if="error" class="text-destructive">{{ error }}</p>
    <p v-if="isFull">{{ messages.links.full(MOST_MODULE_LINKS) }}</p>
    <button
      ref="addTrigger"
      type="button"
      :class="
        buttonVariants({
          variant: 'outline',
          size: 'sm',
          class: 'touch-target aria-disabled:opacity-50',
        })
      "
      :aria-disabled="isFull"
      :aria-invalid="error ? true : undefined"
      @click="add"
    >
      <Plus aria-hidden="true" />
      {{ messages.links.add }}
    </button>
  </div>
</template>

<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import { pageVersionMessages } from "~/messages/pageVersions";

/** A version in the list, with what the user may do with it. */
const props = defineProps<{
  workspaceId: string;
  pageId: string;
  version: PageVersion;
  versionsPath: string;
  canEdit: boolean;
  canDelete: boolean;
  /** The version that the user wants to compare with another one. */
  chosen: PageVersion | undefined;
}>();
const emit = defineEmits<{
  choose: [];
  /** Says what became of the version. */
  changed: [text: string];
}>();

const messages = useMessages(pageVersionMessages);
const { nameVersion, explainRefusal } = usePageVersionTexts();
const { rename, remove } = usePageVersions(props.workspaceId, props.pageId);

const name = computed(() => nameVersion(props.version));
const isChosen = computed(() => props.chosen?.id === props.version.id);
const linkClass = buttonVariants({ variant: "outline", size: "sm", class: "touch-target" });

const panel = useTemplateRef<HTMLElement>("panel");
const trigger = useTemplateRef<HTMLElement>("trigger");
const { isOpen, open, close } = useEditPanel(panel, trigger, () => true);

async function changeName(newName: string): Promise<void> {
  await rename(props.version.id, newName);
  await close();
  const { renamed, removed } = messages.value.naming;
  emit("changed", newName ? renamed(newName) : removed);
}

async function handleRemove(): Promise<void> {
  const removedName = name.value;
  let isGone = false;
  try {
    await remove(props.version.id);
  } catch (failure) {
    if (!isRefusal(failure, "NOT_FOUND")) throw failure;
    isGone = true;
  }
  emit("changed", messages.value.remove[isGone ? "gone" : "done"](removedName));
}
</script>

<template>
  <div class="space-y-2">
    <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
      <h3 class="min-w-0 font-medium wrap-anywhere">
        <NuxtLink
          :to="`${versionsPath}/${version.id}`"
          class="inline-flex touch-target items-center rounded-sm underline underline-offset-4"
        >
          {{ name }}
        </NuxtLink>
      </h3>
      <PageVersionKind :kind="version.kind" />
    </div>
    <PageVersionFacts :version="version" />

    <div v-if="canEdit && isOpen" ref="panel" tabindex="-1" class="space-y-2 outline-none">
      <PageVersionNameForm
        :label="messages.naming.label"
        :submit-text="messages.naming.save"
        :name="version.name"
        :send="changeName"
      >
        <Button type="button" variant="outline" class="touch-target" @click="close">
          {{ messages.naming.cancel }}
        </Button>
      </PageVersionNameForm>
      <RowAction
        v-if="version.name"
        :label="messages.naming.remove"
        :subject="name"
        :question="messages.naming.removeHint"
        :run="() => changeName('')"
        :explain="explainRefusal"
      />
    </div>
    <div v-else class="flex flex-wrap items-start gap-2">
      <NuxtLink
        v-if="chosen && !isChosen"
        :to="toComparisonPath(versionsPath, orderVersions(chosen, version))"
        :aria-label="`${messages.choice.withThis}: ${name}`"
        :class="linkClass"
      >
        {{ messages.choice.withThis }}
      </NuxtLink>
      <template v-else-if="!isChosen">
        <NuxtLink
          :to="toComparisonPath(versionsPath, { from: version.id })"
          :aria-label="`${messages.choice[canEdit ? 'withNowToRestore' : 'withNow']}: ${name}`"
          :class="linkClass"
        >
          {{ messages.choice[canEdit ? "withNowToRestore" : "withNow"] }}
        </NuxtLink>
        <button
          type="button"
          :aria-label="`${messages.choice.start}: ${name}`"
          :class="linkClass"
          @click="emit('choose')"
        >
          {{ messages.choice.start }}
        </button>
      </template>
      <button
        v-if="canEdit"
        ref="trigger"
        type="button"
        :aria-label="`${version.name ? messages.naming.rename : messages.naming.give}: ${name}`"
        :class="linkClass"
        @click="open"
      >
        {{ version.name ? messages.naming.rename : messages.naming.give }}
      </button>
      <RowAction
        v-if="canDelete"
        :label="messages.remove.submit"
        :subject="name"
        :question="messages.remove.question(name)"
        :run="handleRemove"
        :explain="explainRefusal"
      />
    </div>
  </div>
</template>

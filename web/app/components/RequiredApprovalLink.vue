<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import { transitionRequirementMessages } from "~/messages/transitionRequirements";

/** Leads to the approval that keeps a work item from its next status, or to the form that asks for one. */
const props = defineProps<{
  itemKey: string;
  toStatusId: string;
  /** How far the approval is, if the user may know. */
  state?: ApprovalState;
}>();

const messages = useMessages(transitionRequirementMessages);
const { workspace } = useWorkspaceAddress();
const toApproval = useRequiredApprovalLink(() => workspace.value?.slug ?? "");
const text = computed(() => messages.value.outcome.approvalLeads[props.state ?? "missing"]);
</script>

<template>
  <NuxtLink
    :to="toApproval(itemKey, toStatusId)"
    :class="buttonVariants({ variant: 'outline', size: 'sm', class: 'touch-target' })"
    :aria-label="messages.outcome.approvalLeadFor(text, itemKey)"
  >
    {{ text }}
  </NuxtLink>
</template>

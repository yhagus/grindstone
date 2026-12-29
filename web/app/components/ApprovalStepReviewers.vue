<script setup lang="ts">
import { approvalMessages } from "~/messages/approvals";

/** Who can decide in a step of an approval: named people and whoever holds a role. */
const props = defineProps<{
  reviewers: readonly { name?: string; isEligible?: boolean }[];
  roles: readonly { name?: string; isHidden: boolean }[];
  /** Whether to tell who of the people cannot decide now, which matters only until the step is over. */
  showsEligibility?: boolean;
}>();

const messages = useMessages(approvalMessages);
const { namePerson, nameRole } = useApprovalTexts();

const names = computed(() => [
  ...props.reviewers.map((reviewer) => {
    const name = namePerson(reviewer);
    return props.showsEligibility && !reviewer.isEligible
      ? messages.value.step.cannotDecide(name)
      : name;
  }),
  ...props.roles.map(nameRole),
]);
</script>

<template>
  <div class="wrap-anywhere">
    <p>
      <span class="text-muted-foreground">{{ messages.step.reviewers }}:</span>
      {{ names.join(", ") }}
    </p>
    <p v-if="roles.some(({ isHidden }) => isHidden)" class="text-xs text-muted-foreground">
      {{ messages.step.hiddenRoleDetail }}
    </p>
  </div>
</template>

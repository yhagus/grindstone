<script setup lang="ts">
/** What a work item of a public view has in one column. Shows nothing without a value. */
const props = defineProps<{ column: PublicColumn; value: PublicValue | undefined }>();

const { describeValue } = usePublicViewTexts();
const text = computed(() => describeValue(props.column, props.value));
</script>

<template>
  <span v-if="text" class="wrap-anywhere">{{ text }}</span>
  <span v-else-if="value?.choices.length" class="inline-flex max-w-full flex-wrap gap-1">
    <template v-for="{ name, color, effect } in value.choices" :key="name">
      <WorkItemStatus v-if="effect && color" :status="{ name, color, effect }" />
      <span v-else class="inline-flex min-w-0 items-center gap-1.5">
        <ColorMark v-if="color" :color="color" /><span class="min-w-0 wrap-anywhere">{{
          name
        }}</span>
      </span>
    </template>
  </span>
</template>

<script setup lang="ts">
defineProps<{ secret: string; warning: string; label: string; dismissLabel: string }>();
defineEmits<{ dismiss: [] }>();

const input = useTemplateRef("input");
onMounted(() => input.value?.select());
</script>

<template>
  <section class="space-y-3">
    <p role="status" class="font-medium">{{ warning }}</p>
    <label class="block space-y-1"
      >{{ label }}
      <input
        ref="input"
        readonly
        autocomplete="off"
        spellcheck="false"
        :value="secret"
        class="block touch-target w-full rounded-md border border-input bg-background px-2 py-1 font-mono"
        @focus="input?.select()"
      />
    </label>
    <Button @click="$emit('dismiss')">{{ dismissLabel }}</Button>
  </section>
</template>

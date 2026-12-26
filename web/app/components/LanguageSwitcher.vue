<script setup lang="ts">
import { commonMessages } from "~/messages/common";

const { locale, setLocale } = useLocale();
const messages = useMessages(commonMessages);
const id = useId();

function handleChange(event: Event): void {
  if (event.target instanceof HTMLSelectElement && isLocale(event.target.value)) {
    setLocale(event.target.value);
  }
}
</script>

<template>
  <div>
    <label :for="id" class="sr-only">{{ messages.language }}</label>
    <select
      :id="id"
      :value="locale"
      class="h-8 rounded-md border bg-background px-2 text-sm outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50"
      @change="handleChange"
    >
      <option v-for="(name, code) in LOCALE_NAMES" :key="code" :value="code" :lang="code">
        {{ name }}
      </option>
    </select>
  </div>
</template>

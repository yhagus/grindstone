<script setup lang="ts">
import { commonMessages } from "~/messages/common";

const { locale, setLocale } = useLocale();
const messages = useMessages(commonMessages);
const id = useId();
</script>

<template>
  <div>
    <label :for="id" class="sr-only">{{ messages.language }}</label>
    <NativeSelect :id="id" :model-value="locale" class="h-8" @update:model-value="setLocale">
      <option v-for="(name, code) in LOCALE_NAMES" :key="code" :value="code" :lang="code">
        {{ name }}
      </option>
    </NativeSelect>
  </div>
</template>

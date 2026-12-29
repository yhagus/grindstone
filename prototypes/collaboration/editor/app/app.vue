<script setup lang="ts">
// The sessions that the server creates for its document "demo".
const demoUsers = [
  { token: "ada", name: "Ada", role: "editor" },
  { token: "bo", name: "Bo", role: "editor" },
  { token: "rae", name: "Rae", role: "reader" },
] as const;

const serverUrl = ref("ws://127.0.0.1:8090");
const documentId = ref("demo");
const user = shallowRef<(typeof demoUsers)[number]>(demoUsers[0]);
const isOpen = ref(false);
</script>

<template>
  <main>
    <h1>Collaborative editing prototype</h1>

    <form v-if="!isOpen" @submit.prevent="isOpen = true">
      <label>Server <input v-model.trim="serverUrl" required /></label>
      <label>Document <input v-model.trim="documentId" required /></label>
      <label>
        Token
        <select v-model="user">
          <option v-for="option in demoUsers" :key="option.token" :value="option">
            {{ option.token }} ({{ option.role }})
          </option>
        </select>
      </label>
      <button type="submit">Open</button>
    </form>

    <DocumentEditor
      v-else
      :server-url="serverUrl"
      :document-id="documentId"
      :token="user.token"
      :user-name="user.name"
      @leave="isOpen = false"
    />
  </main>
</template>

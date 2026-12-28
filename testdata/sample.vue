<script setup>
import { ref } from "vue";

const count = ref(0); // clicks
</script>

<template>
  <button v-if="count < 10" @click="count++">Clicked {{ count }} times</button>
  <p v-else>That's enough.</p>
</template>

<style scoped>
button {
  color: #0969da;
}
</style>

<script setup lang="ts">
import AgendaForm from './components/AgendaForm.vue';
</script>

<template>
  <div class="app-container">
    <h1>Zen Agenda Generator</h1>
    <p class="subtitle">Generate personalized agenda PDFs based on your birth date</p>
    <AgendaForm />
  </div>
</template>

<style scoped>
.app-container {
  max-width: 600px;
  margin: 0 auto;
  padding: 2rem;
  text-align: center;
}

h1 {
  color: #2c3e50;
  margin-bottom: 0.5rem;
}

.subtitle {
  color: #7f8c8d;
  margin-bottom: 2rem;
}
</style>

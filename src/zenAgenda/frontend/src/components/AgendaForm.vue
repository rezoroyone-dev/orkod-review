<template>
  <form @submit.prevent="onSubmit">
    <div>
      <label for="birthDate">Birth Date:</label>
      <input type="text" id="birthDate" v-model="birthDate" required  mask="##-##-####" placeholder="DD-MM-YYYY"/>
    </div>
    <div>
      <label for="year">Year:</label>
      <input type="number" id="year" v-model.number="year" required min="1900" max="2100" />
    </div>
    <div>
      <label for="language">Language:</label>
      <select id="language" v-model="language" required>
        <option value="en">English</option>
        <option value="fr">Français</option>
        <option value="ar">العربية</option>
      </select>
    </div>
    <button type="submit" :disabled="loading">
      {{ loading ? 'Generating...' : 'Generate Agenda PDF' }}
    </button>
    <div v-if="error" style="color: red;">{{ error }}</div>
  </form>
</template>

<script lang="ts" setup>
import { ref } from 'vue';

const birthDate = ref('');
const year = ref(new Date().getFullYear());
const language = ref('en');
const loading = ref(false);
const error = ref('');

// Use relative path (empty string) in production, localhost for dev
const apiBaseUrl = import.meta.env.VITE_API_BASE_URL !== undefined 
  ? import.meta.env.VITE_API_BASE_URL 
  : 'http://localhost:9091';
const apiUsername = import.meta.env.VITE_API_USERNAME || 'asheq';
const apiPassword = import.meta.env.VITE_API_PASSWORD || '/Jamal@Nabby/';

function getAuthHeader() {
  const credentials = btoa(`${apiUsername}:${apiPassword}`);
  return `Basic ${credentials}`;
}

// Convert date from YYYY-MM-DD (HTML5 input) to dd-MM-YYYY (backend format)
function convertDateFormat(dateStr: string): string {
  const [year, month, day] = dateStr.split('-');
  console.log(`Converted date: ${day}-${month}-${year}`);
  return `${day}-${month}-${year}`;
}

async function onSubmit() {
  error.value = '';
  loading.value = true;
  try {
    // Convert date format before sending
    //const formattedDate = convertDateFormat(birthDate.value);
    
    const response = await fetch(`${apiBaseUrl}/api/generateAgenda`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'Authorization': getAuthHeader()
      },
      body: JSON.stringify({ birthDate: birthDate.value, year: year.value, language: language.value })
    });
    if (!response.ok) throw new Error('Failed to generate agenda');
    const blob = await response.blob();
    const url = window.URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `agenda_${birthDate.value}.pdf`;
    document.body.appendChild(a);
    a.click();
    a.remove();
    window.URL.revokeObjectURL(url);
  } catch (e: any) {
    error.value = e.message || 'Unknown error';
  } finally {
    loading.value = false;
  }
}
</script>

<style scoped>
form {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
  max-width: 400px;
  margin: 2rem auto;
  padding: 2rem;
  border: 1px solid #e0e0e0;
  border-radius: 12px;
  background: #ffffff;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
}

div {
  display: flex;
  flex-direction: column;
  text-align: left;
}

label {
  margin-bottom: 0.5rem;
  font-weight: 600;
  color: #2c3e50;
  font-size: 0.95rem;
}

input, select {
  padding: 0.75rem;
  border: 1px solid #ddd;
  border-radius: 6px;
  font-size: 1rem;
  transition: border-color 0.3s;
}

input:focus, select:focus {
  outline: none;
  border-color: #3498db;
}

button {
  padding: 0.75rem 1.5rem;
  font-size: 1rem;
  font-weight: 600;
  color: white;
  background: #3498db;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  transition: background 0.3s;
}

button:hover:not(:disabled) {
  background: #2980b9;
}

button:disabled {
  background: #bdc3c7;
  cursor: not-allowed;
}

div[style*="color: red"] {
  padding: 0.75rem;
  background: #fee;
  border: 1px solid #fcc;
  border-radius: 6px;
  margin-top: 0.5rem;
}
</style>

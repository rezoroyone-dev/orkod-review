<template>
  <main class="cu-page">
    <PageHero
      title="Contact_Us"
      back-to="/home"
      back-label="Go_Home"
    />

    <section class="cu-section">
      <div class="cu-inner">
        <div class="cu-card">
          <v-form ref="form" v-model="valid" @submit.prevent="submit">
            <v-text-field
              v-model="contactForm.name"
              :label="t('Name')"
              :rules="[v => !!v || t('Name_is_required')]"
              required
              variant="outlined"
              class="cu-field"
            ></v-text-field>

            <v-text-field
              v-model="contactForm.email"
              :label="t('Email')"
              :rules="[
                v => !!v || t('Email_is_required'),
                v => /.+@.+\..+/.test(v) || t('Email_must_be_valid')
              ]"
              required
              variant="outlined"
              class="cu-field"
            ></v-text-field>

            <v-text-field
              v-model="contactForm.subject"
              :label="t('Contact_Subject')"
              :rules="[v => !!v || t('Subject_is_required')]"
              required
              variant="outlined"
              class="cu-field"
            ></v-text-field>

            <v-textarea
              v-model="contactForm.message"
              :label="t('Message')"
              :rules="[v => !!v || t('Message_is_required')]"
              required
              variant="outlined"
              rows="5"
              class="cu-field"
            ></v-textarea>

            <v-btn
              type="submit"
              color="primary"
              size="large"
              block
              :loading="loading"
              :disabled="!valid"
              class="cu-submit"
            >
              {{ t('Send_Message') }}
            </v-btn>
          </v-form>

          <v-alert
            v-if="success"
            type="success"
            class="cu-alert cu-alert--success"
            closable
            @click:close="success = false"
          >
            {{ t('Message_sent_successfully') }}
          </v-alert>

          <v-alert
            v-if="error"
            type="error"
            class="cu-alert cu-alert--error"
            closable
            @click:close="error = ''"
          >
            {{ error }}
          </v-alert>
        </div>
      </div>
    </section>
  </main>
</template>

<script setup lang="ts">
import ContactMessageService from '@/services/ContactMessageService';
import { reactive, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import PageHero from '@/components/layout/PageHero.vue';

const { t } = useI18n();
const form = ref<{ validate: () => Promise<{ valid: boolean }>; reset: () => void } | null>(null);
const valid = ref(false);
const loading = ref(false);
const success = ref(false);
const error = ref<string | null>(null);

const contactForm = reactive({
  name: '',
  email: '',
  subject: '',
  message: ''
});

async function submit() {
  const { valid: isFormValid } = await form.value.validate();
  if (!isFormValid) return;

  loading.value = true;
  error.value = null;
  success.value = false;

  try {
    await ContactMessageService.saveContactMessage(contactForm);
    success.value = true;
    form.value.reset();
  } catch (err: unknown) {
    error.value = err instanceof Error ? err.message : 'An error occurred while sending your message.';
  } finally {
    loading.value = false;
  }
}
</script>

<style scoped lang="scss">
.cu-page {
  background: var(--color-background);
  color: var(--color-text-primary);
}

.cu-section {
  padding-block: clamp(64px, 9vw, 112px);
}

.cu-inner {
  width: min(100% - 48px, 640px);
  margin-inline: auto;
}

.cu-card {
  background: var(--color-surface);
  border: 1px solid color-mix(in srgb, var(--color-primary-darken) 10%, transparent);
  border-radius: 20px;
  padding: 40px;
}

.cu-field {
  width: 100%;
}

.cu-field :deep(.v-label),
.cu-field :deep(.v-field-label) {
  color: var(--color-text-primary);
  opacity: 1;
}

.cu-submit {
  width: 100%;
  text-transform: none;
  letter-spacing: 0;
  font-weight: 700;
  margin-top: 8px;
}

.cu-alert {
  margin-top: 24px;
  border-radius: 12px;
  border: none;
}

.cu-alert--success {
  background: rgba(47, 104, 72, 0.10);
  border: 1px solid color-mix(in srgb, var(--color-primary-darken) 30%, transparent);
  color: var(--color-text-primary);
}

.cu-alert--error {
  background: rgba(211, 47, 47, 0.12);
  border: 1px solid color-mix(in srgb, var(--color-primary-darken) 30%, transparent);
  color: #F5B5B0;
}

@media (max-width: 599px) {
  .cu-card {
    padding: 28px 20px;
  }
}
</style>

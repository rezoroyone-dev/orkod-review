<template>
  <main class="dn-page">
    <PageHero
      eyebrow="Donations_Kicker"
      title="Donations_Title"
      subtitle="Donations_Subtitle"
    />

    <div class="dn-inner">
      <div v-if="!loading && !feed.enabled" class="dn-offline">
        <v-icon size="36" color="primary">mdi-heart-off-outline</v-icon>
        <h2>{{ t('Donations_Offline_Title') }}</h2>
        <p>{{ t('Donations_Offline_Sub') }}</p>
        <button class="dn-btn dn-btn--ghost" @click="router.back()">{{ t('Donations_BackHome') }}</button>
      </div>

      <template v-else>
        <div class="dn-layout">
          <section class="dn-feed">
            <div v-if="loading" class="dn-loading">
              <div class="dn-loader"></div>
            </div>

            <div v-else-if="feed.donations.length === 0" class="dn-empty">
              <v-icon size="28" color="primary">mdi-hand-heart-outline</v-icon>
              <p>{{ t('Donations_Empty') }}</p>
            </div>

            <div v-else class="dn-list">
              <article
                v-for="d in feed.donations"
                :key="d.id"
                class="dn-item"
              >
                <div class="dn-item-top">
                  <span class="dn-item-amount">{{ t('Currency') }}{{ d.amount }}</span>
                  <span class="dn-item-name">{{ d.name }}</span>
                </div>
                <p v-if="d.message" class="dn-item-msg">&ldquo;{{ d.message }}&rdquo;</p>
              </article>
            </div>
          </section>

          <aside class="dn-form-card">
            <h2 class="dn-form-title">{{ t('Donations_Form_Title') }}</h2>
            <p class="dn-form-note">{{ t('Donations_Form_Note') }}</p>

            <form class="dn-form" @submit.prevent="submit">
              <v-text-field
                v-model="form.name"
                :label="t('Donations_Form_Name')"
                density="comfortable"
                variant="outlined"
                required
                :rules="[rules.required]"
              />

              <div class="dn-amount-section">
                <span class="dn-amount-label">{{ t('Donations_Form_Amount') }}</span>
                <div class="dn-amount-grid">
                  <button
                    v-for="preset in amountPresets"
                    :key="preset"
                    type="button"
                    class="dn-amount-pill"
                    :class="{ 'dn-amount-pill--active': form.amount === String(preset) }"
                    :aria-pressed="form.amount === String(preset)"
                    @click="selectAmount(preset)"
                  >
                    {{ t('Currency') }}{{ preset }}
                  </button>
                </div>
                <v-text-field
                  v-model="form.amount"
                  :label="t('Donations_Form_Custom')"
                  density="comfortable"
                  variant="outlined"
                  type="number"
                  min="1"
                  :prefix="t('Currency')"
                />
              </div>

              <v-textarea
                v-model="form.message"
                :label="t('Donations_Form_Message')"
                density="comfortable"
                variant="outlined"
                rows="3"
                :counter="500"
              />

              <div class="dn-form-switch-wrap">
                <v-switch
                  v-model="form.isPublic"
                  color="primary"
                  hide-details
                  inset
                  class="dn-form-switch"
                  :label="t('Donations_Form_Public')"
                />
                <p class="dn-form-switch-sub">{{ t('Donations_Form_Public_Sub') }}</p>
              </div>

              <div class="dn-actions">
                <button
                  type="submit"
                  class="dn-btn dn-btn--gold"
                  :disabled="!canSubmit || submitting"
                >
                  <span v-if="submitting">
                    <div class="dn-loader-small"></div>
                    {{ t('Donations_Form_Processing') }}
                  </span>
                  <span v-else>{{ t('Donations_Form_Cta') }}</span>
                </button>
              </div>
            </form>

            <p class="dn-honesty">{{ t('Donations_Payment_Honesty') }}</p>

            <div v-if="isDemonstrationMode" class="dn-demo-banner">
              <v-icon size="16">mdi-flask-outline</v-icon>
              <span>{{ t('Donations_Demo_Mode') }}</span>
            </div>

            <p v-if="sent" class="dn-sent">
              <v-icon size="16" color="success">mdi-check-circle</v-icon>
              {{ t('Donations_Form_Sent') }}
            </p>
            <p v-if="errorMsg" class="dn-error">{{ errorMsg }}</p>
          </aside>
        </div>
      </template>
    </div>
  </main>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';
import DonationService, { DonationFeed, CreateDonationResult } from '@/services/DonationService';
import { paymentProvider } from '@/services/PaymentProvider';
import PageHero from '@/components/layout/PageHero.vue';

const { t } = useI18n();
const router = useRouter();

const loading = ref(true);
const submitting = ref(false);
const sent = ref(false);
const errorMsg = ref('');
const feed = ref<DonationFeed>({ enabled: false, donations: [] });
const amountPresets = [10, 25, 50, 100];
const isDemonstrationMode = computed(() => paymentProvider.isDemonstrationMode());

const rules = {
  required: (v: string) => !!String(v || '').trim() || t('Validation_Required'),
};

const form = reactive({
  name: '',
  amount: '',
  message: '',
  isPublic: true,
});

const canSubmit = computed(
  () => form.name.trim() !== '' && Number(form.amount) > 0 && !submitting.value
);

function selectAmount(preset: number) {
  form.amount = String(preset);
}

async function load() {
  loading.value = true;
  try {
    feed.value = await DonationService.getPublicDonations();
  } catch {
    feed.value = { enabled: false, donations: [] };
  } finally {
    loading.value = false;
  }
}

async function submit() {
  if (!canSubmit.value) return;
  submitting.value = true;
  errorMsg.value = '';
  sent.value = false;
  try {
    const result: CreateDonationResult = await DonationService.createDonationWithPayment(
      form.name.trim(),
      Number(form.amount),
      form.message.trim(),
      form.isPublic
    );

    if (result.payment.success) {
      form.name = '';
      form.amount = '';
      form.message = '';
      form.isPublic = true;
      sent.value = true;
    } else {
      errorMsg.value = result.payment.error || t('Donations_Form_Error');
    }
  } catch (err: unknown) {
    const data = (err as { response?: { data?: { error?: string } } })?.response?.data;
    errorMsg.value = data?.error || t('Donations_Form_Error');
  } finally {
    submitting.value = false;
  }
}

onMounted(load);
</script>

<style scoped lang="scss">
.dn-page {
  background: var(--color-background);
  color: var(--color-text-primary);
  min-height: 100vh;
  padding-bottom: 40px;
}

.dn-inner {
  width: min(100% - 48px, 1120px);
  margin: clamp(40px, 7vw, 72px) auto 100px;
}

.dn-offline {
  display: grid;
  place-items: center;
  gap: 16px;
  text-align: center;
  padding: 72px 32px;
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: 20px;
  box-shadow: 0 24px 48px -16px color-mix(in srgb, var(--color-forest-deep) 8%, transparent);
}

.dn-offline h2 {
  margin: 0;
  font-size: clamp(24px, 3.2vw, 32px);
  font-weight: 800;
  color: var(--color-text-primary);
}

.dn-offline p {
  color: var(--color-text-secondary);
  max-width: 480px;
  margin: 0;
  font-size: 15px;
  line-height: 1.7;
}

.dn-layout {
  display: grid;
  grid-template-columns: 1.6fr 1fr;
  gap: 32px;
  align-items: start;
}

.dn-loading,
.dn-empty {
  display: grid;
  place-items: center;
  gap: 14px;
  padding: 40px 28px;
  background: var(--color-surface-sage-soft);
  border: 1px solid var(--color-border);
  border-radius: 20px;
  color: var(--color-text-secondary);
  max-width: 480px;
}

.dn-loader {
  width: 32px;
  height: 32px;
}

.dn-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 16px;
}

.dn-item {
  padding: 22px;
  border-radius: 16px;
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  transition: all 200ms ease;
}

.dn-item:hover {
  border-color: color-mix(in srgb, var(--color-primary) 30%, transparent);
  box-shadow: 0 12px 28px -8px rgba(33, 75, 53, 0.06);
}

.dn-item-top {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 10px;
}

.dn-item-amount {
  font-size: 1.5rem;
  font-weight: 800;
  color: var(--color-secondary);
}

html[dir='ltr'] .dn-item-amount {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

html[dir='rtl'] .dn-item-amount {
  font-family: var(--font-family-arabic);
  letter-spacing: 0;
}

.dn-item-name {
  font-size: 0.9375rem;
  font-weight: 700;
  color: var(--color-text-primary);
}

.dn-item-msg {
  margin: 10px 0 0;
  font-size: 0.875rem;
  line-height: 1.6;
  color: color-mix(in srgb, var(--color-forest-deep) 60%, transparent);
  font-style: italic;
}

.dn-form-card {
  padding: 32px;
  border-radius: 20px;
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  box-shadow: 0 20px 40px -20px color-mix(in srgb, var(--color-forest-deep) 6%, transparent);
}

.dn-form-title {
  margin: 0 0 8px;
  font-size: clamp(24px, 3.2vw, 32px);
  font-weight: 800;
  color: var(--color-forest-deep);
}

html[dir='ltr'] .dn-form-title {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

html[dir='rtl'] .dn-form-title {
  font-family: var(--font-family-arabic);
  letter-spacing: 0;
}

.dn-form-note {
  margin: 0 0 24px;
  font-size: 15px;
  color: var(--color-text-secondary);
  line-height: 1.7;
  max-width: 420px;
}

.dn-form {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.dn-form :deep(.v-label),
.dn-form :deep(.v-field-label) {
  color: #000 !important;
  opacity: 1 !important;
}

.dn-amount-section {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.dn-amount-label {
  font-size: 0.875rem;
  font-weight: 700;
  color: var(--color-text-primary);
}

.dn-amount-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
  margin-bottom: 12px;
}

.dn-amount-pill {
  border: 1px solid var(--color-border);
  background: var(--color-surface);
  color: var(--color-text-primary-dark);
  border-radius: 12px;
  padding: 14px 10px;
  font-weight: 800;
  cursor: pointer;
  transition: all 200ms ease;
  text-align: center;
  font-size: 1rem;
}

.dn-amount-pill:hover {
  border-color: color-mix(in srgb, var(--color-primary) 50%, transparent);
}

.dn-amount-pill:focus-visible {
  outline: 2px solid var(--color-primary);
  outline-offset: 2px;
}

.dn-amount-pill--active {
  background: var(--color-secondary);
  color: var(--color-gold-text);
  border-color: transparent;
}

.dn-form-switch-wrap {
  margin-top: 4px;
}

.dn-form-switch {
  margin-top: 18px;
}

.dn-form-switch-sub {
  margin: -4px 0 0;
  font-size: 13px;
  color: var(--color-text-secondary);
}

.dn-actions {
  margin-top: 8px;
}

.dn-btn {
  min-height: 52px;
  padding-inline: 32px;
  border-radius: 12px;
  border: none;
  font: inherit;
  font-size: 1rem;
  font-weight: 800;
  cursor: pointer;
  transition: all 200ms ease;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  text-decoration: none;
  width: 100%;
}

.dn-btn--gold {
  background: var(--color-secondary);
  color: var(--color-gold-text);
}

.dn-btn--gold:hover:not(:disabled) {
  background: var(--color-secondary-dark);
}

.dn-btn--ghost {
  border: 1px solid var(--color-border);
  background: transparent;
  color: var(--color-text-primary);
}

.dn-btn--ghost:hover:not(:disabled) {
  border-color: var(--color-primary);
  color: var(--color-primary);
}

.dn-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.dn-btn:focus-visible {
  outline: 2px solid var(--color-primary);
  outline-offset: 2px;
}

.dn-loader-small {
  width: 16px;
  height: 16px;
  border: 2px solid color-mix(in srgb, var(--color-gold-text) 30%, transparent);
  border-top-color: var(--color-gold-text);
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.dn-honesty {
  margin: 20px 0 0;
  padding-top: 16px;
  border-top: 1px solid var(--color-border);
  font-size: 0.8125rem;
  color: var(--color-text-secondary);
  text-align: center;
  line-height: 1.65;
}

.dn-sent {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: 16px 0 0;
  font-size: 15px;
  color: var(--color-success);
  font-weight: 700;
}

.dn-error {
  margin: 12px 0 0;
  font-size: 0.875rem;
  color: var(--color-error);
}

.dn-demo-banner {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  margin: 16px 0 0;
  padding: 10px 14px;
  border-radius: 8px;
  background: color-mix(in srgb, var(--color-info) 12%, transparent);
  border: 1px solid color-mix(in srgb, var(--color-info) 30%, transparent);
  color: var(--color-info);
  font-size: 0.8125rem;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
}

@media (max-width: 899px) {
  .dn-layout {
    grid-template-columns: 1fr;
    gap: 28px;
  }

  .dn-form-card {
    padding: 24px;
  }

  .dn-amount-grid {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }
}

@media (max-width: 599px) {
  .dn-hero {
    padding: clamp(32px, 6vw, 48px) 16px;
  }

  .dn-hero-title {
    font-size: clamp(32px, 8vw, 48px);
  }

  .dn-inner {
    margin: clamp(32px, 6vw, 48px) auto 80px;
  }

  .dn-form-card {
    padding: 20px;
  }

  .dn-amount-grid {
    gap: 8px;
  }

  .dn-amount-pill {
    padding: 12px 8px;
    font-size: 0.9375rem;
  }
}
</style>

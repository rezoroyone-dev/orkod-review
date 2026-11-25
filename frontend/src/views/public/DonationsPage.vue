<template>
  <main class="dn-page">
    <section class="dn-hero">
      <picture class="dn-hero-media" aria-hidden="true">
        <source type="image/webp" srcset="/images/nature/ch2-forest.webp" />
        <img src="/images/nature/ch2-forest.jpg" alt="" class="dn-hero-photo" loading="eager" decoding="async" />
      </picture>
      <span class="dn-hero-veil" aria-hidden="true" />
      <div class="dn-hero-inner">
        <div class="dn-hero-copy" v-reveal.up>
          <p class="dn-hero-eyebrow">{{ t('Donations_Kicker') }}</p>
          <h1 class="dn-hero-title">{{ t('Donations_Title') }}</h1>
          <p class="dn-hero-subtitle">{{ t('Donations_Subtitle') }}</p>
        </div>
      </div>
    </section>

    <div class="dn-inner">
      <span class="don-aurora" aria-hidden="true" />
      <div v-if="!loading && !feed.enabled" class="dn-offline">
        <v-icon size="36" color="primary">mdi-heart-off-outline</v-icon>
        <h2>{{ t('Donations_Offline_Title') }}</h2>
        <p>{{ t('Donations_Offline_Sub') }}</p>
        <v-btn to="/home" variant="outlined" color="primary" class="pressable">{{ t('Donations_BackHome') }}</v-btn>
      </div>

      <template v-else>
        <div class="dn-layout">
          <section class="dn-feed">
            <div v-if="loading" class="dn-loading">
              <v-progress-circular indeterminate color="primary" size="26" width="2" />
            </div>

            <div v-else-if="feed.donations.length === 0" class="dn-empty">
              <v-icon size="28" color="primary">mdi-hand-heart-outline</v-icon>
              <p>{{ t('Donations_Empty') }}</p>
            </div>

            <div v-else class="dn-list" v-reveal>
              <article
                v-for="(d, i) in feed.donations"
                :key="d.id"
                class="dn-item stagger-in"
                :style="{ '--i': Math.min(i, 10) }"
              >
                <div class="dn-item-top">
                  <span class="dn-item-amount">{{ t('Currency') }}{{ d.amount }}</span>
                  <span class="dn-item-name">{{ d.name }}</span>
                </div>
                <p v-if="d.message" class="dn-item-msg">&ldquo;{{ d.message }}&rdquo;</p>
              </article>
            </div>
          </section>

          <aside class="dn-form-card" v-reveal.up :style="{ '--reveal-delay': '140ms' }">
            <h2 class="dn-form-title">{{ t('Donations_Form_Title') }}</h2>
            <p class="dn-form-note">{{ t('Donations_Form_Note') }}</p>

            <v-text-field v-model="form.name" :label="t('Donations_Form_Name')" density="comfortable" variant="outlined" />
            <div class="dn-amount-grid">
              <button
                v-for="preset in amountPresets"
                :key="preset"
                type="button"
                class="dn-amount-pill"
                :class="{ 'dn-amount-pill--active': form.amount === String(preset) }"
                @click="selectAmount(preset)"
              >
                {{ t('Currency') }}{{ preset }}
              </button>
            </div>
            <v-text-field
              v-model="form.amount"
              :label="t('Donations_Form_Amount')"
              density="comfortable"
              variant="outlined"
              type="number"
              min="1"
              :prefix="t('Currency')"
            />
            <v-textarea
              v-model="form.message"
              :label="t('Donations_Form_Message')"
              density="comfortable"
              variant="outlined"
              rows="3"
              :counter="500"
            />

            <v-switch
              v-model="form.isPublic"
              color="primary"
              hide-details
              inset
              class="dn-form-switch"
              :label="t('Donations_Form_Public')"
            />
            <p class="dn-form-switch-sub">{{ t('Donations_Form_Public_Sub') }}</p>

            <v-btn
              color="primary"
              size="large"
              elevation="0"
              block
              :disabled="!canSubmit"
              :loading="submitting"
              class="pressable dn-submit"
              @click="submit"
            >
              {{ t('Donations_Form_Cta') }}
            </v-btn>

            <p class="dn-honesty">{{ t('Donations_Payment_Honesty') }}</p>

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
import DonationService, { DonationFeed } from '@/services/DonationService';

const { t } = useI18n();

const loading = ref(true);
const submitting = ref(false);
const sent = ref(false);
const errorMsg = ref('');
const feed = ref<DonationFeed>({ enabled: false, donations: [] });
const amountPresets = [10, 25, 50, 100];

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
    await DonationService.createDonation(
      form.name.trim(),
      Number(form.amount),
      form.message.trim(),
      form.isPublic
    );
    form.name = '';
    form.amount = '';
    form.message = '';
    form.isPublic = true;
    sent.value = true;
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
  background: linear-gradient(180deg, var(--color-background) 0%, var(--color-surface-alt) 100%);
  color: var(--color-text-primary);
  min-height: 70svh;
  padding: 0 0 70px;
}

.dn-hero {
  position: relative;
  overflow: hidden;
  border-radius: 0 0 56px 56px;
  min-height: clamp(320px, 42svh, 480px);
  display: flex;
  align-items: center;
}

.dn-hero-media {
  position: absolute;
  inset: 0;
  display: block;
}

.dn-hero-photo {
  width: 100%;
  height: 100%;
  object-fit: cover;
  object-position: 56% center;
  filter: brightness(1.08) saturate(1.12);
}

.dn-hero-veil {
  position: absolute;
  inset: 0;
  background:
    linear-gradient(100deg, color-mix(in srgb, var(--color-forest-deep) 58%, transparent) 0%, color-mix(in srgb, var(--color-forest-deep) 28%, transparent) 38%, color-mix(in srgb, var(--color-forest-deep) 6%, transparent) 70%, transparent 92%),
    linear-gradient(180deg, color-mix(in srgb, var(--color-forest-deep) 22%, transparent) 0%, transparent 30%, transparent 80%, color-mix(in srgb, var(--color-forest-deep) 18%, transparent) 100%);
}

html[dir='rtl'] .dn-hero-veil {
  background:
    linear-gradient(260deg, color-mix(in srgb, var(--color-forest-deep) 58%, transparent) 0%, color-mix(in srgb, var(--color-forest-deep) 28%, transparent) 38%, color-mix(in srgb, var(--color-forest-deep) 6%, transparent) 70%, transparent 92%),
    linear-gradient(180deg, color-mix(in srgb, var(--color-forest-deep) 22%, transparent) 0%, transparent 30%, transparent 80%, color-mix(in srgb, var(--color-forest-deep) 18%, transparent) 100%);
}

.dn-hero-inner {
  position: relative;
  z-index: 1;
  width: min(100% - 48px, 1120px);
  margin: 0 auto;
}

.dn-hero-copy {
  max-width: 620px;
}

.dn-hero-eyebrow {
  margin: 0 0 12px;
  text-transform: uppercase;
  letter-spacing: 0.18em;
  font-size: 12px;
  color: var(--color-lavender);
}

.dn-hero-title {
  margin: 0 0 14px;
  font-family: var(--font-family-display);
  font-weight: 800;
  font-size: clamp(44px, 7vw, 72px);
  color: var(--color-background);
  line-height: 1.05;
  letter-spacing: -0.03em;
}

.dn-hero-subtitle {
  margin: 0;
  font-size: clamp(18px, 1.8vw, 20px);
  color: var(--color-border);
  line-height: 1.7;
  max-width: 56ch;
  text-shadow: 0 2px 14px rgba(0, 0, 0, 0.3);
}

.dn-inner {
  width: min(100% - 48px, 1120px);
  margin: clamp(40px, 7vw, 72px) auto 100px;
}

.dn-title {
  margin: 8px 0 6px;
  font-size: clamp(26px, 3.6vw, 38px);
}

.dn-sub {
  margin: 0 0 28px;
  color: var(--color-text-muted);
  line-height: 1.6;
  max-width: 620px;
}

.dn-offline {
  display: grid;
  place-items: center;
  gap: 16px;
  text-align: center;
  padding: 72px 32px;
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: 24px;
  box-shadow: 0 24px 48px -16px color-mix(in srgb, var(--color-forest-deep) 12%, transparent);
}

.dn-offline h2 {
  margin: 0;
  font-size: clamp(24px, 3.2vw, 32px);
  font-weight: 700;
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
  background: linear-gradient(180deg, var(--color-surface) 0%, var(--color-surface-sage-soft) 100%);
  border: 1px solid var(--color-border);
  border-radius: 24px;
  color: var(--color-text-secondary);
  max-width: 480px;
  box-shadow: 0 20px 40px -20px color-mix(in srgb, var(--color-forest-deep) 8%, transparent);
}

.dn-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 16px;
}

.dn-item {
  padding: 22px;
  border-radius: 20px;
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  transition: all 300ms ease;
}

.dn-item:hover {
  transform: translateY(-4px);
  border-color: color-mix(in srgb, var(--color-secondary) 40%, transparent);
  box-shadow: 0 16px 32px -12px color-mix(in srgb, var(--color-forest-deep) 12%, transparent);
}

.dn-item-top {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 10px;
}

.dn-item-amount {
  font-size: 24px;
  font-weight: 800;
  color: var(--color-secondary);
}

html[dir="ltr"] .dn-item-amount {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

.dn-item-name {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-primary);
}

.dn-item-msg {
  margin: 12px 0 0;
  font-size: 13px;
  line-height: 1.6;
  color: color-mix(in srgb, var(--color-forest-deep) 70%, transparent);
  font-style: italic;
}

.dn-form-card {
  padding: 40px;
  border-radius: 28px;
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  box-shadow: 0 32px 64px -40px color-mix(in srgb, var(--color-forest-deep) 90%, transparent);
}

.dn-form-title {
  margin: 0 0 8px;
  font-size: clamp(24px, 3.2vw, 32px);
  font-weight: 700;
  color: var(--color-forest-deep);
}

html[dir="ltr"] .dn-form-title {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

.dn-form-note {
  margin: 0 0 24px;
  font-size: 15px;
  color: var(--color-text-secondary);
  line-height: 1.7;
  max-width: 420px;
}

.dn-form-switch {
  margin-top: 18px;
}

.dn-form-switch-sub {
  margin: -4px 0 20px;
  font-size: 13px;
  color: var(--color-text-secondary);
}

.dn-amount-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
  margin-bottom: 18px;
}

.dn-amount-pill {
  border: 1px solid var(--color-border);
  background: var(--color-surface);
  color: var(--color-text-primary-dark);
  border-radius: 16px;
  padding: 12px 10px;
  font-weight: 700;
  cursor: pointer;
  transition: all 250ms ease;
  text-align: center;
}

.dn-amount-pill:hover {
  border-color: color-mix(in srgb, var(--color-primary) 50%, transparent);
  transform: translateY(-2px);
}

.dn-amount-pill--active {
  background: linear-gradient(135deg, var(--color-primary) 0%, #3B7A56 100%);
  color: var(--color-background);
  border-color: transparent;
  box-shadow: 0 8px 20px color-mix(in srgb, var(--color-primary) 30%, transparent);
}

.dn-submit {
  border-radius: 16px;
  height: 56px;
  font-size: 16px;
  font-weight: 700;
  background: linear-gradient(135deg, var(--color-secondary) 0%, var(--color-secondary-dark) 100%);
  color: var(--color-gold-text);
  border: none;
  box-shadow: 0 12px 24px color-mix(in srgb, var(--color-secondary) 35%, transparent);
}

.dn-submit:hover:not(:disabled) {
  background: linear-gradient(135deg, var(--color-secondary-dark) 0%, #8C6A24 100%);
  transform: translateY(-2px);
  box-shadow: 0 16px 28px color-mix(in srgb, var(--color-secondary) 45%, transparent);
}

.dn-honesty {
  margin: 16px 0 0;
  font-size: 13px;
  color: var(--color-text-secondary);
  text-align: center;
  line-height: 1.6;
}

.dn-sent {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: 16px 0 0;
  font-size: 15px;
  color: var(--color-success);
  font-weight: 600;
  animation: fade-in-up 420ms var(--ease-out) both;
}

.dn-error {
  margin: 12px 0 0;
  font-size: 14px;
  color: var(--color-error);
}

@media (max-width: 899px) {
  .dn-layout {
    grid-template-columns: 1fr;
    gap: 28px;
  }
  .dn-form-card {
    order: -1;
  }
}

@media (max-width: 599px) {
  .dn-hero {
    border-radius: 0 0 40px 40px;
    min-height: clamp(260px, 40svh, 360px);
  }

  .dn-hero-title {
    font-size: clamp(34px, 8vw, 52px);
  }

  .dn-inner {
    margin: clamp(32px, 6vw, 48px) auto 80px;
  }

  .dn-form-card {
    padding: 32px 28px;
    border-radius: 24px;
  }

  .dn-amount-grid {
    gap: 8px;
  }

  .dn-amount-pill {
    padding: 10px 8px;
    font-size: 14px;
  }
}

.don-aurora {
  position: absolute;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  opacity: 0.45;
  background:
    radial-gradient(60% 50% at 20% 30%, var(--color-gold), transparent 70%),
    radial-gradient(55% 45% at 80% 70%, var(--color-purple-bright), transparent 70%),
    radial-gradient(50% 40% at 50% 50%, var(--color-lavender), transparent 70%);
  filter: blur(54px);
  animation: drifting 27s ease-in-out infinite alternate;
}

@keyframes drifting {
  0% {
    transform: translate(0, 0) scale(1);
  }
  100% {
    transform: translate(2%, 3%) scale(1.05);
  }
}

@media (prefers-reduced-motion: reduce) {
  .don-aurora {
    animation: none;
  }
}
</style>
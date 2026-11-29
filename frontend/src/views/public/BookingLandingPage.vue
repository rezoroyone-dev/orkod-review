<template>
  <main class="bl">
    <PageHero
      eyebrow="Booking_Pick_Kicker"
      title="Booking_Pick_Specialty"
      :subtitle-text="t('Booking_Pick_Specialty_Sub')"
      back-to="/home"
      back-label="Nav_Home"
    />

    <section v-if="loading" class="bl-state">
      <div class="bl-loader">
        <v-progress-circular indeterminate color="primary" size="32" width="3" />
      </div>
      <p class="bl-state-text">{{ t('Booking_Loading') }}</p>
    </section>

    <div v-else-if="error" class="bl-state bl-state--error">
      <v-icon size="24" color="error">mdi-alert-circle-outline</v-icon>
      <p class="bl-state-text">{{ t('Booking_Err_Generic') }}</p>
      <button type="button" class="bl-retry" @click="loadSpecialties">{{ t('Booking_Retry') }}</button>
    </div>

    <div v-else-if="specialties.length === 0" class="bl-state">
      <v-icon size="24" color="warning">mdi-account-clock-outline</v-icon>
      <p class="bl-state-text">{{ t('Booking_NoHealers') }}</p>
    </div>

    <section v-else class="bl-grid">
      <router-link
        v-for="(s, i) in specialties"
        :key="s.specialty"
        :to="`/specialty/${encodeURIComponent(s.specialty)}`"
        class="bl-card pressable"
        :style="{ '--i': i }"
      >
        <div class="bl-card-wrap">
          <span class="bl-card-ico">
            <v-icon size="26">mdi-hands-pray</v-icon>
          </span>
          <h2 class="bl-card-title">{{ pretty(s.specialty) }}</h2>
          <p class="bl-card-meta">
            {{ s.healerCount }} {{ t('Booking_Healers') }}
          </p>
        </div>
        <span class="bl-card-go">
          {{ t('Booking_Explore') }}
          <v-icon size="15">{{ isRtl ? 'mdi-arrow-left' : 'mdi-arrow-right' }}</v-icon>
        </span>
      </router-link>
    </section>

    <section class="bl-disclaimer">
      <Disclaimer variant="notice" class="bl-disclaimer-box">
        <strong class="bl-disclaimer-title">{{ t('Booking_Disclaimer_Title') }}</strong>
        {{ t('Booking_Disclaimer') }}
      </Disclaimer>
    </section>
  </main>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import PageHero from '@/components/layout/PageHero.vue';
import Disclaimer from '@/components/layout/Disclaimer.vue';
import SpecialtyService, { PublicSpecialty } from '@/services/SpecialtyService';

const { t, locale } = useI18n();
const isRtl = computed(() => locale.value === 'ar');

const specialties = ref<PublicSpecialty[]>([]);
const loading = ref(true);
const error = ref(false);

function pretty(raw: string): string {
  return raw
    .replace(/[-_]+/g, ' ')
    .replace(/\b\w/g, (c) => c.toUpperCase());
}

async function loadSpecialties() {
  loading.value = true;
  error.value = false;
  try {
    specialties.value = await SpecialtyService.getPublicSpecialties();
  } catch {
    error.value = true;
  } finally {
    loading.value = false;
  }
}

onMounted(loadSpecialties);
</script>

<style scoped lang="scss">
.bl {
  min-height: 100vh;
  background: var(--color-background);
  color: var(--color-text-primary);
}

.bl-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 14px;
  padding: 80px 0;
  color: var(--color-text-secondary);
  text-align: center;
}

.bl-state--error {
  color: var(--color-error);
}

.bl-loader {
  width: 40px;
  height: 40px;
}

.bl-state-text {
  margin: 0;
  font-size: 1rem;
  line-height: 1.6;
}

.bl-retry {
  margin-top: 12px;
  min-height: 44px;
  padding-inline: 20px;
  border: 1px solid var(--color-border);
  border-radius: 10px;
  background: transparent;
  color: var(--color-primary);
  font: inherit;
  font-size: 0.9rem;
  font-weight: 600;
  cursor: pointer;
  transition: all 160ms ease;
}

.bl-retry:hover {
  border-color: var(--color-primary);
  background: color-mix(in srgb, var(--color-primary) 6%, transparent);
}

.bl-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 20px;
  padding: 0 24px;
  max-width: 1080px;
  margin-inline: auto;
}

.bl-card {
  display: block;
  text-decoration: none;
  color: inherit;
  padding: 0;
  border: 1px solid var(--color-border);
  border-radius: 14px;
  background: var(--color-surface);
  min-height: 0;
  transition: border-color 180ms ease, box-shadow 180ms ease, transform 180ms ease;
}

.bl-card:hover {
  border-color: var(--color-primary);
  box-shadow: 0 12px 32px -8px rgba(33, 75, 53, 0.08);
}

.bl-card:focus-visible {
  outline: 2px solid var(--color-primary);
  outline-offset: 2px;
}

.bl-card-wrap {
  padding: 26px 24px;
}

.bl-card-ico {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  border-radius: 14px;
  background: color-mix(in srgb, var(--color-primary) 12%, transparent);
  color: var(--color-primary);
  margin-bottom: 14px;
}

.bl-card-title {
  font-size: 1.25rem;
  font-weight: 800;
  margin: 0 0 8px;
  line-height: 1.25;
  color: var(--color-forest-deep);
}

html[dir='ltr'] .bl-card-title {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

html[dir='rtl'] .bl-card-title {
  font-family: var(--font-family-arabic);
  letter-spacing: 0;
}

.bl-card-meta {
  margin: 0 0 16px;
  font-size: 0.875rem;
  color: var(--color-text-muted);
}

.bl-card-go {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-weight: 700;
  font-size: 0.875rem;
  color: var(--color-primary);
  transition: color 160ms ease;
}

.bl-card:hover .bl-card-go {
  color: var(--color-primary-darken);
}

.bl-disclaimer {
  padding: 40px 24px;
  max-width: 700px;
  margin-inline: auto;
}

.bl-disclaimer-box {
  margin: 0;
}

.bl-disclaimer-title {
  color: var(--color-primary-darken);
}

@media (max-width: 599px) {
  .bl-grid {
    padding: 0 16px;
    gap: 16px;
    grid-template-columns: 1fr;
  }

  .bl-card-wrap {
    padding: 22px 20px;
  }

  .bl-disclaimer {
    padding: 32px 16px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .bl-card {
    transition: none;
  }
}
</style>

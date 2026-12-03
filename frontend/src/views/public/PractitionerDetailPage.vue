<template>
  <div class="pracd-page">
    <span class="pracd-aurora" aria-hidden="true"></span>
    <template v-if="found">
      <PageHero
        eyebrow="Practitioners_Eyebrow"
        :title="fullName"
        subtitle="Practitioners_Subtitle"
        back-to="/practitioners"
        back-label="Practitioner_Back_Link"
      >
        <template #breadcrumb>{{ t('Practitioners_Title') }}</template>
      </PageHero>

      <section class="pd-section">
        <div class="pd-inner">
          <div class="pd-card">
            <div class="pd-avatar">{{ initials }}</div>
            <div class="pd-body">
              <h2 class="pd-name">{{ fullName }}</h2>
              <div class="pd-meta">
                <span class="pd-pill">
                  <v-icon size="14">mdi-map-marker-outline</v-icon>
                  {{ healer.city ?? t('Practitioners_City_Unknown') }}
                </span>
                <span class="pd-pill pd-pill--level">
                  <v-icon size="14">mdi-certificate-outline</v-icon>
                  {{ t('Practitioners_Level', { level: healer.level ?? '—' }) }}
                </span>
              </div>
              <div v-if="healer.level" class="pd-stats">
                <span class="pd-stat">
                  <v-icon size="14">mdi-certificate-outline</v-icon>
                  {{ t('Practitioners_Level', { level: healer.level }) }}
                </span>
              </div>
              <p class="pd-desc">{{ t('Practitioners_Detail_Intro') }}</p>
              <div class="pd-actions">
                <v-btn color="primary" size="large" rounded="pill" elevation="0" :to="bookingTarget">
                  {{ t('Consultations_Book') }}
                </v-btn>
                <v-btn
                  variant="outlined"
                  color="primary"
                  size="large"
                  rounded="pill"
                  to="/contact"
                >
                  {{ t('Contact_Link') }}
                </v-btn>
              </div>
            </div>
          </div>

          <div class="pd-disclaimer">
            <Disclaimer variant="notice">
              {{ t('Consultations_Desc') }}
            </Disclaimer>
          </div>
        </div>
      </section>
    </template>

    <v-container v-else-if="loading" class="pd-state">
      <v-progress-linear indeterminate color="#2F6848" class="pd-loader" :aria-label="t('Practitioner_Loading')" />
    </v-container>

    <v-container v-else-if="error" class="pd-state">
      <v-empty-state :title="t('Practitioner_NotFound')" icon="mdi-account-question-outline">
        <v-btn color="primary" rounded="pill" to="/practitioners">
          {{ t('Practitioner_Back_Link') }}
        </v-btn>
      </v-empty-state>
    </v-container>

    <v-container v-else-if="!found" class="pd-state">
      <v-empty-state :title="t('Practitioner_NotFound')" icon="mdi-account-question-outline">
        <v-btn color="primary" rounded="pill" to="/practitioners">
          {{ t('Practitioner_Back_Link') }}
        </v-btn>
      </v-empty-state>
    </v-container>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute } from 'vue-router';
import PageHero from '@/components/layout/PageHero.vue';
import Disclaimer from '@/components/layout/Disclaimer.vue';
import { usePublicHealers } from '@/composables/usePublicHealers';

const { t } = useI18n();
const route = useRoute();

const { healers, loading, error } = usePublicHealers();

const requestedId = Number(route.params.id);
const healer = computed(() => healers.value.find((h) => h.id === requestedId));

const found = computed(() => !!healer.value);

const fullName = computed(() => {
  if (!healer.value) return '—';
  const parts = [healer.value.firstName, healer.value.lastName].filter(Boolean);
  return parts.length ? parts.join(' ') : '—';
});

const bookingTarget = computed(() => ({
  path: '/booking',
  query: healer.value?.id ? { healer: String(healer.value.id) } : {},
}));

const initials = computed(() => {
  if (fullName.value === '—') return '?';
  return fullName.value
    .split(/\s+/)
    .map((w) => w.charAt(0))
    .slice(0, 2)
    .join('')
    .toUpperCase();
});
</script>

<style scoped lang="scss">
.pd-section {
  padding-block: clamp(56px, 8vw, 96px);
  background: var(--color-background);
  color: var(--color-text-primary);
}

.pd-inner {
  width: min(100% - 48px, 1180px);
  margin-inline: auto;
}

.pd-card {
  display: flex;
  gap: 28px;
  align-items: flex-start;
  background: var(--color-surface);
  border: 1px solid rgba(33, 75, 53, 0.1);
  border-radius: 20px;
  padding: 32px;
}

.pd-avatar {
  flex-shrink: 0;
  width: 104px;
  height: 104px;
  border-radius: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 2rem;
  font-weight: 800;
  color: var(--color-surface-alt);
  background: linear-gradient(135deg, #214B35, #2F6848);
  box-shadow: inset 0 0 0 1px rgba(220, 232, 216, 0.4);
}

.pd-body {
  flex: 1;
  min-width: 0;
}

.pd-name {
  font-size: 1.7rem;
  font-weight: 600;
  color: var(--color-text-primary);
  margin: 0 0 12px;
  line-height: 1.2;
}

html[dir="ltr"] .pd-name {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

.pd-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin: 0 0 16px;
}

.pd-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  background: rgba(47, 104, 72, 0.1);
  color: var(--color-primary-darken);
  border: 1px solid rgba(47, 104, 72, 0.28);
  border-radius: 10px;
  padding: 6px 12px;
  font-size: 0.78rem;
  font-weight: 600;
  letter-spacing: 0.04em;
}

.pd-pill--level {
  background: var(--color-background);
  color: var(--color-primary-darken);
  border-color: rgba(47, 104, 72, 0.34);
}

.pd-stats {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-bottom: 20px;
}

.pd-stat {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 0.82rem;
  font-weight: 600;
  color: var(--color-text-secondary);
}

.pd-desc {
  font-size: 0.95rem;
  line-height: 1.7;
  color: var(--color-text-secondary);
  margin: 0 0 24px;
  max-width: 640px;
}

.pd-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}

.pd-actions .v-btn {
  text-transform: none;
  letter-spacing: 0;
  font-weight: 700;
}

.pd-disclaimer {
  margin-top: 32px;
  max-width: 860px;
}

.pd-state {
  padding-block: 72px;
}

.pd-loader {
  max-width: 420px;
  margin-inline: auto;
  border-radius: 3px;
}

@media (max-width: 899px) {
  .pd-card {
    flex-direction: column;
  }
  .pd-avatar {
    width: 88px;
    height: 88px;
    font-size: 1.7rem;
  }
}

@media (max-width: 599px) {
  .pd-card {
    flex-direction: column;
    padding: 24px;
  }
  .pd-avatar {
    width: 72px;
    height: 72px;
    font-size: 1.5rem;
  }
  .pd-name { font-size: 1.5rem; margin-bottom: 10px; }
  .pd-desc { font-size: 0.9rem; max-width: 100%; }
}
.pracd-page { position: relative; }
.pracd-aurora {
  position: absolute;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  opacity: 0.4;
  background:
    radial-gradient(circle at 20% 30%, var(--color-green, #2F6848) 0%, transparent 60%),
    radial-gradient(circle at 80% 20%, var(--color-gold, #C6A24A) 0%, transparent 60%),
    radial-gradient(circle at 60% 80%, var(--color-lavender, #B8A9D9) 0%, transparent 60%);
  filter: blur(56px);
  animation: drifting 28s ease-in-out infinite alternate;
}
@keyframes drifting {
  0% { transform: translate3d(-2%, -1%, 0) scale(1); }
  50% { transform: translate3d(2%, 1%, 0) scale(1.05); }
  100% { transform: translate3d(-1%, 2%, 0) scale(1.02); }
}
@media (prefers-reduced-motion: reduce) {
  .pracd-aurora { animation: none; }
}
</style>

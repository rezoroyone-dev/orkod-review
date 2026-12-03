<template>
  <div class="prk-page">
    <PageHero
      eyebrow="Practitioners_Eyebrow"
      title="Practitioners_Title"
      subtitle="Practitioners_Subtitle"
    >
      <template #actions>
        <v-btn variant="tonal" color="primary" size="small" rounded="pill" elevation="0" to="/consultations">
          <v-icon start size="18">mdi-calendar-check-outline</v-icon>
          {{ t('Consultations_Book') }}
        </v-btn>
      </template>
    </PageHero>

    <section class="prk-section">
      <span class="prac-aurora" aria-hidden="true"></span>
      <div class="prk-inner">
        <v-progress-linear
          v-if="loading"
          indeterminate
          color="var(--color-primary)"
          class="prk-loader"
          :aria-label="t('Practitioners_Loading')"
        />

        <div v-else-if="healers.length" class="prk-grid">
          <router-link
            v-for="healer in healers"
            :key="healer.id"
            class="prk-card hover-lift-premium"
            :to="'/practitioners/' + healer.id"
          >
            <div class="prk-avatar" :style="{ '--avatar-color': avatarColor(healer) }">{{ initials(healer) }}</div>
            <div class="prk-body">
              <h3 class="prk-name">{{ fullName(healer) }}</h3>
              <div class="prk-meta">
                <div class="prk-city">
                  <v-icon size="15" aria-hidden="true">mdi-map-marker-outline</v-icon>
                  {{ healer.city || t('Practitioners_City_Unknown') }}
                </div>
                <span class="prk-level">
                  <v-icon size="14" aria-hidden="true">mdi-certificate-outline</v-icon>
                  {{ t('Practitioners_Level', { level: healer.level ?? '—' }) }}
                </span>
              </div>
              <p class="prk-desc">{{ t('Practitioners_Detail_Intro') }}</p>
            </div>
            <v-icon class="prk-arrow" size="20" aria-hidden="true">mdi-chevron-right</v-icon>
          </router-link>
        </div>

        <v-empty-state
          v-else-if="error"
          :title="t('Practitioners_Empty')"
          icon="mdi-wifi-off"
          :text="error"
        />
        <v-empty-state v-else :title="t('Practitioners_Empty')" icon="mdi-account-group-outline" />

        <div class="prk-guide">
          <Disclaimer variant="notice">
            {{ t('Consultations_Desc') }}
          </Disclaimer>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n';
import PageHero from '@/components/layout/PageHero.vue';
import Disclaimer from '@/components/layout/Disclaimer.vue';
import { usePublicHealers, type PublicHealer } from '@/composables/usePublicHealers';

const { t } = useI18n();
const { healers, loading, error } = usePublicHealers();

function fullName(h: PublicHealer): string {
  const parts = [h.firstName, h.lastName].filter(Boolean);
  return parts.length ? parts.join(' ') : '—';
}

function initials(h: PublicHealer): string {
  const name = fullName(h);
  if (name === '—') return '?';
  return name
    .split(/\s+/)
    .map((w) => w.charAt(0))
    .slice(0, 2)
    .join('')
    .toUpperCase();
}

function avatarColor(h: PublicHealer): string {
  const palette = [
    '#2F6848', '#3D8B8E', '#C0404A', '#7B5EA7', '#4A8FC0',
    '#D4915B', '#C060A0', '#B08040', '#6D4C41', '#8D6E63',
  ];
  let hash = 0;
  const key = (h.id || fullName(h)).toString();
  for (let i = 0; i < key.length; i++) {
    hash = ((hash << 5) - hash + key.charCodeAt(i)) | 0;
  }
  return palette[Math.abs(hash) % palette.length];
}
</script>

<style scoped lang="scss">
.prk-page { position: relative; }

.prk-section {
  position: relative;
  padding-block: clamp(56px, 8vw, 96px);
  background: var(--color-background);
  color: var(--color-text-primary);
}

.prk-inner {
  width: min(100% - 48px, 1180px);
  margin-inline: auto;
}

.prk-loader {
  margin-bottom: 24px;
  border-radius: 3px;
  height: 3px;
}

.prk-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 28px;
}

.prk-card {
  display: flex;
  align-items: flex-start;
  gap: 20px;
  padding: 32px;
  background: var(--color-surface);
  border: 1px solid rgba(33, 75, 53, 0.1);
  border-radius: 20px;
  text-decoration: none;
  transition: all 350ms ease;
  position: relative;
  overflow: hidden;
}

.prk-card:hover {
  border-color: rgba(47, 104, 72, 0.5);
  transform: translateY(-8px);
  box-shadow: 0 30px 60px -20px rgba(0, 0, 0, 0.15);
}

.prk-avatar {
  flex-shrink: 0;
  width: 80px;
  height: 80px;
  border-radius: 20px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 1.7rem;
  font-weight: 800;
  letter-spacing: 0;
  color: var(--color-surface-alt);
  background: var(--avatar-color, linear-gradient(135deg, var(--color-primary-darken), var(--color-primary)));
  box-shadow:
    inset 0 0 0 1px rgba(var(--color-primary-light), 0.4),
    0 12px 24px -8px rgba(0, 0, 0, 0.25);
}

.prk-body {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.prk-name {
  font-size: 1.3rem;
  font-weight: 700;
  color: var(--color-text-primary);
  margin: 0;
  line-height: 1.25;
}

html[dir="ltr"] .prk-name {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

.prk-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px 14px;
}

.prk-city {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 0.9rem;
  font-weight: 500;
  color: var(--color-primary);
  margin: 0;
  line-height: 1.5;
}

.prk-level {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 0.75rem;
  font-weight: 800;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  color: var(--color-primary-darken);
  background: rgba(47, 104, 72, 0.1);
  border: 1px solid rgba(47, 104, 72, 0.28);
  border-radius: 10px;
  padding: 5px 12px;
}

.prk-desc {
  font-size: 0.88rem;
  line-height: 1.7;
  color: var(--color-text-secondary);
  margin: 0;
  max-width: 420px;
}

.prk-arrow {
  color: var(--color-primary-darken);
  margin-top: 4px;
  flex-shrink: 0;
  font-size: 18px;
  transition: transform 180ms ease;
}

.prk-card:hover .prk-arrow {
  transform: translateX(4px);
}

[dir='rtl'] .prk-arrow {
  transform: scaleX(-1);
}

[dir='rtl'] .prk-card:hover .prk-arrow {
  transform: scaleX(-1) translateX(4px);
}

.prk-guide {
  margin-top: 56px;
  max-width: 860px;
}

@media (max-width: 899px) {
  .prk-grid {
    grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
    gap: 20px;
  }
  .prk-card {
    padding: 24px;
    gap: 16px;
  }
  .prk-avatar {
    width: 72px;
    height: 72px;
    font-size: 1.5rem;
  }
  .prk-name { font-size: 1.2rem; }
  .prk-inner {
    width: min(100% - 32px, 1180px);
  }
}

@media (max-width: 599px) {
  .prk-section { padding-block: clamp(48px, 6vw, 80px); }
  .prk-grid {
    grid-template-columns: repeat(auto-fill, minmax(100%, 1fr));
    gap: 16px;
  }
  .prk-card {
    padding: 20px;
    gap: 14px;
  }
  .prk-avatar {
    width: 56px;
    height: 56px;
    font-size: 1.3rem;
  }
  .prk-name { font-size: 1.15rem; margin-bottom: 8px; }
  .prk-city, .prk-level { font-size: 0.85rem; }
  .prk-desc { font-size: 0.82rem; }
  .prk-inner { width: min(100% - 24px, 1180px); }
  .prk-guide { margin-top: 40px; max-width: 100%; }
}

@media (max-width: 389px) {
  .prk-card { padding: 16px; gap: 12px; }
  .prk-avatar { width: 48px; height: 48px; font-size: 1.1rem; }
  .prk-name { font-size: 1.05rem; }
  .prk-city, .prk-level { font-size: 0.8rem; gap: 4px 8px; }
  .prk-meta { gap: 8px 12px; }
  .prk-grid { gap: 12px; }
}

/* Aurora overlay */
.prac-aurora {
  position: absolute;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  opacity: 0.4;
  background:
    radial-gradient(60% 60% at 20% 30%, var(--color-green), transparent 70%),
    radial-gradient(50% 50% at 80% 70%, var(--color-gold), transparent 70%),
    radial-gradient(55% 55% at 50% 50%, var(--color-lavender), transparent 70%);
  filter: blur(56px);
  animation: drifting 28s ease-in-out infinite alternate;
}

@keyframes drifting {
  0% { transform: translate3d(-5%, -5%, 0) scale(1); }
  100% { transform: translate3d(5%, 5%, 0) scale(1.05); }
}

@media (prefers-reduced-motion: reduce) {
  .prac-aurora { animation: none; }
}
</style>

<template>
  <div class="doc-page">
    <PageHero
      eyebrow="Doctors_Eyebrow"
      title="Doctors_Title"
      subtitle="Doctors_Subtitle"
    >
      <template #actions>
        <v-btn variant="tonal" color="primary" size="small" rounded="pill" elevation="0" to="/consultations">
          <v-icon start size="18">mdi-calendar-check-outline</v-icon>
          {{ t('Consultations_Book') }}
        </v-btn>
      </template>
    </PageHero>

    <section class="dr-section">
      <span class="doc-aurora" aria-hidden="true"></span>
      <div class="dr-inner">
        <v-progress-linear
          v-if="loading"
          indeterminate
          color="var(--color-primary)"
          class="dr-loader"
          :aria-label="t('Doctors_Loading')"
        />

        <template v-else-if="doctors.length">
          <!-- Search & filter toolbar -->
          <div class="dr-toolbar">
            <div class="dr-toolbar-group">
              <v-text-field
                v-model="search"
                variant="outlined"
                density="comfortable"
                hide-details
                :placeholder="t('Doctors_Search_Placeholder')"
                prepend-inner-icon="mdi-magnify"
                class="dr-search"
                clearable
              />
            </div>
            <div class="dr-toolbar-group">
              <v-select
                v-model="specialty"
                variant="outlined"
                density="comfortable"
                hide-details
                :label="t('Doctors_Specialty')"
                :items="specialtyOptions"
                class="dr-specialty"
                clearable
              />
            </div>
            <div class="dr-toolbar-actions">
              <span class="dr-results-count">{{ filteredDoctors.length }} {{ t('Doctors_Found') }}</span>
            </div>
          </div>

          <!-- Editorial intro -->
          <div class="dr-editorial">
            <div class="dr-editorial-inner">
              <p class="dr-editorial-eyebrow">{{ t('Doctors_Editorial_Eyebrow') }}</p>
              <h2 class="dr-editorial-title">{{ t('Doctors_Editorial_Title') }}</h2>
              <p class="dr-editorial-text">{{ t('Doctors_Editorial_Text') }}</p>
            </div>
          </div>

          <!-- Doctor grid -->
          <div v-if="filteredDoctors.length" class="dr-grid">
            <router-link
              v-for="doctor in filteredDoctors"
              :key="doctor.id"
              class="dr-card-link card-interactive"
              :to="'/doctors/' + doctor.id"
              v-reveal
              :style="{ '--reveal-delay': `${(indexOf(doctor) % 8) * 60}ms` }"
            >
              <div class="dr-card-body">
                <div class="dr-card-media">
                  <div class="dr-avatar" :style="{ '--avatar-color': avatarColor(doctor) }">{{ initials(doctor) }}</div>
                  <span v-if="doctor.verified" class="dr-badge verified">
                    <v-icon size="14">mdi-check-circle</v-icon>
                    {{ t('Doctors_Verified') }}
                  </span>
                  <span v-if="doctor.isAcceptingNew" class="dr-badge accepting">
                    <v-icon size="14">mdi-check-decagram</v-icon>
                    {{ t('Doctor_Detail_AcceptingNew') }}
                  </span>
                </div>
                <div class="dr-card-content">
                  <h3 class="dr-name">{{ fullName(doctor) }}</h3>
                  <div class="dr-meta">
                    <p v-if="doctor.specialty" class="dr-specialty">
                      <v-icon size="15" aria-hidden="true">mdi-briefcase-outline</v-icon>
                      {{ doctor.specialty }}
                    </p>
                    <p v-if="doctor.city" class="dr-city">
                      <v-icon size="15" aria-hidden="true">mdi-map-marker-outline</v-icon>
                      {{ doctor.city }}
                    </p>
                  </div>
                  <div v-if="doctor.yearsExperience || doctor.ratingAvg" class="dr-stats">
                    <span v-if="doctor.yearsExperience" class="dr-stat">
                      <v-icon size="14" aria-hidden="true">mdi-calendar-clock-outline</v-icon>
                      {{ t('Doctor_Detail_Years', { count: doctor.yearsExperience }) }}
                    </span>
                    <span v-if="doctor.ratingAvg" class="dr-stat dr-stat--rating">
                      <v-icon size="14" color="gold" aria-hidden="true">mdi-star</v-icon>
                      {{ doctor.ratingAvg.toFixed(1) }}
                    </span>
                  </div>
                </div>
              </div>
            </router-link>
          </div>

          <v-empty-state
            v-else
            :title="t('Doctors_No_Results')"
            icon="mdi-account-search-outline"
          />
        </template>

        <v-empty-state
          v-else-if="error"
          :title="t('Doctors_Unavailable')"
          icon="mdi-stethoscope"
          :text="t('Doctors_Unavailable_Desc')"
        >
          <v-btn color="primary" rounded="pill" to="/consultations">
            {{ t('Consultations_Ask_Title') }}
          </v-btn>
        </v-empty-state>

        <div v-else class="dr-empty">
          <span class="dr-empty-ico"><v-icon size="44" aria-hidden="true">mdi-stethoscope</v-icon></span>
          <p class="dr-empty-eyebrow">{{ t('Doctors_Editorial_Eyebrow') }}</p>
          <h2 class="dr-empty-title">{{ t('Doctors_Unavailable') }}</h2>
          <p class="dr-empty-desc">{{ t('Doctors_Unavailable_Desc') }}</p>
          <div class="dr-empty-next">
            <p class="dr-empty-sched">{{ t('Doctors_Schedule_Note') }}</p>
          </div>
          <div class="dr-empty-actions">
            <v-btn color="primary" rounded="pill" elevation="0" to="/consultations">
              {{ t('Consultations_Ask_Title') }}
            </v-btn>
            <v-btn variant="outlined" color="primary" rounded="pill" to="/practitioners">
              {{ t('Nav_Practitioners') }}
            </v-btn>
          </div>
        </div>

        <div class="dr-note">
          <Disclaimer variant="redflags">
            {{ t('Doctors_Note') }}
          </Disclaimer>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import PageHero from '@/components/layout/PageHero.vue';
import Disclaimer from '@/components/layout/Disclaimer.vue';
import { useDoctors, type Doctor } from '@/composables/useDoctors';

const { t } = useI18n();
const { doctors, loading, error } = useDoctors();

const search = ref('');
const specialty = ref<string | null>(null);

const specialties = computed(() => Array.from(new Set(doctors.value.map((d) => d.specialty).filter((s): s is string => Boolean(s)))));

const specialtyOptions = computed(() => specialties.value.map((s) => ({ title: s, value: s })));

const filteredDoctors = computed(() => {
  const q = search.value.trim().toLowerCase();
  return doctors.value.filter((d) => {
    if (specialty.value && d.specialty !== specialty.value) return false;
    if (!q) return true;
    const hay = [d.firstName, d.lastName, d.specialty, d.city].filter(Boolean).join(' ').toLowerCase();
    return hay.includes(q);
  });
});

function indexOf(d: Doctor): number {
  return filteredDoctors.value.findIndex((doc) => doc.id === d.id);
}

function fullName(d: Doctor): string {
  const parts = [d.firstName, d.lastName].filter(Boolean);
  return parts.length ? parts.join(' ') : '—';
}

function initials(d: Doctor): string {
  const name = fullName(d);
  if (name === '—') return '?';
  return name
    .split(/\s+/)
    .map((w) => w.charAt(0))
    .slice(0, 2)
    .join('')
    .toUpperCase();
}

function avatarColor(d: Doctor): string {
  const palette = [
    '#2F6848', '#3D8B8E', '#C0404A', '#7B5EA7', '#4A8FC0',
    '#D4915B', '#C060A0', '#B08040', '#6D4C41', '#8D6E63',
  ];
  let hash = 0;
  const key = (d.id || fullName(d)).toString();
  for (let i = 0; i < key.length; i++) {
    hash = ((hash << 5) - hash + key.charCodeAt(i)) | 0;
  }
  return palette[Math.abs(hash) % palette.length];
}
</script>

<style scoped lang="scss">
.doc-page { position: relative; }

.dr-section {
  padding-block: clamp(56px, 8vw, 96px);
  background: var(--color-background);
  color: var(--color-text-primary);
  position: relative;
}

.dr-inner {
  width: min(100% - 48px, 1180px);
  margin-inline: auto;
}

.dr-loader {
  margin-bottom: 28px;
  border-radius: 3px;
  height: 3px;
}

/* ── Toolbar ── */
.dr-toolbar {
  display: grid;
  grid-template-columns: 1fr 280px auto;
  gap: 16px;
  margin-bottom: 40px;
  align-items: end;
}

.dr-toolbar-group {
  display: flex;
  flex-direction: column;
}

.dr-search { max-width: 100%; }
.dr-specialty { width: 100%; }

.dr-results-count {
  font-size: 0.85rem;
  font-weight: 600;
  color: var(--color-text-secondary);
  white-space: nowrap;
}

/* ── Editorial ── */
.dr-editorial {
  max-width: 760px;
  margin: 0 auto 56px;
  padding: 0 24px;
  text-align: center;
}

.dr-editorial-inner {
  display: flex;
  flex-direction: column;
  align-items: center;
}

.dr-editorial-eyebrow {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  font-size: 0.78rem;
  font-weight: 700;
  letter-spacing: 0.18em;
  text-transform: uppercase;
  color: var(--color-primary);
  margin: 0 0 16px;
  justify-content: center;

  &::before {
    content: '';
    width: 40px;
    height: 1px;
    border-radius: 1px;
    background: var(--color-primary);
  }
}

html[dir="rtl"] .dr-editorial-eyebrow::before { width: 0; }

.dr-editorial-title {
  font-size: clamp(1.6rem, 3vw, 2.6rem);
  font-weight: 600;
  line-height: 1.2;
  color: var(--color-text-primary);
  margin: 0 0 16px;
  max-width: 640px;
  margin-inline: auto;
}

html[dir="ltr"] .dr-editorial-title {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

.dr-editorial-text {
  font-size: 1.05rem;
  line-height: 1.8;
  color: var(--color-text-secondary);
  margin: 0;
  max-width: 680px;
  margin-inline: auto;
}

/* ── Grid ── */
.dr-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 28px;
}

.dr-card-link {
  display: block;
  background: var(--color-surface);
  border: 1px solid rgba(33, 75, 53, 0.1);
  border-radius: 20px;
  text-decoration: none;
  transition: all 350ms ease;
  overflow: hidden;
  position: relative;
}

.dr-card-link:hover {
  border-color: rgba(47, 104, 72, 0.5);
  transform: translateY(-8px);
  box-shadow: 0 30px 60px -20px rgba(0, 0, 0, 0.15);
}

.dr-card-body {
  display: flex;
  flex-direction: column;
  gap: 16px;
  padding: 32px;
}

.dr-card-media {
  position: relative;
  display: flex;
  align-items: center;
  gap: 10px;
}

.dr-avatar {
  flex-shrink: 0;
  width: 80px;
  height: 80px;
  border-radius: 20px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 1.7rem;
  font-weight: 800;
  color: var(--color-surface-alt);
  background: var(--avatar-color, linear-gradient(135deg, var(--color-primary-darken), var(--color-primary)));
  box-shadow:
    inset 0 0 0 1px rgba(var(--color-primary-light), 0.4),
    0 12px 24px -8px rgba(0, 0, 0, 0.25);
}

.dr-badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 0.7rem;
  font-weight: 800;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  border-radius: 10px;
  padding: 5px 10px;
  white-space: nowrap;
}

.dr-badge.verified {
  background: rgba(35, 177, 77, 0.1);
  color: #1c7a3d;
  border: 1px solid rgba(35, 177, 77, 0.28);
}

.dr-badge.accepting {
  background: rgba(198, 162, 74, 0.1);
  color: #a87d2e;
  border: 1px solid rgba(198, 162, 74, 0.28);
}

.dr-card-content {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.dr-name {
  font-size: 1.3rem;
  font-weight: 700;
  color: var(--color-text-primary);
  margin: 0;
  line-height: 1.25;
}

html[dir="ltr"] .dr-name {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

.dr-meta {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.dr-specialty,
.dr-city {
  display: flex;
  align-items: center;
  gap: 7px;
  font-size: 0.9rem;
  font-weight: 500;
  color: var(--color-primary);
  margin: 0;
  line-height: 1.5;
}

.dr-stats {
  display: flex;
  gap: 14px;
  margin-top: 4px;
}

.dr-stat {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 0.82rem;
  font-weight: 600;
  color: var(--color-text-secondary);
}

.dr-stat--rating {
  color: var(--color-primary-darken);
}

/* Empty states */
.dr-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 14px;
  text-align: center;
  background: var(--color-surface);
  border: 1px solid rgba(33, 75, 53, 0.12);
  border-radius: 16px;
  padding: clamp(40px, 6vw, 64px) clamp(24px, 4vw, 40px);
  max-width: 760px;
  margin-inline: auto;
}

.dr-empty-ico {
  width: 84px;
  height: 84px;
  border-radius: 18px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--color-surface-alt);
  background: linear-gradient(145deg, var(--color-primary-darken), var(--color-primary));
  box-shadow: inset 0 0 0 1px rgba(var(--color-primary-light), 0.3);
}

.dr-empty-eyebrow {
  margin: 2px 0 0;
  font-size: 0.78rem;
  font-weight: 700;
  letter-spacing: 0.16em;
  text-transform: uppercase;
  color: var(--color-primary);
}

.dr-empty-title {
  font-size: clamp(1.45rem, 2.4vw, 2rem);
  font-weight: 600;
  color: var(--color-text-primary);
  margin: 0;
  line-height: 1.2;
  max-width: 22ch;
  text-wrap: balance;
}

html[dir="ltr"] .dr-empty-title {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

.dr-empty-desc {
  font-size: 1.02rem;
  line-height: 1.75;
  color: var(--color-text-secondary);
  margin: 0;
  max-width: 58ch;
}

.dr-empty-next {
  width: 100%;
  max-width: 58ch;
  margin-top: 4px;
  padding: 14px 16px;
  border-radius: 12px;
  background: var(--color-background);
  border: 1px solid rgba(33, 75, 53, 0.1);
}

.dr-empty-sched {
  font-size: 0.95rem;
  line-height: 1.65;
  color: var(--color-text-deep);
  margin: 0;
}

.dr-empty-actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 12px;
  margin-top: 8px;
}

.dr-empty-actions .v-btn {
  text-transform: none;
  letter-spacing: 0;
  font-weight: 700;
}

.dr-note {
  margin-top: 64px;
  max-width: 860px;
  margin-inline: auto;
}

@media (max-width: 899px) {
  .dr-toolbar {
    grid-template-columns: 1fr;
    gap: 12px;
  }

  .dr-toolbar-actions {
    order: -1;
    text-align: center;
  }
}

@media (max-width: 599px) {
  .dr-toolbar {
    grid-template-columns: 1fr;
    gap: 8px;
  }

  .dr-grid {
    grid-template-columns: repeat(auto-fill, minmax(100%, 1fr));
    gap: 20px;
  }

  .dr-card-body {
    padding: 24px;
  }

  .dr-avatar {
    width: 72px;
    height: 72px;
    font-size: 1.5rem;
  }

  .dr-name { font-size: 1.2rem; }
}

/* Aurora overlay */
.doc-aurora {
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
  .doc-aurora { animation: none; }
}
</style>

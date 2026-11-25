<template>
  <div>
    <PageHero
      eyebrow="Conditions_Eyebrow"
      title="Conditions_Title"
      subtitle="Conditions_Subtitle"
      back-to="/symptoms"
      back-label="Nav_Symptoms"
    />

    <section class="cond-section">
      <span class="cond-aurora" aria-hidden="true" />
      <div class="cond-inner">
        <!-- Safety notice: visible before any list content. -->
        <Disclaimer variant="notice" class="cond-safety">
          <strong class="cond-safety-strong">{{ t('Conditions_Disclaimer_Title') }}</strong>
          {{ t('Conditions_Disclaimer') }}
        </Disclaimer>

        <div class="cond-toolbar">
          <v-text-field
            v-model="search"
            variant="outlined"
            density="comfortable"
            hide-details
            :placeholder="t('Conditions_Search_Placeholder')"
            :aria-label="t('Conditions_Search_Placeholder')"
            prepend-inner-icon="mdi-magnify"
            clearable
            class="cond-search"
            data-test="conditions-search"
          />

          <div class="cond-chips" role="group" :aria-label="t('Conditions_Systems_Label')">
            <button
              type="button"
              class="cond-chip"
              :class="{ active: activeSystem === 'all' }"
              :aria-pressed="activeSystem === 'all'"
              @click="setSystem('all')"
            >
              {{ t('Conditions_All_Systems') }}
              <span class="cond-chip-count">{{ totalConditionCount() }}</span>
            </button>
            <button
              v-for="category in CONDITION_CATEGORIES"
              :key="category.id"
              type="button"
              class="cond-chip"
              :class="{ active: activeSystem === category.id }"
              :aria-pressed="activeSystem === category.id"
              @click="setSystem(category.id)"
            >
              {{ textFor(category.name, locale) }}
              <span class="cond-chip-count">{{ categoryCount(category) }}</span>
            </button>
          </div>
        </div>

        <div class="cond-summary" aria-live="polite">
          <p class="cond-summary-text">
            {{ t('Conditions_Results_Count', { count: resultConditionCount }) }}
          </p>
          <button
            v-if="search || activeSystem !== 'all'"
            type="button"
            class="cond-clear"
            @click="clearFilters"
          >
            <v-icon size="15">mdi-close-circle-outline</v-icon>
            {{ t('Conditions_Clear_Filters') }}
          </button>
        </div>

        <div v-if="filteredCategories.length" class="cond-systems">
          <section
            v-for="category in filteredCategories"
            :id="'system-' + category.id"
            :key="category.id"
            class="cond-system"
            :style="{ '--system-color': category.categoryColor }"
          >
            <header class="cond-system-head">
              <h2 class="cond-system-title">{{ textFor(category.name, locale) }}</h2>
              <span class="cond-system-meta">
                {{ t('Conditions_Organs_Count', { count: category.organs.length }) }}
              </span>
            </header>

            <div class="cond-grid">
              <article
                v-for="organ in category.organs"
                :key="category.id + '-' + organ.id"
                class="cond-organ"
              >
                <div class="cond-organ-head">
                  <h3 class="cond-organ-title">{{ textFor(organ.name, locale) }}</h3>
                  <span class="cond-organ-count">
                    {{ t('Conditions_Items_Count', { count: organ.conditions.length }) }}
                  </span>
                </div>

                <div v-if="organ.anatomy" class="cond-organ-links">
                  <router-link
                    :to="'/body?organ=' + organ.anatomy"
                    class="cond-organ-link"
                  >
                    <v-icon size="14">mdi-human-male-height</v-icon>
                    {{ t('Conditions_In3D') }}
                  </router-link>
                  <router-link
                    :to="'/organs/' + organ.anatomy"
                    class="cond-organ-link cond-organ-link--muted"
                  >
                    {{ t('Conditions_Open_Organ') }}
                    <v-icon size="14">mdi-arrow-right</v-icon>
                  </router-link>
                </div>
                <p v-else class="cond-not-modelled">
                  <v-icon size="13">mdi-cube-off-outline</v-icon>
                  {{ t('Conditions_NotModelled') }}
                </p>

                <ul class="cond-list">
                  <li v-for="(condition, i) in organ.conditions" :key="organ.id + '-c-' + i" class="cond-item">
                    <span>{{ textFor(condition, locale) }}</span>
                    <span
                      v-if="condition.reviewNote"
                      class="cond-flag"
                      :title="textFor(condition.reviewNote, locale)"
                    >
                      <v-icon size="13" aria-hidden="true">mdi-flag-outline</v-icon>
                      <span class="cond-flag-text">{{ textFor(condition.reviewNote, locale) }}</span>
                    </span>
                  </li>
                </ul>
              </article>
            </div>
          </section>
        </div>

        <v-empty-state
          v-else
          icon="mdi-magnify-close"
          :title="t('Conditions_No_Results')"
          :text="t('Conditions_No_Results_Hint')"
        >
          <template #actions>
            <v-btn color="primary" elevation="0" @click="clearFilters">
              {{ t('Conditions_Clear_Filters') }}
            </v-btn>
          </template>
        </v-empty-state>

        <!-- Responsible-use guidance -->
        <section class="cond-about" aria-labelledby="cond-about-title">
          <h2 id="cond-about-title" class="cond-about-title">{{ t('Conditions_About_Title') }}</h2>
          <ul class="cond-about-list">
            <li v-for="key in ABOUT_KEYS" :key="key">
              <v-icon size="17" aria-hidden="true">mdi-check-circle-outline</v-icon>
              <span>{{ t(key) }}</span>
            </li>
          </ul>
          <p class="cond-source">{{ t('Conditions_Source') }}</p>
        </section>

        <div class="cond-actions">
          <v-btn to="/body" class="cond-btn cond-btn--primary" size="large" elevation="0">
            {{ t('Conditions_Explore_Body') }}
            <v-icon end size="18">mdi-human-male-height</v-icon>
          </v-btn>
          <v-btn to="/symptoms" variant="outlined" class="cond-btn" size="large">
            {{ t('Nav_Symptoms') }}
            <v-icon end size="18">mdi-magnify</v-icon>
          </v-btn>
          <v-btn to="/booking" class="cond-btn cond-btn--gold" size="large" elevation="0">
            {{ t('Conditions_Book_CTA') }}
            <v-icon end size="18">mdi-calendar-check</v-icon>
          </v-btn>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';
import PageHero from '@/components/layout/PageHero.vue';
import Disclaimer from '@/components/layout/Disclaimer.vue';
import {
  CONDITION_CATEGORIES,
  searchConditionCategories,
  textFor,
  totalConditionCount,
  type ReferenceCategory,
} from '@/data/conditions';

const { t, locale } = useI18n();
const route = useRoute();
const router = useRouter();

const ABOUT_KEYS = [
  'Conditions_About_NotDiagnosis',
  'Conditions_About_Association',
  'Conditions_About_NoCause',
  'Conditions_About_Consult',
  'Conditions_About_DoNotDelay',
];

const search = ref('');
const activeSystem = ref('all');

function systemFromQuery(): string {
  const raw = route.query.system;
  if (typeof raw === 'string' && CONDITION_CATEGORIES.some((category) => category.id === raw)) {
    return raw;
  }
  return 'all';
}

watch(
  () => route.query.system,
  () => {
    activeSystem.value = systemFromQuery();
  },
  { immediate: true }
);

function setSystem(id: string) {
  activeSystem.value = id;
  const query = { ...route.query };
  if (id === 'all') delete query.system;
  else query.system = id;
  router.replace({ query }).catch(() => {});
}

function clearFilters() {
  search.value = '';
  setSystem('all');
}

function categoryCount(category: ReferenceCategory): number {
  return category.organs.reduce((sum, organ) => sum + organ.conditions.length, 0);
}

const filteredCategories = computed(() => {
  const searched = searchConditionCategories(search.value || '');
  if (activeSystem.value === 'all') return searched;
  return searched.filter((category) => category.id === activeSystem.value);
});

const resultConditionCount = computed(() =>
  filteredCategories.value.reduce(
    (sum, category) => sum + category.organs.reduce((n, organ) => n + organ.conditions.length, 0),
    0
  )
);
</script>

<style scoped lang="scss">
.cond-section {
  position: relative;
  padding-block: clamp(48px, 7vw, 88px) clamp(64px, 9vw, 112px);
  background: var(--color-background);
  color: var(--color-text-primary);
}

.cond-inner {
  width: min(100% - 48px, 1180px);
  margin-inline: auto;
}

.cond-safety {
  margin-bottom: 32px;
}

.cond-safety-strong {
  display: block;
  margin-bottom: 4px;
}

.cond-toolbar {
  display: flex;
  flex-direction: column;
  gap: 18px;
  padding: 22px;
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: 12px;
  box-shadow: 0 10px 28px -22px color-mix(in srgb, var(--color-forest-deep) 22%, transparent);
}

.cond-search {
  max-width: 100%;
}

.cond-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  padding-top: 2px;
}

.cond-chip {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  min-height: 40px;
  padding: 6px 14px;
  border: 1px solid var(--color-border);
  border-radius: 2px;
  background: transparent;
  color: var(--color-text-primary);
  font: inherit;
  font-size: 0.9rem;
  font-weight: 600;
  cursor: pointer;
  text-align: start;
  transition: background 160ms ease, border-color 160ms ease, color 160ms ease;
}

.cond-chip:hover {
  border-color: var(--color-primary);
  color: var(--color-primary);
}

.cond-chip.active {
  background: linear-gradient(135deg, var(--color-forest-deep) 0%, var(--color-primary) 100%);
  border-color: transparent;
  color: var(--color-surface);
}

.cond-chip:focus-visible,
.cond-clear:focus-visible,
.cond-organ-link:focus-visible {
  outline: 2px solid var(--color-secondary);
  outline-offset: 2px;
}

.cond-chip-count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 22px;
  height: 20px;
  padding-inline: 6px;
  border-radius: 999px;
  background: color-mix(in srgb, var(--color-primary) 12%, transparent);
  color: var(--color-primary);
  font-size: 0.7rem;
  font-variant-numeric: tabular-nums;
}

.cond-chip.active .cond-chip-count {
  background: color-mix(in srgb, var(--color-background) 18%, transparent);
  color: var(--color-background);
}

.cond-summary {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  margin-block: 24px 18px;
}

.cond-summary-text {
  margin: 0;
  font-size: 0.9rem;
  font-weight: 600;
  color: var(--color-text-secondary);
}

.cond-clear {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 40px;
  padding: 4px 2px;
  border: 0;
  background: none;
  color: var(--color-primary);
  font: inherit;
  font-size: 0.86rem;
  font-weight: 700;
  cursor: pointer;
}

.cond-systems {
  display: flex;
  flex-direction: column;
  gap: 56px;
}

.cond-system {
  position: relative;
}

.cond-system-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 14px;
  flex-wrap: wrap;
  padding: 0 0 14px 0;
  margin-bottom: 24px;
  position: relative;
}

.cond-system-head::before {
  content: '';
  position: absolute;
  inset-inline-start: 0;
  bottom: -1px;
  height: 4px;
  border-radius: 2px;
  background: var(--system-color, var(--color-primary));
}

.cond-system-title {
  margin: 0;
  font-size: clamp(24px, 3vw, 36px);
  font-weight: 800;
  line-height: 1.1;
  color: var(--color-forest-deep);
  letter-spacing: -0.02em;
}

html[dir='ltr'] .cond-system-title {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

html[dir='rtl'] .cond-system-title {
  font-family: var(--font-family-arabic);
  letter-spacing: 0;
}

.cond-system-meta {
  font-size: 0.85rem;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--color-primary);
  padding-top: 4px;
}

.cond-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 20px;
  align-items: start;
}

.cond-organ {
  padding: 24px;
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: 18px;
  min-width: 0;
  transition: all 300ms ease;
  position: relative;
}

.cond-organ::before {
  content: '';
  position: absolute;
  inset-inline-start: 0;
  top: 0;
  bottom: 0;
  width: 4px;
  border-radius: 0 18px 18px 0;
  background: var(--system-color, var(--color-primary));
  opacity: 0;
  transition: opacity 300ms ease;
}

.cond-organ:hover {
  border-color: color-mix(in srgb, var(--color-primary) 30%, transparent);
  box-shadow: 0 20px 40px -20px color-mix(in srgb, var(--color-primary) 30%, transparent);
  transform: translateY(-4px);
}

.cond-organ:hover::before {
  opacity: 1;
}

.cond-organ-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}

.cond-organ-title {
  margin: 0;
  font-size: 1.15rem;
  font-weight: 700;
  color: var(--color-text-primary);
  line-height: 1.3;
}

html[dir='ltr'] .cond-organ-title {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

.cond-organ-count {
  flex: none;
  font-size: 0.75rem;
  font-weight: 700;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: var(--color-primary);
  background: color-mix(in srgb, var(--color-primary) 8%, transparent);
  padding: 2px 8px;
  border-radius: 999px;
}

.cond-organ-links {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 12px;
}

.cond-organ-link {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-height: 32px;
  font-size: 0.78rem;
  font-weight: 700;
  color: var(--color-primary);
  text-decoration: none;
}

.cond-organ-link:hover {
  color: var(--color-primary-darken);
  text-decoration: underline;
}

.cond-organ-link--muted {
  color: var(--color-text-secondary);
}

[dir='rtl'] .cond-organ-link .mdi-arrow-right {
  transform: scaleX(-1);
}

.cond-not-modelled {
  display: flex;
  align-items: center;
  gap: 5px;
  margin: 0 0 12px;
  font-size: 0.74rem;
  color: var(--color-text-secondary);
}

.cond-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.cond-item {
  position: relative;
  padding-inline-start: 14px;
  font-size: 0.92rem;
  line-height: 1.5;
  color: var(--color-text-deep);
}

.cond-item::before {
  content: '';
  position: absolute;
  inset-inline-start: 0;
  top: 0.58em;
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--color-primary);
  opacity: 0.55;
}

.cond-flag {
  display: flex;
  align-items: flex-start;
  gap: 5px;
  margin-top: 5px;
  padding: 6px 8px;
  border-inline-start: 2px solid var(--color-secondary);
  background: color-mix(in srgb, var(--color-secondary) 8%, transparent);
  color: var(--color-gold-ink);
  font-size: 0.72rem;
  line-height: 1.45;
}

.cond-flag-text {
  min-width: 0;
}

.cond-about {
  margin-top: 56px;
  padding: 28px;
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: 3px;
}

.cond-about-title {
  margin: 0 0 16px;
  font-size: 1.25rem;
  font-weight: 500;
  color: var(--color-text-primary);
}

html[dir='ltr'] .cond-about-title {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

.cond-about-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.cond-about-list li {
  display: flex;
  align-items: flex-start;
  gap: 9px;
  font-size: 0.94rem;
  line-height: 1.65;
  color: var(--color-text-deep);
}

.cond-about-list .v-icon {
  flex: none;
  margin-top: 3px;
  color: var(--color-primary);
}

.cond-source {
  margin: 18px 0 0;
  padding-top: 14px;
  border-top: 1px solid rgba(33, 75, 53, 0.1);
  font-size: 0.76rem;
  line-height: 1.6;
  color: var(--color-text-secondary);
}

.cond-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  justify-content: center;
  margin-top: 40px;
}

.cond-btn {
  text-transform: none;
  font-weight: 600;
}

.cond-btn--primary {
  background: var(--color-primary);
  color: var(--color-surface);
}

.cond-btn--primary:hover {
  background: var(--color-primary-darken);
}

.cond-btn--gold {
  background: var(--color-secondary);
  color: var(--color-gold-text);
}

.cond-btn--gold:hover {
  background: var(--color-secondary-dark);
}

@media (max-width: 599px) {
  .cond-inner {
    width: min(100% - 36px, 1180px);
  }

  .cond-toolbar {
    padding: 18px;
  }

  .cond-grid {
    grid-template-columns: 1fr;
  }

  .cond-system-head {
    align-items: flex-start;
    flex-direction: column;
    gap: 4px;
  }

  .cond-about {
    padding: 20px;
  }

  .cond-actions .cond-btn {
    width: 100%;
  }
}

@media (max-width: 389px) {
  .cond-inner {
    width: min(100% - 28px, 1180px);
  }

  .cond-chip {
    font-size: 0.84rem;
    padding-inline: 11px;
  }

  .cond-organ {
    padding: 18px;
  }
}

.cond-aurora {
  position: absolute;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  opacity: 0.45;
  background:
    radial-gradient(60% 50% at 20% 30%, var(--color-green), transparent 70%),
    radial-gradient(55% 45% at 80% 70%, var(--color-gold), transparent 70%),
    radial-gradient(50% 40% at 50% 50%, var(--color-lavender), transparent 70%);
  filter: blur(56px);
  animation: drifting 28s ease-in-out infinite alternate;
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
  .cond-aurora {
    animation: none;
  }
}
</style>

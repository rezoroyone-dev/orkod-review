<template>
  <div class="conditions-page">
    <PageHero
      eyebrow="Conditions_Eyebrow"
      title="Conditions_Title"
      subtitle="Conditions_Subtitle"
      back-to="/symptoms"
      back-label="Nav_Symptoms"
    />

    <section class="conditions-safety">
      <Disclaimer variant="notice" class="conditions-safety-box">
        <strong class="conditions-safety-title">{{ t('Conditions_Disclaimer_Title') }}</strong>
        {{ t('Conditions_Disclaimer') }}
      </Disclaimer>
    </section>

    <section class="conditions-toolbar">
      <div class="conditions-search-wrap">
        <div class="conditions-search-field">
          <v-icon class="conditions-search-icon" size="18">mdi-magnify</v-icon>
          <input
            v-model="search"
            type="search"
            :placeholder="t('Conditions_Search_Placeholder')"
            :aria-label="t('Conditions_Search_Placeholder')"
            class="conditions-search-input"
            data-test="conditions-search"
            spellcheck="false"
          />
          <button
            v-if="search"
            type="button"
            class="conditions-search-clear"
            @click="search = ''"
            :aria-label="t('Conditions_Clear_Search')"
          >
            <v-icon size="16">mdi-close</v-icon>
          </button>
        </div>
        <p v-if="search" class="conditions-search-hint">{{ t('Conditions_Search_Hint') }}</p>
      </div>

      <div class="conditions-systems-wrap">
        <span class="conditions-systems-label">{{ t('Conditions_Systems_Label') }}</span>
        <div class="conditions-system-chips" role="group" :aria-label="t('Conditions_Systems_Label')">
          <button
            type="button"
            class="conditions-system-chip"
            :class="{ active: activeSystem === 'all' }"
            :aria-pressed="activeSystem === 'all'"
            @click="setSystem('all')"
          >
            <span class="conditions-chip-dot" :style="{ background: 'var(--color-primary)' }"></span>
            {{ t('Conditions_All_Systems') }}
          </button>
          <button
            v-for="category in CONDITION_CATEGORIES"
            :key="category.id"
            type="button"
            class="conditions-system-chip"
            :class="{ active: activeSystem === category.id }"
            :aria-pressed="activeSystem === category.id"
            @click="setSystem(category.id)"
          >
            <span class="conditions-chip-dot" :style="{ background: category.categoryColor }"></span>
            {{ textFor(category.name, locale) }}
          </button>
        </div>
      </div>
    </section>

    <section class="conditions-summary" v-if="filteredCategories.length || search || activeSystem !== 'all'">
      <p class="conditions-summary-text">
        {{ t('Conditions_Results_Count', { count: resultConditionCount }) }}
      </p>
      <button
        v-if="search || activeSystem !== 'all'"
        type="button"
        class="conditions-clear"
        @click="clearFilters"
      >
        <span class="conditions-clear-icon">×</span>
        {{ t('Conditions_Clear_Filters') }}
      </button>
    </section>

    <section v-if="filteredCategories.length" class="conditions-body">
      <section
        v-for="category in filteredCategories"
        :key="category.id"
        class="conditions-system-section"
        :data-system="category.id"
      >
        <header class="conditions-system-head">
          <div class="conditions-system-identity">
            <span class="conditions-system-swatch" :style="{ background: category.categoryColor }" aria-hidden="true"></span>
            <div>
              <h2 class="conditions-system-title">{{ textFor(category.name, locale) }}</h2>
              <span class="conditions-system-meta">{{ t('Conditions_Organs_Count', { count: category.organs.length }) }}</span>
            </div>
          </div>
          <router-link
            v-if="category.organs.some((o) => o.anatomy)"
            :to="{ name: 'BodyExplorer', query: { organ: category.organs.find((o) => o.anatomy)?.anatomy } }"
            class="conditions-system-3d"
          >
            <v-icon size="14">mdi-human-male-height</v-icon>
            {{ t('Conditions_In3D') }}
          </router-link>
        </header>

        <div class="conditions-organ-list">
          <article
            v-for="organ in category.organs"
            :key="category.id + '-' + organ.id"
            class="conditions-organ"
            :data-organ="organ.id"
          >
            <header class="conditions-organ-head">
              <div class="conditions-organ-info">
                <h3 class="conditions-organ-title">{{ textFor(organ.name, locale) }}</h3>
                <span class="conditions-organ-count">{{ t('Conditions_Items_Count', { count: organ.conditions.length }) }}</span>
              </div>
              <div class="conditions-organ-actions">
                <router-link
                  v-if="organ.anatomy"
                  :to="'/body?organ=' + organ.anatomy"
                  class="conditions-organ-action conditions-organ-action--3d"
                >
                  <v-icon size="13">mdi-human-male-height</v-icon>
                  {{ t('Conditions_In3D') }}
                </router-link>
                <router-link
                  :to="'/organs/' + organ.anatomy"
                  class="conditions-organ-action conditions-organ-action--organ"
                >
                  {{ t('Conditions_Open_Organ') }}
                  <v-icon size="13" class="conditions-organ-action-icon">mdi-arrow-right</v-icon>
                </router-link>
              </div>
            </header>

            <ul class="conditions-condition-list">
              <li
                v-for="(condition, i) in organ.conditions"
                :key="organ.id + '-c-' + i"
                class="conditions-condition"
              >
                <router-link
                  :to="conditionPath(category.id, organ.id, condition.fr)"
                  class="conditions-condition-link"
                >
                  {{ textFor(condition, locale) }}
                </router-link>
                <span
                  v-if="condition.reviewNote"
                  class="conditions-condition-flag"
                  :title="textFor(condition.reviewNote, locale)"
                >
                  <v-icon size="12" aria-hidden="true">mdi-flag-outline</v-icon>
                  <span class="conditions-condition-flag-text">{{ textFor(condition.reviewNote, locale) }}</span>
                </span>
              </li>
            </ul>

            <p v-if="!organ.anatomy" class="conditions-organ-not-modelled">
              <v-icon size="12" aria-hidden="true">mdi-cube-off-outline</v-icon>
              {{ t('Conditions_NotModelled') }}
            </p>
          </article>
        </div>
      </section>
    </section>

    <v-empty-state
      v-else-if="filteredCategories.length === 0 && !filteredCategories.length"
      icon="mdi-magnify-close"
      :title="t('Conditions_No_Results')"
      :text="t('Conditions_No_Results_Hint')"
    >
      <template #actions>
        <button class="conditions-clear-btn" @click="clearFilters">{{ t('Conditions_Clear_Filters') }}</button>
      </template>
    </v-empty-state>

    <section class="conditions-about" aria-labelledby="conditions-about-title">
      <h2 id="conditions-about-title" class="conditions-about-title">{{ t('Conditions_About_Title') }}</h2>
      <ul class="conditions-about-list">
        <li v-for="key in ABOUT_KEYS" :key="key" class="conditions-about-item">
          <v-icon size="16" aria-hidden="true" class="conditions-about-icon">mdi-check-circle-outline</v-icon>
          <span>{{ t(key) }}</span>
        </li>
      </ul>
      <p class="conditions-source">{{ t('Conditions_Source') }}</p>
    </section>

    <section class="conditions-actions">
      <router-link to="/body" class="conditions-btn conditions-btn--primary">
        {{ t('Conditions_Explore_Body') }}
        <v-icon end size="17">mdi-human-male-height</v-icon>
      </router-link>
      <router-link to="/symptoms" class="conditions-btn conditions-btn--outline">
        {{ t('Nav_Symptoms') }}
        <v-icon end size="17">mdi-magnify</v-icon>
      </router-link>
      <router-link to="/booking" class="conditions-btn conditions-btn--gold">
        {{ t('Conditions_Book_CTA') }}
        <v-icon end size="17">mdi-calendar-check</v-icon>
      </router-link>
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

function conditionPath(categoryId: string, organId: string, conditionFr: string): string {
  const slug = conditionFr
    .toLowerCase()
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .replace(/œ/g, 'oe')
    .replace(/æ/g, 'ae')
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/(^-|-$)/g, '');
  return `/conditions/${categoryId}/${organId}/${slug}`;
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
.conditions-page {
  position: relative;
  background: var(--color-background);
  color: var(--color-text-primary);
  min-height: 100vh;
}

.conditions-safety {
  padding-block: clamp(24px, 4vw, 40px);
}

.conditions-safety-box {
  margin: 0;
}

.conditions-safety-title {
  color: var(--color-primary-darken);
}

.conditions-toolbar {
  display: flex;
  flex-direction: column;
  gap: 20px;
  padding: 24px;
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: 16px;
  box-shadow: 0 4px 20px -10px color-mix(in srgb, var(--color-forest-deep) 10%, transparent);
}

.conditions-search-wrap {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.conditions-search-field {
  position: relative;
  display: flex;
  align-items: center;
}

.conditions-search-icon {
  position: absolute;
  left: 14px;
  color: var(--color-text-secondary);
  z-index: 2;
}

.conditions-search-input {
  width: 100%;
  min-height: 48px;
  padding-inline: 46px 16px;
  padding-block: 10px;
  border: 1px solid var(--color-border);
  border-radius: 10px;
  background: var(--color-background);
  color: var(--color-text-primary);
  font: inherit;
  font-size: 0.95rem;
  outline: none;
  transition: border-color 180ms ease, box-shadow 180ms ease;
}

.conditions-search-input::placeholder {
  color: var(--color-text-secondary);
}

.conditions-search-input:focus {
  border-color: var(--color-primary);
  box-shadow: 0 0 0 4px color-mix(in srgb, var(--color-primary) 15%, transparent);
}

.conditions-search-clear {
  position: absolute;
  right: 12px;
  background: none;
  border: none;
  color: var(--color-text-secondary);
  cursor: pointer;
  padding: 6px;
  line-height: 0;
}

.conditions-search-clear:hover {
  color: var(--color-primary);
}

.conditions-search-hint {
  margin: 0;
  font-size: 0.82rem;
  color: var(--color-text-secondary);
  font-style: italic;
}

.conditions-systems-wrap {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.conditions-systems-label {
  font-size: 0.8rem;
  font-weight: 700;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: var(--color-text-secondary);
  padding-left: 2px;
}

.conditions-system-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.conditions-system-chip {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  min-height: 40px;
  padding: 6px 14px;
  border: 1px solid var(--color-border);
  border-radius: 10px;
  background: transparent;
  color: var(--color-text-primary);
  font: inherit;
  font-size: 0.88rem;
  font-weight: 600;
  cursor: pointer;
  text-align: start;
  transition: all 160ms ease;
}

.conditions-system-chip:hover {
  border-color: var(--color-primary);
  color: var(--color-primary);
  background: color-mix(in srgb, var(--color-primary) 5%, transparent);
}

.conditions-system-chip.active {
  background: var(--color-primary);
  border-color: transparent;
  color: var(--color-surface);
}

.conditions-chip-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}

.conditions-system-chip.active .conditions-chip-dot {
  background: var(--color-surface);
}

.conditions-summary {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  margin-block: 20px 0;
  padding: 0 24px;
}

.conditions-summary-text {
  margin: 0;
  font-size: 0.9rem;
  font-weight: 600;
  color: var(--color-text-secondary);
}

.conditions-clear {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 36px;
  padding: 4px 12px;
  border: 1px solid var(--color-border);
  border-radius: 8px;
  background: transparent;
  color: var(--color-primary);
  font: inherit;
  font-size: 0.86rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 160ms ease;
}

.conditions-clear:hover {
  border-color: var(--color-primary);
  background: color-mix(in srgb, var(--color-primary) 5%, transparent);
}

.conditions-clear-icon {
  font-size: 1.1rem;
  line-height: 1;
}

.conditions-body {
  padding: 0 24px;
  display: flex;
  flex-direction: column;
  gap: 48px;
}

.conditions-system-section {
  position: relative;
}

.conditions-system-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
  margin-bottom: 20px;
  padding-bottom: 14px;
  border-bottom: 1px solid var(--color-border);
}

.conditions-system-identity {
  display: flex;
  align-items: center;
  gap: 12px;
}

.conditions-system-swatch {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  flex-shrink: 0;
}

.conditions-system-title {
  margin: 0;
  font-size: clamp(20px, 2.5vw, 28px);
  font-weight: 800;
  line-height: 1.15;
  color: var(--color-forest-deep);
  letter-spacing: -0.02em;
}

html[dir='ltr'] .conditions-system-title {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

html[dir='rtl'] .conditions-system-title {
  font-family: var(--font-family-arabic);
  letter-spacing: 0;
}

.conditions-system-meta {
  font-size: 0.8rem;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--color-primary);
  margin-top: 2px;
}

.conditions-system-3d {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 36px;
  padding: 6px 14px;
  border: 1px solid var(--color-border);
  border-radius: 8px;
  background: transparent;
  color: var(--color-primary);
  font: inherit;
  font-size: 0.82rem;
  font-weight: 600;
  text-decoration: none;
  transition: all 160ms ease;
}

.conditions-system-3d:hover {
  border-color: var(--color-primary);
  color: var(--color-primary);
  background: color-mix(in srgb, var(--color-primary) 5%, transparent);
}

.conditions-organ-list {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.conditions-organ {
  position: relative;
  padding: 22px;
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: 14px;
  min-width: 0;
  transition: border-color 160ms ease, box-shadow 160ms ease;
}

.conditions-organ:hover {
  border-color: var(--color-primary);
  box-shadow: 0 8px 24px -12px color-mix(in srgb, var(--color-forest-deep) 8%, transparent);
}

.conditions-organ-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 14px;
}

.conditions-organ-info {
  flex: 1;
  min-width: 0;
}

.conditions-organ-title {
  margin: 0 0 4px;
  font-size: 1.1rem;
  font-weight: 700;
  color: var(--color-text-primary);
  line-height: 1.3;
}

html[dir='ltr'] .conditions-organ-title {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

html[dir='rtl'] .conditions-organ-title {
  font-family: var(--font-family-arabic);
  letter-spacing: 0;
}

.conditions-organ-count {
  font-size: 0.75rem;
  font-weight: 700;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: var(--color-primary);
  background: color-mix(in srgb, var(--color-primary) 8%, transparent);
  padding: 2px 8px;
  border-radius: 999px;
}

.conditions-organ-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.conditions-organ-action {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-height: 32px;
  padding: 4px 10px;
  border: 1px solid var(--color-border);
  border-radius: 8px;
  background: transparent;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: 0.78rem;
  font-weight: 600;
  text-decoration: none;
  transition: all 160ms ease;
}

.conditions-organ-action:hover {
  border-color: var(--color-primary);
  color: var(--color-primary);
}

.conditions-organ-action--3d {
  color: var(--color-primary);
}

.conditions-organ-action--organ {
  color: var(--color-text-secondary);
}

.conditions-organ-action-icon {
  transform: scaleX(-1);
}

[dir='rtl'] .conditions-organ-action-icon {
  transform: scaleX(1);
}

.conditions-condition-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.conditions-condition {
  position: relative;
}

.conditions-condition-link {
  display: block;
  padding: 10px 14px;
  border-radius: 8px;
  color: var(--color-text-primary);
  text-decoration: none;
  font-size: 0.92rem;
  line-height: 1.5;
  transition: all 160ms ease;
  border: 1px solid transparent;
}

.conditions-condition-link:hover {
  background: color-mix(in srgb, var(--color-primary) 6%, transparent);
  border-color: color-mix(in srgb, var(--color-primary) 20%, transparent);
  color: var(--color-forest-deep);
  padding-inline-start: 18px;
}

html[dir='rtl'] .conditions-condition-link:hover {
  padding-inline-start: 14px;
  padding-inline-end: 18px;
}

.conditions-condition-flag {
  display: flex;
  align-items: flex-start;
  gap: 5px;
  margin-top: 4px;
  padding: 5px 10px;
  border-inline-start: 2px solid var(--color-secondary);
  background: color-mix(in srgb, var(--color-secondary) 8%, transparent);
  color: var(--color-gold-ink);
  font-size: 0.7rem;
  line-height: 1.45;
}

.conditions-condition-flag-text {
  min-width: 0;
}

.conditions-organ-not-modelled {
  margin: 0;
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 0.72rem;
  color: var(--color-text-secondary);
}

.conditions-about {
  margin-top: 56px;
  padding: 28px;
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: 14px;
}

.conditions-about-title {
  margin: 0 0 16px;
  font-size: 1.2rem;
  font-weight: 700;
  color: var(--color-text-primary);
}

html[dir='ltr'] .conditions-about-title {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

html[dir='rtl'] .conditions-about-title {
  font-family: var(--font-family-arabic);
  letter-spacing: 0;
}

.conditions-about-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.conditions-about-item {
  display: flex;
  align-items: flex-start;
  gap: 9px;
  font-size: 0.92rem;
  line-height: 1.65;
  color: var(--color-text-deep);
}

.conditions-about-icon {
  flex: none;
  margin-top: 3px;
  color: var(--color-primary);
}

.conditions-source {
  margin: 18px 0 0;
  padding-top: 14px;
  border-top: 1px solid rgba(33, 75, 53, 0.1);
  font-size: 0.76rem;
  line-height: 1.6;
  color: var(--color-text-secondary);
}

.conditions-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  justify-content: center;
  margin-top: 48px;
  padding-bottom: 40px;
}

.conditions-btn {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  min-height: 48px;
  padding-inline: 24px;
  border-radius: 10px;
  font: inherit;
  font-size: 0.9rem;
  font-weight: 600;
  text-decoration: none;
  text-transform: none;
  transition: all 160ms ease;
}

.conditions-btn--primary {
  background: var(--color-primary);
  color: var(--color-surface);
  border: none;
}

.conditions-btn--primary:hover {
  background: var(--color-primary-darken);
}

.conditions-btn--outline {
  border: 1px solid var(--color-border);
  background: transparent;
  color: var(--color-text-primary);
}

.conditions-btn--outline:hover {
  border-color: var(--color-primary);
  color: var(--color-primary);
}

.conditions-btn--gold {
  background: var(--color-secondary);
  color: var(--color-gold-text);
  border: none;
}

.conditions-btn--gold:hover {
  background: var(--color-secondary-dark);
}

.c-cond-empty {
  padding: 0 24px;
}

@media (max-width: 599px) {
  .conditions-toolbar {
    padding: 18px;
  }

  .conditions-search-input {
    min-height: 44px;
    font-size: 1rem;
  }

  .conditions-system-chips {
    overflow-x: auto;
    padding-bottom: 8px;
    scrollbar-width: none;
  }

  .conditions-system-chips::-webkit-scrollbar {
    display: none;
  }

  .conditions-system-chip {
    white-space: nowrap;
    min-height: 44px;
  }

  .conditions-summary {
    padding: 0 18px;
  }

  .conditions-body {
    padding: 0 18px;
    gap: 36px;
  }

  .conditions-system-head {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }

  .conditions-organ {
    padding: 18px;
  }

  .conditions-organ-head {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }

  .conditions-organ-actions {
    width: 100%;
    justify-content: space-between;
  }

  .conditions-condition-link {
    padding: 10px 16px;
    font-size: 0.95rem;
  }

  .conditions-about {
    padding: 20px;
  }

  .conditions-actions {
    margin-top: 36px;
  }

  .conditions-actions .conditions-btn {
    width: 100%;
    justify-content: center;
  }
}

@media (max-width: 389px) {
  .conditions-toolbar {
    padding: 16px;
  }

  .conditions-system-chip {
    font-size: 0.82rem;
    padding-inline: 11px;
  }

  .conditions-organ {
    padding: 16px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .conditions-condition-link {
    transition: none;
  }
}
</style>

<template>
  <div class="condition-detail-page">
    <PageHero
      eyebrow="Conditions_Reference_Title"
      :title="resolvedTitle"
      :subtitle="resolvedSubtitle"
      back-to="/conditions"
      back-label="Nav_Conditions"
    />

    <section class="condition-safety">
      <Disclaimer variant="notice" class="condition-safety-box">
        <strong class="condition-safety-title">{{ t('Conditions_Disclaimer_Title') }}</strong>
        {{ t('Conditions_Disclaimer') }}
      </Disclaimer>
    </section>

    <section v-if="condition" class="condition-header">
      <div class="condition-context">
        <span class="condition-system-badge" :style="{ background: systemBadgeColor }" aria-hidden="true"></span>
        <span class="condition-system-label">{{ textFor(system.name, locale) }}</span>
        <span class="condition-separator">/</span>
        <span class="condition-organ-label">{{ textFor(organ.name, locale) }}</span>
      </div>
      <h1 class="condition-title">{{ textFor(condition, locale) }}</h1>
      <p class="condition-organ-note">{{ t('Conditions_In_Organ', { organ: textFor(organ.name, locale) }) }}</p>

      <div class="condition-actions">
        <router-link
          v-if="organ.anatomy"
          :to="'/body?organ=' + organ.anatomy"
          class="condition-action condition-action--3d"
        >
          <v-icon size="15">mdi-human-male-height</v-icon>
          {{ t('Conditions_In3D') }}
        </router-link>
        <router-link
          v-if="organ.anatomy"
          :to="'/organs/' + organ.anatomy"
          class="condition-action condition-action--organ"
        >
          {{ t('Conditions_Open_Organ') }}
          <v-icon size="15" class="condition-action-icon">mdi-arrow-right</v-icon>
        </router-link>
        <router-link
          :to="{ name: 'Conditions', query: { system: system.id } }"
          class="condition-action condition-action--back"
        >
          <v-icon size="15" class="condition-action-icon">mdi-arrow-left</v-icon>
          {{ t('Conditions_View_System') }}
        </router-link>
      </div>
    </section>

    <section v-if="condition" class="condition-related">
      <h2 class="condition-related-title">{{ t('Conditions_Related_For_Organ', { organ: textFor(organ.name, locale) }) }}</h2>
      <ul class="condition-related-list">
        <li
          v-for="(other, i) in relatedConditions"
          :key="organ.id + '-rel-' + i"
          class="condition-related-item"
        >
          <router-link
            :to="conditionPath(system.id, organ.id, other.fr)"
            class="condition-related-link"
            :class="{ active: other.fr === condition.fr }"
          >
            {{ textFor(other, locale) }}
          </router-link>
        </li>
      </ul>
      <p v-if="relatedConditions.length > 8" class="condition-related-more">
        +{{ relatedConditions.length - 8 }} {{ t('Conditions_More') }}
      </p>
    </section>

    <section v-if="!condition" class="condition-not-found">
      <v-empty-state
        icon="mdi-alert-outline"
        :title="t('Conditions_Not_Found')"
        :text="t('Conditions_Not_Found_Hint')"
      >
        <template #actions>
          <router-link to="/conditions" class="condition-not-found-btn">{{ t('Conditions_View_All') }}</router-link>
        </template>
      </v-empty-state>
    </section>

    <section class="condition-about" aria-labelledby="condition-about-title">
      <h2 id="condition-about-title" class="condition-about-title">{{ t('Conditions_About_Title') }}</h2>
      <ul class="condition-about-list">
        <li v-for="key in ABOUT_KEYS" :key="key" class="condition-about-item">
          <v-icon size="16" aria-hidden="true" class="condition-about-icon">mdi-check-circle-outline</v-icon>
          <span>{{ t(key) }}</span>
        </li>
      </ul>
      <p class="condition-source">{{ t('Conditions_Source') }}</p>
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
  normalizeConditionSearch,
  textFor,
  type ReferenceCategory,
  type ReferenceCondition,
  type ReferenceOrgan,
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

const condition = ref<ReferenceCondition | null>(null);
const system = ref<ReferenceCategory | null>(null);
const organ = ref<ReferenceOrgan | null>(null);
const relatedConditions = ref<ReferenceCondition[]>([]);

function makeSlug(fr: string): string {
  return fr
    .toLowerCase()
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .replace(/œ/g, 'oe')
    .replace(/æ/g, 'ae')
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/(^-|-$)/g, '');
}

function findCondition() {
  const { categoryId, organId, conditionSlug } = route.params;
  for (const cat of CONDITION_CATEGORIES) {
    if (cat.id !== categoryId) continue;
    for (const org of cat.organs) {
      if (org.id !== organId) continue;
      const found = org.conditions.find((c) => makeSlug(c.fr) === conditionSlug);
      if (found) {
        condition.value = found;
        system.value = cat;
        organ.value = org;
        relatedConditions.value = org.conditions;
        return;
      }
    }
  }
  condition.value = null;
}

watch(
  () => route.params,
  () => {
    findCondition();
  },
  { immediate: true }
);

const resolvedTitle = computed(() => (condition.value ? textFor(condition.value, locale.value as any) : t('Conditions_Not_Found')));

const resolvedSubtitle = computed(() => {
  if (!condition.value || !system.value || !organ.value) return '';
  return `${textFor(system.value.name, locale.value)} / ${textFor(organ.value.name, locale.value)}`;
});

const systemBadgeColor = computed(() => (system.value ? system.value.categoryColor : 'var(--color-primary)'));

function conditionPath(categoryId: string, organId: string, conditionFr: string): string {
  const slug = makeSlug(conditionFr);
  return `/conditions/${categoryId}/${organId}/${slug}`;
}
</script>

<style scoped lang="scss">
.condition-detail-page {
  position: relative;
  background: var(--color-background);
  color: var(--color-text-primary);
  min-height: 100vh;
}

.condition-safety {
  padding-block: clamp(20px, 3vw, 32px);
}

.condition-safety-box {
  margin: 0;
}

.condition-safety-title {
  color: var(--color-primary-darken);
}

.condition-header {
  padding: 0 24px;
}

.condition-context {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 10px;
}

.condition-system-badge {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}

.condition-system-label {
  font-size: 0.8rem;
  font-weight: 700;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  color: var(--color-primary);
}

.condition-separator {
  font-size: 0.8rem;
  color: var(--color-text-secondary);
  margin: 0 6px;
}

.condition-organ-label {
  font-size: 0.8rem;
  font-weight: 600;
  color: var(--color-text-secondary);
}

.condition-title {
  margin: 0 0 8px;
  font-size: clamp(24px, 3.5vw, 36px);
  font-weight: 800;
  line-height: 1.15;
  color: var(--color-forest-deep);
  letter-spacing: -0.02em;
}

html[dir='ltr'] .condition-title {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

html[dir='rtl'] .condition-title {
  font-family: var(--font-family-arabic);
  letter-spacing: 0;
}

.condition-organ-note {
  margin: 0 0 20px;
  font-size: 0.9rem;
  color: var(--color-text-secondary);
}

.condition-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-bottom: 40px;
}

.condition-action {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 40px;
  padding: 6px 14px;
  border: 1px solid var(--color-border);
  border-radius: 8px;
  background: transparent;
  color: var(--color-text-primary);
  font: inherit;
  font-size: 0.85rem;
  font-weight: 600;
  text-decoration: none;
  transition: all 160ms ease;
}

.condition-action:hover {
  border-color: var(--color-primary);
  color: var(--color-primary);
}

.condition-action--3d {
  color: var(--color-primary);
}

.condition-action--organ {
  color: var(--color-text-secondary);
}

.condition-action--back {
  color: var(--color-text-secondary);
}

.condition-action-icon {
  transform: scaleX(-1);
}

[dir='rtl'] .condition-action-icon {
  transform: scaleX(1);
}

.condition-related {
  padding: 0 24px 40px;
}

.condition-related-title {
  margin: 0 0 16px;
  font-size: 1.25rem;
  font-weight: 700;
  color: var(--color-text-primary);
}

html[dir='ltr'] .condition-related-title {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

html[dir='rtl'] .condition-related-title {
  font-family: var(--font-family-arabic);
  letter-spacing: 0;
}

.condition-related-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.condition-related-item {
  margin: 0;
}

.condition-related-link {
  display: block;
  padding: 10px 16px;
  border-radius: 8px;
  color: var(--color-text-primary);
  text-decoration: none;
  font-size: 0.92rem;
  line-height: 1.5;
  transition: all 160ms ease;
  border: 1px solid transparent;
}

.condition-related-link:hover {
  background: color-mix(in srgb, var(--color-primary) 6%, transparent);
  border-color: color-mix(in srgb, var(--color-primary) 20%, transparent);
  color: var(--color-forest-deep);
}

.condition-related-link.active {
  background: color-mix(in srgb, var(--color-primary) 12%, transparent);
  border-color: color-mix(in srgb, var(--color-primary) 30%, transparent);
  color: var(--color-primary);
  font-weight: 600;
}

.condition-related-more {
  margin: 0;
  font-size: 0.8rem;
  color: var(--color-text-secondary);
  font-style: italic;
}

.condition-not-found {
  padding: 0 24px 60px;
}

.condition-not-found-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 44px;
  padding-inline: 20px;
  border: 1px solid var(--color-border);
  border-radius: 8px;
  background: transparent;
  color: var(--color-primary);
  font: inherit;
  font-size: 0.9rem;
  font-weight: 600;
  text-decoration: none;
  transition: all 160ms ease;
}

.condition-not-found-btn:hover {
  border-color: var(--color-primary);
  background: color-mix(in srgb, var(--color-primary) 5%, transparent);
}

.condition-about {
  margin-top: 56px;
  padding: 28px;
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: 14px;
}

.condition-about-title {
  margin: 0 0 16px;
  font-size: 1.2rem;
  font-weight: 700;
  color: var(--color-text-primary);
}

html[dir='ltr'] .condition-about-title {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

html[dir='rtl'] .condition-about-title {
  font-family: var(--font-family-arabic);
  letter-spacing: 0;
}

.condition-about-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.condition-about-item {
  display: flex;
  align-items: flex-start;
  gap: 9px;
  font-size: 0.92rem;
  line-height: 1.65;
  color: var(--color-text-deep);
}

.condition-about-icon {
  flex: none;
  margin-top: 3px;
  color: var(--color-primary);
}

.condition-source {
  margin: 18px 0 0;
  padding-top: 14px;
  border-top: 1px solid rgba(33, 75, 53, 0.1);
  font-size: 0.76rem;
  line-height: 1.6;
  color: var(--color-text-secondary);
}

@media (max-width: 599px) {
  .condition-header {
    padding: 0 18px;
  }

  .condition-title {
    font-size: 1.5rem;
  }

  .condition-actions {
    margin-bottom: 32px;
  }

  .condition-action {
    min-height: 44px;
    font-size: 0.9rem;
  }

  .condition-related {
    padding: 0 18px 40px;
  }

  .condition-related-link {
    padding: 10px 16px;
    font-size: 0.95rem;
  }

  .condition-about {
    padding: 20px;
  }
}

@media (max-width: 389px) {
  .condition-header {
    padding: 0 16px;
  }

  .condition-related {
    padding: 0 16px 40px;
  }
}
</style>

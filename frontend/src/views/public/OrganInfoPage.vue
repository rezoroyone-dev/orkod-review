<template>
  <div class="org-page">
    <span class="org-aurora" aria-hidden="true"></span>
    <PageHero
      eyebrow="Organ_Kicker"
      :title="regionKey(activeRegion)"
      :subtitle="regionDescKey(activeRegion)"
      back-to="/body"
      :back-label="pageBackLabel"
    />

    <section class="org-section">
      <div class="org-inner">
        <template v-if="activeRegion">
          <!-- Identity strip: ties this page back to the 3D selection so the
               journey reads as one continuous experience. -->
          <div class="org-identity" v-reveal.up>
            <span class="org-identity-swatch" :style="{ background: regionColor }" aria-hidden="true"></span>
            <div class="org-identity-text">
              <span class="org-identity-label">{{ t('Organ_Identity_Label') }}</span>
              <strong class="org-identity-name">{{ t(regionKey(activeRegion)) }}</strong>
            </div>
            <router-link to="/body" class="org-identity-back pressable">
              <v-icon size="16" class="org-identity-back-ico">mdi-human-male-height</v-icon>
              {{ t('Organ_Identity_Reopen') }}
            </router-link>
          </div>

          <!-- Anatomical illustration: visual representation of the selected organ. -->
          <section v-if="organIllustrationPath" class="org-illustration" v-reveal.up>
            <div class="org-illustration-frame" :style="{ '--organ-color': regionColor }">
              <svg viewBox="0 0 120 120" class="org-illustration-svg" aria-hidden="true">
                <path :d="organIllustrationPath" :fill="regionColor" fill-opacity="0.15" :stroke="regionColor" stroke-width="1.5" />
                <path :d="organIllustrationPath" :fill="regionColor" fill-opacity="0.08" :stroke="regionColor" stroke-width="0.5" stroke-dasharray="4,3" transform="translate(2, 2)" />
              </svg>
              <span class="org-illustration-label">{{ t('Organ_Illustration_Label') }}</span>
            </div>
          </section>

          <!-- Placeholder for the medical/healing content that has not been
               supplied yet. Deliberately says so rather than inventing copy. -->
          <section class="org-about" v-reveal.up>
            <h2 class="org-about-title">{{ t('Organ_About_Title') }}</h2>
            <div class="org-about-placeholder">
              <v-icon size="22" class="org-about-ico">mdi-file-document-outline</v-icon>
              <p class="org-about-text">{{ t('Organ_About_Pending') }}</p>
              <span class="org-about-note">{{ t('Organ_About_Placeholder_Note') }}</span>
            </div>
          </section>

          <section v-if="conditionReference" class="org-reference" v-reveal.up>
            <div class="org-reference-head">
              <div>
                <h2 class="org-reference-title">{{ t('Conditions_Reference_Title') }}</h2>
                <p class="org-reference-sub">
                  {{ t('Conditions_Reference_Intro', { organ: t(regionKey(activeRegion)) }) }}
                </p>
              </div>
              <router-link
                :to="`/conditions?system=${conditionReference.categoryId}#system-${conditionReference.categoryId}`"
                class="org-reference-all"
              >
                {{ t('Conditions_View_All') }}
                <v-icon size="15" class="arrow-shift">mdi-arrow-right</v-icon>
              </router-link>
            </div>
            <ul class="org-reference-list">
              <li
                v-for="(condition, i) in conditionReference.organ.conditions.slice(0, 8)"
                :key="'ref-' + i"
              >
                {{ textFor(condition, locale) }}
              </li>
              <li v-if="conditionReference.organ.conditions.length > 8" class="org-reference-more">
                +{{ conditionReference.organ.conditions.length - 8 }}
              </li>
            </ul>
            <p class="org-reference-note">{{ t('Conditions_Reference_Note') }}</p>
          </section>

          <div class="org-guides-head" v-reveal.up>
            <h2 class="org-guides-title">{{ t('Organ_Guides_Title') }}</h2>
            <p class="org-guides-sub">{{ t('Organ_Guides_Intro') }}</p>
          </div>

          <div v-if="guides.length" class="org-grid">
            <router-link
              v-for="(g, i) in guides"
              :key="g.slug"
              class="org-card card-interactive"
              :to="'/symptoms/' + g.slug"
              v-reveal
              :style="{ '--reveal-delay': `${40 + (i % 8) * 60}ms` }"
            >
              <span class="org-card-ico"><v-icon size="26">{{ g.icon }}</v-icon></span>
              <div class="org-card-body">
                <h3 class="org-card-title">{{ g.title }}</h3>
                <p class="org-card-summary">{{ g.summary }}</p>
                <span class="org-card-link">
                  {{ t('Symptoms_Topic_Guide') }}
                  <v-icon size="16" class="org-card-arrow arrow-shift">mdi-arrow-right</v-icon>
                </span>
              </div>
            </router-link>
          </div>

          <v-empty-state
            v-else
            :text="t('Search_No_All')"
            icon="mdi-map-marker-question"
          />

          <div class="org-actions">
            <v-btn :to="`/specialty/${primarySlug}`" color="primary" elevation="0" size="large" class="pressable">
              {{ t('Symptom_Book_CTA') }}
              <v-icon end>mdi-calendar-check</v-icon>
            </v-btn>
            <v-btn to="/body" variant="outlined" color="primary" size="large" class="pressable">
              {{ t('Body_CTA') }}
              <v-icon end>mdi-human</v-icon>
            </v-btn>
          </div>

          <div class="org-disclaimer">
            <Disclaimer variant="notice">
              {{ t('Symptoms_Disclaimer') }}
            </Disclaimer>
          </div>
        </template>

        <v-empty-state
          v-else
          icon="mdi-map-marker-question"
          :title="t('Body_Fallback')"
          :text="t('Search_No_All')"
        >
          <template #actions>
            <v-btn to="/body" color="primary" elevation="0">{{ t('Organ_Back_Link') }}</v-btn>
          </template>
        </v-empty-state>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute } from 'vue-router';
import PageHero from '@/components/layout/PageHero.vue';
import Disclaimer from '@/components/layout/Disclaimer.vue';
import { regionById } from '@/data/body-regions';
import { ANATOMY_ORGANS } from '@/data/anatomy';
import { TOPICS, LangCode } from '@/data/wellness';
import { conditionReferenceForAnatomy, textFor } from '@/data/conditions';

const { t, locale } = useI18n();
const route = useRoute();

const currentLocale = computed(() => (locale.value as LangCode) || 'en');

const regionParam = computed(() =>
  typeof route.params.region === 'string' ? route.params.region : ''
);

const activeRegion = computed(() =>
  regionParam.value ? regionById(regionParam.value) : undefined
);

const pageBackLabel = computed(() =>
  locale.value === 'ar' ? 'Organ_Back_Link' : 'Body_CTA'
);

function regionKey(region: { titleKey: string } | undefined): string {
  return region ? region.titleKey : 'Organs_NotFound';
}

function regionDescKey(region: { descKey: string } | undefined): string {
  return region ? region.descKey : 'Body_Fallback';
}

const primarySlug = computed(() => activeRegion.value?.symptomSlug ?? 'back-pain');

/**
 * Reuse the exact organ colour from the 3D body so the swatch here matches what
 * the user just clicked. Surface regions that are not organs fall back to the
 * skin tone already used by the anatomy palette.
 */
const regionColor = computed(() => {
  const id = activeRegion.value?.id;
  if (!id) return '#DCE8D8';
  return ANATOMY_ORGANS.find((o) => o.id === id)?.color ?? '#DCE8D8';
});

const conditionReference = computed(() =>
  conditionReferenceForAnatomy(activeRegion.value?.id)
);

/**
 * Anatomical illustration for each organ (SVG paths).
 * These are simplified medical illustrations for educational purposes.
 */
const organIllustrations: Record<string, string> = {
  brain: 'M20 60 Q20 30 50 20 Q80 30 80 60 Q80 85 50 95 Q20 85 20 60 Z M50 25 Q50 35 60 40 Q65 45 60 55 Q50 60 40 55 Q35 45 40 40 Q50 35 50 25 Z',
  heart: 'M50 30 Q70 30 80 55 Q50 95 50 95 Q50 95 20 55 Q30 30 50 30 Z M45 45 Q45 55 50 60 Q55 55 55 45 Q55 40 50 35 Q45 40 45 45 Z',
  lungs: 'M25 25 Q25 15 45 15 Q65 15 65 25 Q65 45 45 45 Q25 45 25 25 Z M75 25 Q75 15 95 15 Q115 15 115 25 Q115 45 95 45 Q75 45 75 25 Z',
  liver: 'M20 30 Q20 20 50 15 Q80 20 80 30 Q80 70 50 80 Q20 70 20 30 Z M50 20 Q50 30 65 35 Q50 40 35 35 Q50 30 50 20 Z',
  stomach: 'M35 30 Q35 20 55 20 Q75 20 75 35 Q75 55 55 65 Q35 65 35 50 Q35 40 50 40 Q35 30 35 30 Z',
  intestines: 'M40 30 Q40 20 60 20 Q70 20 70 30 Q70 80 60 80 Q40 80 40 70 Q40 60 50 60 Q40 50 40 40 Q40 30 40 30 Z',
  kidneys: 'M35 40 Q35 35 45 35 Q50 35 50 40 Q50 55 45 55 Q35 55 35 50 Q35 45 35 40 Z M65 40 Q65 35 75 35 Q80 35 80 40 Q80 55 75 55 Q65 55 65 50 Q65 45 65 40 Z',
};

/**
 * Get the SVG path for the active organ's illustration.
 */
const organIllustrationPath = computed(() => {
  const id = activeRegion.value?.id;
  if (!id) return '';
  return organIllustrations[id] ?? '';
});

const guides = computed(() => {
  const region = activeRegion.value;
  if (!region) return [];
  return region.topicSlugs
    .map((slug) => {
      const topic = TOPICS.find((tp) => tp.slug === slug);
      if (!topic) return null;
      const content = topic.content[currentLocale.value] || topic.content.en;
      return {
        slug,
        icon: topic.icon,
        title: content.title,
        summary: content.summary,
      };
    })
    .filter((x): x is NonNullable<typeof x> => x !== null);
});
</script>

<style scoped lang="scss">
.org-section {
  padding-block: clamp(64px, 9vw, 112px);
  background: var(--color-background);
  color: var(--color-text-primary);
}

.org-inner {
  width: min(100% - 48px, 1000px);
  margin-inline: auto;
}

// ── identity strip ──────────────────────────────────────────────────────────
.org-identity {
  display: flex;
  align-items: center;
  gap: 16px;
  flex-wrap: wrap;
  padding: 16px 20px;
  margin-bottom: 28px;
  border-radius: 3px;
  background: var(--color-surface);
  border: 1px solid rgba(33, 75, 53, 0.1);
}

.org-identity-swatch {
  flex: none;
  width: 40px;
  height: 40px;
  border-radius: 3px;
  box-shadow: inset 0 0 0 1px rgba(33, 75, 53, 0.14);
}

.org-identity-text {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.org-identity-label {
  font-size: 0.82rem;
  font-weight: 700;
  letter-spacing: 0.16em;
  text-transform: uppercase;
  color: var(--color-primary);
}

.org-identity-name {
  font-size: 1.18rem;
  font-weight: 500;
  color: var(--color-text-primary);
  line-height: 1.2;
}

html[dir="ltr"] .org-identity-name {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

.org-identity-back {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 9px 16px;
  min-height: 40px;
  border-radius: 2px;
  border: 1px solid rgba(47, 104, 72, 0.4);
  background: transparent;
  color: var(--color-primary-darken);
  font-size: 0.88rem;
  font-weight: 600;
  text-decoration: none;
  white-space: nowrap;
  transition: background 180ms var(--ease-out), border-color 180ms var(--ease-out);

  &:hover {
    background: rgba(47, 104, 72, 0.1);
    border-color: var(--color-primary);
  }

  &:focus-visible {
    outline: 2px solid var(--color-primary);
    outline-offset: 2px;
  }
}

.org-identity-back-ico {
  flex: none;
}

[dir='rtl'] .org-identity-back-ico {
  transform: scaleX(-1);
}

// ── about / placeholder ─────────────────────────────────────────────────────
.org-illustration {
  margin-bottom: 40px;
}

.org-illustration-frame {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16px;
  padding: 32px;
  border-radius: 12px;
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  box-shadow: 0 12px 32px -12px rgba(4, 18, 11, 0.10);
}

.org-illustration-svg {
  width: 200px;
  height: 200px;
  filter: drop-shadow(0 8px 24px color-mix(in srgb, var(--organ-color) 30%, transparent));
}

.org-illustration-label {
  font-size: 0.82rem;
  font-weight: 600;
  letter-spacing: 0.04em;
  color: var(--color-text-secondary);
  text-transform: uppercase;
}

.org-about {
  margin-bottom: 40px;
}

.org-about-title {
  margin: 0 0 14px;
  font-size: clamp(1.35rem, 2.4vw, 1.8rem);
  font-weight: 500;
  color: var(--color-text-primary);
}

html[dir="ltr"] .org-about-title {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

.org-about-placeholder {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 10px;
  padding: 24px;
  border-radius: 3px;
  /* Dashed, muted: visibly a reserved slot rather than finished content. */
  border: 1px dashed rgba(47, 104, 72, 0.4);
  background: var(--color-background);
}

.org-about-ico {
  color: var(--color-primary);
  opacity: 0.9;
}

.org-about-text {
  margin: 0;
  font-size: 0.95rem;
  line-height: 1.7;
  color: rgba(24, 37, 28, 0.7);
  max-width: 68ch;
}

.org-about-note {
  font-size: 0.82rem;
  font-weight: 600;
  letter-spacing: 0.04em;
  color: var(--color-text-secondary);
}

@media (max-width: 599px) {
  .org-identity {
    gap: 12px;
  }

  .org-identity-back {
    width: 100%;
    justify-content: center;
  }
}

.org-reference {
  margin: 40px 0 56px;
  padding: 26px;
  background: var(--color-surface);
  border: 1px solid rgba(33, 75, 53, 0.12);
  border-inline-start: 3px solid var(--color-primary);
  border-radius: 3px;
}

.org-reference-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 20px;
  flex-wrap: wrap;
  margin-bottom: 16px;
}

.org-reference-title {
  margin: 0 0 6px;
  font-size: 1.3rem;
  font-weight: 500;
  color: var(--color-text-primary);
}

html[dir="ltr"] .org-reference-title {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

.org-reference-sub {
  margin: 0;
  max-width: 620px;
  font-size: 0.92rem;
  line-height: 1.6;
  color: var(--color-text-secondary);
}

.org-reference-all {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-height: 40px;
  font-size: 0.86rem;
  font-weight: 700;
  color: var(--color-primary);
  text-decoration: none;
}

.org-reference-all:hover {
  text-decoration: underline;
}

.org-reference-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  list-style: none;
  margin: 0;
  padding: 0;
}

.org-reference-list li {
  padding: 5px 11px;
  background: var(--color-background);
  border: 1px solid rgba(33, 75, 53, 0.1);
  border-radius: 999px;
  font-size: 0.82rem;
  color: var(--color-text-deep);
}

.org-reference-list .org-reference-more {
  background: transparent;
  border-style: dashed;
  color: var(--color-text-secondary);
  font-weight: 700;
}

.org-reference-note {
  margin: 14px 0 0;
  font-size: 0.75rem;
  line-height: 1.55;
  color: var(--color-text-secondary);
}

.org-guides-head {
  text-align: center;
  margin-bottom: 40px;

  h2 {
    font-size: clamp(1.5rem, 3vw, 2.2rem);
    font-weight: 500;
    color: var(--color-text-primary);
    margin: 0 0 10px;
  }

  p {
    max-width: 620px;
    margin: 0 auto;
    font-size: 1rem;
    line-height: 1.7;
    color: var(--color-text-secondary);
  }
}

html[dir="ltr"] .org-guides-head h2 {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

.org-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 20px;
}

.org-card {
  display: flex;
  gap: 16px;
  padding: 24px;
  background: var(--color-surface);
  border: 1px solid rgba(33, 75, 53, 0.1);
  border-radius: 3px;
  text-decoration: none;
  transition: border-color 200ms ease, transform 200ms ease;

  &:hover {
    border-color: var(--color-primary);
    transform: translateY(-2px);
  }
}

.org-card-ico {
  flex-shrink: 0;
  width: 48px;
  height: 48px;
  border-radius: 3px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--color-surface-alt);
  background: linear-gradient(135deg, #214B35, #2F6848);
  box-shadow: inset 0 0 0 1px rgba(220, 232, 216, 0.4);
}

.org-card-body {
  min-width: 0;
  display: flex;
  flex-direction: column;
  justify-content: center;
}

.org-card-title {
  font-size: 1.12rem;
  font-weight: 600;
  color: var(--color-text-primary);
  margin: 0 0 8px;
  line-height: 1.3;
}

html[dir="ltr"] .org-card-title {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

.org-card-summary {
  font-size: 0.95rem;
  line-height: 1.6;
  color: var(--color-text-secondary);
  margin: 0 0 12px;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.org-card-link {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 0.82rem;
  font-weight: 700;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  color: var(--color-primary);
  transition: color 180ms ease;
}

.org-card-arrow {
  transition: transform 200ms var(--ease-out);
}

[dir='rtl'] .org-card-arrow { transform: scaleX(-1); }
.org-card:hover .org-card-arrow { transform: none; }
[dir='rtl'] .org-card:hover .org-card-arrow { transform: none; }

.org-actions {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
  justify-content: center;
  margin-top: 40px;
}

.org-disclaimer {
  margin-top: 48px;
}
.org-page { position: relative; }
.org-aurora {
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
  .org-aurora { animation: none; }
}
</style>
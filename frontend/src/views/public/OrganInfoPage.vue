<template>
  <div class="org-page">
    <span class="org-aurora" aria-hidden="true"></span>
    
    <!-- Hero section with organ illustration background -->
    <header class="org-hero" :style="heroStyle">
      <div class="org-hero-overlay" aria-hidden="true"></div>
      <div class="org-hero-content" v-reveal.up>
        <PageHero
          eyebrow="Organ_Kicker"
          :title="regionKey(activeRegion)"
          :subtitle="regionDescKey(activeRegion)"
          back-to="/body"
          :back-label="pageBackLabel"
          class="org-page-hero"
        />
      </div>
      <!-- Large organ illustration as background element -->
      <div 
        v-if="activeRegion && organImageUrl"
        class="org-hero-illustration"
        :style="{ '--organ-color': regionColor }"
        aria-hidden="true"
      >
        <img 
          :src="organImageUrl" 
          :alt="`${t(regionKey(activeRegion))} anatomical illustration`"
          class="org-hero-img"
          @error="onImageError"
          loading="eager"
        />
        <div class="org-hero-img-gradient"></div>
      </div>
    </header>

    <section class="org-section">
      <div class="org-inner">
        <template v-if="activeRegion">
          <!-- Identity strip: ties this page back to the 3D selection -->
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

          <!-- About / placeholder content -->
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
import { computed, ref } from 'vue';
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
 * Map organ IDs to their illustration asset URLs.
 * These are large SVG files optimized for background display.
 */
const organImageMap: Record<string, string> = {
  brain: '/images/anatomy/illustrations/brain.svg',
  heart: '/images/anatomy/illustrations/heart.svg',
  lungs: '/images/anatomy/illustrations/lungs.svg',
  liver: '/images/anatomy/illustrations/liver.svg',
  stomach: '/images/anatomy/illustrations/stomach.svg',
  intestines: '/images/anatomy/illustrations/intestines.svg',
  kidneys: '/images/anatomy/illustrations/kidneys.svg',
};

/**
 * Get the illustration asset URL for the active organ.
 */
const organImageUrl = computed(() => {
  const id = activeRegion.value?.id;
  if (!id) return '';
  return organImageMap[id] ?? '';
});

/**
 * Track image load errors for fallback handling.
 */
const imageLoadError = ref(false);

function onImageError() {
  imageLoadError.value = true;
}

/**
 * Hero section style with organ-specific accent.
 */
const heroStyle = computed(() => ({
  '--organ-color': regionColor.value,
}));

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
.org-page { 
  position: relative; 
  min-height: 100vh;
}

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

// ── Hero section with large organ illustration ────────────────────────────────
.org-hero {
  position: relative;
  min-height: 50vh;
  max-height: 600px;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  background: var(--color-background);
  border-bottom: 1px solid var(--color-border);
}

.org-hero-overlay {
  position: absolute;
  inset: 0;
  z-index: 1;
  background: linear-gradient(
    180deg,
    color-mix(in srgb, var(--color-background) 95%, transparent) 0%,
    color-mix(in srgb, var(--color-background) 85%, transparent) 40%,
    color-mix(in srgb, var(--color-background) 60%, transparent) 70%,
    var(--color-background) 100%
  );
  pointer-events: none;
}

.org-hero-content {
  position: relative;
  z-index: 2;
  width: 100%;
  max-width: 1000px;
  padding: clamp(48px, 8vw, 80px) 24px;
  text-align: center;
}

.org-page-hero :deep(.ph-page-hero) {
  background: transparent !important;
  border: none !important;
  padding: 0 !important;
}

.org-page-hero :deep(.ph-eyebrow) {
  color: var(--color-primary) !important;
}

.org-page-hero :deep(.ph-title) {
  color: var(--color-text-primary) !important;
  text-shadow: 0 2px 8px rgba(4, 18, 11, 0.15);
}

.org-page-hero :deep(.ph-subtitle) {
  color: var(--color-text-secondary) !important;
  text-shadow: 0 1px 4px rgba(4, 18, 11, 0.1);
}

.org-page-hero :deep(.ph-back) {
  background: var(--color-surface) !important;
  border-color: var(--color-border) !important;
  color: var(--color-text-primary) !important;
}

.org-page-hero :deep(.ph-back:hover) {
  background: var(--color-surface-alt) !important;
  border-color: var(--color-primary) !important;
}

.org-hero-illustration {
  position: absolute;
  top: 0;
  right: 0;
  width: 55%;
  height: 100%;
  max-width: 55%;
  z-index: 0;
  pointer-events: none;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  padding-right: clamp(24px, 5vw, 80px);
}

.org-hero-img {
  width: 100%;
  max-width: 520px;
  height: auto;
  max-height: 92%;
  object-fit: contain;
  filter: drop-shadow(0 24px 48px color-mix(in srgb, var(--organ-color) 30%, transparent));
  opacity: 1;
  transition: opacity 400ms ease, transform 400ms ease;
  transform: translateX(15px);
}

.org-hero-img.loaded {
  opacity: 1;
  transform: translateX(0);
}

.org-hero-img-gradient {
  position: absolute;
  inset: 0;
  z-index: 1;
  background: linear-gradient(
    90deg,
    transparent 0%,
    color-mix(in srgb, var(--organ-color) 8%, transparent) 40%,
    color-mix(in srgb, var(--organ-color) 15%, transparent) 70%,
    var(--organ-color) 100%
  );
  opacity: 0.4;
  pointer-events: none;
}

// Mobile: illustration above content, full width
@media (max-width: 899px) {
  .org-hero {
    min-height: auto;
    max-height: none;
    padding-bottom: clamp(32px, 6vw, 56px);
    flex-direction: column;
    align-items: stretch;
  }

  .org-hero-overlay {
    background: linear-gradient(
      180deg,
      color-mix(in srgb, var(--color-background) 98%, transparent) 0%,
      color-mix(in srgb, var(--color-background) 90%, transparent) 30%,
      color-mix(in srgb, var(--color-background) 70%, transparent) 60%,
      var(--color-background) 100%
    );
  }

  .org-hero-content {
    padding: clamp(32px, 6vw, 48px) 20px clamp(16px, 3vw, 24px);
    z-index: 3;
  }

  .org-hero-illustration {
    position: relative;
    width: 100%;
    max-width: 100%;
    height: auto;
    max-height: 380px;
    min-height: 240px;
    padding: 0;
    justify-content: center;
    align-items: flex-end;
    order: -1;
    margin-bottom: clamp(16px, 3vw, 24px);
  }

  .org-hero-img {
    max-width: 90%;
    max-height: 360px;
    transform: none;
    filter: drop-shadow(0 16px 32px color-mix(in srgb, var(--organ-color) 20%, transparent));
  }

  .org-hero-img-gradient {
    background: linear-gradient(
      180deg,
      transparent 0%,
      color-mix(in srgb, var(--organ-color) 5%, transparent) 40%,
      color-mix(in srgb, var(--organ-color) 12%, transparent) 70%,
      var(--organ-color) 100%
    );
    opacity: 0.35;
  }
}

@media (max-width: 599px) {
  .org-hero-illustration {
    max-height: 320px;
    min-height: 200px;
  }

  .org-hero-img {
    max-width: 95%;
    max-height: 300px;
  }
}

// Very small mobile
@media (max-width: 375px) {
  .org-hero-illustration {
    max-height: 280px;
    min-height: 180px;
  }

  .org-hero-img {
    max-height: 260px;
  }
}

// ── Section content ───────────────────────────────────────────────────────────
.org-section {
  padding-block: clamp(48px, 7vw, 80px);
  background: var(--color-background);
  color: var(--color-text-primary);
}

.org-inner {
  width: min(100% - 48px, 1000px);
  margin-inline: auto;
}

// ── identity strip ────────────────────────────────────────────────────────────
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

.org-identity-back-ico { flex: none; }

[dir='rtl'] .org-identity-back-ico { transform: scaleX(-1); }

// ── about / placeholder ──────────────────────────────────────────────────────
.org-about { margin-bottom: 40px; }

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
  border: 1px dashed rgba(47, 104, 72, 0.4);
  background: var(--color-background);
}

.org-about-ico { color: var(--color-primary); opacity: 0.9; }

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

// ── condition reference ──────────────────────────────────────────────────────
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

.org-reference-all:hover { text-decoration: underline; }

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

// ── guides ───────────────────────────────────────────────────────────────────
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

.org-card-arrow { transition: transform 200ms var(--ease-out); }

[dir='rtl'] .org-card-arrow { transform: scaleX(-1); }
.org-card:hover .org-card-arrow { transform: none; }
[dir='rtl'] .org-card:hover .org-card-arrow { transform: none; }

// ── actions ──────────────────────────────────────────────────────────────────
.org-actions {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
  justify-content: center;
  margin-top: 40px;
}

.org-disclaimer { margin-top: 48px; }

@media (max-width: 599px) {
  .org-identity {
    gap: 12px;
  }

  .org-identity-back {
    width: 100%;
    justify-content: center;
  }
}
</style>
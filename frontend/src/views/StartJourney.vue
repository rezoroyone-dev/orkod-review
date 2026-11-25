<template>
  <main class="start">
    <div class="start-skip">
      <router-link to="/home" class="start-skip-btn">{{ t('Skip_to_home') }}</router-link>
    </div>

    <div class="start-scene">
      <picture class="start-scene-media" aria-hidden="true">
        <source media="(max-width: 767px)" type="image/avif" :srcset="sceneBgMobileAvif" width="1080" height="1620" />
        <source media="(max-width: 767px)" type="image/webp" :srcset="sceneBgMobile" width="1080" height="1620" />
        <source type="image/avif" :srcset="sceneBgAvif" width="1920" height="1080" />
        <source type="image/webp" :srcset="sceneBgWebp" width="1920" height="1080" />
        <img :src="sceneBg" alt="" class="start-scene-img" width="1920" height="1080" loading="eager" decoding="async" />
      </picture>
      <span class="start-scene-veil" aria-hidden="true" />
      <span class="start-aurora" aria-hidden="true" />

      <div class="start-scroll-hint" aria-hidden="true">
        <span class="start-scroll-line"></span>
        <span class="start-scroll-dot"></span>
      </div>

      <div class="start-content">
        <div class="start-hero-copy">
          <p class="start-eyebrow">{{ t('Home_Kicker') }}</p>
          <h1 class="start-h1">{{ t('Start_Your_Healing_Journey_Today') }}</h1>
          <p class="start-lead">{{ t('Home_HeroSubtitle') }}</p>
        </div>

        <div class="start-choices">
          <!-- CHOICE 01 — I know where I feel discomfort → body explorer -->
          <section class="start-choice start-choice--body">
            <div class="start-choice-card">
              <header class="start-choice-header">
                <div class="start-choice-badge">{{ t('Start_Choice_01') }}</div>
                <p class="start-choice-kicker">{{ t('Body_Kicker') }}</p>
              </header>
              <div class="start-choice-preview">
                <img
                  :src="bodyPreview"
                  :srcset="`${bodyPreviewMobile} 800w, ${bodyPreview} 1000w`"
                  sizes="(max-width: 960px) calc(100vw - 24px), min(560px, 46vw)"
                  :alt="t('Start_Preview_Body_Alt')"
                  class="start-choice-img"
                  width="1000"
                  height="1250"
                  loading="eager"
                  decoding="async"
                />
              </div>
              <div class="start-choice-copy">
                <h2 class="start-choice-title">{{ t('Start_Know_Title') }}</h2>
                <p class="start-choice-desc">{{ t('Home_ChoiceKnow_Desc') }}</p>
                <a :href="'/body'" class="start-choice-btn">{{ t('Body_CTA') }} <span class="start-choice-arrow">›</span></a>
              </div>
            </div>
          </section>

          <!-- CHOICE 02 — I don't know why I am sick → quiz -->
          <section class="start-choice start-choice--quiz">
            <div class="start-choice-card">
              <header class="start-choice-header">
                <div class="start-choice-badge">{{ t('Start_Choice_02') }}</div>
                <p class="start-choice-kicker">{{ t('Quiz_Kicker') }}</p>
              </header>
              <div class="start-choice-preview">
                <img
                  :src="quizPreview"
                  :srcset="`${quizPreviewMobile} 800w, ${quizPreview} 1000w`"
                  sizes="(max-width: 960px) calc(100vw - 24px), min(560px, 46vw)"
                  :alt="t('Start_Preview_Quiz_Alt')"
                  class="start-choice-img start-choice-img--quiz"
                  width="1000"
                  height="1250"
                  loading="eager"
                  decoding="async"
                />
              </div>
              <div class="start-choice-copy">
                <h2 class="start-choice-title">{{ t('Start_Unknown_Title') }}</h2>
                <p class="start-choice-desc">{{ t('Home_ChoiceQuiz_Desc') }}</p>
                <router-link to="/quiz" class="start-choice-btn">{{ t('Quiz_Start') }} <span class="start-choice-arrow">›</span></router-link>
              </div>
            </div>
          </section>
        </div>
      </div>
    </div>
  </main>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';

const { t, locale } = useI18n();

// Brighter approved nature asset for a more alive Start background (Home Ch2 assets unchanged).
// Asian garden/waterfall/lotus — warm daylight, premium, compositional interest to the right.
const sceneBg = '/images/nature/01-orkod-home-hero-waterfall-lotus-garden.webp';
const sceneBgWebp = '/images/nature/01-orkod-home-hero-waterfall-lotus-garden.webp';
const sceneBgAvif = '/images/nature/01-orkod-home-hero-waterfall-lotus-garden.avif';
const sceneBgMobile = '/images/nature/01-orkod-home-hero-waterfall-lotus-garden-mobile.webp';
const sceneBgMobileAvif = '/images/nature/01-orkod-home-hero-waterfall-lotus-garden-mobile.avif';
// Actual ORKOD captures (no SVG illustrations): 3D body explorer and questionnaire UI.
const bodyPreview = '/images/start/orkod-body-explorer.png';
const bodyPreviewMobile = '/images/start/orkod-body-explorer-mobile.png';

const quizLocale = computed(() => {
  const l = String(locale.value || 'en').toLowerCase();
  if (l.startsWith('fr')) return 'fr';
  if (l.startsWith('ar')) return 'ar';
  if (l.startsWith('id')) return 'id';
  return 'en';
});
const quizPreview = computed(() => `/images/start/orkod-quiz-preview-${quizLocale.value}.png`);
const quizPreviewMobile = computed(() => `/images/start/orkod-quiz-preview-${quizLocale.value}-mobile.png`);
</script>

<style scoped lang="scss">
.start {
  position: relative;
  min-height: 100svh;
background: var(--color-background);
color: var(--color-text-primary);
  overflow-x: hidden;
}

.start-skip {
  position: absolute;
  top: 14px;
  right: 22px;
  z-index: 20;
}

html[dir='rtl'] .start-skip {
  right: auto;
  left: 22px;
}

.start-skip-btn {
  color: var(--color-primary-darken);
  text-decoration: none;
  font-size: 13px;
  padding: 6px 12px;
  border-radius: 999px;
  border: 1px solid rgba(216, 226, 213, 0.9);
  background: rgba(247, 250, 245, 0.78);
  backdrop-filter: blur(6px);
  transition: background 160ms ease, color 160ms ease, border-color 160ms ease;
}

.start-skip-btn:hover,
.start-skip-btn:focus-visible {
  background: var(--color-background);
  color: var(--color-primary);
  border-color: var(--color-primary);
  outline: none;
}

.start-skip-btn:focus-visible {
  outline: 2px solid #2F6848;
  outline-offset: 2px;
}

/* ── Scene: full-viewport nature hero ───────────────────────────────── */
.start-scene {
  position: relative;
  min-height: 100svh;
  display: flex;
  align-items: flex-start;
  overflow: visible;
  padding-top: 8px;
  background-color: var(--color-off-white);
}

.start-scene-media {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  z-index: 0;
  overflow: hidden;
}

.start-scene-img {
  width: 100%;
  min-height: 100%;
  object-fit: cover;
  object-position: 58% 42%;
  filter: brightness(1.06) contrast(1.02) saturate(1.04);
}

.start-scene-veil {
  position: absolute;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  background:
    linear-gradient(180deg, rgba(247, 250, 245, 0.05) 0%, rgba(247, 250, 245, 0.00) 24%, rgba(198, 162, 74, 0.02) 50%, rgba(47, 104, 72, 0.03) 100%),
    radial-gradient(55% 42% at 28% 20%, rgba(247, 250, 245, 0.06), transparent 50%);
}

.start-aurora {
  position: absolute;
  inset: 0;
  z-index: 2;
  pointer-events: none;
  opacity: 0.5;
  background:
    radial-gradient(60% 55% at 20% 30%, color-mix(in srgb, var(--color-green-dark) 35%, transparent), transparent 62%),
    radial-gradient(50% 45% at 80% 70%, color-mix(in srgb, var(--color-gold) 30%, transparent), transparent 64%),
    radial-gradient(55% 40% at 50% 90%, color-mix(in srgb, var(--color-forest-deep) 28%, transparent), transparent 66%);
  filter: blur(52px);
  animation: drifting 26s ease-in-out infinite alternate;
}

@keyframes drifting {
  0%   { transform: translate3d(-4%, -3%, 0) scale(1); }
  50%  { transform: translate3d(4%, 3%, 0) scale(1.08); }
  100% { transform: translate3d(-3%, 4%, 0) scale(1.04); }
}

@media (prefers-reduced-motion: reduce) {
  .start-aurora {
    animation: none;
  }
}

.start-scroll-hint {
  position: absolute;
  bottom: 24px;
  left: 50%;
  transform: translateX(-50%);
  z-index: 10;
  display: none;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  color: rgba(247, 250, 245, 0.6);
}

.start-scroll-hint .start-scroll-line {
  width: 2px;
  height: 40px;
  background: linear-gradient(to bottom, currentColor, transparent);
}

.start-scroll-hint .start-scroll-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: currentColor;
}

.start-content {
  position: relative;
  z-index: 1;
  width: 100%;
  max-width: 1240px;
  margin-inline: auto;
  padding: clamp(10px, 2vw, 24px);
}

/* ── Hero copy ──────────────────────────────────────────────────────── */
.start-hero-copy {
  position: relative;
  z-index: 1;
  max-width: 720px;
  margin-bottom: clamp(16px, 3vh, 28px);
  padding: clamp(16px, 2vw, 24px);
  border-radius: 20px;
  background: rgba(247, 250, 245, 0.82);
  border: 1px solid rgba(216, 226, 213, 0.72);
  box-shadow: 0 18px 44px -28px rgba(24, 37, 28, 0.22);
  backdrop-filter: blur(8px);
}

.start-eyebrow {
  margin: 0 0 14px;
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.14em;
  text-transform: uppercase;
  color: var(--color-primary);
  display: inline-flex;
  align-items: center;
  gap: 10px;
}

.start-eyebrow::before {
  content: '';
  width: 28px;
  height: 1px;
  background: rgba(47, 104, 72, 0.55);
}

html[dir='rtl'] .start-eyebrow::before { display: none; }

.start-h1 {
  margin: 0 0 16px;
  font-family: var(--font-family-display);
  font-size: clamp(30px, 4.5vw, 48px);
  font-weight: 700;
  line-height: 1.06;
  letter-spacing: -0.03em;
  color: var(--color-text-primary);
  max-width: 640px;
}

html[dir='rtl'] .start-h1 {
  font-family: var(--font-family-arabic);
  letter-spacing: 0;
}

.start-lead {
  margin: 0;
  font-size: 18px;
  line-height: 1.75;
  color: var(--color-text-secondary);
  max-width: 520px;
}

/* ── Two choices: editorial cards with image-as-background ── */
.start-choices {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 24px;
}

.start-choice {
  position: relative;
  min-height: 0;
}

.start-choice-card {
  position: relative;
  z-index: 1;
  width: 100%;
  display: flex;
  flex-direction: column;
  height: 560px;
  min-height: 420px;
  border-radius: 30px;
  overflow: hidden;
  border: 1px solid rgba(93, 113, 99, 0.18);
  box-shadow:
    0 30px 80px -24px rgba(24, 37, 28, 0.18),
    0 0 0 1px rgba(255, 255, 255, 0.72) inset;
  transition: transform 350ms ease, box-shadow 350ms ease, border-color 350ms ease;
}

.start-choice-card:hover {
  transform: translateY(-8px);
  box-shadow:
    0 40px 100px -32px rgba(24, 37, 28, 0.28),
    0 0 0 1px rgba(47, 104, 72, 0.5);
  border-color: rgba(47, 104, 72, 0.6);
}

.start-choice--body .start-choice-card {
  background: linear-gradient(135deg, #0F2A20 0%, #143324 45%, #1E4D37 100%);
}

.start-choice--quiz .start-choice-card {
  background: linear-gradient(135deg, #F7FAF5 0%, #FFFFFF 100%);
}

/* ── Card header: number badge + kicker ── */
.start-choice-header {
  position: absolute;
  top: 28px;
  left: 32px;
  right: 32px;
  z-index: 3;
  display: flex;
  align-items: center;
  gap: 14px;
}

.start-choice-badge {
  flex: none;
  width: 44px;
  height: 44px;
  min-width: 44px;
  min-height: 44px;
  border-radius: 14px;
  background: var(--color-gold);
  color: #15100A;
  font-family: var(--font-family-display);
  font-size: 18px;
  font-weight: 800;
  line-height: 1;
  display: grid;
  place-items: center;
  box-shadow: 0 8px 20px rgba(198, 162, 74, 0.35);
}

.start-choice--body .start-choice-badge {
  background: var(--color-gold);
  color: #15100A;
}

.start-choice--quiz .start-choice-badge {
  background: #2F6848;
  color: #FFFFFF;
  box-shadow: 0 8px 20px rgba(47, 104, 72, 0.35);
}

.start-choice-kicker {
  margin: 0;
  flex: 1;
  font-size: 12px;
  font-weight: 800;
  letter-spacing: 0.18em;
  text-transform: uppercase;
}

.start-choice--body .start-choice-kicker {
  color: #F0E3BE;
  text-shadow: 0 1px 3px rgba(0, 0, 0, 0.4);
}

.start-choice--quiz .start-choice-kicker {
  color: var(--color-primary-darken);
}

/* ── Choice preview: image fills the card ── */
.start-choice-preview {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  z-index: 1;
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: center;
}

.start-choice-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  object-position: 50% 50%;
  transition: transform 800ms ease;
  filter: saturate(0.95) contrast(1.02);
}

.start-choice-card:hover .start-choice-img {
  transform: scale(1.04);
}

.start-choice--body .start-choice-img {
  filter: saturate(0.85) contrast(1.05) brightness(0.5);
}

.start-choice--quiz .start-choice-img {
  filter: saturate(1.0) contrast(1.0) brightness(0.92);
}

/* ── Choice preview veil for readability ── */
.start-choice-preview::after {
  content: '';
  position: absolute;
  inset: 0;
  z-index: 2;
  background: linear-gradient(
    180deg,
    rgba(0, 0, 0, 0.2) 0%,
    rgba(0, 0, 0, 0.35) 35%,
    rgba(0, 0, 0, 0.55) 70%,
    rgba(0, 0, 0, 0.75) 100%
  );
}

.start-choice--quiz .start-choice-preview::after {
  background: linear-gradient(
    180deg,
    rgba(247, 250, 245, 0.15) 0%,
    rgba(247, 250, 245, 0.25) 35%,
    rgba(247, 250, 245, 0.45) 70%,
    rgba(247, 250, 245, 0.65) 100%
  );
}

/* ── Choice copy ── */
.start-choice-copy {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  z-index: 3;
  padding: 32px 40px 40px;
  display: flex;
  flex-direction: column;
}

.start-choice--body .start-choice-copy {
  color: #F7FAF5;
}

.start-choice--quiz .start-choice-copy {
  color: var(--color-text-primary);
}

.start-choice-title {
  margin: 0 0 10px;
  font-family: var(--font-family-display);
  font-size: clamp(22px, 3vw, 32px);
  font-weight: 800;
  line-height: 1.12;
  letter-spacing: -0.03em;
}

.start-choice--body .start-choice-title {
  color: #F7FAF5;
  text-shadow: 0 2px 8px rgba(0, 0, 0, 0.5);
}

.start-choice--quiz .start-choice-title {
  color: var(--color-forest-deep);
}

.start-choice-desc {
  margin: 0 0 24px;
  font-size: 14px;
  line-height: 1.65;
  opacity: 0.95;
  max-width: 280px;
}

.start-choice--body .start-choice-desc {
  color: rgba(247, 250, 245, 0.88);
}

.start-choice--quiz .start-choice-desc {
  color: var(--color-text-deep);
}

.start-choice-btn {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  height: 48px;
  padding-inline: 28px;
  border-radius: 14px;
  font-family: inherit;
  font-size: 15px;
  font-weight: 700;
  text-decoration: none;
  cursor: pointer;
  transition: all 250ms ease;
  align-self: flex-start;
  white-space: nowrap;
}

.start-choice--body .start-choice-btn {
  background: var(--color-gold);
  color: #15100A;
  border: 1px solid #C6A24A;
  box-shadow: 0 10px 24px rgba(198, 162, 74, 0.3);
}

.start-choice--body .start-choice-btn:hover {
  background: #B18A31;
  border-color: var(--color-secondary);
  transform: translateY(-2px);
}

.start-choice--quiz .start-choice-btn {
  background: #2F6848;
  color: #FFFFFF;
  border: 1px solid #2F6848;
  box-shadow: 0 10px 24px rgba(47, 104, 72, 0.3);
}

.start-choice--quiz .start-choice-btn:hover {
  background: var(--color-primary-darken);
  border-color: var(--color-primary-darken);
  transform: translateY(-2px);
}

.start-choice-btn:active { transform: translateY(1px); }

.start-choice-arrow {
  font-size: 16px;
  font-weight: 800;
  line-height: 1;
  transition: transform 250ms ease;
}

.start-choice-btn:hover .start-choice-arrow {
  transform: translateX(4px);
}

html[dir='rtl'] .start-choice-btn:hover .start-choice-arrow {
  transform: translateX(-4px);
}

html[dir='rtl'] .start-choice-header {
  flex-direction: row-reverse;
}

html[dir='rtl'] .start-choice-kicker {
  text-align: right;
}

html[dir='rtl'] .start-choice-desc {
  text-align: right;
}

@media (max-width: 899px) {
  .start-choices {
    grid-template-columns: 1fr;
    gap: 20px;
  }

  .start-choice-card {
    height: 420px;
    flex-direction: column;
  }

  .start-choice-header {
    top: 20px;
    left: 24px;
    right: 24px;
  }

  .start-choice-badge {
    width: 36px;
    height: 36px;
    font-size: 15px;
  }

  .start-choice-preview {
    height: 55%;
  }

  .start-choice-copy {
    padding: 24px 32px 32px;
    position: relative;
    bottom: auto;
    left: auto;
    right: auto;
  }

  .start-choice-title {
    font-size: clamp(20px, 5vw, 28px);
  }

  .start-choice-desc {
    font-size: 14px;
    margin-bottom: 20px;
  }

  .start-choice-btn {
    height: 44px;
    padding-inline: 24px;
    font-size: 14px;
  }
}

@media (max-width: 599px) {
  .start-h1 {
    font-size: clamp(28px, 8vw, 42px);
  }

  .start-lead {
    font-size: 16px;
  }

  .start-choice-card {
    height: 380px;
    border-radius: 24px;
  }

  .start-choice-header {
    padding: 0;
    top: 20px;
    left: 20px;
    right: 20px;
  }

  .start-choice-badge {
    width: 32px;
    height: 32px;
    font-size: 14px;
  }

  .start-choice-preview {
    height: 50%;
  }

  .start-choice-copy {
    padding: 20px 28px 28px;
  }

  .start-choice-title {
    font-size: clamp(18px, 5vw, 26px);
  }

  .start-choice-desc {
    font-size: 14px;
    margin-bottom: 18px;
  }

  .start-choice-badge {
    width: 30px;
    height: 30px;
    font-size: 14px;
  }

  .start-choice-desc {
    max-width: 100%;
  }
}

/* ── Override global section rhythm for /start compact layout ── */
main.start {
  padding-block: 0 !important;
}

main .start-choice {
  padding-block: 0 !important;
}
</style>
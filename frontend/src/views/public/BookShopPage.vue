<template>
  <main class="bk-page">
    <PageHero eyebrow="Book_Kicker" title="Book_Title" subtitle="Book_Subtitle" />

    <!-- ── The editorial spread: a concept, not a shop ─────────────────── -->
    <section class="bk-spread">
      <span class="shop-aurora" aria-hidden="true" />
      <picture class="bk-media" aria-hidden="true">
        <source media="(max-width: 767px)" type="image/avif" :srcset="backdropMobileAvif" width="1080" height="1620" />
        <source media="(max-width: 767px)" type="image/webp" :srcset="backdropMobile" width="1080" height="1620" />
        <source type="image/avif" :srcset="backdropAvif" width="1672" height="941" />
        <source type="image/webp" :srcset="backdrop" width="1672" height="941" />
        <img :src="backdrop" alt="" class="bk-photo" width="1672" height="941" decoding="async" />
      </picture>
      <span class="bk-veil" aria-hidden="true" />

      <div class="bk-inner bk-grid">
        <!-- The status ribbon sits above the spread on every size: on a phone
             it is the first thing under the hero, so the honest "in
             preparation" state is read before the cover, not after it. -->
        <span class="bk-badge">
          <v-icon size="15">mdi-clock-outline</v-icon>
          {{ t('Book_Status') }}
        </span>

        <figure class="bk-stage">
          <div class="bk-book">
            <div class="bk-book-cover">
              <span class="bk-cover-emblem" aria-hidden="true">
                <svg viewBox="0 0 44 44" fill="none" xmlns="http://www.w3.org/2000/svg">
                  <circle cx="22" cy="22" r="20" stroke="currentColor" stroke-width="1.1" />
                  <circle cx="22" cy="22" r="16.2" stroke="currentColor" stroke-width="0.7" stroke-opacity="0.5" />
                  <path
                    d="M22 32c-6.5-3-10-8.4-9-14.6 6.4 1.2 10.6 5.4 12 10.8 1.3-5.4 4.6-9.7 10.6-10.9.9 6.3-2.6 11.8-9 14.7"
                    fill="currentColor" fill-opacity="0.22" stroke="currentColor" stroke-width="0.9"
                  />
                </svg>
              </span>
              <span class="bk-cover-brand">ORKOD</span>
              <span class="bk-cover-title">{{ t('Book_Title') }}</span>
              <span class="bk-cover-rule" />
              <span class="bk-cover-sub">{{ t('Book_Cover_Sub') }}</span>
              <span class="bk-cover-sprig" aria-hidden="true">
                <svg viewBox="0 0 120 170" fill="none" xmlns="http://www.w3.org/2000/svg">
                  <path d="M18 162C30 118 48 78 92 24" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" />
                  <path d="M36 118c14 2 24 12 28 26-14-2-24-12-28-26Z" fill="currentColor" fill-opacity="0.2" stroke="currentColor" stroke-width="1" />
                  <path d="M46 88c-14 0-24-10-27-24 14 1 24 10 27 24Z" fill="currentColor" fill-opacity="0.2" stroke="currentColor" stroke-width="1" />
                  <path d="M62 60c14 3 24 13 27 27-14-3-24-13-27-27Z" fill="currentColor" fill-opacity="0.2" stroke="currentColor" stroke-width="1" />
                  <path d="M80 34c-12 1-21-8-23-20 12 1 21 8 23 20Z" fill="currentColor" fill-opacity="0.2" stroke="currentColor" stroke-width="1" />
                  <circle cx="97" cy="17" r="2.6" fill="currentColor" fill-opacity="0.35" />
                </svg>
              </span>
              <span class="bk-cover-concept">{{ t('Book_Cover_Concept') }}</span>
            </div>
            <span class="bk-book-spine" />
            <span class="bk-book-pages" />
          </div>
          <figcaption class="bk-concept-note">
            {{ t('Book_Concept_Note') }}
          </figcaption>
        </figure>

        <div class="bk-info">
          <h2 class="bk-info-title">{{ t('Book_Info_Title') }}</h2>
          <p class="bk-info-text">{{ t('Book_Info_Text') }}</p>

          <ul v-if="highlights.length" class="bk-list">
            <li v-for="item in highlights" :key="item" class="bk-list-item">
              <v-icon size="17" class="bk-list-ico">mdi-check-circle</v-icon>
              {{ item }}
            </li>
          </ul>

          <p class="bk-availability">
            <v-icon size="16" class="bk-availability-ico">mdi-information-outline</v-icon>
            {{ t('Book_Unavailable_Note') }}
          </p>

          <div class="bk-actions">
            <v-btn to="/booking" color="primary" size="large" class="pressable">
              {{ t('Book_a_Healing_Session') }}
              <v-icon end>mdi-arrow-right</v-icon>
            </v-btn>
          </div>

          <div v-if="isDemonstrationMode" class="bk-demo-banner">
            <v-icon size="15">mdi-flask-outline</v-icon>
            <span>{{ t('Book_Demo_Mode') }}</span>
          </div>
        </div>
      </div>
    </section>
  </main>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';
import PageHero from '@/components/layout/PageHero.vue';
import { paymentProvider } from '@/services/PaymentProvider';

const { t } = useI18n();
const isDemonstrationMode = computed(() => paymentProvider.isDemonstrationMode());

// Desktop crop avoids the bottom-right generic book stack in the source image;
// mobile crop preserved. Real Orkod Book cover remains the only product.
const backdrop = '/images/nature/02-orkod-book-section-pond-golden-hour-desktop.webp';
const backdropAvif = '/images/nature/02-orkod-book-section-pond-golden-hour-desktop.avif';
const backdropMobile = '/images/nature/02-orkod-book-section-pond-golden-hour-mobile.webp';
const backdropMobileAvif = '/images/nature/02-orkod-book-section-pond-golden-hour-mobile.avif';

const highlights = computed(() => {
  const items = [t('Book_Hl_1'), t('Book_Hl_2'), t('Book_Hl_3')];
  return items.filter((s) => s && !/^book_hl_/i.test(s) && !/healing with energy|deep breathing exercises|energy bathing/i.test(s));
});
</script>

<style scoped lang="scss">
.bk-page {
  background: var(--color-background);
  color: var(--color-text-primary);
  min-height: 70svh;
  padding: 0 0 70px;
}

/* ── The spread ────────────────────────────────────────────────────────────
   A dark editorial page: the photograph carries the surface, the gradients
   are local (a pool under each column), and nothing is veiled flat.
   The top edge is a wide, shallow arc with a mist over it, so the page
   dissolves from the pale hero into the forest instead of being cut by a
   straight line. */
.bk-spread {
  position: relative;
  overflow: hidden;
  color: var(--color-background);
  background: var(--color-stage-void);
  padding-block: clamp(32px, 5vw, 64px);
  border-radius: 50% 50% 0 0 / 5% 5% 0 0;
}

/* The hero's hairline would cut straight across the arc, so it is dropped
   here: the spread's own edge is the boundary. */
.bk-page :deep(.ph-page-hero) {
  border-bottom: none;
}

/* The mist that seats the forest under the hero. */
.bk-spread::before {
  content: '';
  position: absolute;
  inset-inline: 0;
  top: 0;
  height: 220px;
  z-index: 1;
  pointer-events: none;
  background: linear-gradient(
    180deg,
    rgba(247, 250, 245, 0.52) 0%,
    rgba(240, 246, 238, 0.16) 48%,
    rgba(240, 246, 238, 0) 100%
  );
}

.bk-media {
  position: absolute;
  inset: 0;
  display: block;
  z-index: 0;
}

.bk-photo {
  width: 100%;
  height: 100%;
  object-fit: cover;
  /* Pond/garden/golden atmosphere; real cover foreground. Desktop cropped source
     removes bottom-right generic book stack; copy kept on calmer left. */
  object-position: 56% 42%;
  filter: saturate(1.04) contrast(1.02) brightness(0.96);
  /* Placeholder background that matches the dominant deep-slate green of the
     source photo, so the page never shows a white/empty flash while the image
     is still downloading. */
  background-color: var(--color-forest-deep);
}

.bk-veil {
  position: absolute;
  inset: 0;
  z-index: 1;
  background:
    radial-gradient(62% 82% at 24% 46%, color-mix(in srgb, var(--color-forest-deep) 58%, transparent), color-mix(in srgb, var(--color-forest-deep) 8%, transparent) 74%),
    radial-gradient(56% 78% at 78% 46%, color-mix(in srgb, var(--color-forest-deep) 46%, transparent), transparent 74%),
    linear-gradient(180deg, color-mix(in srgb, var(--color-forest-deep) 34%, transparent) 0%, color-mix(in srgb, var(--color-forest-deep) 6%, transparent) 26%, transparent 54%, color-mix(in srgb, var(--color-forest-deep) 42%, transparent) 100%);
}

html[dir='rtl'] .bk-veil {
  background:
    radial-gradient(56% 78% at 74% 46%, color-mix(in srgb, var(--color-forest-deep) 42%, transparent), transparent 74%),
    radial-gradient(56% 78% at 22% 46%, color-mix(in srgb, var(--color-forest-deep) 58%, transparent), transparent 74%),
    linear-gradient(180deg, color-mix(in srgb, var(--color-forest-deep) 40%, transparent) 0%, color-mix(in srgb, var(--color-forest-deep) 8%, transparent) 26%, transparent 54%, color-mix(in srgb, var(--color-forest-deep) 38%, transparent) 100%);
}

.bk-inner {
  position: relative;
  z-index: 2;
  width: min(100% - 48px, 1180px);
  margin-inline: auto;
}

.bk-grid {
  display: grid;
  grid-template-columns: 340px minmax(0, 1fr);
  grid-template-areas:
    'badge badge'
    'stage info';
  gap: clamp(26px, 3.4vw, 44px) clamp(38px, 6vw, 84px);
  align-items: center;
}

/* ── The real book object (3D) ─────────────────────────────────────────── */
.bk-stage {
  grid-area: stage;
  margin: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 22px;
}

.bk-book {
  position: relative;
  transform: rotateY(-16deg) rotateX(4deg) scale(1.06);
  transform-style: preserve-3d;
  perspective: 1200px;
  filter: drop-shadow(0 50px 100px rgba(2, 10, 7, 0.64));
  transition: transform 420ms ease;
}

.bk-stage:hover .bk-book {
  transform: rotateY(-12deg) rotateX(3deg) translateY(-8px) scale(1.07);
}

.bk-book-cover {
  position: relative;
  width: 100%;
  aspect-ratio: 176 / 252;
  border-radius: 6px 16px 16px 6px;
  overflow: hidden;
  padding: clamp(24px, 3vw, 34px) clamp(22px, 2.6vw, 30px);
  display: flex;
  flex-direction: column;
  /* The board: a deep forest gradient, a warm sheen from the top-left and a
     shadowed foot, so the board reads as a solid object under the type. */
  background:
    radial-gradient(120% 80% at 12% 6%, color-mix(in srgb, var(--color-background) 9%, transparent), transparent 44%),
    radial-gradient(90% 55% at 78% 104%, color-mix(in srgb, var(--color-forest-deep) 62%, transparent), transparent 72%),
    linear-gradient(155deg, var(--color-forest-deep) 0%, var(--color-primary) 52%, var(--color-primary) 100%);
  box-shadow:
    0 2px 2px color-mix(in srgb, var(--color-forest-deep) 30%, transparent),
    0 34px 64px -20px color-mix(in srgb, var(--color-forest-deep) 75%, transparent),
    inset 0 0 0 1px color-mix(in srgb, var(--color-surface-alt) 18%, transparent);
}

/* The cloth: a woven linen weave over the board. The texture carries the
   weave in its alpha, so it darkens and lightens the board without shifting
   the colour of the print above it. */
.bk-book-cover::before {
  content: '';
  position: absolute;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  background-image: url('/images/book/cover-cloth.png');
  background-size: 128px 128px;
  background-repeat: repeat;
}

/* The board's bevel: a lit top edge and a lit spine-side edge. */
.bk-book-cover::after {
  content: '';
  position: absolute;
  inset: 0;
  z-index: 1;
  pointer-events: none;
  border-radius: inherit;
  background:
    linear-gradient(180deg, rgba(255, 255, 255, 0.14) 0%, rgba(255, 255, 255, 0) 16%),
    linear-gradient(90deg, rgba(255, 255, 255, 0.1) 0%, rgba(255, 255, 255, 0) 11%);
}

.bk-book-cover > * {
  position: relative;
  z-index: 2;
}

/* A small foil seal above the imprint. */
.bk-cover-emblem {
  width: 34px;
  height: 34px;
  margin-bottom: 14px;
  color: var(--color-secondary);
  opacity: 0.85;
  filter: drop-shadow(0 1px 0 rgba(0, 0, 0, 0.5));
}

.bk-cover-emblem svg {
  width: 100%;
  height: 100%;
  display: block;
}

/* The botanical sprig: one line drawing in the top-right, the way a printed
   cover carries its ornament. Restrained on purpose - the ornament frames
   the type, it does not compete with it. */
.bk-cover-sprig {
  position: absolute;
  top: clamp(16px, 2vw, 26px);
  right: clamp(12px, 1.6vw, 20px);
  z-index: 1;
  width: 34%;
  color: var(--color-secondary);
  opacity: 0.42;
  pointer-events: none;
}

.bk-cover-sprig svg {
  width: 100%;
  height: auto;
  display: block;
}

/* The spine: the dark binding edge, offset in 3D so the depth reads real. */
.bk-book-spine {
  position: absolute;
  top: 0;
  left: 0;
  width: 14px;
  height: 100%;
  border-radius: 6px 0 0 6px;
  background: linear-gradient(90deg, rgba(0, 0, 0, 0.68), rgba(0, 0, 0, 0.16) 64%, rgba(255, 255, 255, 0.07));
  transform: translateX(-6px);
}

/* The fore-edge: a sliver of paper, so the object reads as a bound book. */
.bk-book-pages {
  position: absolute;
  top: 2%;
  right: -9px;
  width: 9px;
  height: 96%;
  border-radius: 0 4px 4px 0;
  background: linear-gradient(90deg, rgba(232, 226, 208, 0.92), rgba(196, 186, 164, 0.6));
  box-shadow: 0 10px 26px -14px rgba(0, 0, 0, 0.7);
}

/* A small foil seal above the imprint. */
.bk-cover-emblem {
  width: 34px;
  height: 34px;
  margin-bottom: 14px;
  color: var(--color-secondary);
  opacity: 0.85;
  filter: drop-shadow(0 1px 0 rgba(0, 0, 0, 0.5));
}

.bk-cover-emblem svg {
  width: 100%;
  height: 100%;
  display: block;
}

/* The botanical sprig: one line drawing in the top-right, the way a printed
   cover carries its ornament. Restrained on purpose - the ornament frames
   the type, it does not compete with it. */
.bk-cover-sprig {
  position: absolute;
  top: clamp(16px, 2vw, 26px);
  right: clamp(12px, 1.6vw, 20px);
  z-index: 1;
  width: 34%;
  color: var(--color-secondary);
  opacity: 0.42;
  pointer-events: none;
}

.bk-cover-sprig svg {
  width: 100%;
  height: auto;
  display: block;
}

/* The spine: the dark binding edge, offset in 3D so the depth reads real. */
.bk-book-spine {
  position: absolute;
  top: 0;
  left: 0;
  width: 14px;
  height: 100%;
  border-radius: 6px 0 0 6px;
  background: linear-gradient(90deg, color-mix(in srgb, var(--color-forest-deep) 68%, transparent), color-mix(in srgb, var(--color-forest-deep) 16%, transparent) 64%, color-mix(in srgb, var(--color-background) 7%, transparent));
  transform: translateX(-6px);
}

/* The fore-edge: a sliver of paper, so the object reads as a bound book. */
.bk-book-pages {
  position: absolute;
  top: 2%;
  right: -9px;
  width: 9px;
  height: 96%;
  border-radius: 0 4px 4px 0;
  background: linear-gradient(90deg, color-mix(in srgb, var(--color-surface-alt) 92%, transparent), color-mix(in srgb, var(--color-gold) 60%, transparent));
  box-shadow: 0 10px 26px -14px color-mix(in srgb, var(--color-forest-deep) 70%, transparent);
}

.bk-cover-brand {
  font-family: var(--font-family-display);
  font-size: 11px;
  font-weight: 800;
  letter-spacing: 0.34em;
  text-indent: 0.34em;
  color: var(--color-secondary);
  text-shadow: 0 1px 0 color-mix(in srgb, var(--color-forest-deep) 55%, transparent);
}

/* The title is foil-stamped: a real metal gradient across the glyphs, with a
   hard shadow line under them, so the print sits on the board rather than
   floating over it. The flat gold is the fallback for engines without
   background-clip. */
.bk-cover-title {
  margin-top: auto;
  font-family: var(--font-family-display);
  font-size: clamp(24px, 2.4vw, 31px);
  font-weight: 600;
  line-height: 1.12;
  letter-spacing: -0.01em;
  color: var(--color-gold);
}

@supports ((-webkit-background-clip: text) or (background-clip: text)) {
  .bk-cover-title {
    background-image: linear-gradient(168deg, var(--color-gold) 0%, var(--color-secondary) 38%, color-mix(in srgb, var(--color-secondary) 60%, var(--color-forest-deep)) 74%, color-mix(in srgb, var(--color-gold) 80%, var(--color-surface)) 100%);
    -webkit-background-clip: text;
    background-clip: text;
    color: transparent;
    filter:
      drop-shadow(0 1px 0 color-mix(in srgb, var(--color-forest-deep) 55%, transparent))
      drop-shadow(0 0 16px color-mix(in srgb, var(--color-secondary) 14%, transparent));
  }
}

.bk-cover-rule {
  width: 52px;
  height: 3px;
  border-radius: 3px;
  background: linear-gradient(90deg, color-mix(in srgb, var(--color-secondary) 60%, var(--color-forest-deep)) 0%, var(--color-secondary) 48%, color-mix(in srgb, var(--color-gold) 80%, var(--color-surface)) 100%);
  box-shadow: 0 1px 0 color-mix(in srgb, var(--color-forest-deep) 40%, transparent);
  margin: 18px 0;
}

.bk-cover-sub {
  font-size: 13.5px;
  line-height: 1.55;
  color: color-mix(in srgb, var(--color-surface-alt) 85%, var(--color-text-primary));
}

.bk-cover-concept {
  margin-top: auto;
  padding-top: 18px;
  font-size: 10.5px;
  font-weight: 700;
  letter-spacing: 0.18em;
  text-transform: uppercase;
  color: color-mix(in srgb, var(--color-surface-alt) 70%, var(--color-text-primary));
}

.bk-concept-note {
  max-width: 300px;
  text-align: center;
  font-size: 12.5px;
  line-height: 1.6;
  color: color-mix(in srgb, var(--color-surface-alt) 70%, var(--color-text-primary));
}

/* ── The information column ──────────────────────────────────────────────── */
.bk-info {
  grid-area: info;
  max-width: 560px;
}

.bk-badge {
  grid-area: badge;
  justify-self: start;
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 7px 14px;
  border-radius: 999px;
  background: color-mix(in srgb, var(--color-surface-alt) 16%, transparent);
  border: 1px solid color-mix(in srgb, var(--color-surface-alt) 42%, transparent);
  color: var(--color-surface-alt);
  font-size: 11.5px;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  line-height: 1.4;
}

.bk-info-title {
  margin: 0 0 10px;
  font-size: clamp(22px, 2.6vw, 30px);
  font-weight: 500;
  color: var(--color-background);
}

html[dir="ltr"] .bk-info-title {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

.bk-info-text {
  margin: 0;
  color: color-mix(in srgb, var(--color-surface-alt) 85%, var(--color-text-primary));
  line-height: 1.7;
  max-width: 520px;
}

.bk-list {
  list-style: none;
  margin: 24px 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 11px;
}

.bk-list-item {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 14.5px;
  color: color-mix(in srgb, var(--color-surface-alt) 90%, var(--color-text-primary));
}

.bk-list-ico {
  color: color-mix(in srgb, var(--color-primary) 70%, var(--color-surface-alt));
  flex: none;
}

.bk-availability {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  margin: 0;
  padding: 16px;
  border-radius: 6px;
  background: color-mix(in srgb, var(--color-forest-deep) 50%, transparent);
  border: 1px dashed color-mix(in srgb, var(--color-surface-alt) 38%, transparent);
  font-size: 14px;
  line-height: 1.6;
  color: color-mix(in srgb, var(--color-surface-alt) 75%, var(--color-text-primary));
}

.bk-availability-ico {
  color: color-mix(in srgb, var(--color-primary) 70%, var(--color-surface-alt));
  flex: none;
  margin-top: 2px;
}

.bk-actions {
  display: flex;
  gap: 14px;
  margin-top: 24px;
  flex-wrap: wrap;
}

@media (max-width: 899px) {
  .bk-grid {
    grid-template-columns: minmax(0, 1fr);
    grid-template-areas:
      'badge'
      'stage'
      'info';
    gap: 28px;
  }

  /* The cover keeps its proportion but never bleeds past the viewport. */
  .bk-stage {
    width: min(100%, 260px);
    margin-inline: auto;
  }

  .bk-info {
    max-width: 100%;
  }

  .bk-badge {
    font-size: 11px;
    padding: 6px 12px;
  }
}

@media (max-width: 599px) {
  .bk-photo { object-position: 62% 46%; }
  .bk-spread {
    border-radius: 30px 30px 0 0;
  }

  .bk-spread::before {
    height: 160px;
    background: linear-gradient(
      180deg,
      color-mix(in srgb, var(--color-background) 40%, transparent) 0%,
      color-mix(in srgb, var(--color-surface) 12%, transparent) 48%,
      transparent 100%
    );
  }
}

.shop-aurora {
  position: absolute;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  opacity: 0.4;
  background:
    radial-gradient(60% 50% at 20% 30%, var(--color-gold), transparent 70%),
    radial-gradient(55% 45% at 80% 70%, var(--color-green), transparent 70%),
    radial-gradient(50% 40% at 50% 50%, var(--color-lavender), transparent 70%);
  filter: blur(58px);
  animation: drifting 30s ease-in-out infinite alternate;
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
  .shop-aurora {
    animation: none;
  }
}

.bk-demo-banner {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  margin-top: 16px;
  padding: 10px 14px;
  border-radius: 8px;
  background: color-mix(in srgb, var(--color-info) 12%, transparent);
  border: 1px solid color-mix(in srgb, var(--color-info) 30%, transparent);
  color: var(--color-info);
  font-size: 0.8125rem;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
}
</style>

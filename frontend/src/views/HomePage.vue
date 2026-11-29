<template>
  <main class="hp">
    <!-- Section 01 - immersive nature hero -->
    <section
      ref="ch1"
      id="hp-ch1"
      class="hp-chapter hp-chapter--one"
      :aria-label="t('Home_Ch1_Label')"
      tabindex="-1"
    >
      <picture class="hp-hero-media" aria-hidden="true">
        <source media="(max-width: 767px)" type="image/avif" :srcset="heroMobileAvif" width="1080" height="1620" />
        <source media="(max-width: 767px)" type="image/webp" :srcset="heroMobileWebp" width="1080" height="1620" />
        <source media="(max-width: 767px)" :srcset="heroMobile" width="1080" height="1620" />
        <source type="image/avif" :srcset="heroDesktopAvif" width="1672" height="941" />
        <source type="image/webp" :srcset="heroDesktopWebp" width="1672" height="941" />
        <img :src="heroDesktop" alt="" class="hp-hero-photo" width="1672" height="941" loading="eager" fetchpriority="high" decoding="async" />
      </picture>
      <span class="hp-hero-veil" aria-hidden="true" />
      <span class="hp-ch1-aurora" aria-hidden="true" />

      <div class="hp-wrap hp-ch1-grid">
        <div class="hp-ch1-copy">
          <div class="hp-ch1-kicker-wrap">
            <span class="hp-ch1-number">01</span>
            <p class="hp-eyebrow">{{ t('Home_Kicker') }}</p>
          </div>
          <h1 class="hp-h1">{{ t('Home_HeroTitle') }}</h1>
          <p class="hp-lead">{{ t('Home_HeroSubtitle') }}</p>
          <div class="hp-actions">
            <router-link to="/start" class="hp-btn hp-btn--primary">{{ t('Start_Journey') }} <span class="hp-btn-arrow">&rsaquo;</span></router-link>
            <router-link to="/body" class="hp-btn hp-btn--ghost">{{ t('Nav_BodyExplorer') }} <span class="hp-btn-arrow">&rsaquo;</span></router-link>
          </div>
        </div>
      </div>

      <button
        v-if="currentChapter === 0"
        type="button"
        class="hp-scroll-cue"
        :aria-label="t('Home_Scroll_Discover')"
        @click="scrollToChapter(1)"
      >
        <span class="hp-scroll-cue-text">{{ t('Home_Scroll_Discover') }}</span>
        <span class="hp-scroll-cue-icon" aria-hidden="true">
          <svg viewBox="0 0 24 24" width="20" height="20" focusable="false">
            <path d="M12 5v12m0 0 5-5m-5 5-5-5" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/>
          </svg>
        </span>
      </button>
    </section>

    <!-- Chapter divider -->
    <hr class="hp-divider" aria-hidden="true" />

    <!-- Section 02 - the Orkod book (premium nature atmosphere + real cover) -->
    <section
      ref="ch2"
      id="hp-ch2"
      class="hp-chapter hp-chapter--two"
      :aria-label="t('Home_Ch2_Label')"
      tabindex="-1"
    >
      <picture class="hp-book-media" aria-hidden="true">
        <source media="(max-width: 767px)" type="image/avif" :srcset="bookBackdropMobileAvif" width="1080" height="1620" />
        <source media="(max-width: 767px)" type="image/webp" :srcset="bookBackdropMobile" width="1080" height="1620" />
        <source type="image/avif" :srcset="bookBackdropAvif" width="1672" height="941" />
        <source type="image/webp" :srcset="bookBackdrop" width="1672" height="941" />
        <img :src="bookBackdrop" alt="" class="hp-book-photo" width="1672" height="941" loading="lazy" decoding="async" />
      </picture>
      <span class="hp-book-veil" aria-hidden="true" />
      <span class="hp-ch2-aurora" aria-hidden="true" />

      <div class="hp-wrap hp-ch2-grid">
        <div class="hp-ch2-info">
          <div class="hp-ch2-kicker-wrap">
            <span class="hp-ch2-number">02</span>
            <p class="hp-eyebrow">{{ t('Home_Ch2_Kicker') }}</p>
          </div>
          <h2 class="hp-h2 hp-h2--lg">{{ t('Book_Title') }}</h2>
          <p class="hp-book-badge">{{ t('Book_Status') }}</p>
          <p class="hp-book-body">{{ t('Book_Info_Text') }}</p>
          <div class="hp-actions">
            <router-link to="/book" class="hp-btn hp-btn--premium">{{ t('Book_ComingSoon') }} <span class="hp-btn-arrow">&rsaquo;</span></router-link>
          </div>
        </div>

        <div class="hp-ch2-visual">
          <div class="hp-book-stage">
            <div class="hp-book" aria-hidden="true">
              <div class="hp-book-cover">
                <span class="hp-book-cover-brand">{{ t('Book_Cover_Title') }}</span>
                <span class="hp-book-cover-rule" aria-hidden="true"></span>
                <span class="hp-book-cover-title">{{ t('Book_Title') }}</span>
                <span class="hp-book-cover-sub">{{ t('Book_Cover_Sub') }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>
  </main>

  <!-- Chapter navigation dots -->
  <nav
    v-if="!reducedMotion"
    class="hp-nav"
    :aria-label="t('Home_ChapterNav')"
  >
    <button
      v-for="(label, i) in chapterLabels"
      :key="i"
      type="button"
      class="hp-nav-dot"
      :class="{ 'hp-nav-dot--active': currentChapter === i }"
      :aria-label="label"
      :aria-current="currentChapter === i ? 'location' : undefined"
      @click="scrollToChapter(i)"
    />
  </nav>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';

const { t } = useI18n();

const ch1 = ref<HTMLElement | null>(null);
const ch2 = ref<HTMLElement | null>(null);
const currentChapter = ref(0);

const heroDesktop = '/images/nature/01-orkod-home-hero-waterfall-lotus-garden.webp';
const heroDesktopWebp = '/images/nature/01-orkod-home-hero-waterfall-lotus-garden.webp';
const heroDesktopAvif = '/images/nature/01-orkod-home-hero-waterfall-lotus-garden.avif';
const heroMobile = '/images/nature/01-orkod-home-hero-waterfall-lotus-garden-mobile.webp';
const heroMobileWebp = '/images/nature/01-orkod-home-hero-waterfall-lotus-garden-mobile.webp';
const heroMobileAvif = '/images/nature/01-orkod-home-hero-waterfall-lotus-garden-mobile.avif';
// Home Chapter 2 desktop uses a dedicated crop that excludes the bottom-right
// generic book stack in the approved source; mobile preserved. Real Orkod Book
// cover remains the only recognizable book product.
const bookBackdrop = '/images/nature/02-orkod-book-section-pond-golden-hour-home-desktop.webp';
const bookBackdropAvif = '/images/nature/02-orkod-book-section-pond-golden-hour-home-desktop.avif';
const bookBackdropMobile = '/images/nature/02-orkod-book-section-pond-golden-hour-mobile.webp';
const bookBackdropMobileAvif = '/images/nature/02-orkod-book-section-pond-golden-hour-mobile.avif';

const prefersReducedMotion = () =>
  typeof window !== 'undefined' &&
  typeof window.matchMedia === 'function' &&
  window.matchMedia('(prefers-reduced-motion: reduce)').matches;

const reducedMotion = ref(prefersReducedMotion());

let motionQuery: MediaQueryList | null = null;
let observer: IntersectionObserver | null = null;
let isProgrammatic = false;
let scrollTick = 0;

// Chapter transition state (direction-aware gesture)
let wheelAccum = 0;
let wheelDeadline: number | null = null;
let transitionLock = false;
const WHEEL_THRESHOLD = 120; // px-equivalent delta before a chapter jump
const WHEEL_DECAY_MS = 150; // ms of inactivity before resetting accumulator

const chapterLabels = computed(() => [t('Home_Ch1_Label'), t('Home_Ch2_Label')]);

const chapterEls = computed(() => [ch1.value, ch2.value].filter((el): el is HTMLElement => !!el));

function clearSettle() {
  if (wheelDeadline != null) {
    window.clearTimeout(wheelDeadline);
    wheelDeadline = null;
  }
  wheelAccum = 0;
}

function getScrollRoot(): HTMLElement {
  return (document.scrollingElement as HTMLElement) || document.documentElement;
}

function nearestChapterIndex(): number {
  const els = chapterEls.value;
  if (els.length === 0) return 0;
  const center = window.innerHeight / 2;
  let best = 0;
  let bestDist = Infinity;
  for (let i = 0; i < els.length; i++) {
    const r = els[i].getBoundingClientRect();
    const d = Math.abs(r.top + r.height / 2 - center);
    if (d < bestDist) {
      bestDist = d;
      best = i;
    }
  }
  return best;
}

function chapterTop(index: number): number {
  const el = chapterEls.value[index];
  if (!el) return 0;
  return el.offsetTop;
}

function jumpToChapter(index: number) {
  if (transitionLock || isProgrammatic) return;
  const els = chapterEls.value;
  if (index < 0 || index >= els.length) return;
  const el = els[index];
  if (!el) return;
  const target = chapterTop(index);
  const root = getScrollRoot();
  if (Math.abs(root.scrollTop - target) < 4) return;
  // One gesture = one jump: lock during the scroll animation.
  transitionLock = true;
  isProgrammatic = true;
  el.scrollIntoView({ behavior: reducedMotion.value ? 'auto' : 'smooth', block: 'start' });
  const settleMs = reducedMotion.value ? 120 : 400;
  window.setTimeout(() => {
    transitionLock = false;
    isProgrammatic = false;
    currentChapter.value = index;
    clearSettle();
  }, settleMs);
}

function syncCurrentChapter() {
  currentChapter.value = nearestChapterIndex();
}

function scrollToChapter(index: number) {
  jumpToChapter(index);
}

function observeChapters() {
  if (typeof window === 'undefined' || !('IntersectionObserver' in window)) return;
  const els = chapterEls.value;
  if (els.length === 0) return;

  observer = new IntersectionObserver(
    (entries) => {
      entries.forEach((entry) => {
        if (entry.isIntersecting) {
          const index = els.indexOf(entry.target as HTMLElement);
          if (index >= 0) currentChapter.value = index;
        }
      });
    },
    { root: null, rootMargin: '-15% 0% -15% 0%', threshold: 0 },
  );

  els.forEach((el) => observer!.observe(el));
}

function disconnectObserver() {
  if (observer) {
    observer.disconnect();
    observer = null;
  }
}

const onMotionChange = (e: MediaQueryListEvent) => {
  reducedMotion.value = e.matches;
};

// Direction-aware wheel handler: accumulates deltaY and triggers one chapter
// jump per intentional gesture. Ignores tiny trackpad noise and residual
// events during an active transition.
function onWheel(e: WheelEvent) {
  if (reducedMotion.value || transitionLock || isProgrammatic) return;
  // Don't intercept when a focusable control or inner scrollable needs it.
  const target = e.target as HTMLElement | null;
  if (target && (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA' || target.tagName === 'SELECT' || target.isContentEditable)) return;
  if (target && target.closest('[role="dialog"], .v-dialog, .v-menu')) return;
  if (target && target.closest('button, a, [tabindex]')) return;

  // Accumulate in the scroll direction.
  wheelAccum += e.deltaY;
  if (wheelDeadline != null) {
    window.clearTimeout(wheelDeadline);
  }
  wheelDeadline = window.setTimeout(() => {
    wheelAccum = 0;
    wheelDeadline = null;
  }, WHEEL_DECAY_MS) as unknown as number;

  const cur = nearestChapterIndex();
  const total = chapterEls.value.length;
  if (wheelAccum >= WHEEL_THRESHOLD && cur < total - 1) {
    wheelAccum = 0;
    if (wheelDeadline != null) {
      window.clearTimeout(wheelDeadline);
      wheelDeadline = null;
    }
    e.preventDefault();
    jumpToChapter(cur + 1);
  } else if (wheelAccum <= -WHEEL_THRESHOLD && cur > 0) {
    wheelAccum = 0;
    if (wheelDeadline != null) {
      window.clearTimeout(wheelDeadline);
      wheelDeadline = null;
    }
    e.preventDefault();
    jumpToChapter(cur - 1);
  }
}

function onKeydown(e: KeyboardEvent) {
  if (reducedMotion.value || transitionLock || isProgrammatic) return;
  const cur = nearestChapterIndex();
  const total = chapterEls.value.length;
  let target: number | null = null;
  switch (e.key) {
    case 'ArrowDown':
    case 'PageDown':
      e.preventDefault();
      target = Math.min(cur + 1, total - 1);
      break;
    case 'ArrowUp':
    case 'PageUp':
      e.preventDefault();
      target = Math.max(cur - 1, 0);
      break;
    case 'Home':
      e.preventDefault();
      target = 0;
      break;
    case 'End':
      e.preventDefault();
      target = total - 1;
      break;
    default:
      return;
  }
  if (target !== null && target !== cur) {
    jumpToChapter(target);
  }
}

function onWindowScroll() {
  if (reducedMotion.value || transitionLock || isProgrammatic) return;
  if (scrollTick) return;
  scrollTick = window.requestAnimationFrame(() => {
    scrollTick = 0;
    syncCurrentChapter();
  });
}

onMounted(() => {
  requestAnimationFrame(() => {
    observeChapters();
  });

  if (window.matchMedia) {
    motionQuery = window.matchMedia('(prefers-reduced-motion: reduce)');
    reducedMotion.value = motionQuery.matches;
    motionQuery.addEventListener('change', onMotionChange);
  }

  // Wheel (with passive: false so we can preventDefault when needed).
  window.addEventListener('wheel', onWheel, { passive: false });
  window.addEventListener('keydown', onKeydown);
  window.addEventListener('scroll', onWindowScroll, { passive: true });
  syncCurrentChapter();
});

onBeforeUnmount(() => {
  disconnectObserver();
  clearSettle();
  if (scrollTick && typeof window !== 'undefined') window.cancelAnimationFrame(scrollTick);
  if (typeof window !== 'undefined') {
    window.removeEventListener('wheel', onWheel);
    window.removeEventListener('keydown', onKeydown);
    window.removeEventListener('scroll', onWindowScroll);
  }
  if (motionQuery) motionQuery.removeEventListener('change', onMotionChange);
});
</script>

<style scoped lang="scss">
/* The document (html) is the scroll container; chapters stack naturally.
   CSS scroll-snap gives native wheel/trackpad/touch/keyboard behavior; a small
   scrollend/timeout settle handler (JS, below) prevents resting between chapters
   without trapping the user. Reduced motion disables snap/smoothing. */
.hp {
background: var(--color-background);
color: var(--color-text-primary);
  min-height: 100%;
  display: block;
}

:global(html) {
  scroll-snap-type: y proximity;
}

:global(html:has(.hp)) {
  scroll-padding-top: var(--bx-chrome-top, 72px);
}

@media (prefers-reduced-motion: reduce) {
  :global(html) { scroll-snap-type: none; }
}

/* Shared horizontal container. The width is explicit so every chapter keeps
   the same left/right gutters at any viewport size. */
.hp-wrap {
  position: relative;
  z-index: 2;
  width: min(100% - 48px, 1240px);
  margin-inline: auto;
  min-width: 0;
}

/* Chapters: independent sequential sections. They are at least one viewport
   tall but are allowed to grow when their content needs more room, so nothing
   is ever clipped. */
.hp-chapter {
  position: relative;
  min-height: calc(100svh - var(--bx-chrome-top, 72px));
  overflow: visible;
  display: flex;
  flex-direction: column;
  scroll-margin-top: var(--bx-chrome-top, 72px);
  scroll-snap-align: start;
  scroll-snap-stop: normal;
}

@media (max-width: 899px) {
  .hp-chapter {
    min-height: calc(100dvh - var(--bx-chrome-top, 57px));
  }
}

@media (prefers-reduced-motion: reduce) {
  .hp-chapter { scroll-snap-align: none; }
}

/* Scroll cue (Chapter 1) */
.hp-scroll-cue {
  position: absolute;
  left: 50%;
  bottom: clamp(14px, 2.8vh, 28px);
  transform: translateX(-50%);
  z-index: 4;
  display: inline-flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  padding: 10px 14px;
  border-radius: 999px;
  border: 1px solid rgba(220, 232, 216, 0.42);
  background: rgba(16, 38, 28, 0.28);
  color: rgba(247, 250, 245, 0.96);
  font: inherit;
  font-size: 13px;
  font-weight: 600;
  letter-spacing: 0.01em;
  cursor: pointer;
  backdrop-filter: blur(4px);
  box-shadow: 0 10px 24px -18px rgba(0, 0, 0, 0.55);
}

.hp-scroll-cue:hover,
.hp-scroll-cue:focus-visible {
  background: rgba(16, 38, 28, 0.42);
  border-color: rgba(220, 232, 216, 0.62);
  outline: none;
}

.hp-scroll-cue:focus-visible {
  outline: 2px solid rgba(220, 232, 216, 0.9);
  outline-offset: 3px;
}

.hp-scroll-cue-icon {
  display: inline-flex;
  line-height: 0;
  animation: hp-cue-bob 1.8s ease-in-out infinite;
}

@keyframes hp-cue-bob {
  0%, 100% { transform: translateY(0); opacity: 0.92; }
  50% { transform: translateY(4px); opacity: 1; }
}

@media (max-width: 899px) {
  .hp-scroll-cue {
    bottom: 12px;
    padding: 8px 12px;
    font-size: 12.5px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .hp-scroll-cue-icon { animation: none; }
}

/* Chapter indicator dots */
.hp-nav {
  position: fixed;
  top: 50%;
  right: 26px;
  transform: translateY(-50%);
  z-index: 40;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

html[dir='rtl'] .hp-nav {
  right: auto;
  left: 26px;
}

.hp-nav-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  border: 2px solid rgba(220, 232, 216, 0.5);
  background: transparent;
  cursor: pointer;
  transition: all 150ms ease;
  padding: 0;
}

.hp-nav-dot--active,
.hp-nav-dot:hover {
  background: #2F6848;
  border-color: var(--color-primary);
}

@media (max-width: 899px) {
  .hp-nav { display: none; }
}

/* Section 01 - immersive nature hero */
.hp-chapter--one {
  background: var(--color-green-dark);
  color: var(--color-off-white);
  padding-block: clamp(48px, 7vw, 80px);
}

.hp-hero-media {
  position: absolute;
  inset: 0;
  display: block;
  z-index: 0;
}

.hp-hero-photo {
  width: 100%;
  height: 100%;
  object-fit: cover;
  /* Rule of thirds: pavilion/bridge/lake interest sits to the right; keep the
     left third quieter so headline/CTAs read without busy overlap. */
  object-position: 72% center;
  filter: brightness(1.06) saturate(1.05);
  border: none;
  outline: none;
}

.hp-hero-veil {
  position: absolute;
  inset: 0;
  z-index: 1;
  pointer-events: none;
  background:
    linear-gradient(94deg, rgba(16, 38, 28, 0.72) 0%, rgba(16, 38, 28, 0.48) 34%, rgba(16, 38, 28, 0.18) 58%, rgba(16, 38, 28, 0.04) 78%, rgba(16, 38, 28, 0.08) 100%),
    linear-gradient(180deg, rgba(16, 38, 28, 0.18) 0%, rgba(16, 38, 28, 0.02) 38%, rgba(16, 38, 28, 0.22) 100%);
}

.hp-ch1-grain {
  position: absolute;
  inset: 0;
  z-index: 3;
  pointer-events: none;
  opacity: 0.15;
  mix-blend-mode: soft-light;
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='140' height='140'%3E%3Cfilter id='n'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='0.82' numOctaves='2' stitchTiles='stitch'/%3E%3C/filter%3E%3Crect width='100%25' height='100%25' filter='url(%23n)'/%3E%3C/svg%3E");
  background-size: 180px 180px;
}

/* Aurora — Chapter 1: drifting green/gold wash over the hero photo. */
.hp-ch1-aurora {
  position: absolute;
  inset: 0;
  z-index: 2;
  pointer-events: none;
  opacity: 0.35;
  background:
    radial-gradient(50% 60% at 18% 28%, rgba(47, 104, 72, 0.14), transparent 64%),
    radial-gradient(42% 50% at 82% 72%, rgba(198, 162, 74, 0.10), transparent 66%);
  filter: blur(64px);
  animation: hp-ch1-aurora 26s ease-in-out infinite alternate;
}

@keyframes hp-ch1-aurora {
  0%   { transform: translate3d(-3%, -2%, 0) scale(1.03); }
  50%  { transform: translate3d(3%, 2%, 0) scale(1.08); }
  100% { transform: translate3d(-2%, 3%, 0) scale(1.05); }
}

@media (prefers-reduced-motion: reduce) {
  .hp-ch1-aurora { animation: none; }
}

/* Chapter divider — subtle visual transition between chapters. */
.hp-divider {
  border: none;
  height: 1px;
  background: linear-gradient(90deg, transparent, rgba(220, 232, 216, 0.35), transparent);
  margin: 0;
  width: 100%;
}

@media (max-width: 899px) {
  .hp-divider { margin: 0 clamp(16px, 3vw, 32px); }
}

/* Chapter 1 grid: tighter copy column, more negative space around hero content. */
.hp-ch1-grid {
  display: flex;
  flex-direction: column;
  padding-block: 0;
}

.hp-ch1-kicker-wrap {
  display: flex;
  align-items: baseline;
  gap: 14px;
  margin-bottom: 20px;
  min-width: 0;
}

.hp-ch1-number {
  font-family: var(--font-family-display);
  font-size: 13px;
  font-weight: 800;
  letter-spacing: 0.2em;
  color: rgba(247, 250, 245, 0.35);
  white-space: nowrap;
  flex-shrink: 0;
}

.hp-ch1-copy {
  max-width: min(680px, 100%);
  margin-top: clamp(72px, 10vh, 120px);
  overflow-wrap: break-word;
  min-width: 0;
}

.hp-eyebrow {
  margin: 0 0 16px;
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.16em;
  text-transform: uppercase;
  color: var(--color-lavender);
  display: inline-flex;
  align-items: center;
  gap: 12px;
  overflow-wrap: break-word;
  min-width: 0;
}

.hp-eyebrow::before {
  content: '';
  width: 32px;
  height: 1px;
  background: var(--color-gold);
  flex-shrink: 0;
}

html[dir='rtl'] .hp-eyebrow::before { display: none; }

.hp-ch1-kicker-wrap .hp-eyebrow::before,
.hp-ch2-kicker-wrap .hp-eyebrow::before {
  display: none;
}

.hp-h1 {
  margin: 0 0 18px;
  font-family: var(--font-family-display);
  font-size: clamp(44px, 5.5vw, 80px);
  font-weight: 800;
  line-height: 1.02;
  letter-spacing: -0.04em;
  color: var(--color-white);
  max-width: 100%;
  overflow-wrap: break-word;
  min-width: 0;
}

html[dir='ltr'] .hp-h1 {
  max-width: 82ch;
  text-wrap: balance;
}

html[dir='rtl'] .hp-h1,
html[dir='rtl'] .hp-h2 {
  font-family: var(--font-family-arabic);
  letter-spacing: 0;
  max-width: 100%;
}

.hp-lead {
  margin: 0 0 36px;
  font-size: clamp(18px, 1.5vw, 22px);
  line-height: 1.7;
  color: var(--color-off-white);
  max-width: 60ch;
  text-shadow: 0 2px 16px rgba(0, 0, 0, 0.32);
  overflow-wrap: break-word;
  min-width: 0;
}

.hp-chapter--two {
  position: relative;
  background: var(--color-forest-deep);
  color: var(--color-off-white);
  padding-block: clamp(40px, 6vw, 70px);
  overflow: hidden;
}

.hp-book-media {
  position: absolute;
  inset: 0;
  display: block;
  z-index: 0;
}

.hp-book-photo {
  width: 100%;
  height: 100%;
  object-fit: cover;
  /* Pond/water reflections, Asian garden, golden sunlight, mountains/greenery.
     Dedicated desktop crop removes the bottom-right generic book stack. */
  object-position: 48% 36%;
  filter: brightness(1.06) contrast(1.03) saturate(1.05);
  border: none;
  outline: none;
}

.hp-book-veil {
  position: absolute;
  inset: 0;
  z-index: 1;
  pointer-events: none;
  background:
    linear-gradient(94deg, rgba(16, 38, 28, 0.82) 0%, rgba(16, 38, 28, 0.64) 38%, rgba(16, 38, 28, 0.34) 62%, rgba(16, 38, 28, 0.16) 100%),
    linear-gradient(180deg, rgba(16, 38, 28, 0.22) 0%, rgba(16, 38, 28, 0.04) 42%, rgba(16, 38, 28, 0.30) 100%);
}

/* Aurora — Chapter 2: gold halo behind the floating book stage. */
.hp-ch2-aurora {
  position: absolute;
  inset: 0;
  z-index: 1;
  pointer-events: none;
  opacity: 0.5;
  background:
    radial-gradient(46% 46% at 72% 48%, rgba(198, 162, 74, 0.18), transparent 70%),
    radial-gradient(38% 50% at 22% 62%, rgba(47, 104, 72, 0.14), transparent 68%),
    radial-gradient(30% 40% at 50% 90%, rgba(20, 51, 36, 0.10), transparent 70%);
  filter: blur(52px);
  animation: hp-ch2-aurora 28s ease-in-out infinite alternate;
}

@keyframes hp-ch2-aurora {
  0%   { transform: translate3d(4%, -2%, 0) scale(1.05); }
  50%  { transform: translate3d(-4%, 2%, 0) scale(1.11); }
  100% { transform: translate3d(3%, -3%, 0) scale(1.07); }
}

@media (prefers-reduced-motion: reduce) {
  .hp-ch2-aurora { animation: none; }
}

.hp-ch2-grid {
  display: grid;
  grid-template-columns: minmax(0, 0.9fr) minmax(0, 1.1fr);
  gap: clamp(40px, 6vw, 96px);
  align-items: center;
  min-height: calc(100% - 112px);
}

.hp-ch2-kicker-wrap {
  display: flex;
  align-items: baseline;
  gap: 14px;
  margin-bottom: 20px;
  min-width: 0;
}

.hp-ch2-number {
  font-family: var(--font-family-display);
  font-size: 13px;
  font-weight: 800;
  letter-spacing: 0.2em;
  color: rgba(247, 250, 245, 0.35);
  white-space: nowrap;
  flex-shrink: 0;
}

.hp-ch2-info {
  max-width: 100%;
  overflow-wrap: break-word;
  min-width: 0;
}

.hp-h2 {
  margin: 0;
  font-family: var(--font-family-display);
  font-size: clamp(32px, 3.2vw, 48px);
  font-weight: 800;
  line-height: 1.08;
  color: var(--color-white);
  overflow-wrap: break-word;
  min-width: 0;
  letter-spacing: -0.03em;
}

.hp-h2--lg { font-size: clamp(40px, 4vw, 60px); }

.hp-book-body {
  margin: 14px 0 0;
  font-size: 15px;
  line-height: 1.75;
  color: var(--color-lavender);
  max-width: 44ch;
  overflow-wrap: break-word;
  min-width: 0;
}

.hp-book-badge {
  display: inline-block;
  margin: 22px 0 0;
  padding: 8px 18px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 800;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: var(--color-gold);
  background: rgba(198, 162, 74, 0.12);
  border: 1px solid rgba(198, 162, 74, 0.35);
  backdrop-filter: blur(4px);
  overflow-wrap: break-word;
  min-width: 0;
}

.hp-ch2-visual {
  display: flex;
  justify-content: center;
  min-width: 0;
}

.hp-book-stage {
  position: relative;
  display: flex;
  justify-content: center;
  align-items: center;
  padding: clamp(24px, 3.4vw, 52px);
  min-width: 0;
  perspective: 1600px;
}

.hp-book-stage::before {
  content: '';
  position: absolute;
  inset: -4% -10%;
  border-radius: 50%;
  background: radial-gradient(60% 60% at 50% 45%, rgba(198, 162, 74, 0.18), rgba(198, 162, 74, 0) 70%);
  filter: blur(8px);
}

.hp-book {
  position: relative;
  transform: rotateY(-20deg) rotateX(5deg) scale(1.06);
  transform-style: preserve-3d;
  transition: transform 420ms ease;
}

.hp-book-stage:hover .hp-book {
  transform: rotateY(-14deg) rotateX(4deg) translateY(-6px) scale(1.07);
}

@media (prefers-reduced-motion: reduce) {
  .hp-book { transition: none; }
}

.hp-book-cover {
  position: relative;
  width: clamp(210px, 17vw, 290px);
  aspect-ratio: 176 / 252;
  border-radius: 5px 12px 12px 5px;
  background:
    radial-gradient(120% 80% at 12% 8%, rgba(255, 255, 255, 0.10), transparent 42%),
    radial-gradient(90% 55% at 78% 104%, rgba(5, 22, 14, 0.7), transparent 72%),
    linear-gradient(155deg, #143324 0%, #214B35 52%, #2F6848 100%);
  box-shadow:
    0 2px 2px rgba(0, 0, 0, 0.25),
    0 40px 80px -24px rgba(0, 0, 0, 0.8),
    inset 0 0 0 1px rgba(220, 232, 216, 0.12);
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  justify-content: flex-end;
  gap: 0;
  padding: 24px;
  overflow: hidden;
}

/* The cloth: a woven linen weave over the board. The texture carries the
   weave in its alpha, so it darkens and lightens the board without shifting
   the colour of the print above it. */
.hp-book-cover::before {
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
.hp-book-cover::after {
  content: '';
  position: absolute;
  inset: 0;
  z-index: 1;
  pointer-events: none;
  border-radius: inherit;
  background:
    linear-gradient(180deg, rgba(255, 255, 255, 0.13) 0%, rgba(255, 255, 255, 0) 15%),
    linear-gradient(90deg, rgba(255, 255, 255, 0.10) 0%, rgba(255, 255, 255, 0) 10%);
}

.hp-book-cover > * {
  position: relative;
  z-index: 2;
}

/* The foil-stamped brand: small caps in warm gold, hard shadow so it reads
   as printed rather than floating. */
.hp-book-cover-brand {
  font-family: var(--font-family-display);
  font-size: 12px;
  font-weight: 800;
  letter-spacing: 0.42em;
  text-indent: 0.42em;
  color: var(--color-secondary);
  text-shadow: 0 1px 0 rgba(0, 0, 0, 0.55);
}

/* The rule: a thin foil line under the brand. */
.hp-book-cover-rule {
  width: 42px;
  height: 2px;
  background: linear-gradient(90deg, #8C6E2E 0%, #C6A24A 48%, #F0E3BE 100%);
  margin: 14px 0;
}

/* The title is foil-stamped: a real metal gradient across the glyphs, with a
   hard shadow line under them, so the print sits on the board rather than
   floating over it. The flat gold is the fallback for engines without
   background-clip. */
.hp-book-cover-title {
  font-family: var(--font-family-display);
  font-size: clamp(16px, 1.5vw, 22px);
  font-weight: 600;
  text-align: left;
  line-height: 1.2;
  color: #EFE3C4;
  max-width: 88%;
}

@supports ((-webkit-background-clip: text) or (background-clip: text)) {
  .hp-book-cover-title {
    background-image: linear-gradient(168deg, #F7EFD6 0%, #C6A24A 38%, #8C6E2E 74%, #E8D9AE 100%);
    -webkit-background-clip: text;
    background-clip: text;
    color: transparent;
    filter:
      drop-shadow(0 1px 0 rgba(0, 0, 0, 0.55))
      drop-shadow(0 0 14px rgba(198, 162, 74, 0.14));
  }
}

/* The sub imprint: a calm pale-green note under the title. */
.hp-book-cover-sub {
  font-size: 11.5px;
  line-height: 1.5;
  text-align: left;
  color: #D8E2D5;
  max-width: 88%;
}

/* Buttons */
.hp-actions {
  display: flex;
  gap: 12px;
  margin-top: 32px;
  flex-wrap: wrap;
  min-width: 0;
}

.hp-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  min-height: 52px;
  padding-inline: 28px;
  border-radius: 12px;
  font-family: inherit;
  font-size: 15px;
  font-weight: 600;
  text-decoration: none;
  cursor: pointer;
  transition: background 160ms ease, border-color 160ms ease, color 160ms ease, transform 160ms ease;
  overflow-wrap: break-word;
  white-space: nowrap;
  text-align: center;
  min-width: 0;
}

.hp-btn--primary {
  background: #2F6848;
  color: #FFFFFF;
  border: 1px solid #2F6848;
  box-shadow: 0 10px 24px -8px rgba(16, 38, 28, 0.45);
}

.hp-btn--primary:hover {
  background: #214B35;
  border-color: var(--color-primary-darken);
}

.hp-btn--ghost {
  background: rgba(247, 250, 245, 0.06);
  color: #F7FAF5;
  border: 1px solid rgba(220, 232, 216, 0.42);
  backdrop-filter: blur(2px);
}

.hp-btn--ghost:hover {
  border-color: rgba(220, 232, 216, 0.7);
  background: rgba(220, 232, 216, 0.12);
}

/* ── Premium book CTA ───────────────────────────────────────────────── */
.hp-btn--premium {
  background: #14532d;
  color: #F7FAF5;
  border: 1px solid #14532d;
  box-shadow: 0 8px 20px -6px rgba(20, 83, 45, 0.35);
}

.hp-btn--premium:hover {
  background: #1B4332;
  border-color: var(--color-secondary);
  color: #F0E3BE;
  box-shadow: 0 12px 28px -8px rgba(20, 83, 45, 0.45);
}

.hp-btn--premium:focus-visible {
  outline: 2px solid #C6A24A;
  outline-offset: 3px;
}

.hp-btn--premium .hp-btn-arrow {
  color: var(--color-secondary);
}

.hp-btn--premium:hover .hp-btn-arrow {
  color: #F0E3BE;
}

.hp-btn-arrow {
  font-size: 16px;
  font-weight: 700;
  line-height: 1;
  transition: transform 160ms ease;
}

.hp-btn:hover .hp-btn-arrow {
  transform: translateX(3px);
}

html[dir='rtl'] .hp-btn:hover .hp-btn-arrow {
  transform: translateX(-3px);
}

/* Tablet — max 900px */
@media (max-width: 899px) {
  .hp-wrap { width: min(100% - 40px, 1240px); }

  .hp-ch2-grid {
    gap: clamp(24px, 4vw, 48px);
  }
}

/* Mobile layout — max 600px */
@media (max-width: 599px) {
  .hp-wrap { width: min(100% - 32px, 1240px); }

  .hp-ch2-grid {
    grid-template-columns: minmax(0, 1fr);
    gap: 24px;
    min-height: 0;
  }

  .hp-book-stage { order: -1; }

  .hp-chapter--one {
    padding-block: clamp(36px, 6vh, 56px);
  }

  .hp-chapter--two {
    padding-block: clamp(36px, 7vh, 64px);
  }

  .hp-hero-photo { object-position: 68% 42%; }

  .hp-ch1-copy {
    max-width: 100%;
    margin-top: clamp(24px, 4vh, 48px);
  }

  .hp-h1 {
    font-size: clamp(28px, 7.5vw, 36px);
    line-height: 1.12;
    max-width: 100%;
    letter-spacing: -0.02em;
  }

  .hp-lead {
    font-size: 15px;
    line-height: 1.6;
    max-width: 100%;
    margin-bottom: 22px;
  }

  .hp-eyebrow {
    font-size: 11px;
    letter-spacing: 0.14em;
    margin-bottom: 12px;
  }

  .hp-eyebrow::before {
    width: 24px;
  }

  .hp-ch2-info { max-width: 100%; }

  .hp-book-stage { padding: 20px; }

  .hp-btn {
    min-height: 48px;
    padding-inline: 22px;
    font-size: 13.5px;
  }

  .hp-actions {
    margin-top: 26px;
    flex-direction: column;
    align-items: stretch;
    gap: 10px;
  }

  .hp-actions .hp-btn {
    width: 100%;
    white-space: normal;
  }
}

/* Very narrow phones — max 389px */
@media (max-width: 389px) {
  .hp-wrap { width: min(100% - 24px, 1240px); }

  .hp-h1 { font-size: clamp(28px, 9vw, 34px); }

  .hp-eyebrow { letter-spacing: 0.1em; }

  .hp-book-stage { padding: 16px; }
}
</style>

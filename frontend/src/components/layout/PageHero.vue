<template>
  <section class="ph-page-hero" :dir="textDirection">
    <span class="ph-grain" aria-hidden="true"></span>
    <span class="ph-aurora" aria-hidden="true"></span>
    <div class="ph-inner">
      <div v-if="backTo || $slots.breadcrumb" class="ph-crumbs">
        <router-link v-if="backTo" :to="backTo" class="ph-back">
          <v-icon start size="18">{{ backIcon }}</v-icon>
          {{ t(backLabel) }}
        </router-link>
        <span v-if="backTo && $slots.breadcrumb" class="ph-sep" aria-hidden="true">/</span>
        <span v-if="$slots.breadcrumb" class="ph-crumb"><slot name="breadcrumb" /></span>
      </div>
      <p v-if="eyebrow" class="ph-eyebrow">{{ t(eyebrow) }}</p>
      <SplitHeading tag="h1" class="ph-title" :text="resolvedTitle" />
      <p v-if="resolvedSubtitle" class="ph-subtitle">{{ resolvedSubtitle }}</p>
      <div v-if="$slots.actions" class="ph-actions"><slot name="actions" /></div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';
import SplitHeading from '@/components/common/SplitHeading.vue';

const props = withDefaults(
  defineProps<{
    eyebrow?: string;
    title?: string;
    titleText?: string;
    subtitle?: string;
    subtitleText?: string;
    backTo?: string;
    backLabel?: string;
  }>(),
  { backLabel: 'PageHero_Back' }
);

const { t, locale } = useI18n();
const textDirection = computed(() => (locale.value === 'ar' ? 'rtl' : 'ltr'));
const backIcon = computed(() => (locale.value === 'ar' ? 'mdi-arrow-right' : 'mdi-arrow-left'));

// `title` / `subtitle` are i18n keys; `titleText` / `subtitleText` let a caller
// pass an already-resolved string (e.g. a topic name from the route) verbatim.
const resolvedTitle = computed(() => props.titleText ?? (props.title ? t(props.title) : ''));
const resolvedSubtitle = computed(() => props.subtitleText ?? (props.subtitle ? t(props.subtitle) : ''));
</script>

<style scoped lang="scss">
.ph-page-hero {
  position: relative;
  overflow: hidden;
  background:
    radial-gradient(90% 120% at 92% -20%, rgba(47, 104, 72, 0.10), transparent 58%),
    radial-gradient(70% 100% at -8% 120%, rgba(198, 162, 74, 0.07), transparent 60%),
    linear-gradient(165deg, var(--color-surface) 0%, var(--color-surface-alt) 100%);
  padding-block: 72px 80px;
  border-bottom: 1px solid var(--color-surface-alt);
}

/* Fine botanical linework — original, restrained. */
.ph-grain {
  position: absolute;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  opacity: 0.5;
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='420' height='420' viewBox='0 0 420 420' fill='none'%3E%3Cpath d='M340 20c-40 30-60 80-52 130 8 48 40 88 84 108' stroke='%23214B35' stroke-opacity='.10' stroke-width='1'/%3E%3Cpath d='M288 150c-18-6-30-22-32-42 20 2 38 14 46 32M300 210c-20-2-38-14-48-32 20-6 40 0 54 16M318 268c-20 2-40-6-54-22 18-10 40-10 56 2' stroke='%23214B35' stroke-opacity='.10' stroke-width='1'/%3E%3Cpath d='M60 400c30-40 40-92 26-140-12-44-44-80-86-98' stroke='%23214B35' stroke-opacity='.08' stroke-width='1'/%3E%3Cpath d='M100 268c16-8 26-24 26-44-18 4-34 18-40 36M86 210c18-4 32-16 40-34-18-4-38 2-50 18M70 152c18 0 36-10 46-26-16-10-36-12-52-2' stroke='%23214B35' stroke-opacity='.08' stroke-width='1'/%3E%3C/svg%3E");
  background-size: 420px 420px;
  background-position: right -60px top -40px;
  background-repeat: no-repeat;
}

.ph-aurora {
  position: absolute;
  inset: 0;
  z-index: 1;
  pointer-events: none;
  opacity: 0.5;
  background:
    radial-gradient(45% 55% at 20% 30%, rgba(47, 104, 72, 0.16), transparent 62%),
    radial-gradient(38% 45% at 80% 70%, rgba(198, 162, 74, 0.12), transparent 64%),
    radial-gradient(30% 40% at 50% 90%, rgba(20, 51, 36, 0.10), transparent 66%);
  filter: blur(50px);
  animation: ph-hero-aurora 24s ease-in-out infinite alternate;
}

@keyframes ph-hero-aurora {
  0%   { transform: translate3d(-3%, -2%, 0) scale(1); }
  50%  { transform: translate3d(3%, 2%, 0) scale(1.08); }
  100% { transform: translate3d(-2%, 3%, 0) scale(1.04); }
}

@media (prefers-reduced-motion: reduce) {
  .ph-aurora { animation: none; }
}

.ph-page-hero::after {
  content: '';
  position: absolute;
  bottom: 0;
  inset-inline: 0;
  height: 1px;
  pointer-events: none;
  background: linear-gradient(90deg, rgba(33, 75, 53, 0) 0%, rgba(33, 75, 53, 0.28) 50%, rgba(33, 75, 53, 0) 100%);
}

.ph-inner {
  position: relative;
  z-index: 1;
  width: min(100% - 32px, 1280px);
  margin-inline: auto;
  animation: ph-hero-rise 620ms var(--ease-out) both;
}

@keyframes ph-hero-rise {
  from { opacity: 0; transform: translateY(18px); }
  to   { opacity: 1; transform: translateY(0); }
}

.ph-crumbs {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 28px;
  font-size: 0.85rem;
}

.ph-back {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  color: var(--color-text-primary) !important;
  text-decoration: none;
  font-weight: 600;
  padding: 12px 16px;
  min-height: 44px;
  border-radius: 8px;
  background: var(--color-surface) !important;
  border: 1px solid var(--color-surface-alt);
  transition: color 180ms ease, background 180ms ease, border-color 180ms ease, transform 180ms ease;
}

.ph-back:hover {
  color: var(--color-primary-darken);
  background: var(--color-surface);
  border-color: var(--color-primary);
}

.ph-back:focus-visible {
  outline: 2px solid var(--color-primary);
  outline-offset: 2px;
}

[dir="rtl"] .ph-back:hover { transform: translateX(3px); }

.ph-sep { color: var(--color-text-secondary); }

.ph-crumb {
  color: var(--color-primary);
  font-weight: 600;
}

.ph-eyebrow {
  display: inline-flex;
  align-items: center;
  gap: 12px;
  font-size: 0.8rem;
  font-weight: 700;
  letter-spacing: 0.16em;
  text-transform: uppercase;
  color: var(--color-primary);
  margin: 0 0 20px;

  &::before {
    content: '';
    width: 40px;
    height: 1px;
    border-radius: 1px;
    background: var(--color-primary);
  }
}

html[dir="rtl"] .ph-eyebrow::before { width: 0; }

.ph-title {
  font-size: clamp(2.2rem, 4.8vw, 3.5rem);
  font-weight: 800;
  line-height: 1.08;
  letter-spacing: -0.03em;
  color: var(--color-text-primary);
  margin: 0 0 20px;
  max-width: 820px;
}

html[dir="ltr"] .ph-title {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
  font-weight: 600;
  letter-spacing: -0.02em;
}

.ph-subtitle {
  font-size: 1.1rem;
  line-height: 1.8;
  color: var(--color-text-secondary);
  margin: 0;
  max-width: 720px;
}

.ph-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
  margin-top: 36px;
}

@media (max-width: 599px) {
  .ph-page-hero { padding-block: 48px 56px; }
  .ph-crumbs { margin-bottom: 20px; }
  .ph-actions { justify-content: flex-start; }
}
</style>
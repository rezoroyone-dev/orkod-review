<template>
  <main ref="pageEl" class="bx-page">
  <span class="be-aurora" aria-hidden="true" />
    <!-- ── Header ───────────────────────────────────────────────────────── -->
    <header class="bx-bar" :dir="textDirection">
      <router-link to="/home" class="bx-bar-back" :aria-label="t('Home')">
        <v-icon size="19">{{ textDirection === 'rtl' ? 'mdi-arrow-right' : 'mdi-arrow-left' }}</v-icon>
      </router-link>

      <div class="bx-bar-copy">
        <p class="bx-bar-eyebrow">{{ t('Body_3D_Body') }}</p>
        <h1 class="bx-bar-title">{{ t('Body_Title') }}</h1>
      </div>

      <div class="bx-bar-actions">
        <button
          type="button"
          class="bx-bar-reset"
          :aria-label="t('Body_3D_Reset')"
          :title="t('Body_3D_Reset')"
          @click="resetBody"
        >
          <v-icon size="18">mdi-rotate-3d-variant</v-icon>
        </button>
      </div>
    </header>

    <!-- ── Studio ───────────────────────────────────────────────────────── -->
    <div class="bx-studio" :class="{ 'bx-studio--rtl': textDirection === 'rtl' }">
      <!-- Left: anatomy navigator -->
      <nav class="bx-selector" :dir="textDirection" :aria-label="t('Body_3D_Regions')">
        <p class="bx-selector-label">{{ t('Body_3D_Regions') }}</p>

        <ul class="bx-selector-list">
          <!-- Full body reset row, always first -->
          <li>
            <button
              type="button"
              class="bx-selector-all"
              :class="{ 'bx-selector-all--active': !active }"
              @click="onSelect(null)"
            >
              <span class="bx-selector-idx" aria-hidden="true">
                <v-icon size="15">mdi-human</v-icon>
              </span>
              <span class="bx-selector-name">{{ t('Body_3D_Whole_Body') }}</span>
            </button>
          </li>

          <!-- Internal Organs group -->
          <li class="bx-selector-group">
            <span class="bx-selector-group-label">{{ t('Body_3D_Internal_Organs') }}</span>
          </li>
          <li v-for="(o, i) in organs" :key="'sel-' + o.id">
            <button
              type="button"
              class="bx-selector-item"
              :class="{ active: active === o.id }"
              :style="{ '--organ': o.color }"
              :aria-pressed="active === o.id"
              @click="onSelect(active === o.id ? null : o.id)"
            >
              <span class="bx-selector-idx" aria-hidden="true">
                <span class="bx-selector-dot"></span>
              </span>
              <span class="bx-selector-name">{{ t(o.titleKey) }}</span>
              <span class="bx-selector-num" aria-hidden="true">{{ String(i + 1).padStart(2, '0') }}</span>
            </button>
          </li>

          <!-- External Body Regions (Front) group -->
          <li class="bx-selector-group">
            <span class="bx-selector-group-label">{{ t('Body_3D_Front_Regions') }}</span>
          </li>
          <li v-for="(r, _i) in frontRegions" :key="'sel-front-' + r.id">
            <button
              type="button"
              class="bx-selector-item bx-selector-item--area"
              :class="{ active: active === r.id }"
              :style="{ '--organ': r.color }"
              :aria-pressed="active === r.id"
              @click="onSelect(active === r.id ? null : r.id)"
            >
              <span class="bx-selector-idx" aria-hidden="true">
                <span class="bx-selector-dot"></span>
              </span>
              <span class="bx-selector-name">{{ t(r.titleKey) }}</span>
            </button>
          </li>

          <!-- External Body Regions (Back) group -->
          <li class="bx-selector-group">
            <span class="bx-selector-group-label">{{ t('Body_3D_Back_Regions') }}</span>
          </li>
          <li v-for="(r, _i) in backRegions" :key="'sel-back-' + r.id">
            <button
              type="button"
              class="bx-selector-item bx-selector-item--area"
              :class="{ active: active === r.id }"
              :style="{ '--organ': r.color }"
              :aria-pressed="active === r.id"
              @click="onSelect(active === r.id ? null : r.id)"
            >
              <span class="bx-selector-idx" aria-hidden="true">
                <span class="bx-selector-dot"></span>
              </span>
              <span class="bx-selector-name">{{ t(r.titleKey) }}</span>
            </button>
          </li>

          <!-- Hand regions: selectable anatomical areas, distinct from organs -->
          <li class="bx-selector-group">
            <span class="bx-selector-group-label">{{ t('Body_3D_Hands') }}</span>
          </li>
          <li v-for="(h) in handRegions" :key="'sel-hand-' + h.id">
            <button
              type="button"
              class="bx-selector-item bx-selector-item--hand"
              :class="{ active: active === h.id }"
              :style="{ '--organ': h.color }"
              :aria-pressed="active === h.id"
              @click="onSelect(active === h.id ? null : h.id)"
            >
              <span class="bx-selector-idx" aria-hidden="true">
                <span class="bx-selector-dot"></span>
              </span>
              <span class="bx-selector-name">{{ t(h.titleKey) }}</span>
            </button>
          </li>
        </ul>
      </nav>

      <!-- Center: anatomy stage -->
      <div class="bx-canvas-wrap">
        <HumanBody3D
          ref="bodyRef"
          :active-id="active || null"
          :show-hint="false"
          :bottom-inset="mobileBottomInset"
          :top-inset="0"
          toolbar-position="left-rail"
          :labels="humanLabels"
          @select="onSelect"
          @anchor="onAnchor"
        />

        <!-- Leader-line callout -->
        <button
          v-if="callout && activeRegion"
          type="button"
          class="bx-callout"
          :class="'bx-callout--' + calloutSide"
          :style="{ left: callout.x + '%', top: callout.y + '%', '--organ': activeOrgan?.color }"
          :aria-label="t('Body_Open_Region', { region: t(activeRegion.titleKey) })"
          @click="openRegion(active!)"
        >
          <span class="bx-callout-dot" aria-hidden="true"></span>
          <span class="bx-callout-lead" aria-hidden="true"></span>
          <span class="bx-callout-pill">{{ t(activeRegion.titleKey) }}</span>
        </button>
      </div>

      <!-- Right: insight panel -->
      <aside class="bx-detail" :dir="textDirection" :aria-live="activeRegion ? 'polite' : 'off'">
        <template v-if="activeRegion">
          <p class="bx-detail-eyebrow">
            <span
              v-if="activeOrgan"
              class="bx-detail-swatch"
              :style="{ background: activeOrgan.color }"
              aria-hidden="true"
            ></span>
            {{ t('Body_3D_Organ_Selected') }}
          </p>
          <h2 class="bx-detail-title">{{ t(activeRegion.titleKey) }}</h2>
          <p class="bx-detail-desc">{{ t(activeRegion.descKey) }}</p>

          <div class="bx-detail-actions">
            <router-link :to="regionRoute(active!)" class="bx-detail-btn bx-detail-btn--primary">
              {{ t('Body_Panel_ReadMore') }}
              <v-icon size="15" class="bx-detail-btn-icon">{{ textDirection === 'rtl' ? 'mdi-arrow-left' : 'mdi-arrow-right' }}</v-icon>
            </router-link>
            <router-link to="/booking" class="bx-detail-btn bx-detail-btn--secondary">
              {{ t('Body_Panel_Book') }}
            </router-link>
          </div>

          <router-link
            v-if="activeConditionReference"
            :to="referenceRoute"
            class="bx-detail-ref"
          >
            <v-icon size="14">mdi-book-search-outline</v-icon>
            {{ t('Conditions_Reference_Link') }}
          </router-link>

          <button type="button" class="bx-detail-clear" @click="onSelect(null)">
            <v-icon size="15">mdi-close</v-icon>
            {{ t('Body_3D_Whole_Body') }}
          </button>
        </template>

        <template v-else>
          <div class="bx-empty">
            <p class="bx-detail-eyebrow">{{ t('Body_3D_Start_Here') }}</p>
            <p class="bx-detail-empty">{{ t('Body_Hint') }}</p>
            <p class="bx-empty-cta">{{ t('Body_Empty_Selector') }}</p>
          </div>
        </template>
      </aside>
    </div>
  </main>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';
import HumanBody3D from '@/components/body/HumanBody3D.vue';
import { ANATOMY_ORGANS, HAND_IDS, AREA_IDS, isOrgan, REGION_COLORS, type AnatomyOrgan } from '@/data/anatomy';
import {
  BODY_REGIONS,
  BACK_BODY_REGIONS,
  FRONT_BODY_REGIONS,
  regionById,
  regionSymptomSlug,
} from '@/data/body-regions';
import { conditionReferenceForAnatomy } from '@/data/conditions';

const { t, locale } = useI18n();
const route = useRoute();
const router = useRouter();

const pageEl = ref<HTMLElement | null>(null);
const bodyRef = ref<InstanceType<typeof HumanBody3D> | null>(null);

const textDirection = computed(() => (locale.value === 'ar' ? 'rtl' : 'ltr'));

const humanLabels = computed(() => ({
  front: t('Body_Front'),
  back: t('Body_Back'),
  hint: t('Body_3D_Hint'),
  loading: t('Body_3D_Loading'),
  error: t('Body_3D_Error'),
  retry: t('Body_3D_Retry'),
  preparing: t('Body_3D_Preparing'),
  reset: t('Body_3D_Reset'),
  body: t('Body_3D_Body'),
  organs: t('Body_3D_Organs'),
  credit: t('Body_3D_Credit'),
}));

const active = ref<string>('');
const organs = ANATOMY_ORGANS;

/** Hand regions — selectable anatomical areas, distinct from the seven organs. */
const handRegions = computed(() =>
  ['leftHand', 'rightHand'].map((id) => ({
    id,
    titleKey: `Region_${id.charAt(0).toUpperCase() + id.slice(1)}`,
    descKey: `Region_${id.charAt(0).toUpperCase() + id.slice(1)}_desc`,
    color: `#${REGION_COLORS[id]?.toString(16).padStart(6, '0') ?? 'b8c4b8'}`,
  }))
);
const activeOrgan = computed<AnatomyOrgan | null>(
  () => organs.find((o) => o.id === active.value) ?? null
);
const activeConditionReference = computed(() =>
  conditionReferenceForAnatomy(active.value)
);
const referenceRoute = computed(() =>
  activeConditionReference.value
    ? `/conditions?system=${activeConditionReference.value.categoryId}#system-${activeConditionReference.value.categoryId}`
    : '/conditions'
);

const allRegions = BODY_REGIONS.map((r) => ({
  id: r.id,
  titleKey: r.titleKey,
  descKey: r.descKey,
}));

/** Front external body regions (from anchors) - excludes internal organs and hands. */
const frontRegions = computed(() =>
  FRONT_BODY_REGIONS.filter(
    (r) => !isOrgan(r.id) && !HAND_IDS.has(r.id)
  ).map((r) => ({
    id: r.id,
    titleKey: r.titleKey,
    descKey: r.descKey,
    color: `#${REGION_COLORS[r.id]?.toString(16).padStart(6, '0') ?? 'b8c4b8'}`,
  }))
);

/** Back external body regions (from anchors) - excludes internal organs and hands. */
const backRegions = computed(() =>
  BACK_BODY_REGIONS.filter(
    (r) => !isOrgan(r.id) && !HAND_IDS.has(r.id)
  ).map((r) => ({
    id: r.id,
    titleKey: r.titleKey,
    descKey: r.descKey,
    color: `#${REGION_COLORS[r.id]?.toString(16).padStart(6, '0') ?? 'b8c4b8'}`,
  }))
);

const activeRegion = computed(() =>
  active.value ? allRegions.find((r) => r.id === active.value) ?? null : null
);

const callout = ref<{ id: string; x: number; y: number } | null>(null);

// On mobile, raise the figure slightly so the feet stay clear of the bottom edge
// when the canvas is short. On desktop the selector sits beside the stage, so
// no inset is needed.
const mobileBottomInset = computed(() => {
  const w = window.innerWidth;
  if (w <= 389) return 60;
  if (w <= 599) return 50;
  if (w <= 899) return 40;
  return 0;
});

function regionRoute(id: string): string {
  if (regionById(id)) return `/organs/${id}`;
  return `/symptoms/${regionSymptomSlug(id)}`;
}

function onSelect(id: string | null) {
  active.value = id ?? '';
  if (!id) callout.value = null;
}

function onAnchor(payload: { id: string; x: number; y: number } | null) {
  const isArea = AREA_IDS.has(payload?.id ?? '');
  callout.value = payload && (isOrgan(payload.id) || HAND_IDS.has(payload.id) || isArea) ? payload : null;
}

function openRegion(id: string) {
  router.push(regionRoute(id)).catch(() => {});
}

function resetBody() {
  bodyRef.value?.resetView();
  onSelect(null);
}

// Keyboard: Escape clears selection
function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape' && active.value) {
    onSelect(null);
  }
}

onMounted(() => {
  const organ = route.query.organ;
  const area = route.query.area;
  if (typeof organ === 'string' && isOrgan(organ)) active.value = organ;
  else if (typeof area === 'string' && AREA_IDS.has(area)) active.value = area;
  window.addEventListener('keydown', onKeydown);
});

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeydown);
});

// The label is drawn out in the side margin and joined to the organ by a thin
// leader. Organs on the left half send their label to the left margin, organs
// on the right half to the right margin, so the pill never sits over the
// anatomy. Very low organs fall back to a label placed below the dot instead.
const calloutSide = computed<'left' | 'right' | 'below'>(() => {
  const c = callout.value;
  if (!c) return 'right';
  if (c.y > 64) return 'below';
  return c.x < 50 ? 'left' : 'right';
});
</script>

<style scoped lang="scss">
.bx-page {
  position: relative;
  background: var(--color-surface);
  color: var(--color-text-primary);
  height: calc(100svh - var(--bx-chrome-top, 72px));
  min-height: 560px;
  display: flex;
  flex-direction: column;
  overflow: visible;
}

.bx-studio {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: minmax(0, 220px) minmax(0, 1.4fr) minmax(0, 280px);
  grid-template-rows: minmax(0, 1fr);
  align-items: stretch;
  gap: 24px;
}

.be-aurora {
  position: absolute;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  opacity: 0.4;
  background:
    radial-gradient(55% 50% at 30% 20%, color-mix(in srgb, var(--color-purple-bright) 35%, transparent), transparent 62%),
    radial-gradient(45% 45% at 70% 80%, color-mix(in srgb, var(--color-gold) 30%, transparent), transparent 64%),
    radial-gradient(50% 40% at 50% 100%, color-mix(in srgb, var(--color-stage-void) 30%, transparent), transparent 66%);
  filter: blur(60px);
  animation: drifting 30s ease-in-out infinite alternate;
}

@keyframes drifting {
  0%   { transform: translate3d(-4%, -3%, 0) scale(1); }
  50%  { transform: translate3d(4%, 3%, 0) scale(1.08); }
  100% { transform: translate3d(-3%, 4%, 0) scale(1.04); }
}

@media (prefers-reduced-motion: reduce) {
  .be-aurora {
    animation: none;
  }
}

/* ── Header ──────────────────────────────────────────────────────────── */
.bx-bar {
  display: flex;
  align-items: center;
  gap: 16px;
  height: 72px;
  padding-inline: 28px;
  background: var(--color-surface);
  border-bottom: 1px solid var(--color-border);
  flex-shrink: 0;
  z-index: 10;
  pointer-events: none;
}

.bx-bar-back,
.bx-bar-reset {
  pointer-events: auto;
}

.bx-bar-back {
  display: grid;
  place-items: center;
  width: 42px;
  height: 42px;
  border-radius: 12px;
  color: var(--color-text-secondary);
  text-decoration: none;
  border: 1px solid var(--color-surface-alt);
  transition: background 160ms ease, color 160ms ease, border-color 160ms ease;
}

.bx-bar-back:hover {
  background: var(--color-surface-alt);
  border-color: var(--color-border);
  color: var(--color-text-primary);
}

.bx-bar-copy {
  flex: 1;
  min-width: 0;
  text-align: start;
}

.bx-bar-eyebrow {
  margin: 0;
  font-size: 10.5px;
  font-weight: 700;
  letter-spacing: 0.2em;
  text-transform: uppercase;
  color: var(--color-primary);
  text-align: start;
}

html[dir='rtl'] .bx-bar-eyebrow {
  letter-spacing: normal;
}

.bx-bar-title {
  margin: 2px 0 0;
  font-size: 20px;
  font-weight: 700;
  color: var(--color-text-primary);
  line-height: 1.2;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  text-align: start;
}

.bx-bar-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.bx-bar-reset {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  height: 42px;
  padding-inline: 14px;
  border-radius: 12px;
  border: 1px solid var(--color-surface-alt);
  background: var(--color-surface);
  color: var(--color-text-secondary);
  cursor: pointer;
  transition: background 160ms ease, border-color 160ms ease, color 160ms ease;
}

.bx-bar-reset:hover {
  background: var(--color-surface-alt);
  border-color: var(--color-border);
  color: var(--color-text-primary);
}

.bx-bar-reset:focus-visible {
  outline: 2px solid var(--color-primary);
  outline-offset: 2px;
}

/* ── Studio layout ───────────────────────────────────────────────────── */
/* Three columns: compact navigator, large stage, compact insight panel. */
.bx-studio {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: minmax(0, 220px) minmax(0, 1.4fr) minmax(0, 280px);
  grid-template-rows: minmax(0, 1fr);
  align-items: stretch;
  gap: 24px;
  padding: 24px 32px;
  max-width: 1440px;
  margin-inline: auto;
  width: 100%;
}

.bx-studio > .bx-selector,
.bx-studio > .bx-canvas-wrap,
.bx-studio > .bx-detail {
  grid-row: 1;
  min-height: 0;
}

/* RTL: navigator right, panel left — single row, balanced columns, model fully visible. */
.bx-studio--rtl {
  grid-template-columns: minmax(0, 300px) minmax(0, 1fr) minmax(0, 240px);
  grid-template-rows: minmax(0, 1fr);
  align-items: stretch;
}

.bx-studio--rtl .bx-selector { grid-column: 3; grid-row: 1; min-height: 0; }
.bx-studio--rtl .bx-canvas-wrap { grid-column: 2; grid-row: 1; min-height: 0; }
.bx-studio--rtl .bx-detail { grid-column: 1; grid-row: 1; min-height: 0; }
.bx-studio--rtl .bx-selector-item,
.bx-studio--rtl .bx-selector-all { text-align: right; }

/* ── Left: anatomy navigator ─────────────────────────────────────────── */
.bx-selector {
  display: flex;
  flex-direction: column;
  min-height: 0;
  overflow-y: auto;
  scrollbar-width: thin;
}

.bx-selector-label {
  margin: 0 0 14px;
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.18em;
  text-transform: uppercase;
  color: var(--color-primary);
  text-align: start;
}

html[dir='rtl'] .bx-selector-label {
  letter-spacing: normal;
}

.bx-selector-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.bx-selector-item,
.bx-selector-all {
  position: relative;
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;
  min-height: 48px;
  padding-inline: 14px;
  border-radius: 12px;
  border: 1px solid transparent;
  background: transparent;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: 15px;
  font-weight: 500;
  cursor: pointer;
  text-align: start;
  transition: background 150ms ease, border-color 150ms ease, color 150ms ease;
}

.bx-selector-item:hover,
.bx-selector-all:hover {
  background: var(--color-surface-alt);
  border-color: var(--color-border);
  color: var(--color-text-primary);
}

/* Active = clean capsule with organ-coloured hairline and subtle background tint. */
.bx-selector-item.active,
.bx-selector-all--active {
  background: color-mix(in srgb, var(--organ, var(--color-primary)) 6%, transparent);
  border-color: var(--color-primary);
  color: var(--color-text-primary);
  font-weight: 600;
  position: relative;
  overflow: hidden;
  box-shadow: 0 2px 8px -4px rgba(33, 75, 53, 0.08);
}

.bx-selector-item.active::before,
.bx-selector-all--active::before {
  content: '';
  position: absolute;
  inset-inline-start: 0;
  top: 9px;
  bottom: 9px;
  width: 3px;
  border-radius: 2px;
  background: var(--organ, var(--color-primary));
}

.bx-selector-idx {
  display: grid;
  place-items: center;
  width: 18px;
  height: 18px;
  flex: none;
  color: var(--color-sage-muted);
}

.bx-selector-item.active .bx-selector-idx,
.bx-selector-all--active .bx-selector-idx {
  color: var(--organ, var(--color-primary));
}

.bx-selector-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--organ);
  box-shadow: 0 0 0 3px rgba(216, 226, 216, 0.06);
}

.bx-selector-name {
  flex: 1;
  min-width: 0;
  overflow-wrap: break-word;
  line-height: 1.3;
}

.bx-selector-num {
  flex: none;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.06em;
  color: var(--color-sage-muted);
  font-variant-numeric: tabular-nums;
}

.bx-selector-item.active .bx-selector-num,
.bx-selector-all--active .bx-selector-num {
  color: var(--color-primary);
}

.bx-selector-item:focus-visible,
.bx-selector-all:focus-visible {
  outline: 2px solid var(--color-primary);
  outline-offset: 2px;
}

/* Hand selector items: sage-grey badge instead of organ number, subtle lift. */
.bx-selector-item--hand {
  padding-inline: 12px;
  min-height: 42px;
}

.bx-selector-item--hand .bx-selector-idx {
  width: 20px;
  height: 20px;
  background: var(--color-border);
  border-radius: 50%;
  color: var(--color-primary);
  font-weight: 700;
  font-size: 11px;
}

.bx-selector-item--hand.active .bx-selector-idx {
  background: var(--color-primary);
  color: var(--color-surface);
}

.bx-empty-item--hand {
  min-height: 38px;
}

.bx-empty-item--hand .bx-empty-swatch {
  width: 10px;
  height: 10px;
  border-radius: 2px;
  background: var(--organ, #b8c4b8);
}

/* Group labels in the selector */
.bx-selector-group {
  margin: 16px 0 4px;
  padding: 0 14px;
}

.bx-selector-group-label {
  display: block;
  font-size: 10.5px;
  font-weight: 700;
  letter-spacing: 0.18em;
  text-transform: uppercase;
  color: var(--color-primary);
  text-align: start;
}

html[dir='rtl'] .bx-selector-group-label {
  letter-spacing: normal;
}

/* External body-area selector items: distinct from organs and hands */
.bx-selector-item--area {
  padding-inline: 12px;
  min-height: 42px;
}

.bx-selector-item--area .bx-selector-idx {
  width: 18px;
  height: 18px;
}

.bx-selector-item--area .bx-selector-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--organ);
  box-shadow: 0 0 0 3px rgba(216, 226, 216, 0.06);
}

.bx-selector-item--area .bx-selector-num {
  display: none;
}

/* ── Center: anatomy stage ───────────────────────────────────────────── */
.bx-canvas-wrap {
  position: relative;
  min-width: 0;
  min-height: 0;
  border-radius: 20px;
  overflow: hidden;
  background: linear-gradient(180deg, var(--color-surface-raised) 0%, var(--color-background) 100%);
  border: 1px solid var(--color-border);
  box-shadow: 0 12px 32px -16px rgba(4, 18, 11, 0.10);
}

/* Calm green light behind the figure — no pulsing animation. */
.bx-canvas-wrap::before {
  content: '';
  position: absolute;
  inset: 0;
  pointer-events: none;
  z-index: 0;
  background:
    radial-gradient(60% 50% at 50% 40%, rgba(47, 104, 72, 0.08), rgba(47, 104, 72, 0) 70%);
}

/* ── Callout ─────────────────────────────────────────────────────────── */
.bx-callout {
  position: absolute;
  z-index: 8;
  display: flex;
  align-items: center;
  gap: 0;
  background: none;
  border: 0;
  padding: 0;
  font: inherit;
  pointer-events: auto;
}

.bx-callout--right { transform: translate(-5px, -50%); flex-direction: row; }
.bx-callout--left { transform: translate(calc(-100% + 5px), -50%); flex-direction: row-reverse; }
.bx-callout--below { transform: translate(-50%, -5px); flex-direction: column; }

.bx-callout-pill {
  display: inline-flex;
  align-items: center;
  padding: 8px 16px;
  border-radius: 10px;
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-left: 4px solid var(--organ, var(--color-primary));
  color: var(--color-text-primary);
  font-size: 13px;
  font-weight: 700;
  white-space: nowrap;
  box-shadow: 0 10px 24px -6px rgba(4, 18, 11, 0.1);
  position: relative;
  overflow: hidden;
}

html[dir='rtl'] .bx-callout-pill {
  border-left: 1px solid var(--color-border);
  border-right: 3px solid var(--organ, var(--color-primary));
}

.bx-callout-lead {
  width: 72px;
  height: 1px;
  background: linear-gradient(90deg, rgba(47, 104, 72, 0.12), rgba(47, 104, 72, 0.5), rgba(47, 104, 72, 0.12));
}

.bx-callout--below .bx-callout-lead {
  width: 1px;
  height: 34px;
  background: linear-gradient(180deg, rgba(47, 104, 72, 0.12), rgba(47, 104, 72, 0.5), rgba(47, 104, 72, 0.12));
}

.bx-callout-dot {
  width: 9px;
  height: 9px;
  flex: none;
  border-radius: 50%;
  background: var(--organ, var(--color-primary));
  border: 2px solid var(--color-surface);
  box-shadow: 0 0 0 1px rgba(4, 18, 11, 0.2);
}

.bx-callout:hover .bx-callout-pill {
  border-color: var(--color-primary);
}

/* ── Right: insight panel ────────────────────────────────────────────── */
.bx-detail {
  display: flex;
  flex-direction: column;
  padding: 24px;
  background: var(--color-surface-raised);
  border: 1px solid var(--color-border);
  border-radius: 16px;
  overflow-y: auto;
  min-height: 0;
  scrollbar-width: thin;
  box-shadow: 0 8px 24px -12px rgba(4, 18, 11, 0.08);
}

.bx-detail-eyebrow {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0 0 12px;
  font-size: 10.5px;
  font-weight: 700;
  letter-spacing: 0.18em;
  text-transform: uppercase;
  color: var(--color-primary);
}

.bx-detail-swatch {
  width: 9px;
  height: 9px;
  border-radius: 50%;
  flex-shrink: 0;
}

.bx-detail-title {
  margin: 0;
  font-size: 26px;
  font-weight: 700;
  line-height: 1.15;
  letter-spacing: -0.015em;
  color: var(--color-text-primary);
  text-wrap: balance;
}

.bx-detail-desc {
  margin: 16px 0 0;
  font-size: 14.5px;
  line-height: 1.75;
  color: var(--color-text-secondary);
  flex: 1;
  max-width: 42ch;
}

.bx-detail-actions {
  display: flex;
  flex-direction: column;
  gap: 9px;
  margin-top: 18px;
}

.bx-detail-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  min-height: 46px;
  padding-inline: 16px;
  border-radius: 11px;
  font-size: 14px;
  font-weight: 600;
  text-decoration: none;
  cursor: pointer;
  transition: background 160ms ease, border-color 160ms ease, transform 120ms ease;
}

.bx-detail-btn:active { transform: translateY(1px); }

/* Information action — green. Gold stays reserved for booking. */
.bx-detail-btn--primary {
  background: var(--color-primary);
  color: var(--color-surface);
  border: 1px solid var(--color-primary);
  font-weight: 700;
}

.bx-detail-btn--primary:hover {
  background: var(--color-primary-darken);
  border-color: var(--color-primary-darken);
}

.bx-detail-btn--secondary {
  background: var(--color-surface-alt);
  color: var(--color-text-primary);
  border: 1px solid var(--color-surface-alt);
  font-weight: 700;
}

.bx-detail-btn--secondary:hover {
  background: var(--color-surface-alt);
  border-color: var(--color-border);
}

.bx-detail-btn-icon { flex: none; }

.bx-detail-ref {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 36px;
  margin-top: 14px;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-secondary);
  text-decoration: none;
}

.bx-detail-ref:hover { color: var(--color-primary); text-decoration: underline; }

.bx-detail-clear {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  align-self: flex-start;
  margin-top: 18px;
  padding: 6px 2px;
  border: 0;
  background: none;
  color: var(--color-sage-muted);
  font: inherit;
  font-size: 12.5px;
  cursor: pointer;
  transition: color 160ms ease;
}

.bx-detail-clear:hover { color: var(--color-primary); }

.bx-detail-clear:focus-visible {
  outline: 2px solid var(--color-primary);
  outline-offset: 2px;
  border-radius: 6px;
}

.bx-detail-empty {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: 14.5px;
  line-height: 1.75;
  padding: 20px;
  background: var(--color-surface-alt);
  border-radius: 12px;
  border: 1px solid var(--color-border);
}

/* Empty state panel. */
.bx-empty {
  display: flex;
  flex-direction: column;
  min-height: 0;
  padding: 24px;
  background: var(--color-surface-alt);
  border-radius: 12px;
  border: 1px solid var(--color-border);
}

.bx-empty-cta {
  margin-top: 16px;
  font-size: 13px;
  color: var(--color-text-secondary);
  line-height: 1.6;
}

/* Removed: duplicate organ list in empty state — selection lives in the left panel only. */

/* ── Tablet — max 900px ──────────────────────────────────────────────────────────── */
@media (max-width: 899px) {
  .bx-stage-caption {
    bottom: 14px;
    max-width: calc(100% - 32px);
    font-size: 0.68rem;
  }

  .bx-studio {
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: auto minmax(460px, 1fr) auto;
    gap: 12px;
    padding: 12px 16px;
    overflow-y: auto;
  }

  .bx-studio > .bx-selector,
  .bx-studio > .bx-canvas-wrap,
  .bx-studio > .bx-detail {
    grid-column: 1;
    min-width: 0;
    max-width: 100%;
  }
  .bx-studio > .bx-selector { grid-row: 1; }
  .bx-studio > .bx-canvas-wrap { grid-row: 2; min-height: 0; }
  .bx-studio > .bx-detail { grid-row: 3; }

  .bx-studio--rtl .bx-selector,
  .bx-studio--rtl .bx-canvas-wrap,
  .bx-studio--rtl .bx-detail {
    grid-column: 1;
    grid-row: auto;
  }
  .bx-studio--rtl > .bx-selector { grid-row: 1; }
  .bx-studio--rtl > .bx-canvas-wrap { grid-row: 2; min-height: 0; }
  .bx-studio--rtl > .bx-detail { grid-row: 3; }

  .bx-selector {
    max-height: 120px;
    overflow-y: auto;
    padding: 8px;
    background: var(--color-surface-raised);
    border: 1px solid var(--color-border);
    border-radius: 12px;
  }

  .bx-selector-list {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    padding: 0;
    margin: 0;
    list-style: none;
  }

  .bx-selector-item,
  .bx-selector-all {
    min-height: 36px;
    padding-inline: 10px;
    font-size: 13px;
    border-radius: 8px;
    flex: 0 0 auto;
  }

  .bx-selector {
    flex-direction: row;
    align-items: center;
    gap: 10px;
    overflow-x: hidden;
    overflow-y: visible;
    max-height: none;
    padding-bottom: 4px;
    scrollbar-width: none;
  }

  .bx-selector::-webkit-scrollbar { display: none; }

  .bx-selector-label { margin: 0; flex-shrink: 0; }

  .bx-selector-list { flex-direction: row; flex-wrap: wrap; gap: 7px; }

  .bx-selector-item,
  .bx-selector-all {
    min-height: 44px;
    width: auto;
    white-space: normal;
    flex-shrink: 0;
    padding-inline: 14px;
    padding-block: 8px;
    border: 1px solid var(--color-surface-alt);
    border-radius: 10px;
    font-size: 13px;
    line-height: 1.3;
    flex-basis: auto;
    position: relative;
    z-index: 20;
  }

  .bx-selector-item.active,
  .bx-selector-all--active {
    background: color-mix(in srgb, var(--organ, var(--color-primary)) 12%, transparent);
    border-color: var(--color-primary);
  }

  .bx-selector-item.active::before,
  .bx-selector-all--active::before {
    inset-inline-start: 12px;
    inset-inline-end: 12px;
    top: auto;
    bottom: -1px;
    width: auto;
    height: 2px;
  }

  .bx-selector-num { display: none; }

  .bx-canvas-wrap { min-height: 360px; flex: 1 1 auto; }

  .bx-detail { padding: 20px; }

  .bx-detail-actions { flex-direction: row; }
  .bx-detail-btn { flex: 1; }

  .bx-detail-clear { margin-top: 14px; }
}

/* ── Mobile — max 600px ──────────────────────────────────────────────────────────── */
@media (max-width: 599px) {
  .bx-bar { height: 57px; padding-inline: 16px; gap: 12px; }
  .bx-bar-title { font-size: 16px; }
  .bx-bar-eyebrow { font-size: 10px; }
  .bx-bar-back, .bx-bar-reset { width: 40px; height: 40px; padding-inline: 0; justify-content: center; }

  .bx-studio { gap: 10px; padding: 10px 14px; }
  .bx-selector { padding-bottom: 2px; }
  .bx-selector-list { flex-direction: row; flex-wrap: wrap; gap: 7px; }
  .bx-selector-all { position: relative; top: 100px; }
  .bx-selector-item { min-height: 44px; font-size: 13px; padding-inline: 12px; position: relative; top: 100px; }
  .bx-canvas-wrap { min-height: 420px; flex: 1 1 auto; height: auto; border-radius: 16px; }
  .bx-detail { border-radius: 16px; overflow: visible; }
  .bx-detail-title { font-size: 22px; }
  .bx-detail-desc { font-size: 14px; }
  .bx-detail-actions { flex-direction: column; }
  .bx-detail-btn { min-height: 46px; }
}

@media (max-width: 389px) {
  .bx-studio { padding: 8px 12px; gap: 8px; }
  .bx-canvas-wrap { min-height: 380px; flex: 1 1 auto; height: auto; }
}
</style>

<style lang="scss">
.bx-page *:focus-visible {
  outline: 2px solid var(--color-primary);
  outline-offset: 2px;
}

.bx-page ::selection {
  background: rgba(47, 104, 72, 0.55);
  color: var(--color-surface);
}
</style>

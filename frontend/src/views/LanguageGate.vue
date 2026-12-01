<template>
  <main class="gate">
    <div class="gate-bg" aria-hidden="true" />
    <div class="gate-overlay" aria-hidden="true" />

    <div class="gate-grid">
      <!-- Centered brand + welcome on the photographic field -->
      <div class="gate-intro">
        <img :src="markLogo" alt="Orkod" class="gate-logo" loading="eager" decoding="async" width="34" height="34" />
        <div class="gate-globe" aria-hidden="true">
          <v-icon size="26">mdi-earth</v-icon>
        </div>
        <h1 class="gate-title">{{ t('Gate_Subtitle') }}</h1>
        <p class="gate-sub">{{ t('Gate_ChooseLanguage') }}</p>
      </div>

      <!-- Centered language panel -->
      <div class="gate-panel">
        <div class="gate-panel-inner">
          <!-- Search -->
          <div class="gate-search-wrap">
            <label class="gate-search-label" for="gate-search">{{ t('Gate_ChooseLanguage') }}</label>
            <div class="gate-search-field">
              <v-icon size="18" class="gate-search-icon" aria-hidden="true">mdi-magnify</v-icon>
              <input
                id="gate-search"
                ref="searchInput"
                v-model="query"
                type="text"
                class="gate-search"
                :placeholder="t('Gate_Search_Placeholder')"
                :aria-label="t('Gate_Search_Placeholder')"
                autocomplete="off"
                @keydown.down.prevent="moveFocus(1)"
                @keydown.up.prevent="moveFocus(-1)"
                @keydown.enter.prevent="onEnter"
                @keydown.escape="query = ''"
              />
              <button
                v-if="query"
                type="button"
                class="gate-search-clear"
                :aria-label="t('Search_Clear')"
                @click="query = ''"
              >
                <v-icon size="16">mdi-close</v-icon>
              </button>
            </div>
          </div>

          <!-- Language list -->
          <ul class="gate-list" role="listbox" :aria-label="t('Gate_ChooseLanguage')">
            <li
              v-for="(opt, idx) in filtered"
              :key="opt.value"
              role="option"
              tabindex="0"
              :class="{ 'gate-row': true, 'gate-row--active': locale === opt.value, 'gate-row--focus': idx === focusIdx }"
              :lang="opt.value"
              :aria-label="opt.text"
              :aria-selected="locale === opt.value"
              @click="choose(opt.value)"
              @keydown.enter.prevent="choose(opt.value)"
              @keydown.space.prevent="choose(opt.value)"
            >
              <span :class="['fi', 'fi-' + opt.flag]" class="gate-flag" aria-hidden="true" />
              <span class="gate-row-name">{{ opt.text }}</span>
              <span class="gate-row-code" aria-hidden="true">{{ opt.value.toUpperCase() }}</span>
              <span class="gate-row-check" aria-hidden="true">
                <v-icon size="18" v-if="locale === opt.value">mdi-check</v-icon>
              </span>
            </li>

            <!-- Empty state -->
            <li v-if="filtered.length === 0" class="gate-empty" role="status">
              <p>{{ t('Gate_No_Languages') }}</p>
              <button type="button" class="gate-empty-reset" @click="query = ''">
                {{ t('Search_Clear') }}
              </button>
            </li>
          </ul>

          <p class="gate-foot">{{ t('Gate_Footnote') }}</p>
        </div>
      </div>
    </div>
  </main>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';
import { useAppStore } from '@/stores/app';
import Language from '@/utilities/Language';

const { t, locale } = useI18n();
const router = useRouter();
const appStore = useAppStore();

// OrkodMark.png is the logo cropped to its visible wreath, so the circular
// medallion reads as a round seal instead of a padded white square.
const markLogo = computed(() =>
  new URL('@/static/OrkodMark.webp', import.meta.url).href
);

const flagByLang: Record<string, string> = {
  en: 'gb',
  fr: 'fr',
  id: 'id',
  ar: 'sa',
};

const searchAlias: Record<string, string> = {
  en: 'english en',
  fr: 'french fr',
  id: 'indonesian bahasa',
  ar: 'arabic arab',
};

const allOptions = Language.langs.map((l) => ({
  value: l.value,
  text: l.text,
  flag: flagByLang[l.value] || 'gb',
  // English aliases so typing "arabic", "french" or "indonesian" finds the
  // row whose display name is written in its own script.
  alias: searchAlias[l.value] || '',
}));

const query = ref('');
const focusIdx = ref(0);
const searchInput = ref<HTMLInputElement | null>(null);

const filtered = computed(() => {
  const q = query.value.trim().toLowerCase();
  if (!q) return allOptions;
  return allOptions.filter(
    (o) =>
      o.value.toLowerCase().includes(q) ||
      o.text.toLowerCase().includes(q) ||
      o.alias.includes(q)
  );
});

watch(query, () => {
  focusIdx.value = 0;
});

function moveFocus(delta: number) {
  const max = filtered.value.length;
  if (max === 0) return;
  focusIdx.value = (focusIdx.value + delta + max) % max;
}

function onEnter() {
  const list = filtered.value;
  if (list.length === 1) {
    choose(list[0].value);
  } else if (list.length > 0 && focusIdx.value < list.length) {
    choose(list[focusIdx.value].value);
  }
}

function choose(lang: string) {
  locale.value = lang;
  appStore.setLocale(lang);
  router.push('/start');
}

onMounted(() => {
  searchInput.value?.focus();
});
</script>

<style scoped lang="scss">
.gate {
  position: relative;
  min-height: 100svh;
  display: flex;
  align-items: stretch;
  overflow: hidden;
  background: var(--color-forest-deep);
}

/* Full-viewport nature photograph */
.gate-bg {
  position: absolute;
  inset: 0;
  background-image: url('/images/language-gate-nature.webp');
  background-size: cover;
  background-position: center;
  background-repeat: no-repeat;
}

/* Tuned forest tint: light enough that the photo stays clearly visible. */
.gate-overlay {
  position: absolute;
  inset: 0;
  background: linear-gradient(
    100deg,
    rgba(20, 51, 36, 0.46) 0%,
    rgba(20, 51, 36, 0.22) 45%,
    rgba(20, 51, 36, 0.10) 100%
  );
  pointer-events: none;
}

/* Centered composition: logo + globe + heading + language selector in the middle */
.gate-grid {
  position: relative;
  z-index: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  gap: clamp(14px, 2.4vw, 22px);
  width: min(100% - 48px, 540px);
  margin-inline: auto;
  min-height: 100svh;
  padding-block: clamp(20px, 5vh, 52px);
  overflow-y: auto;
}

/* Centered brand + welcome */
.gate-intro {
  display: flex;
  flex-direction: column;
  align-items: center;
  width: 100%;
}

.gate-logo {
  width: 130px;
  height: 130px;
  object-fit: contain;
  border-radius: 50%;
  background: radial-gradient(circle, #FFFFFF 0%, #F8FAF6 100%);
  border: 1px solid rgba(216, 226, 213, 0.95);
  padding: 6px;
  box-sizing: border-box;
  box-shadow: 0 16px 48px rgba(20, 51, 36, 0.42), 0 0 0 1px rgba(255, 255, 255, 0.12) inset;
}

.gate-globe {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  margin-top: clamp(18px, 3vw, 26px);
  border-radius: 50%;
  background: radial-gradient(circle, rgba(255, 255, 255, 0.98) 0%, rgba(247, 250, 245, 0.92) 100%);
  color: var(--color-primary-darken);
  box-shadow: 0 12px 32px rgba(20, 51, 36, 0.36);
  border: 1px solid rgba(216, 226, 213, 0.9);
}

.gate-title {
  margin: clamp(10px, 1.6vw, 14px) 0 0;
  font-family: var(--font-family-display);
  font-size: clamp(26px, 3.6vw, 36px);
  font-weight: 600;
  line-height: 1.14;
  color: #FFFFFF;
  text-shadow: 0 2px 18px rgba(20, 51, 36, 0.62);
}

html[dir='rtl'] .gate-title {
  font-family: var(--font-family-arabic);
}

.gate-sub {
  margin: 10px 0 0;
  font-size: clamp(15px, 1.6vw, 17px);
  line-height: 1.7;
  color: rgba(255, 255, 255, 0.92);
  text-shadow: 0 1px 12px rgba(20, 51, 36, 0.58);
}

/* Centered language panel */
.gate-panel {
  background: rgba(255, 255, 255, 0.94);
  backdrop-filter: blur(14px);
  border: 1px solid rgba(216, 226, 213, 0.85);
  border-radius: 18px;
  box-shadow: 0 24px 60px rgba(20, 51, 36, 0.30);
  padding: 28px;
  max-height: calc(100svh - 96px);
  display: flex;
  flex-direction: column;
}

.gate-panel-inner {
  display: flex;
  flex-direction: column;
  min-height: 0;
  gap: 14px;
}

.gate-search-label {
  display: block;
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  color: var(--color-text-secondary);
  margin-bottom: 8px;
}

.gate-search-field {
  position: relative;
  width: 100%;
}

.gate-search-icon {
  position: absolute;
  left: 14px;
  top: 50%;
  transform: translateY(-50%);
  color: var(--color-text-secondary);
  pointer-events: none;
}

html[dir='rtl'] .gate-search-icon {
  left: auto;
  right: 14px;
}

.gate-search {
  width: 100%;
  height: 48px;
  padding: 0 40px 0 42px;
  border-radius: 12px;
  border: 1px solid #D8E2D5;
background: var(--color-surface);
color: var(--color-text-primary);
  font-family: inherit;
  font-size: 15px;
  outline: none;
  transition: border-color 160ms ease, box-shadow 160ms ease;
  box-sizing: border-box;
}

html[dir='rtl'] .gate-search {
  padding: 0 42px 0 40px;
}

.gate-search:focus {
  border-color: var(--color-primary);
  box-shadow: 0 0 0 3px rgba(47, 104, 72, 0.18);
}

.gate-search::placeholder {
  color: var(--color-text-secondary);
}

.gate-search-clear {
  position: absolute;
  right: 10px;
  top: 50%;
  transform: translateY(-50%);
  width: 28px;
  height: 28px;
  border-radius: 50%;
  border: none;
  background: transparent;
  color: var(--color-text-secondary);
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
}

html[dir='rtl'] .gate-search-clear {
  right: auto;
  left: 10px;
}

.gate-search-clear:hover {
  color: var(--color-text-primary);
  background: rgba(47, 104, 72, 0.08);
}

/* Scrollable vertical list */
.gate-list {
  list-style: none;
  margin: 0;
  padding: 0;
  width: 100%;
  flex: 1 1 auto;
  min-height: 160px;
  max-height: 280px;
  overflow-y: auto;
  border-radius: 12px;
  background: var(--color-surface);
  border: 1px solid #D8E2D5;
  overscroll-behavior: contain;
}

.gate-list::-webkit-scrollbar {
  width: 6px;
}

.gate-list::-webkit-scrollbar-track {
  background: transparent;
}

.gate-list::-webkit-scrollbar-thumb {
  background: rgba(47, 104, 72, 0.25);
  border-radius: 3px;
}

.gate-row {
  display: flex;
  align-items: center;
  gap: 14px;
  width: 100%;
  height: 56px;
  padding: 0 18px;
  border: none;
  border-bottom: 1px solid rgba(216, 226, 213, 0.55);
  background: transparent;
  color: var(--color-text-primary);
  font-family: inherit;
  font-size: 16px;
  font-weight: 500;
  cursor: pointer;
  text-align: start;
  transition: background 140ms ease;
}

.gate-row:last-child {
  border-bottom: none;
}

.gate-row:hover {
  background: var(--color-surface-alt);
}

.gate-row:focus-visible {
  outline: 2px solid #C6A24A;
  outline-offset: -2px;
}

.gate-row--active {
  background: #DCE8D8;
  font-weight: 600;
}

.gate-row--active .gate-row-code {
  color: var(--color-text-primary);
}

.gate-row--focus {
  background: var(--color-surface-alt);
}

.gate-flag {
  width: 26px;
  height: 18px;
  border-radius: 3px;
  flex-shrink: 0;
  box-shadow: 0 1px 3px rgba(20, 51, 36, 0.15);
}

.gate-row-name {
  flex: 1;
  text-align: start;
}

.gate-row-code {
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.08em;
  color: var(--color-text-secondary);
}

.gate-row-check {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  color: var(--color-primary);
}

/* Empty state */
.gate-empty {
  padding: 24px 18px;
  text-align: center;
  color: var(--color-text-secondary);
  font-size: 14px;
}

.gate-empty p {
  margin: 0 0 8px;
}

.gate-empty-reset {
  border: 1px solid #D8E2D5;
  background: var(--color-surface);
  color: var(--color-primary);
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  padding: 6px 14px;
  border-radius: 8px;
}

.gate-empty-reset:hover {
  background: var(--color-surface-alt);
}

.gate-foot {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-secondary);
  text-align: center;
}

/* Tablet & mobile: single column, background stays legible */
@media (max-width: 899px) {
  .gate-grid {
    grid-template-columns: 1fr;
    gap: 28px;
    align-content: start;
    width: min(100% - 40px, 520px);
    padding-block: 40px 32px;
    min-height: auto;
  }

  .gate {
    overflow-y: auto;
  }

  .gate-overlay {
    background: linear-gradient(
      180deg,
      rgba(20, 51, 36, 0.42) 0%,
      rgba(20, 51, 36, 0.30) 55%,
      rgba(20, 51, 36, 0.38) 100%
    );
  }

  .gate-intro {
    align-items: center;
    text-align: center;
    max-width: none;
  }

  .gate-title {
    margin-top: 24px;
    font-size: 28px;
    max-width: 420px;
  }

  .gate-sub {
    font-size: 15px;
  }

  .gate-panel {
    max-height: none;
    padding: 20px;
  }

  .gate-list {
    max-height: 300px;
  }
}

@media (max-width: 389px) {
  .gate-grid {
    width: min(100% - 28px, 520px);
    padding-block: 28px 24px;
  }

  .gate-grid {
    width: min(100% - 20px, 440px);
    padding-block: clamp(20px, 12vh, 48px);
    gap: clamp(14px, 5vw, 18px);
  }
  .gate-logo {
    width: 120px;
    height: 120px;
    padding: 6px;
  }
  .gate-globe {
    width: 42px;
    height: 42px;
    margin-top: 16px;
  }
  .gate-title {
    font-size: 26px;
    margin-top: 14px;
  }
  .gate-sub {
    font-size: 14px;
  }
  .gate-row {
    height: 52px;
    padding-inline: 14px;
    font-size: 15px;
  }
  .gate-panel {
    padding: 18px;
    border-radius: 16px;
    max-height: min(360px, calc(100svh - 340px));
  }
  .gate-list {
    max-height: 220px;
  }
}
</style>

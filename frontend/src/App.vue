<template>
  <v-app :class="{ 'app-stage': isStageRoute }">
    <!-- Admin shell -->
    <template v-if="chrome === 'admin'">
      <AppToolbar v-if="appStore.isToolBarVisible" />
      <AppDrawer v-if="appStore.isToolBarVisible" />
      <v-main>
        <v-container fluid class="MyContainer">
          <router-view />
        </v-container>
      </v-main>
    </template>

    <!-- Public site shell (header + footer) -->
    <template v-else-if="showPublicChrome && !isStageRoute">
      <PublicHeader />
      <div class="orkod-public">
        <router-view />
      </div>
      <PublicFooter v-if="showPublicFooter" />
    </template>

    <!-- Full-bleed stage (/body): page owns its header (.bx-bar), no PublicHeader -->
    <template v-else-if="showPublicChrome">
      <div class="orkod-public orkod-stage">
        <router-view />
      </div>
    </template>

    <!-- Bare shell (language gate, login, 404) -->
    <template v-else>
      <router-view />
    </template>
  </v-app>
</template>

<script setup lang="ts">
import AppDrawer from '@/components/AppDrawer.vue';
import AppToolbar from '@/components/AppToolbar.vue';
import PublicFooter from '@/components/layout/PublicFooter.vue';
import PublicHeader from '@/components/layout/PublicHeader.vue';
import { useAppStore } from '@/stores/app';
import { useUserStore } from '@/stores/user';
import { computed, onMounted, provide, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useTheme } from 'vuetify';
import { useRoute, useRouter } from 'vue-router';
import { langsEnum } from './enumerators/enums';
import SicknessNatureService from './services/SicknessNatureService';
import Language from './utilities/Language';
import { persistLocale } from './utilities/locale';
import { readStoredTheme, persistTheme, type ThemeName } from './utilities/theme';

const router = useRouter();
const route = useRoute();
const appStore = useAppStore();
const userStore = useUserStore();
const { locale } = useI18n();

/** Which shell wraps the current route. Defaults to the public shell. */
const chrome = computed(() => (route.meta.chrome as string) || 'public');

/** True for the header + footer public pages. */
const showPublicChrome = computed(() => chrome.value === 'public');

/** The public shell renders the shared footer except on routes that manage
   their own footer inside the page scroll (currently /home, where the footer
   must flow after chapter 2 of the scrolling chapters). */
const showPublicFooter = computed(() =>
  showPublicChrome.value && !(route.meta.hidePublicFooter === true)
);

/**
 * The public site is nature-green/light; the legacy admin area keeps the dark
 * theme it was designed against. Pick the Vuetify theme from the route shell so
 * one app can serve both without restaffing the admin UI. The choice is also
 * mirrored onto <html data-theme>, which drives the CSS custom-property blocks
 * in styles/_themes.scss.
 */
const theme = useTheme();
const appTheme = ref<ThemeName>('light');

function applyTheme(name: ThemeName) {
  appTheme.value = name;
  const t = theme as unknown as { change?: (n: string) => void };
  if (typeof t.change === 'function') t.change(name);
  else theme.global.name.value = name;
  document.documentElement.setAttribute('data-theme', name);
  persistTheme(name);
}

// Restore the visitor's theme choice on first render, falling back to light
// for the public shell and dark for the admin shell.
const storedTheme = readStoredTheme();
const initialTheme: ThemeName = storedTheme ?? (chrome.value === 'admin' ? 'dark' : 'light');
applyTheme(initialTheme);

watch(
  chrome,
  (mode) => {
    // Only auto-switch when no explicit theme has been chosen by the visitor.
    if (storedTheme) return;
    applyTheme(mode === 'admin' ? 'dark' : 'light');
  },
  { immediate: false }
);

// Expose theme control to child components (e.g. PublicHeader theme switcher).
provide('themeState', appTheme);
provide('changeTheme', applyTheme);

/**
 * /body sets `meta.stage`, which turns the page into a true full-bleed black
 * stage: the footer is suppressed so no cream or brown sits around the canvas.
 */
const isStageRoute = computed(() => route.meta.stage === true);

function isAdminRoute(): boolean {
  return route.path.startsWith('/admin');
}

// Keep <html> lang/dir in sync with the active locale so RTL and the
// direction-aware typography (Cairo for Arabic, Inter for Latin) apply.
// This is also the single write point for language persistence: every switcher
// already drives the i18n locale, so remembering it here (and mirroring it into
// the store for the admin services) keeps all three in step. `immediate` means a
// restored language is persisted back and pushed to the store on first paint.
watch(
  () => locale.value,
  (l) => {
    const value = l || 'en';
    document.documentElement.lang = value;
    document.documentElement.dir = value === 'ar' ? 'rtl' : 'ltr';
    persistLocale(value);
    if (appStore.locale !== value) {
      appStore.setLocale(value);
    }
  },
  { immediate: true }
);

onMounted(async () => {
  const admin = isAdminRoute();
  if (!userStore.superUser || userStore.superUser.id === -1) {
    if (admin) {
      goToLoginPage();
    }
    appStore.setIsToolBarVisible(false);
  } else {
    appStore.setIsToolBarVisible(admin);
    // Populate sickness natures for the admin UI.
    const activeLang: langsEnum = Language.getActiveLang(appStore.locale);
    await SicknessNatureService.populateSickNatures(activeLang);
  }
});

watch(
  () => route.path,
  (newPath) => {
    const admin = newPath.startsWith('/admin');
    if (userStore.superUser && userStore.superUser.id !== -1) {
      appStore.setIsToolBarVisible(admin);
    }
  }
);

function goToLoginPage() {
  if (route.name === 'login') {
    return;
  }
  router.push('/login').catch((error) => {
    console.log(error);
  });
}
</script>

<style lang="scss">
  :root {
    --bx-chrome-top: 72px;
  }

  @media (max-width: 899px) {
    :root { --bx-chrome-top: 61px; }
  }

  @media (max-width: 599px) {
    :root { --bx-chrome-top: 57px; }
  }

  html {
    overflow: auto;
  }

  #app {
    font-weight: normal;
  }

  .MyContainer {
    min-width: 100%;
    max-width: 100%;
    margin-right: 0;
    margin-left: 0;
    padding-right: 10px;
    padding-left: 10px;
  }

  /* The public site owns its own full-bleed surfaces; make sure the shell
     never introduces the default Vuetify application background on top.
     The minimum height is "what is left under the sticky header", not 100vh —
     with 100vh the shell itself grows taller than the viewport and a strip of
     this light background shows below every full-height page (e.g. /body). */
  .orkod-public {
    background: var(--color-background);
    color: var(--color-text-primary);
    min-height: calc(100svh - var(--bx-chrome-top, 72px));
  }

   /* The full-bleed /body stage paints the whole application deep slate;
      the stage wrapper matches it so any rounding sliver stays in-palette. */
   .orkod-public.orkod-stage {
     background: var(--color-stage-bg);
   }

   .v-application.app-stage {
     background: var(--color-stage-bg);
   }

  .material-icons {
    font-family: "Material Icons";
    font-weight: normal;
    font-style: normal;
    font-size: 24px;
    display: inline-block;
    line-height: 1;
    text-transform: none;
    letter-spacing: normal;
    word-wrap: normal;
    white-space: nowrap;
    direction: ltr;
    -webkit-font-smoothing: antialiased;
    text-rendering: optimizeLegibility;
  }
</style>

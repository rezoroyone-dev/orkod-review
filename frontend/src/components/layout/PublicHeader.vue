<template>
<header
    class="public-header"
    :class="{ scrolled, 'public-header--stage': isStageRoute }"
    :dir="textDirection"
  >
    <span class="ph-aurora" aria-hidden="true"></span>
    <div class="ph-inner">
      <div class="ph-left">
        <router-link to="/home" class="ph-brand" aria-label="Orkod home">
          <img :src="markLogo" alt="Orkod" class="ph-brand-logo" loading="eager" decoding="async" width="34" height="34" />
          <span class="ph-brand-name">
            Orkod<span class="ph-brand-dot">.</span>
          </span>
        </router-link>

        <v-btn to="/start" class="ph-btn-start ph-btn-start--lead" size="small" elevation="0">
          {{ t('Home_Ch1_Label') }}
          <v-icon end size="16">mdi-arrow-right</v-icon>
        </v-btn>
      </div>

      <div class="ph-right">
        <nav class="ph-quick d-none d-md-flex align-center" :aria-label="t('Header_MainNav')">
          <router-link to="/book" class="ph-link">{{ t('Nav_Book') }}</router-link>
        </nav>

        <div class="d-none d-md-flex align-center">
          <v-menu offset-y>
            <template #activator="{ props }">
              <v-btn
                v-bind="props"
                variant="text"
                color="charcoal-muted"
                size="small"
                class="ph-lang-btn pressable"
                :aria-label="t('Language') + ': ' + currentLang"
              >
                <span :class="['fi', 'fi-' + currentFlag]" class="ph-lang-flag" aria-hidden="true" />
                {{ currentLang }}
                <v-icon end size="16">mdi-chevron-down</v-icon>
              </v-btn>
            </template>
            <v-list density="compact" min-width="176">
              <v-list-item v-for="lang in langsList" :key="lang.value" @click="changeLanguage(lang.value)">
                <div class="ph-lang-option">
                  <span :class="['fi', 'fi-' + flagFor(lang.value)]" class="ph-lang-flag" aria-hidden="true" />
                  <span>{{ lang.text }}</span>
                  <v-icon v-if="lang.value === locale" end size="14" class="ph-lang-check">mdi-check</v-icon>
                </div>
              </v-list-item>
            </v-list>
          </v-menu>
        </div>

        <div class="d-none d-md-flex align-center">
          <v-menu offset-y>
            <template #activator="{ props }">
              <v-btn
                v-bind="props"
                variant="text"
                color="charcoal-muted"
                size="small"
                class="ph-theme-btn pressable"
                :aria-label="t('Theme') + ': ' + currentTheme"
              >
                <span class="ph-theme-icon" aria-hidden="true">
                  <v-icon size="16">
                    {{ currentTheme === 'dark' ? 'mdi-weather-night' : currentTheme === 'purple' ? 'mdi-weather-sunset' : 'mdi-weather-sunny' }}
                  </v-icon>
                </span>
                <v-icon end size="16">mdi-chevron-down</v-icon>
              </v-btn>
            </template>
            <v-list density="compact" min-width="176">
              <v-list-item v-for="th in themes" :key="th.value" @click="changeThemeHandler(th.value)">
                <div class="ph-theme-option">
                  <span>{{ th.label }}</span>
                  <v-icon v-if="th.value === currentTheme" end size="14" class="ph-theme-check">mdi-check</v-icon>
                </div>
              </v-list-item>
            </v-list>
          </v-menu>
        </div>

        <div class="ph-actions d-none d-md-flex align-center ga-2 ms-2">
          <v-btn variant="outlined" size="small" to="/donations" class="ph-btn-donate pressable">
            {{ t('Donate') }}
          </v-btn>
          <template v-if="isAuthenticated">
            <v-btn variant="text" size="small" to="/admin/Dashboard" class="ph-btn-account pressable">
              {{ t('Dashboard') }}
            </v-btn>
            <v-btn variant="text" size="small" class="ph-btn-logout pressable" @click="logout">
              {{ t('Logout') }}
            </v-btn>
          </template>
          <v-btn v-else variant="outlined" size="small" to="/login" class="ph-btn-login pressable">
            {{ t('Login') }}
          </v-btn>
        </div>

        <v-app-bar-nav-icon
          class="d-flex d-md-none"
          color="charcoal"
          :aria-label="t('Header_OpenMenu')"
          @click="mobileOpen = true"
        />
      </div>
    </div>
  </header>

  <!-- Mobile navigation -->
  <v-navigation-drawer
      v-model="mobileOpen"
      temporary
      width="320"
      :location="isRtl ? 'left' : 'right'"
      class="ph-mobile-drawer"
    >
      <div class="ph-mobile-header">
        <router-link to="/home" class="ph-brand" @click="mobileOpen = false">
          <img :src="markLogo" alt="Orkod" class="ph-brand-logo" loading="eager" decoding="async" width="34" height="34" />
          <span class="ph-brand-name">Orkod<span class="ph-brand-dot">.</span></span>
        </router-link>
        <v-btn icon :aria-label="t('Header_CloseMenu')" variant="text" @click="mobileOpen = false" class="pressable">
          <v-icon>mdi-close</v-icon>
        </v-btn>
      </div>

      <v-divider />

        <v-list nav density="comfortable">
          <v-list-item
            v-for="(item, i) in mobileNavItems"
            :key="item.path"
            :to="item.path"
            :prepend-icon="item.icon"
            :title="t(item.labelKey)"
            :active="isActive(item)"
            @click="mobileOpen = false"
            class="stagger-in ph-drawer-link"
            :class="{ 'ph-drawer-link--active': isActive(item) }"
            :style="{ '--i': i + 1 }"
          />
        <template v-if="isAuthenticated">
          <v-list-item
            prepend-icon="mdi-view-dashboard-outline"
            :title="t('Dashboard')"
            to="/admin/Dashboard"
            @click="mobileOpen = false"
            class="stagger-in ph-drawer-account"
            :style="{ '--i': mobileNavItems.length + 2 }"
          />
          <v-list-item
            prepend-icon="mdi-logout"
            :title="t('Logout')"
            @click="logout(); mobileOpen = false"
            class="stagger-in ph-drawer-account"
            :style="{ '--i': mobileNavItems.length + 3 }"
          />
        </template>
        <v-list-item
          v-else
          prepend-icon="mdi-login"
          :title="t('Login')"
          to="/login"
          @click="mobileOpen = false"
          class="stagger-in ph-drawer-account"
          :style="{ '--i': mobileNavItems.length + 2 }"
        />
      </v-list>

      <template #append>
        <div class="pa-4 stagger-in" :style="{ '--i': mobileNavItems.length + 4 }">
          <v-btn block color="primary" to="/start" elevation="0" class="ph-drawer-book pressable" @click="mobileOpen = false">
            {{ t('Home_Ch1_Label') }}
          </v-btn>
        </div>

        <!-- Language switcher in mobile drawer -->
        <div class="pa-4 stagger-in" :style="{ '--i': mobileNavItems.length + 5 }">
          <v-divider class="my-4" />
          <v-menu offset-y>
            <template #activator="{ props }">
              <v-btn
                v-bind="props"
                variant="text"
                color="charcoal-muted"
                size="small"
                class="ph-lang-btn pressable w-full"
                :aria-label="t('Language') + ': ' + currentLang"
                block
              >
                <span :class="['fi', 'fi-' + currentFlag]" class="ph-lang-flag" aria-hidden="true" />
                {{ currentLang }}
                <v-icon end size="16">mdi-chevron-down</v-icon>
              </v-btn>
            </template>
            <v-list density="compact" min-width="176">
              <v-list-item v-for="lang in langsList" :key="lang.value" @click="changeLanguage(lang.value)">
                <div class="ph-lang-option">
                  <span :class="['fi', 'fi-' + flagFor(lang.value)]" class="ph-lang-flag" aria-hidden="true" />
                  <span>{{ lang.text }}</span>
                  <v-icon v-if="lang.value === locale" end size="14" class="ph-lang-check">mdi-check</v-icon>
                </div>
              </v-list-item>
            </v-list>
          </v-menu>
        </div>
      </template>
  </v-navigation-drawer>
</template>

<script setup lang="ts">
import { computed, inject, onBeforeUnmount, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';
import { useAppStore } from '@/stores/app';
import { useUserStore } from '@/stores/user';
import Language from '@/utilities/Language';
import { readStoredTheme, persistTheme, type ThemeName } from '@/utilities/theme';

const flagByLang: Record<string, string> = { en: 'gb', fr: 'fr', id: 'id', ar: 'sa' };

const { t, locale } = useI18n();
const appStore = useAppStore();
const userStore = useUserStore();
const route = useRoute();
const router = useRouter();

const mobileOpen = ref(false);
const scrolled = ref(false);

// Theme control — injected from App.vue.
const themeState = inject<ReturnType<typeof import('vue').ref> | null>('themeState', null);
const changeTheme = inject<(name: ThemeName) => void>('changeTheme', null);

const currentTheme = computed<ThemeName>(() => {
  if (themeState?.value) return themeState.value as ThemeName;
  const stored = readStoredTheme();
  return stored ?? 'light';
});

const themes: { value: ThemeName; label: string }[] = [
  { value: 'light', label: t('Theme_Light') },
  { value: 'dark', label: t('Theme_Dark') },
  { value: 'purple', label: t('Theme_Purple') },
];

function changeThemeHandler(theme: ThemeName) {
  if (changeTheme) {
    changeTheme(theme);
  } else {
    // Fallback: write directly to localStorage and DOM.
    localStorage.setItem('orkod.theme', theme);
    document.documentElement.setAttribute('data-theme', theme);
    window.dispatchEvent(new CustomEvent('theme-change', { detail: { theme } }));
  }
}

// Signed-in state drives the header's account cluster (Dashboard + Logout
// instead of Login). The store reads the persisted session, so this survives
// reloads.
const isAuthenticated = computed(() => userStore.isAuthenticated);

function logout() {
  userStore.clearUser();
  router.push('/home').catch(() => {});
}

/**
 * The /body route renders as a true full-bleed stage: a near-black void with the
 * figure floating in it. This header normally sits on a warm ivory page and uses
 * charcoal text plus the brand bronze for links and the logo dot; left alone on a
 * black stage it reads as a white bar with brown accents at the top of the void,
 * which is exactly the "white page with a 3D widget" look the stage is meant to
 * avoid. So on stage routes the header is recoloured into the same
 * black/purple/gold system. Every other route is untouched.
 */
const isStageRoute = computed(() => route.meta.stage === true);

let scrollRaf = 0;
function checkScroll() {
  scrollRaf = 0;
  scrolled.value = window.scrollY > 8;
}
function onWindowScroll() {
  if (!scrollRaf) scrollRaf = window.requestAnimationFrame(checkScroll);
}

onMounted(() => {
  checkScroll();
  window.addEventListener('scroll', onWindowScroll, { passive: true });
});

onBeforeUnmount(() => {
  if (scrollRaf) window.cancelAnimationFrame(scrollRaf);
  window.removeEventListener('scroll', onWindowScroll);
});

const markLogo = computed(() => new URL('@/static/OrkodMark.webp', import.meta.url).href);
const textDirection = computed(() => (locale.value === 'ar' ? 'rtl' : 'ltr'));
const isRtl = computed(() => locale.value === 'ar');

const langsList = computed(() => Language.langs);

const currentLang = computed(() => {
  const lang = langsList.value.find((l) => l.value === locale.value);
  return lang ? lang.text : 'English';
});

const currentFlag = computed(() => flagByLang[locale.value] || 'gb');

function flagFor(value: string): string {
  return flagByLang[value] || 'gb';
}

// One source of truth for the mobile drawer navigation. The desktop bar no
// longer carries these links (the header is deliberately reduced to brand +
// Get started on the left and Book / Donate / Language / account on the right);
// every remaining public surface stays reachable from the drawer and footer.
interface NavItem {
  path: string;
  name: string;
  icon: string;
  labelKey: string;
}

const NAV_ITEMS: NavItem[] = [
  { path: '/home', name: 'Home', icon: 'mdi-home-outline', labelKey: 'Home' },
  { path: '/body', name: 'BodyExplorer', icon: 'mdi-human-male-height', labelKey: 'Nav_BodyExplorer' },
  { path: '/quiz', name: 'Quiz', icon: 'mdi-comment-question', labelKey: 'Nav_Quiz' },
  { path: '/symptoms', name: 'Symptoms', icon: 'mdi-magnify', labelKey: 'Nav_Symptoms' },
  { path: '/conditions', name: 'Conditions', icon: 'mdi-book-search-outline', labelKey: 'Nav_Conditions' },
  { path: '/practitioners', name: 'practitioners', icon: 'mdi-account-heart-outline', labelKey: 'Nav_Experts' },
  { path: '/book', name: 'BookShop', icon: 'mdi-book-open-page-variant', labelKey: 'Nav_Book' },
  { path: '/academy', name: 'Academy', icon: 'mdi-school-outline', labelKey: 'Nav_Academy' },
  { path: '/family', name: 'Family', icon: 'mdi-account-group-outline', labelKey: 'Nav_Family' },
  { path: '/assistant', name: 'Assistant', icon: 'mdi-robot-outline', labelKey: 'Nav_Assistant' },
  { path: '/donations', name: 'Donations', icon: 'mdi-hand-heart-outline', labelKey: 'Nav_Donations' },
  { path: '/contact', name: 'ContactUs', icon: 'mdi-email-outline', labelKey: 'Contact_Us' },
];

const mobileNavItems = computed(() => NAV_ITEMS);

/**
 * Active state has to survive nested routes: on /symptoms/headache or
 * /practitioners/4 an exact route-name match highlighted nothing at all.
 */
function isActive(item: NavItem): boolean {
  if (route.path === item.path) return true;
  // Guard against '/' matching everything.
  if (item.path === '/home') return false;
  return route.path.startsWith(item.path + '/');
}

function changeLanguage(langValue: string) {
  locale.value = langValue;
  appStore.setLocale(langValue);
}
</script>

<style scoped lang="scss">
.public-header {
  position: sticky;
  top: 0;
  z-index: 1000;
  overflow: hidden;
  background: rgba(247, 250, 245, 0.96);
  backdrop-filter: blur(16px);
  border-bottom: 1px solid var(--color-surface-alt);
  transition: background 180ms ease, border-color 180ms ease;
}

.public-header.scrolled {
  background: rgba(247, 250, 245, 0.98);
  border-bottom-color: var(--color-surface-alt);
}

/*
 * â”€â”€ Stage mode (/body) â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
 * The stage page is near-black; keep the header in the same palette but
 * slightly more opaque so the body canvas below stays legible.
 */
.public-header--stage {
  background: rgba(6, 16, 9, 0.96);
  border-bottom-color: rgba(220, 232, 216, 0.18);
}

.public-header--stage.scrolled {
  background: rgba(6, 16, 9, 0.99);
}

/*
 * The stage header sits on the near-black body canvas, so the light-theme
 * text colours (#18251C / #5D7163) would be unreadable there. Flip them to
 * pearl/sage; the filled buttons keep their own colours.
 */
.public-header--stage .ph-brand-name { color: var(--color-surface); }
.public-header--stage .ph-brand-dot { color: var(--color-surface-alt); }
.public-header--stage .ph-link { color: var(--color-surface-alt); }
.public-header--stage .ph-link:hover,
.public-header--stage .ph-link.active { color: var(--color-surface); }
.public-header--stage .ph-link:hover { background: rgba(220, 232, 216, 0.12); }
.public-header--stage .ph-link.active::after { background: var(--color-surface-alt); }
.public-header--stage .ph-lang-btn { color: var(--color-surface-alt) !important; }
.public-header--stage .v-app-bar-nav-icon { color: var(--color-surface-alt) !important; }
.public-header--stage .ph-btn-login {
  color: var(--color-background) !important;
  border-color: rgba(220, 232, 216, 0.45) !important;
}
.public-header--stage .ph-btn-login:hover {
  color: var(--color-surface) !important;
  border-color: var(--color-surface-alt) !important;
  background: rgba(220, 232, 216, 0.10) !important;
}
.public-header--stage .ph-btn-account,
.public-header--stage .ph-btn-logout {
  color: var(--color-surface-alt) !important;
}
.public-header--stage .ph-btn-account:hover,
.public-header--stage .ph-btn-logout:hover {
  color: var(--color-surface) !important;
  background: rgba(220, 232, 216, 0.12) !important;
}

.ph-aurora {
    position: absolute;
    inset: 0;
    z-index: 0;
    pointer-events: none;
    opacity: 0.45;
    background:
      radial-gradient(40% 60% at 18% 20%, rgba(47, 104, 72, 0.20), transparent 60%),
      radial-gradient(35% 50% at 82% 80%, rgba(198, 162, 74, 0.14), transparent 62%);
    filter: blur(44px);
    animation: ph-aurora-drift 28s ease-in-out infinite alternate;
  }

  @keyframes ph-aurora-drift {
    0%   { transform: translate3d(-2%, -1%, 0) scale(1); }
    50%  { transform: translate3d(2%, 1%, 0) scale(1.06); }
    100% { transform: translate3d(-1%, 2%, 0) scale(1.03); }
  }

  @media (prefers-reduced-motion: reduce) {
    .ph-aurora { animation: none; }
  }

  .ph-inner {
    position: relative;
    z-index: 1;
    width: min(100% - 24px, 1280px);
  margin-inline: auto;
  height: 71px; /* 72px total including 1px border-bottom */
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
}

.ph-left {
  display: flex;
  align-items: center;
  gap: 22px;
  min-width: 0;
}

.ph-brand {
  display: flex;
  align-items: center;
  gap: 10px;
  text-decoration: none;
  flex-shrink: 0;
}

.ph-brand-logo {
  height: 40px;
  width: 40px;
  object-fit: contain;
  border-radius: 50%;
background: var(--color-surface);
border: 1px solid var(--color-surface-alt);
  padding: 3px;
  box-sizing: border-box;
}

.ph-brand-name {
  font-family: var(--font-family-display);
  font-weight: 800;
  font-size: 1.05rem;
  letter-spacing: -0.02em;
  color: var(--color-text-primary);
  line-height: 1;
}

.ph-brand-dot { color: var(--color-primary); }

.ph-nav {
  display: flex;
  align-items: center;
  gap: 6px;
  position: relative;
}

.ph-link {
  position: relative;
  font-size: 14px;
  font-weight: 500;
  color: var(--color-text-secondary);
  padding: 12px 14px;
  min-height: 44px;
  border-radius: 8px;
  text-decoration: none;
  transition: color 160ms ease, background 160ms ease;
}

.ph-link:hover {
  color: var(--color-text-primary);
  background: rgba(47, 104, 72, 0.08);
}

.ph-link:focus-visible {
  outline: 2px solid var(--color-primary);
  outline-offset: 2px;
}

.ph-link.active {
  color: var(--color-text-primary);
}

/* Thin 2px green marker under the active nav item */
.ph-link.active::after {
  content: '';
  position: absolute;
  bottom: 2px;
  left: 50%;
  transform: translateX(-50%);
  width: 20px;
  height: 2px;
  border-radius: 1px;
  background: #2F6848;
}

.ph-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.ph-lang-btn {
  text-transform: none;
  font-weight: 500;
  font-size: 13px;
  color: var(--color-text-secondary);
  display: inline-flex;
  align-items: center;
  gap: 7px;
  min-height: 44px;
  padding: 10px 12px;
}

.ph-lang-btn:focus-visible {
  outline: 2px solid var(--color-primary);
  outline-offset: 2px;
  border-radius: 8px;
}

.ph-lang-flag {
  width: 20px;
  height: 14px;
  border-radius: 2px;
  flex-shrink: 0;
}

.ph-lang-option {
  display: flex;
  align-items: center;
  gap: 10px;
  min-height: 20px;
}

.ph-lang-check {
  margin-inline-start: auto;
  color: var(--color-primary);
}

.ph-btn-login {
  text-transform: none;
  font-weight: 600;
  font-size: 14px;
  color: var(--color-text-primary) !important;
  border: 1px solid var(--color-surface-alt) !important;
  border-radius: 10px;
  height: 44px;
  padding-inline: 18px;
  min-width: 44px;
}

.ph-btn-login:hover {
  color: var(--color-primary-darken) !important;
  border-color: var(--color-primary) !important;
  background: rgba(47, 104, 72, 0.06) !important;
}

/*
 * Donate is transactional â†’ gold. Filled (not outlined) so the label is dark
 * on gold: #A98C36 text on the light header only reached 3.07:1, below AA.
 */
.ph-btn-donate {
  text-transform: none;
  letter-spacing: 0;
  font-weight: 600;
  font-size: 14px;
  color: var(--color-gold-text) !important;
  background: var(--color-secondary);
  border: 1px solid var(--color-secondary) !important;
  border-radius: 10px;
  height: 44px;
  padding-inline: 18px;
  min-width: 44px;
}

.ph-btn-donate:hover {
  color: var(--color-gold-text) !important;
  background: var(--color-secondary-dark);
  border-color: var(--color-secondary-dark) !important;
}

/* Book a session â†’ main action green */
.ph-btn-book {
  text-transform: none;
  letter-spacing: 0;
  font-weight: 600;
  font-size: 14px;
  color: var(--color-surface) !important;
  background: var(--color-primary);
  border: 1px solid var(--color-primary);
  border-radius: 10px;
  height: 44px;
  padding-inline: 22px;
  min-width: 44px;
  transition: background 160ms ease, border-color 160ms ease;
}

.ph-btn-book:hover {
  background: var(--color-primary-darken);
  border-color: var(--color-primary-darken);
}

.ph-btn-book:active {
  background: var(--color-forest-deep);
}

/* Get Started â†’ the single primary action in the header */
.ph-btn-start {
  text-transform: none;
  letter-spacing: 0;
  font-weight: 600;
  font-size: 14px;
  color: var(--color-surface) !important;
  background: var(--color-primary);
  border: 1px solid var(--color-primary);
  border-radius: 10px;
  height: 44px;
  padding-inline: 20px;
  min-width: 44px;
  transition: background 160ms ease, border-color 160ms ease;
}

/* In the left cluster it sits right after the brand. */
.ph-btn-start--lead {
  flex-shrink: 0;
}

/* The single desktop nav link that survives in the right cluster. */
.ph-quick {
  margin-inline-end: 4px;
}

.ph-btn-start:hover {
  background: var(--color-primary-darken);
  border-color: var(--color-primary-darken);
}

.ph-btn-start:active {
  background: var(--color-forest-deep);
}

/* Signed-in account actions stay quiet text buttons */
.ph-btn-account,
.ph-btn-logout {
  text-transform: none;
  font-weight: 600;
  font-size: 14px;
  color: var(--color-text-primary) !important;
  height: 44px;
  padding-inline: 12px;
  min-width: 44px;
}

.ph-btn-logout {
  color: var(--color-text-secondary) !important;
}

.ph-btn-account:hover,
.ph-btn-logout:hover {
  color: var(--color-primary-darken) !important;
  background: rgba(47, 104, 72, 0.06) !important;
}

/* Drawer active state */
.ph-drawer-link--active {
  color: var(--color-primary-darken);
}

.ph-drawer-link--active :deep(.v-list-item__overlay) {
  background: rgba(47, 104, 72, 0.12);
  opacity: 1;
}
.ph-mobile-drawer :deep(.v-navigation-drawer__content) {
  display: flex;
  flex-direction: column;
}

.ph-drawer-book {
  text-transform: none;
  letter-spacing: 0;
  font-weight: 600;
  background: var(--color-primary);
  color: var(--color-surface);
  min-height: 48px;
}

.ph-drawer-book:focus-visible {
  outline: 2px solid var(--color-primary);
  outline-offset: 2px;
}

.ph-drawer-account {
  border-top: 1px solid var(--color-surface-alt);
  margin-top: 8px;
  padding-top: 8px;
}

.ph-mobile-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 20px;
}

/* Tablet — align with $breakpoint-md (900px) */
@media (max-width: 899px) {
  .ph-inner {
    height: 60px;
    width: min(100% - 24px, 1280px);
  }

  .ph-link.active::after { display: none; }
  .ph-link.active {
    color: var(--color-primary);
  }
}

/* Mobile — align with $breakpoint-sm (600px) */
@media (max-width: 599px) {
  .ph-inner {
    height: 56px;
    width: min(100% - 16px, 1280px);
    gap: 12px;
  }
  .ph-left { gap: 12px; }
  .ph-brand-logo { height: 30px; width: 30px; }
  .ph-brand-name { font-size: 1rem; }
  .ph-right { gap: 8px; }
  .ph-btn-start--lead {
    height: 36px;
    padding-inline: 12px;
    font-size: 13px;
    flex-shrink: 1;
    min-width: 0;
    overflow-wrap: anywhere;
  }
}

/* Small mobile (320px–389px) */
@media (max-width: 389px) {
  .ph-inner {
    width: min(100% - 16px, 1280px);
  }
  .ph-brand-name { display: none; }
  .ph-btn-start--lead {
    padding-inline: 6px;
    font-size: 11px;
    flex-shrink: 1;
    min-width: 0;
  }
}

/* RTL-specific adjustments */
html[dir="rtl"] .public-header {
  .ph-left { gap: 12px; }
  .ph-right { gap: 8px; }
}

html[dir="rtl"] .ph-lang-check {
  margin-inline-start: 0;
  margin-inline-end: auto;
}

.ph-theme-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.ph-theme-icon {
  width: 20px;
  height: 20px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.ph-theme-option {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 12px;
}

.ph-theme-check {
  margin-inline-start: auto;
}
</style>

<style lang="scss">
/*
 * The header's height, published for the shell that follows it. Full-bleed
 * pages (.bx-page) and the home chapter scroller size themselves as
 * `100svh - var(--bx-chrome-top)`, so header + page always sum to exactly the
 * viewport and no strip of page background can show beneath them.
 * Unscoped on purpose: the variable must reach sibling subtrees.
 * Keep these breakpoints in step with the .ph-inner heights above
 * (71 / 60 / 56 + 1px border).
 */
:root {
  --bx-chrome-top: 72px;
}

@media (max-width: 899px) {
  :root { --bx-chrome-top: 61px; }
}

@media (max-width: 599px) {
  :root { --bx-chrome-top: 57px; }
}
</style>
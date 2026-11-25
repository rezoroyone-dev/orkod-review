<template>
  <footer class="public-footer" :dir="textDirection">
    <span class="pf-aurora" aria-hidden="true"></span>
    <div class="pf-inner">
      <div class="pf-grid">
        <div class="pf-brand-col">
          <div class="pf-brand">
            <img :src="markLogo" alt="Orkod" class="pf-brand-logo" loading="eager" decoding="async" width="34" height="34" />
            <span class="pf-brand-name">Orkod<span class="pf-brand-dot">.</span></span>
          </div>
          <p class="pf-tagline">{{ t('ORKOD_Tagline') }}</p>
        </div>

        <nav class="pf-col" :aria-label="t('Quick_Links')">
          <p class="pf-heading">{{ t('Quick_Links') }}</p>
          <!-- "/" is the language gate, not the home page: pointing "Home" there sent
           visitors back to the language picker instead of the site. -->
      <router-link to="/home" class="pf-link">{{ t('Home') }}</router-link>
          <router-link to="/symptoms" class="pf-link">{{ t('Nav_Symptoms') }}</router-link>
          <router-link to="/conditions" class="pf-link">{{ t('Nav_Conditions') }}</router-link>
          <router-link to="/practitioners" class="pf-link">{{ t('Nav_Experts') }}</router-link>
          <router-link to="/consultations" class="pf-link">{{ t('Nav_Consultations') }}</router-link>
          <router-link to="/academy" class="pf-link">{{ t('Nav_Academy') }}</router-link>
        </nav>

        <nav class="pf-col" :aria-label="t('Treatments')">
          <p class="pf-heading">{{ t('Treatments') }}</p>
          <router-link to="/booking" class="pf-link">{{ t('Remote_Sessions') }}</router-link>
          <router-link to="/assistant" class="pf-link">{{ t('Nav_Assistant') }}</router-link>
          <router-link to="/community" class="pf-link">{{ t('Community_Title') }}</router-link>
          <router-link to="/doctors" class="pf-link">{{ t('Doctors_Title') }}</router-link>
        </nav>

        <div class="pf-col">
          <p class="pf-heading">{{ t('Contact_Us') }}</p>
          <div class="pf-contact"><v-icon size="16" color="#2F6848">mdi-email-outline</v-icon><span>info@orkod.com</span></div>
          <div class="pf-contact"><v-icon size="16" color="#2F6848">mdi-phone-outline</v-icon><span>+212 600 000 000</span></div>
          <div class="pf-contact"><v-icon size="16" color="#2F6848">mdi-map-marker-outline</v-icon><span>Casablanca, Morocco</span></div>
        </div>
      </div>

      <div class="pf-bottom">
        <span>&copy; {{ currentYear }} Orkod. {{ t('All_Rights_Reserved') }}</span>
      </div>
    </div>
  </footer>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';

const { t, locale } = useI18n();
const currentYear = computed(() => new Date().getFullYear());
const textDirection = computed(() => (locale.value === 'ar' ? 'rtl' : 'ltr'));
const markLogo = computed(() => new URL('@/static/OrkodMark.webp', import.meta.url).href);
</script>

<style scoped lang="scss">
.public-footer {
  position: relative;
  overflow: hidden;
  background: var(--color-background);
  border-top: 1px solid var(--color-surface-alt);
}

.pf-aurora {
    position: absolute;
    inset: 0;
    z-index: 0;
    pointer-events: none;
    opacity: 0.35;
    background:
      radial-gradient(50% 80% at 10% 0%, rgba(47, 104, 72, 0.22), transparent 60%),
      radial-gradient(45% 60% at 90% 100%, rgba(198, 162, 74, 0.16), transparent 62%);
    filter: blur(48px);
    animation: pf-aurora-drift 30s ease-in-out infinite alternate;
  }

  @keyframes pf-aurora-drift {
    0%   { transform: translate3d(-2%, 0, 0) scale(1); }
    50%  { transform: translate3d(2%, -1%, 0) scale(1.05); }
    100% { transform: translate3d(-1%, 1%, 0) scale(1.02); }
  }

  @media (prefers-reduced-motion: reduce) {
    .pf-aurora { animation: none; }
  }

  .pf-inner {
    position: relative;
    z-index: 1;
    width: min(100% - 20px, 1280px);
  margin-inline: auto;
  padding-block: 36px 28px;
}

.pf-grid {
  display: grid;
  grid-template-columns: 1.2fr 1fr 1fr 1fr;
  gap: 32px;
  padding-bottom: 28px;
}

.pf-brand {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 12px;
  min-width: 0;
}

.pf-brand-logo {
  height: 34px;
  width: 34px;
  object-fit: contain;
  border-radius: 50%;
background: var(--color-surface);
border: 1px solid var(--color-surface-alt);
  padding: 2px;
  box-sizing: border-box;
}

.pf-brand-name {
  font-family: var(--font-family-display);
  font-weight: 800;
  font-size: 1.1rem;
  letter-spacing: -0.02em;
  color: var(--color-text-primary);
  line-height: 1;
  overflow-wrap: anywhere;
  word-wrap: break-word;
  min-width: 0;
}

.pf-brand-dot {
  color: var(--color-primary);
}

.pf-tagline {
  font-size: 13px;
  line-height: 1.6;
  color: var(--color-text-secondary);
  max-width: 280px;
  margin: 0 0 16px;
  overflow-wrap: anywhere;
  word-wrap: break-word;
  min-width: 0;
}

.pf-col {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
}

.pf-heading {
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--color-text-secondary);
  margin: 0 0 6px;
}

.pf-link {
  color: var(--color-text-secondary);
  text-decoration: none;
  font-size: 13px;
  line-height: 1.5;
  transition: color 160ms ease;
  width: fit-content;
  display: inline-flex;
  align-items: center;
  min-height: 26px;
  padding: 2px 0;
  overflow-wrap: anywhere;
  word-wrap: break-word;
  min-width: 0;
}

.pf-link:hover {
  color: var(--color-primary);
}

@media (pointer: coarse) {
  .pf-link {
    min-height: 44px;
    padding: 6px 0;
  }
}

.pf-contact {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--color-text-primary);
  font-size: 12px;
  overflow-wrap: anywhere;
  word-wrap: break-word;
  min-width: 0;
}

.pf-contact span {
  overflow-wrap: anywhere;
  word-wrap: break-word;
  min-width: 0;
}

.pf-bottom {
  border-top: 1px solid var(--color-surface-alt);
  padding-block: 16px;
  text-align: center;
  font-size: 12px;
  color: var(--color-text-secondary);
}

@media (max-width: 899px) {
  .pf-grid { grid-template-columns: 1fr 1fr; gap: 28px; }
}

@media (max-width: 599px) {
  .pf-inner { width: min(100% - 16px, 1280px); padding-block: 28px 20px; }
  .pf-grid { grid-template-columns: 1fr; gap: 24px; }
}
</style>
<template>
  <main class="nf-page">
    <PageHero
      title="Page_Not_Found"
      subtitle="Page_Not_Found_Description"
      back-to="/home"
      back-label="Go_Home"
    />

    <section class="nf-section">
      <div class="nf-inner">
        <div class="nf-card">
          <div class="nf-visual" aria-hidden="true">
            <v-icon size="120" class="nf-icon">mdi-alert-circle-outline</v-icon>
          </div>
          <div class="nf-actions">
            <router-link to="/home" class="nf-btn nf-btn--primary">{{ t('Go_Home') }} <span class="nf-arrow">&rsaquo;</span></router-link>
            <router-link to="/body" class="nf-btn nf-btn--ghost">{{ t('Nav_BodyExplorer') }} <span class="nf-arrow">&rsaquo;</span></router-link>
          </div>
        </div>
      </div>
    </section>
  </main>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n';
import PageHero from '@/components/layout/PageHero.vue';

const { t } = useI18n();
</script>

<style scoped lang="scss">
.nf-page {
  background: var(--color-background);
  color: var(--color-text-primary);
}

.nf-section {
  padding-block: clamp(64px, 9vw, 112px);
}

.nf-inner {
  width: min(100% - 48px, 1180px);
  margin-inline: auto;
}

.nf-card {
  background: var(--color-surface);
  border: 1px solid color-mix(in srgb, var(--color-primary-darken) 10%, transparent);
  border-radius: 20px;
  padding: 48px;
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  gap: 24px;
}

.nf-visual {
  width: 120px;
  height: 120px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(47, 104, 72, 0.08);
  border: 1px solid color-mix(in srgb, var(--color-primary-darken) 15%, transparent);
}

.nf-icon {
  color: var(--color-primary);
}

.nf-actions {
  display: flex;
  gap: 14px;
  flex-wrap: wrap;
  justify-content: center;
}

.nf-btn {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  height: 48px;
  padding-inline: 28px;
  border-radius: 12px;
  font-family: inherit;
  font-size: 15px;
  font-weight: 600;
  text-decoration: none;
  transition: all 160ms ease;
  white-space: nowrap;
}

.nf-btn--primary {
  background: #2F6848;
  color: #FFFFFF;
  border: 1px solid #2F6848;
}

.nf-btn--primary:hover {
  background: #214B35;
  border-color: #214B35;
}

.nf-btn--ghost {
  background: rgba(247, 250, 245, 0.06);
  color: #F7FAF5;
  border: 1px solid rgba(220, 232, 216, 0.42);
}

.nf-btn--ghost:hover {
  background: rgba(220, 232, 216, 0.12);
  border-color: rgba(220, 232, 216, 0.7);
}

.nf-arrow {
  font-size: 16px;
  font-weight: 700;
  line-height: 1;
  transition: transform 160ms ease;
}

.nf-btn:hover .nf-arrow {
  transform: translateX(3px);
}

html[dir='rtl'] .nf-btn:hover .nf-arrow {
  transform: translateX(-3px);
}

@media (max-width: 599px) {
  .nf-card {
    padding: 32px 24px;
  }

  .nf-actions {
    flex-direction: column;
    align-items: stretch;
  }

  .nf-btn {
    width: 100%;
    justify-content: center;
  }
}
</style>

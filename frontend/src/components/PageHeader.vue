<template>
  <div class="app--page-header">
    <div class="page-header-inner">
      <div class="page-header-left">
        <h2 class="page-header-title">{{ title }}</h2>
      </div>
      <nav class="page-header-breadcrumbs" aria-label="Breadcrumb">
        <a href="/" class="ph-bc-home" aria-label="Home">
          <span class="material-symbols-outlined">home</span>
        </a>
        <span class="ph-bc-sep">/</span>
        <span v-for="(item, key) in breadcrumbs" :key="key" class="ph-bc-item">
          {{ item }}
          <span v-if="key < breadcrumbs.length - 1" class="ph-bc-sep">/</span>
        </span>
      </nav>
      <div class="page-header-right">
        <button class="ph-refresh-btn" type="button" aria-label="Refresh">
          <span class="material-symbols-outlined">refresh</span>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue';
import { useRoute } from 'vue-router';
import menu from '@/api/menu';

const route = useRoute();
const title = ref('');

const breadcrumbs = computed(() => {
  let breadcrumbs = [];
  menu.forEach(item => {
    if (item.items) {
      let child = item.items.find(i => {
        return i.component === route.name;
      });
      if (child) {
        breadcrumbs.push(item.title);
        breadcrumbs.push(child.title);
      }
    } else {
      if (item.name === route.name) {
        breadcrumbs.push(item.title);
      }
    }
  });
  return breadcrumbs;
});
</script>

<style scoped>
.app--page-header {
  padding: var(--spacing-md) var(--spacing-lg);
  border-bottom: 1px solid var(--color-border);
  background: var(--color-surface-raised);
}

.page-header-inner {
  display: flex;
  align-items: center;
  gap: var(--spacing-md);
  max-width: var(--container-max-width);
  margin: 0 auto;
}

.page-header-title {
  font-size: var(--font-size-xl);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
  margin: 0;
  letter-spacing: -0.01em;
}

.page-header-breadcrumbs {
  display: flex;
  align-items: center;
  gap: var(--spacing-xs);
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
}

.ph-bc-home {
  display: inline-flex;
  align-items: center;
  color: var(--color-text-muted);
  text-decoration: none;
}

.ph-bc-home:hover {
  color: var(--color-turquoise);
}

.ph-bc-sep {
  color: var(--color-border);
  margin: 0 var(--spacing-2xs);
}

.ph-bc-item {
  color: var(--color-text-muted);
}

.page-header-right {
  margin-inline-start: auto;
}

.ph-refresh-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  border: none;
  border-radius: var(--radius-md);
  background: transparent;
  color: var(--color-text-muted);
  cursor: pointer;
  transition: background var(--transition-fast), color var(--transition-fast);
}

.ph-refresh-btn:hover {
  background: var(--color-surface-alt);
  color: var(--color-turquoise);
}

@media (max-width: 639px) {
  .page-header-inner {
    flex-wrap: wrap;
  }

  .page-header-breadcrumbs {
    display: none;
  }
}
</style>

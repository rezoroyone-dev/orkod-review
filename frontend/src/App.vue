<template>
  <v-app>
    <AppToolbar v-if="appStore.isToolBarVisible" />
    <AppDrawer v-if="appStore.isToolBarVisible" />
    <v-main>
      <v-container fluid class="MyContainer">
        <router-view />
      </v-container>
    </v-main>
    <Footer />
  </v-app>
</template>

<script setup lang="ts">
import AppDrawer from '@/components/AppDrawer.vue';
import AppToolbar from '@/components/AppToolbar.vue';
import { useAppStore } from '@/stores/app';
import { useUserStore } from '@/stores/user';
import Footer from '@/views/Footer.vue';
import { onMounted, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { langsEnum } from './enumerators/enums';
import SicknessNatureService from './services/SicknessNatureService';
import Language from './utilities/Language';

const router = useRouter();
const route = useRoute();
const appStore = useAppStore();
const userStore = useUserStore();

function isPublicRoute():boolean {
  return route.path === '/' || route.path === '/login' || route.path === '/booking' || route.path === '/contact';
}

onMounted(async () => {
  const isAdminRoute = route.path.startsWith('/admin');
  if (!userStore.superUser || userStore.superUser.id === -1) {
    if (isAdminRoute) {
      goToLoginPage();
    }
    // Show toolbar on public routes even if not logged in
    appStore.setIsToolBarVisible(isPublicRoute());
  } else {
    // If logged in, show toolbar on admin routes OR public landing pages
    appStore.setIsToolBarVisible(isAdminRoute || isPublicRoute());
    
    // Populate sickness natures
    const activeLang: langsEnum = Language.getActiveLang(appStore.locale);
    await SicknessNatureService.populateSickNatures(activeLang);
  }
});

// Watch route changes to toggle toolbar
watch(() => route.path, (newPath) => {
  const isAdminRoute = newPath.startsWith('/admin');
  
  if (userStore.superUser && userStore.superUser.id !== -1) {
    appStore.setIsToolBarVisible(isAdminRoute || isPublicRoute());
  } else {
    appStore.setIsToolBarVisible(isPublicRoute());
  }
});

// Note: Global error handling is centralized in main.ts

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
  html {
    overflow: auto;
  }

  #app{
      font-family: Helvetica, Arial, sans-serif;
      font-weight: bold;
  }

  .MyContainer {
    min-width: 100%;
    max-width: 100%;
    margin-right: 0;
    margin-left: 0;
    padding-right: 10px;
    padding-left: 10px;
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

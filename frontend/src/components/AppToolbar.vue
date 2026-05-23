<template>
  <div class="d-print-none">
    <v-app-bar color="primary" elevation="4">
      <img :src="logo" height="36" alt="Logo" />
      <div class="ml-0 pl-3">
        <v-btn variant="text" to="/" class="text-h6 font-weight-bold" color="white" :ripple="false" style="min-width: fit-content; padding: 0 8px;">
          <strong class="hidden-sm-and-down">Orkod Center</strong>
        </v-btn>
      </div>
      <v-spacer />

      <!-- ── Authenticated user controls ── -->
      <template v-if="isLoggedIn">
        <v-app-bar-nav-icon @click.stop="handleDrawerToggle" />
        <v-spacer />
        <QuickSearch />
        <v-spacer />
        <v-btn icon @click="handleFullScreen()">
          <v-icon>mdi-fullscreen</v-icon>
        </v-btn>
        <v-spacer />
        <v-menu>
          <template v-slot:activator="{ props }">
            <v-btn icon v-bind="props">
              <v-badge color="red" :content="notificationsNumber">
                <v-icon>mdi-bell</v-icon>
              </v-badge>
            </v-btn>
          </template>
          <notification-list></notification-list>
        </v-menu>
        <v-spacer />
        <v-menu>
          <template v-slot:activator="{ props }">
            <v-btn icon v-bind="props">
              <v-avatar size="40" :color="avatarColor" class="elevation-2">
                <span v-if="!hasPhoto" class="text-subtitle-2 font-weight-bold text-white">{{ userInitials }}</span>
                <img v-else :src="profileAvatar" alt="User" style="object-fit: cover; width: 100%; height: 100%;" />
              </v-avatar>
            </v-btn>
          </template>
          <v-list min-width="180">
            <!-- User name header -->
            <v-list-item class="pb-1">
              <v-list-item-title class="font-weight-bold text-body-2">{{ displayName }}</v-list-item-title>
              <v-list-item-subtitle class="text-caption">{{ userRoleName }}</v-list-item-subtitle>
            </v-list-item>
            <v-divider />
            <v-list-item v-for="(item, index) in items" :key="index" @click="item.click">
              <template v-slot:prepend>
                <v-icon>{{ item.icon }}</v-icon>
              </template>
              <v-list-item-title>{{ item.title }}</v-list-item-title>
            </v-list-item>
          </v-list>
        </v-menu>
      </template>

      <!-- ── Public (unauthenticated) controls ── -->
      <template v-else>
        <!-- Desktop nav links -->
        <div class="d-none d-sm-flex align-center">
          <v-btn variant="text" color="white" to="/" class="mr-1">{{ t('Home') }}</v-btn>
          <v-btn variant="text" color="white" to="/booking" class="mr-1">{{ t('Book_a_Session') }}</v-btn>
          <v-btn variant="text" color="white" to="/contact" class="mr-3">{{ t('Contact_Us') }}</v-btn>
          <v-btn color="white" variant="outlined" to="/login">{{ t('Login') }}</v-btn>
        </div>

        <!-- Mobile hamburger for public nav -->
        <v-app-bar-nav-icon
          class="d-flex d-sm-none"
          color="white"
          @click="publicMobileDrawer = true"
        />
      </template>

      <v-spacer />
    </v-app-bar>

    <!-- ── Mobile public navigation drawer ── -->
    <v-navigation-drawer
      v-model="publicMobileDrawer"
      location="right"
      temporary
      width="240"
    >
      <v-list-item
        prepend-icon="mdi-spa"
        title="Orkod Center"
        subtitle="Pranic Healing"
        class="py-4"
      />
      <v-divider />
      <v-list nav density="compact">
        <v-list-item prepend-icon="mdi-home" :title="t('Home')" to="/" @click="publicMobileDrawer = false" />
        <v-list-item prepend-icon="mdi-calendar-check" :title="t('Book_a_Session')" to="/booking" @click="publicMobileDrawer = false" />
        <v-list-item prepend-icon="mdi-email-outline" :title="t('Contact_Us')" to="/contact" @click="publicMobileDrawer = false" />
        <v-divider class="my-2" />
        <v-list-item prepend-icon="mdi-login" :title="t('Login')" to="/login" @click="publicMobileDrawer = false" />
      </v-list>
    </v-navigation-drawer>

    <!-- ── Theme settings drawer ── -->
    <v-navigation-drawer class="setting-drawer" temporary location="right" v-model="rightDrawer" hide-overlay>
      <ThemeSettings />
    </v-navigation-drawer>

    <MessageBoxDialog :msgBox="msgBox" :close="closeMsgBox" />
  </div>
</template>

<script setup lang="ts">
import ThemeSettings from '@/components/ThemeSettings.vue';
import NotificationList from '@/components/widgets/list/NotificationList.vue';
import { useLicense } from '@/composables/useLicense';
import { useMessageBox } from '@/composables/useMessageBox';
import MessageBoxDialog from "@/dialogs/MessageBoxDialog.vue";
import QuickSearch from '@/dialogs/QuickSearch.vue';
import Schedule from '@/interfaces/Schedule';
import NotificationService from '@/services/NotificationService';
import { useAppStore } from '@/stores/app';
import { useUserStore } from '@/stores/user';
import BrowserFullScreen from "@/utilities/BrowserFullScreen";
import { logout } from '@/utilities/MyUtilities';
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';

const router = useRouter();
const appStore = useAppStore();
const userStore = useUserStore();
const { t } = useI18n();
const { msgBox, closeMsgBox } = useMessageBox();
const { checkLicenseStatus, getLicenseSummary } = useLicense();

const rightDrawer = ref(false);
const publicMobileDrawer = ref(false);
const timer = ref(0);
const notificationsList = ref<Schedule[]>([]);

const items = ref([
  {
    icon: 'mdi-account-circle',
    translationKey: 'Profile',
    title: '',
    click: () => goToProfile(),
  },
  {
    icon: 'mdi-logout',
    translationKey: 'Logout',
    title: '',
    click: () => logoutUser(),
  },
]);

// ── Computed ──────────────────────────────────────────────────────────────────

const superUser = computed(() => userStore.superUser);

const isLoggedIn = computed(() =>
  superUser.value !== undefined &&
  superUser.value.id !== undefined &&
  superUser.value.id !== -1
);

const displayName = computed(() => {
  const u = superUser.value;
  if (!u) return '';
  // Use Person object for name (from backend relationship)
  const first = u.person?.firstName || '';
  const last = u.person?.lastName || '';
  return (first + ' ' + last).trim() || u.userName || '';
});

const userInitials = computed(() => {
  const u = superUser.value;
  if (!u) return '?';
  // Use Person object for name (from backend relationship)
  const first = (u.person?.firstName || u.userName || '?')[0].toUpperCase();
  const last = u.person?.lastName ? u.person.lastName[0].toUpperCase() : '';
  return first + last;
});

const userRoleName = computed(() => {
  const u = superUser.value;
  if (!u) return '';
  if (u.role?.name) return u.role.name;
  if (u.roles && u.roles.length > 0) return u.roles[0].name;
  return '';
});

// Generate a consistent color from the username
const avatarColor = computed(() => {
  const colors = ['indigo', 'teal', 'purple', 'blue', 'green', 'orange', 'deep-purple'];
  const name = superUser.value?.userName || '';
  const idx = name.split('').reduce((acc, c) => acc + c.charCodeAt(0), 0) % colors.length;
  return colors[idx];
});

const hasPhoto = computed(() => false); // extend later when photo upload is supported

const profileAvatar = computed(() =>
  new URL('@/static/avatar/man.jpg', import.meta.url).href
);

const logo = computed(() =>
  new URL('@/static/PranicHealingLogo.png', import.meta.url).href
);

const notificationsNumber = computed((): number => {
  const notList: Schedule[] = appStore.getNotificationList;
  return notList ? notList.length : 0;
});

// ── Methods ───────────────────────────────────────────────────────────────────

const goToProfile = () => {
  if (router.currentRoute.value.path === '/admin/Profile') return;
  router.push('/admin/Profile').catch(console.log);
};

const logoutUser = () => {
  if (document.fullscreenElement) document.exitFullscreen();
  logout(router);
  router.push('/');
};

const handleDrawerToggle = () => {
  appStore.setAPP_DRAWER_TOGGLED();
};

const handleFullScreen = () => {
  BrowserFullScreen.toggleFullScreen(document);
};

const translateContents = () => {
  items.value.forEach((item) => {
    item.title = t(item.translationKey);
  });
};

// ── Lifecycle ─────────────────────────────────────────────────────────────────

onMounted(async () => {
  if (userStore.superUser?.id) {
    await NotificationService.updateNotificationsList(appStore);
    await checkLicenseStatus(userStore.superUser);
    getLicenseSummary();
  }
  translateContents();
});

onBeforeUnmount(() => {
  clearInterval(timer.value);
});

watch(() => appStore.locale, (newLocale, oldLocale) => {
  if (!newLocale || newLocale === oldLocale) return;
  translateContents();
});

watch(superUser, async (newUser) => {
  if (newUser?.id) {
    await NotificationService.updateNotificationsList(appStore);
    await checkLicenseStatus(newUser);
    getLicenseSummary();
  }
});

watch(() => appStore.getNotificationList, (notList) => {
  if (notList?.length > 0) notificationsList.value = notList;
});
</script>

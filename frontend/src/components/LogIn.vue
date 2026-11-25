<template>
  <div class="login-page">
    <!-- Background image fills the whole viewport -->
    <v-img :src="LoginBackgroundSrc" cover class="login-bg-image" />

    <!-- Centered overlay card -->
    <div class="login-overlay d-flex align-center justify-center">
      <v-card class="login-card elevation-16 rounded-xl" width="420">
        <!-- Logo / brand header -->
        <div class="login-card-header d-flex flex-column align-center pt-8 pb-4 px-6">
          <v-avatar color="white" size="64" class="mb-3 elevation-2 login-logo">
            <v-img :src="markLogo" contain />
          </v-avatar>
          <h1 class="text-h5 font-weight-bold text-white">{{ t('Authenticate') }}</h1>
          <p class="text-caption text-white opacity-80 mt-1">{{ t('Login_Brand_Sub') }}</p>
        </div>

        <v-card-text class="px-6 pt-4 pb-2">
          <!-- Public-route gate: explain why sign-in is required and, since
               there is no public registration flow, be honest about it. -->
          <v-alert
            v-if="gatedPublicRoute"
            type="info"
            variant="tonal"
            density="comfortable"
            class="mb-4 login-gate-note"
          >
            <p class="login-gate-note__lead mb-1">{{ t('Login_Gate_Notice') }}</p>
            <p class="login-gate-note__sub mb-0">{{ t('Login_No_Public_Account') }}</p>
          </v-alert>

          <v-form ref="form">
            <!-- Language selector -->
            <v-select
              :items="langs"
              v-model="locale"
              item-title="text"
              item-value="value"
              prepend-inner-icon="mdi-web"
              :label="t('Language')"
              variant="outlined"
              density="compact"
              hide-details
              class="mb-4"
            />

            <div v-if="mode === 'email'">
              <p class="text-body-2 text-medium-emphasis mb-3">{{ t('Login_Email_First_Desc') }}</p>
              <v-text-field
                prepend-inner-icon="mdi-email-outline"
                :label="t('Email')"
                type="email"
                v-model="email"
                required
                variant="outlined"
                density="comfortable"
                :rules="[v => !!v || t('Field_Required')]"
                @keyup.enter="formSubmit()"
                class="mb-3"
              />
            </div>

            <div v-if="mode === 'register'">
              <p class="text-body-2 text-medium-emphasis mb-3">{{ t('Login_Create_Account_Desc') }}</p>
              <v-text-field
                prepend-inner-icon="mdi-email-outline"
                :label="t('Email')"
                type="email"
                v-model="email"
                required
                variant="outlined"
                density="comfortable"
                disabled
                class="mb-3"
              />
              <v-text-field
                prepend-inner-icon="mdi-account-outline"
                :label="t('First_Name')"
                type="text"
                v-model="firstName"
                required
                variant="outlined"
                density="comfortable"
                :rules="[v => !!v || t('Field_Required')]"
                class="mb-3"
              />
              <v-text-field
                prepend-inner-icon="mdi-account-outline"
                :label="t('Last_Name')"
                type="text"
                v-model="lastName"
                required
                variant="outlined"
                density="comfortable"
                :rules="[v => !!v || t('Field_Required')]"
                class="mb-3"
              />
              <v-text-field
                prepend-inner-icon="mdi-phone-outline"
                :label="t('Phone')"
                type="tel"
                v-model="phone"
                variant="outlined"
                density="comfortable"
                class="mb-3"
              />
              <v-text-field
                prepend-inner-icon="mdi-lock-outline"
                :append-inner-icon="showPassword ? 'mdi-eye' : 'mdi-eye-off'"
                :type="showPassword ? 'text' : 'password'"
                :label="t('Password')"
                v-model="password"
                required
                variant="outlined"
                density="comfortable"
                @click:append-inner="showPassword = !showPassword"
                :rules="[v => !!v || t('Field_Required')]"
                @keyup.enter="formSubmit()"
                class="mb-3"
              />
            </div>

            <div v-if="mode === 'login'">
              <p class="text-body-2 text-medium-emphasis mb-3">{{ t('Login_Password_Desc') }}</p>
              <v-text-field
                prepend-inner-icon="mdi-email-outline"
                :label="t('Email')"
                type="email"
                v-model="email"
                required
                variant="outlined"
                density="comfortable"
                disabled
                class="mb-3"
              />
              <v-text-field
                prepend-inner-icon="mdi-lock-outline"
                :append-inner-icon="showPassword ? 'mdi-eye' : 'mdi-eye-off'"
                :type="showPassword ? 'text' : 'password'"
                :label="t('Password')"
                v-model="password"
                required
                variant="outlined"
                density="comfortable"
                @click:append-inner="showPassword = !showPassword"
                :rules="[v => !!v || t('Field_Required')]"
                @keyup.enter="formSubmit()"
                class="mb-3"
              />
            </div>

            <!-- Staff login (legacy) -->
            <div v-if="mode === 'staff'">
              <v-text-field
                prepend-inner-icon="mdi-account-circle"
                :label="t('userName')"
                type="text"
                v-model="username"
                required
                variant="outlined"
                density="comfortable"
                :rules="[v => !!v || t('Field_Required')]"
                @keyup.enter="formSubmit()"
                class="mb-3"
              />
              <v-text-field
                prepend-inner-icon="mdi-lock"
                :append-inner-icon="showPassword ? 'mdi-eye' : 'mdi-eye-off'"
                :type="showPassword ? 'text' : 'password'"
                :label="t('Password')"
                v-model="password"
                required
                variant="outlined"
                density="comfortable"
                @click:append-inner="showPassword = !showPassword"
                :rules="[v => !!v || t('Field_Required')]"
                @keyup.enter="formSubmit()"
                class="mb-3"
              />
            </div>

            <!-- Error alert -->
            <v-alert
              v-if="errored"
              type="error"
              variant="tonal"
              density="compact"
              class="mb-3"
            >
              {{ errorMSG }}
            </v-alert>
          </v-form>
        </v-card-text>

        <v-card-actions class="px-6 pb-6 pt-0 d-flex flex-column ga-2">
          <v-btn
            id="loginBtn"
            color="primary"
            variant="elevated"
            size="large"
            block
            rounded="lg"
            :loading="mode === 'email' ? checkingEmail : loggingIn"
            @click="formSubmit"
          >
            <v-icon start>mdi-arrow-right</v-icon>
            {{ mode === 'email' ? t('Continue') : mode === 'register' ? t('Create_Account') : t('Login') }}
          </v-btn>
          <v-btn
            v-if="mode !== 'email'"
            variant="text"
            size="small"
            block
            @click="goToEmail"
          >
            {{ t('Back') }}
          </v-btn>
          <v-btn
            v-if="mode === 'email' && !gatedPublicRoute"
            variant="text"
            size="small"
            block
            @click="mode = 'staff'"
          >
            {{ t('Login_Staff') }}
          </v-btn>
        </v-card-actions>

        <div v-if="gatedPublicRoute" class="login-gate-back px-6 pb-6 text-center">
          <router-link to="/home" class="login-gate-back__link">
            {{ t('Login_Gate_Back') }}
          </router-link>
        </div>
      </v-card>
    </div>

    <!-- 2FA Verification Dialog -->
    <v-dialog v-model="show2FADialog" max-width="400px" persistent>
      <v-card>
        <v-card-title>{{ t('Two_Factor_Auth') }}</v-card-title>
        <v-card-text>
          <p class="mb-4">{{ t('Enter_2FA_Code') }}</p>
          <v-text-field
            :label="t('Verification_Code')"
            v-model="totpCode"
            prepend-icon="mdi-two-factor-authentication"
            variant="outlined"
            type="password"
            inputmode="numeric"
            pattern="[0-9]*"
            @keyup.enter="verify2FA()"
          ></v-text-field>
          <v-alert
            v-if="totpError"
            type="error"
            variant="tonal"
            density="compact"
            class="mb-3"
          >
            {{ totpErrorMessage }}
          </v-alert>
        </v-card-text>
        <v-card-actions>
          <v-spacer></v-spacer>
          <v-btn variant="text" @click="clear2FAError()">{{ t('Clear') }}</v-btn>
          <v-btn variant="text" @click="cancel2FA()">{{ t('Cancel') }}</v-btn>
          <v-btn color="primary" @click="verify2FA()" :loading="verifying2FA">{{ t('Verify') }}</v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>

    <MessageBoxDialog :msgBox="msgBox" :close="closeMsgBox" />
  </div>
</template>

<script setup lang="ts">
import { useMessageBox } from '@/composables/useMessageBox';
import MessageBoxDialog from "@/dialogs/MessageBoxDialog.vue";
import SuperUser from '@/interfaces/SuperUser';
import SuperUserService from '@/services/SuperUserService';
import { useAppStore } from '@/stores/app';
import { useSuperUserStore } from '@/stores/superUser';
import { useUserStore } from '@/stores/user';
import Language from "@/utilities/Language";
import { computed, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';
import { langsEnum } from '../enumerators/enums';
import SicknessNatureService from '../services/SicknessNatureService';
import PatientPortalService from '@/services/PatientPortalService';
import type { VForm } from 'vuetify/components';

const { t, locale } = useI18n();
const router = useRouter();
const route = useRoute();
const appStore = useAppStore();
const userStore = useUserStore();
const superUserStore = useSuperUserStore();
const { msgBox, showMsgBox, closeMsgBox } = useMessageBox();

const form = ref<VForm | null>(null);
const mode = ref<'email' | 'login' | 'register' | 'staff'>('email');
const email = ref('');
const password = ref('');
const firstName = ref('');
const lastName = ref('');
const phone = ref('');
const showPassword = ref(false);
const errored = ref(false);
const loggingIn = ref(false);
const checkingEmail = ref(false);
const errorMSG = ref('');
const emailExists = ref(false);
const langs = Language.langs;

// Legacy staff login
const username = ref('');

// 2FA state
const show2FADialog = ref(false);
const totpCode = ref('');
const totpError = ref(false);
const totpErrorMessage = ref('');
const verifying2FA = ref(false);
const userId = ref(0);

const LoginBackgroundSrc = computed(() => '/images/nature/login-backdrop.jpg');
const markLogo = computed(() => new URL('@/static/OrkodMark.webp', import.meta.url).href);

// Public routes (questionnaire, booking) that require a signed-in account hand
// the login page a `redirect` query so the visitor returns to where they were
// headed once authenticated. Only same-origin absolute paths are honoured.
const redirectTarget = computed(() => {
  const raw = route.query.redirect;
  const value = Array.isArray(raw) ? raw[0] : raw;
  if (typeof value !== 'string') return null;
  if (!value.startsWith('/') || value.startsWith('//')) return null;
  return value;
});
const gatedPublicRoute = computed(() => !!redirectTarget.value);

function goAfterLogin() {
  const dest = redirectTarget.value ?? '/admin/Dashboard';
  router.push(dest).catch(console.log);
}

async function checkEmail() {
  errored.value = false;
  const validationResult = await form.value?.validate();
  if (validationResult && !validationResult.valid) {
    errored.value = true;
    errorMSG.value = t('Field_Required');
    return;
  }

  checkingEmail.value = true;
  try {
    const res = await PatientPortalService.checkEmail(email.value.trim());
    emailExists.value = res.exists;
    if (res.exists) {
      mode.value = 'login';
    } else {
      mode.value = 'register';
    }
  } catch {
    errored.value = true;
    errorMSG.value = t('Login_Error_Generic');
  } finally {
    checkingEmail.value = false;
  }
}

function goToEmail() {
  mode.value = 'email';
  errored.value = false;
  password.value = '';
  firstName.value = '';
  lastName.value = '';
  phone.value = '';
}

async function registerPatient() {
  errored.value = false;
  const validationResult = await form.value?.validate();
  if (validationResult && !validationResult.valid) {
    errored.value = true;
    errorMSG.value = t('Field_Required');
    return;
  }

  loggingIn.value = true;
  try {
    await PatientPortalService.register({
      email: email.value.trim(),
      password: password.value,
      firstName: firstName.value.trim(),
      lastName: lastName.value.trim(),
      phone: phone.value.trim() || undefined,
    });
    errored.value = false;
    emailExists.value = true;
    mode.value = 'login';
    errorMSG.value = '';
  } catch (error: unknown) {
    const data = (error as { response?: { data?: { error?: string } } })?.response?.data;
    errored.value = true;
    errorMSG.value = data?.error || t('Login_Error_Generic');
  } finally {
    loggingIn.value = false;
  }
}

async function loginPatient() {
  errored.value = false;
  const validationResult = await form.value?.validate();
  if (validationResult && !validationResult.valid) {
    errored.value = true;
    errorMSG.value = t('Field_Required');
    return;
  }

  loggingIn.value = true;
  try {
    const res = await PatientPortalService.login(email.value.trim(), password.value);
    if (res.token && res.patient) {
      // Store patient session
      localStorage.setItem('patient_token', res.token);
      localStorage.setItem('patient', JSON.stringify(res.patient));
      router.push(redirectTarget.value ?? '/').catch(console.log);
      return;
    }
    errored.value = true;
    errorMSG.value = t('Incorrect_UserName_Password');
  } catch (error: unknown) {
    const data = (error as { response?: { data?: { error?: string } } })?.response?.data;
    errored.value = true;
    errorMSG.value = data?.error || t('Incorrect_UserName_Password');
  } finally {
    loggingIn.value = false;
  }
}

async function formSubmit() {
  if (mode.value === 'email') {
    await checkEmail();
    return;
  }
  if (mode.value === 'register') {
    await registerPatient();
    return;
  }
  if (mode.value === 'login') {
    await loginPatient();
    return;
  }

  errored.value = false;
  const validationResult = await form.value?.validate();
  if (validationResult && !validationResult.valid) {
    errored.value = true;
    errorMSG.value = t('Field_Required');
    return;
  }

  loggingIn.value = true;
  try {
    // Use raw axios call to handle different response structures
    const response = await SuperUserService.authenticateRaw(username.value, password.value);
    
    // Check if 2FA is required
    if (response && response.requires2FA) {
      show2FADialog.value = true;
      userId.value = response.userId || 0;
      return;
    }
    
    // Handle full authentication response
    if (response && response.user && response.token) {
      const superUser: SuperUser = response.user;
      appStore.setIsToolBarVisible(true);
      appStore.setSuperUser(superUser);
      appStore.setLocale(locale.value);
      userStore.setUser(superUser);
      superUserStore.setSuperUser(superUser);

      const activeLang: langsEnum = Language.getActiveLang(locale.value);
      await SicknessNatureService.populateSickNatures(activeLang);

      goAfterLogin();
    } else {
      errored.value = true;
      errorMSG.value = t('Incorrect_UserName_Password');
    }
  } catch (error: unknown) {
    const msg: string = error instanceof Error ? error.message : String(error);
    if (msg.startsWith('401')) {
      errored.value = true;
      errorMSG.value = t('Incorrect_UserName_Password');
    } else if (msg.startsWith('580')) {
      errorMSG.value = t('License_Expired_Contact_US');
      errored.value = true;
      router.push('/admin/license').catch(console.error);
    } else {
      errorMSG.value = msg;
      errored.value = true;
      showMsgBox('Login Error', `Error occurred while authenticating user, ${msg}`);
    }
  } finally {
    loggingIn.value = false;
  }
}

async function verify2FA() {
  if (!totpCode.value) {
    totpError.value = true;
    totpErrorMessage.value = t('Field_Required');
    return;
  }

  verifying2FA.value = true;
  totpError.value = false;
  
  try {
    const response = await SuperUserService.verifyTOTPForLogin(userId.value, totpCode.value);
    
    if (response && response.token && response.user) {
      // Successful 2FA verification
      appStore.setIsToolBarVisible(true);
      appStore.setSuperUser(response.user);
      appStore.setLocale(locale.value);
      userStore.setUser(response.user);
      superUserStore.setSuperUser(response.user);

      const activeLang: langsEnum = Language.getActiveLang(locale.value);
      await SicknessNatureService.populateSickNatures(activeLang);

      show2FADialog.value = false;
      totpCode.value = '';
      goAfterLogin();
    } else {
      totpError.value = true;
      totpErrorMessage.value = t('Invalid_2FA_Code');
      // Keep dialog open to show error - DO NOT close dialog here
    }
  } catch (error: unknown) {
    // The error should now be a user-friendly message from the service layer
    let errorMessage = String(error);
    
    console.log('2FA Verification Error:', error);
    console.log('Extracted Error Message:', errorMessage);
    
    totpError.value = true;
    totpErrorMessage.value = errorMessage;
    // Keep dialog open to show error - DO NOT close dialog here
  } finally {
    verifying2FA.value = false;
  }
}

function cancel2FA() {
  show2FADialog.value = false;
  totpCode.value = '';
  totpError.value = false;
  totpErrorMessage.value = '';
}

function clear2FAError() {
  totpError.value = false;
  totpErrorMessage.value = '';
}

onMounted(() => {
  const initialLocale = Language.getActiveLang(navigator.language);
  locale.value = initialLocale;
  appStore.setLocale(initialLocale);
  errorMSG.value = t('Incorrect_UserName_Password');
});

watch(locale, (newLocale) => {
  appStore.setLocale(newLocale);
});
</script>

<style scoped>
.login-page {
  position: relative;
  width: 100vw;
  height: 100vh;
  overflow: hidden;
}

.login-bg-image {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  z-index: 0;
}

.login-overlay {
  position: absolute;
  inset: 0;
  z-index: 1;
  background: rgba(0, 0, 0, 0.45);
  backdrop-filter: blur(2px);
}

.login-card {
  background: rgba(20, 51, 36, 0.94);
  border: 1px solid rgba(216, 226, 213, 0.24);
  backdrop-filter: blur(18px);
  max-width: 420px;
  width: 100%;
}

.login-logo {
  padding: 8px;
  box-sizing: border-box;
}

.login-card-header {
  background: linear-gradient(135deg, #214B35 0%, #143324 100%);
  border-radius: 12px 12px 0 0;
}

/*
 * The card is deep green, but Vuetify's default field colours are dark
 * (rgba(0,0,0,.87)) → 1.59:1, effectively invisible. Use pearl/sage here.
 */
.login-card :deep(.v-field) { color: var(--color-surface-alt); }
.login-card :deep(.v-field__input) { color: var(--color-background); caret-color: var(--color-surface-alt); }
.login-card :deep(.v-field input),
.login-card :deep(.v-field textarea) { color: var(--color-background); }
.login-card :deep(.v-label),
.login-card :deep(.v-field-label),
.login-card :deep(.v-select__selection-text) { color: var(--color-surface-pale); opacity: 1; }
.login-card :deep(.v-field__outline) { color: rgba(220, 232, 216, 0.45); }
.login-card :deep(.v-field--focused .v-field__outline),
.login-card :deep(.v-field--active .v-field__outline) { color: var(--color-surface-pale); }
.login-card :deep(.v-field__prepend-inner),
.login-card :deep(.v-field__append-inner),
.login-card :deep(.v-field__prepend-inner .v-icon),
.login-card :deep(.v-field__append-inner .v-icon) { color: var(--color-surface-pale); }
.login-card :deep(.v-messages__message) { color: var(--color-surface-alt); }

.login-gate-note {
  background: rgba(220, 232, 216, 0.1) !important;
  border: 1px solid rgba(220, 232, 216, 0.3);
  color: var(--color-surface-alt);
}

.login-gate-note__lead {
  color: var(--color-background);
  font-weight: 600;
  font-size: 13.5px;
  line-height: 1.5;
}

.login-gate-note__sub {
  color: var(--color-surface-pale);
  font-size: 12.5px;
  line-height: 1.5;
}

.login-gate-back__link {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 44px;
  padding: 0 12px;
  color: var(--color-surface-pale);
  font-size: 13px;
  font-weight: 600;
  text-decoration: none;
  border-bottom: 1px solid rgba(220, 232, 216, 0.45);
  transition: color 160ms ease, border-color 160ms ease;
}

.login-gate-back__link:hover,
.login-gate-back__link:focus-visible {
  color: var(--color-background);
  border-color: var(--color-surface-pale);
}

@media (max-width: 389px) {
  .login-card {
    margin: 16px;
    width: calc(100% - 32px);
  }
}
</style>

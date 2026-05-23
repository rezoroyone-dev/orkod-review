<template>
  <v-footer class="no-print footer-root" color="grey-darken-4">
    <v-container>
      <v-row class="py-4" align="start" justify="space-between">

        <!-- Brand column -->
        <v-col cols="12" sm="4" class="mb-4 mb-sm-0">
          <div class="d-flex align-center mb-2">
            <v-img :src="logo" height="36" width="36" contain class="mr-2" />
            <span class="text-h6 font-weight-bold text-white">Orkod Center</span>
          </div>
          <p class="text-caption text-grey-lighten-1 mb-0" style="max-width:220px">
            {{ t('Restore_balance_to_your_energy_and_well-being_with_Pranic_Healing') }}
          </p>
        </v-col>

        <!-- Quick links column -->
        <v-col cols="6" sm="2" class="mb-4 mb-sm-0">
          <p class="text-caption font-weight-bold text-grey-lighten-2 text-uppercase mb-2">{{ t('Quick_Links') }}</p>
          <div class="d-flex flex-column ga-1">
            <router-link to="/" class="footer-link text-caption">{{ t('Home') }}</router-link>
            <router-link to="/booking" class="footer-link text-caption">{{ t('Book_a_Session') }}</router-link>
            <router-link to="/contact" class="footer-link text-caption">{{ t('Contact_Us') }}</router-link>
            <router-link to="/login" class="footer-link text-caption">{{ t('Login') }}</router-link>
          </div>
        </v-col>

        <!-- Contact column -->
        <v-col cols="6" sm="3" class="mb-4 mb-sm-0">
          <p class="text-caption font-weight-bold text-grey-lighten-2 text-uppercase mb-2">{{ t('Contact_Us') }}</p>
          <div class="d-flex align-center mb-1">
            <v-icon size="14" color="grey-lighten-1" class="mr-1">mdi-email-outline</v-icon>
            <span class="text-caption text-grey-lighten-1">info@orkod.com</span>
          </div>
          <div class="d-flex align-center mb-1">
            <v-icon size="14" color="grey-lighten-1" class="mr-1">mdi-phone-outline</v-icon>
            <span class="text-caption text-grey-lighten-1">+212 600 000 000</span>
          </div>
          <div class="d-flex align-center">
            <v-icon size="14" color="grey-lighten-1" class="mr-1">mdi-map-marker-outline</v-icon>
            <span class="text-caption text-grey-lighten-1">Casablanca, Morocco</span>
          </div>
        </v-col>

        <!-- Social column -->
        <v-col cols="12" sm="3">
          <p class="text-caption font-weight-bold text-grey-lighten-2 text-uppercase mb-2">{{ t('Join_us') }}</p>
          <div class="d-flex ga-1 flex-wrap">
            <v-btn
              icon
              size="small"
              variant="tonal"
              color="blue"
              href="https://facebook.com"
              target="_blank"
              aria-label="Facebook"
            >
              <v-icon size="18">mdi-facebook</v-icon>
            </v-btn>
            <v-btn
              icon
              size="small"
              variant="tonal"
              color="light-blue"
              href="https://twitter.com"
              target="_blank"
              aria-label="Twitter / X"
            >
              <v-icon size="18">mdi-twitter</v-icon>
            </v-btn>
            <v-btn
              icon
              size="small"
              variant="tonal"
              color="blue-darken-3"
              href="https://linkedin.com"
              target="_blank"
              aria-label="LinkedIn"
            >
              <v-icon size="18">mdi-linkedin</v-icon>
            </v-btn>
            <v-btn
              icon
              size="small"
              variant="tonal"
              color="pink"
              href="https://instagram.com"
              target="_blank"
              aria-label="Instagram"
            >
              <v-icon size="18">mdi-instagram</v-icon>
            </v-btn>
            <v-btn
              icon
              size="small"
              variant="tonal"
              color="red"
              href="https://youtube.com"
              target="_blank"
              aria-label="YouTube"
            >
              <v-icon size="18">mdi-youtube</v-icon>
            </v-btn>
          </div>
        </v-col>
      </v-row>

      <v-divider color="grey-darken-2" class="my-2" />

      <!-- Bottom bar -->
      <v-row align="center" class="py-2">
        <v-col cols="12" sm="6" class="text-center text-sm-start">
          <span class="text-caption text-grey-lighten-1">
            &copy; {{ currentYear }} ORKOD Center. {{ t('All_Rights_Reserved') }}
          </span>
        </v-col>
        <v-col cols="12" sm="6" class="text-center text-sm-end">
          <span class="text-caption text-grey-lighten-1">
            {{ t('Powered_by_Pranic_Healing') }}
          </span>
        </v-col>
      </v-row>
    </v-container>
  </v-footer>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';

const { t } = useI18n();

const currentYear = computed(() => new Date().getFullYear());
const logo = computed(() => new URL('@/static/PranicHealingLogo.png', import.meta.url).href);
</script>

<style scoped>
.footer-root {
  border-top: 1px solid rgba(255,255,255,0.08);
}

.footer-link {
  color: rgba(255, 255, 255, 0.6);
  text-decoration: none;
  transition: color 0.2s;
}
.footer-link:hover {
  color: #fff;
}

@media print {
  .no-print {
    display: none;
  }
}
</style>

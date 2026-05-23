<template>
  <div class="landing-page">
    <!-- ── Hero Section ── -->
    <div class="hero-section">
      <!-- Pure CSS animated gradient background — no image dependency -->
      <div class="hero-bg"></div>
      <!-- Decorative SVG orbs -->
      <div class="hero-orb hero-orb-1"></div>
      <div class="hero-orb hero-orb-2"></div>
      <div class="hero-orb hero-orb-3"></div>

      <v-container class="hero-content">
        <v-row justify="center" align="center" style="min-height: 80vh">
          <v-col cols="12" sm="10" md="8" class="text-center">
            <!-- Logo badge -->
            <v-avatar size="96" color="white" class="mb-6 elevation-8">
              <v-img :src="logo" contain />
            </v-avatar>

            <h1 class="text-h4 text-sm-h3 text-md-h2 font-weight-bold mb-4 text-white hero-title">
              {{ t('Experience_Divine_Healing') }}
            </h1>
            <p class="text-body-1 text-sm-h6 mb-8 text-white hero-subtitle opacity-90">
              {{ t('Restore_balance_to_your_energy_and_well-being_with_Pranic_Healing') }}
            </p>

            <div class="d-flex flex-column flex-sm-row justify-center ga-4">
              <v-btn
                color="white"
                size="large"
                rounded="pill"
                @click="router.push('/booking')"
                prepend-icon="mdi-calendar-check"
                elevation="4"
                class="text-primary font-weight-bold"
              >
                {{ t('Book_a_Session') }}
              </v-btn>
              <v-btn
                variant="outlined"
                color="white"
                size="large"
                rounded="pill"
                @click="scrollTo('about')"
              >
                {{ t('Learn_More') }}
              </v-btn>
            </div>

            <!-- Stats row -->
            <v-row justify="center" class="mt-12 ga-2">
              <v-col cols="auto" v-for="stat in stats" :key="stat.label">
                <div class="stat-chip text-center px-5 py-3">
                  <div class="text-h5 font-weight-bold text-white">{{ stat.value }}</div>
                  <div class="text-caption text-white opacity-80">{{ t(stat.label) }}</div>
                </div>
              </v-col>
            </v-row>
          </v-col>
        </v-row>
      </v-container>

      <!-- Scroll indicator -->
      <div class="scroll-indicator" @click="scrollTo('about')">
        <v-icon color="white" size="32" class="bounce">mdi-chevron-down</v-icon>
      </div>
    </div>

    <!-- ── Features Section ── -->
    <v-container id="about" class="py-16">
      <v-row class="text-center mb-12">
        <v-col cols="12">
          <h2 class="text-h4 text-sm-h3 font-weight-bold">{{ t('Why_Pranic_Healing') }}</h2>
          <v-divider class="mx-auto mt-4" width="80" thickness="3" color="primary"></v-divider>
        </v-col>
      </v-row>

      <v-row>
        <v-col cols="12" sm="6" md="4" v-for="(feature, i) in features" :key="i">
          <v-card variant="flat" class="text-center pa-6 h-100 feature-card" rounded="xl">
            <v-avatar :color="feature.color + '-lighten-4'" size="72" class="mb-6">
              <v-icon :icon="feature.icon" :color="feature.color + '-darken-2'" size="36"></v-icon>
            </v-avatar>
            <h3 class="text-h5 font-weight-bold mb-3">{{ t(feature.title) }}</h3>
            <p class="text-body-1 text-grey-darken-1">{{ t(feature.desc) }}</p>
          </v-card>
        </v-col>
      </v-row>
    </v-container>

    <!-- ── How It Works ── -->
    <v-sheet color="grey-lighten-4" class="py-16">
      <v-container>
        <v-row class="text-center mb-12">
          <v-col cols="12">
            <h2 class="text-h4 text-sm-h3 font-weight-bold">{{ t('How_It_Works') }}</h2>
            <v-divider class="mx-auto mt-4" width="80" thickness="3" color="primary"></v-divider>
          </v-col>
        </v-row>
        <v-row justify="center">
          <v-col cols="12" sm="6" md="3" v-for="(step, i) in howItWorks" :key="i" class="text-center">
            <div class="step-number mx-auto mb-4">{{ i + 1 }}</div>
            <v-icon :icon="step.icon" color="primary" size="36" class="mb-3"></v-icon>
            <h4 class="text-h6 font-weight-bold mb-2">{{ t(step.title) }}</h4>
            <p class="text-body-2 text-grey-darken-1">{{ t(step.desc) }}</p>
          </v-col>
        </v-row>
      </v-container>
    </v-sheet>

    <!-- ── CTA Section ── -->
    <v-sheet color="primary" class="py-16 text-white text-center">
      <v-container>
        <h2 class="text-h4 text-sm-h3 font-weight-bold mb-6">{{ t('Start_Your_Healing_Journey_Today') }}</h2>
        <p class="text-body-1 text-sm-h6 mb-8 opacity-80">{{ t('Connect_with_our_certified_healers_worldwide') }}</p>
        <div class="d-flex flex-column flex-sm-row justify-center ga-4">
          <v-btn
            color="white"
            variant="elevated"
            size="large"
            rounded="pill"
            @click="router.push('/booking')"
            class="text-primary font-weight-bold"
          >
            {{ t('Get_Started_Now') }}
          </v-btn>
          <v-btn
            variant="outlined"
            color="white"
            size="large"
            rounded="pill"
            @click="router.push('/contact')"
          >
            {{ t('Contact_Us') }}
          </v-btn>
        </div>
      </v-container>
    </v-sheet>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';

const { t } = useI18n();
const router = useRouter();

const logo = computed(() => new URL('@/static/PranicHealingLogo.png', import.meta.url).href);

const stats = [
  { value: '500+', label: 'Patients_Healed' },
  { value: '10+', label: 'Certified_Healers' },
  { value: '5+', label: 'Years_Experience' },
];

const features = [
  {
    icon: 'mdi-auto-fix',
    title: 'Natural_Healing',
    desc: 'Harness_the_universal_life_energy_to_accelerate_bodys_innate_ability_to_heal',
    color: 'green',
  },
  {
    icon: 'mdi-meditation',
    title: 'Inner_Peace',
    desc: 'Reduce_stress_and_anxiety_while_achieving_emotional_clarity_and_mental_focus',
    color: 'purple',
  },
  {
    icon: 'mdi-shield-check',
    title: 'Remote_Sessions',
    desc: 'Healing_is_not_limited_by_space_Experience_effective_sessions_from_anywhere',
    color: 'blue',
  },
];

const howItWorks = [
  { icon: 'mdi-calendar-check', title: 'Step_Book',    desc: 'Step_Book_desc' },
  { icon: 'mdi-account-tie',    title: 'Step_Meet',    desc: 'Step_Meet_desc' },
  { icon: 'mdi-spa',            title: 'Step_Heal',    desc: 'Step_Heal_desc' },
  { icon: 'mdi-heart-pulse',    title: 'Step_Recover', desc: 'Step_Recover_desc' },
];

function scrollTo(id: string) {
  const element = document.getElementById(id);
  if (element) element.scrollIntoView({ behavior: 'smooth' });
}
</script>

<style scoped>
/* ── Hero ── */
.hero-section {
  position: relative;
  min-height: 90vh;
  display: flex;
  align-items: center;
  overflow: hidden;
}

/* Animated multi-stop gradient background */
.hero-bg {
  position: absolute;
  inset: 0;
  background: linear-gradient(
    135deg,
    #1a0533 0%,
    #3a0d6e 20%,
    #1565c0 50%,
    #0d47a1 70%,
    #4a148c 90%,
    #1a0533 100%
  );
  background-size: 300% 300%;
  animation: gradientShift 12s ease infinite;
}

@keyframes gradientShift {
  0%   { background-position: 0% 50%; }
  50%  { background-position: 100% 50%; }
  100% { background-position: 0% 50%; }
}

/* Decorative glowing orbs */
.hero-orb {
  position: absolute;
  border-radius: 50%;
  filter: blur(60px);
  opacity: 0.35;
  pointer-events: none;
}

.hero-orb-1 {
  width: 500px;
  height: 500px;
  background: radial-gradient(circle, #ce93d8 0%, #7b1fa2 60%, transparent 100%);
  top: -120px;
  right: -100px;
  animation: orbFloat1 8s ease-in-out infinite;
}

.hero-orb-2 {
  width: 400px;
  height: 400px;
  background: radial-gradient(circle, #90caf9 0%, #1565c0 60%, transparent 100%);
  bottom: -80px;
  left: -80px;
  animation: orbFloat2 10s ease-in-out infinite;
}

.hero-orb-3 {
  width: 300px;
  height: 300px;
  background: radial-gradient(circle, #f8bbd0 0%, #e91e63 60%, transparent 100%);
  top: 40%;
  left: 50%;
  transform: translateX(-50%);
  animation: orbFloat3 7s ease-in-out infinite;
}

@keyframes orbFloat1 {
  0%, 100% { transform: translate(0, 0) scale(1); }
  50%       { transform: translate(-30px, 30px) scale(1.1); }
}
@keyframes orbFloat2 {
  0%, 100% { transform: translate(0, 0) scale(1); }
  50%       { transform: translate(20px, -20px) scale(1.08); }
}
@keyframes orbFloat3 {
  0%, 100% { transform: translateX(-50%) scale(1); }
  50%       { transform: translateX(-50%) scale(1.15); }
}

.hero-content {
  position: relative;
  z-index: 1;
}

.hero-title {
  text-shadow: 0 2px 20px rgba(0,0,0,0.5);
  letter-spacing: -0.5px;
}

.hero-subtitle {
  text-shadow: 0 1px 8px rgba(0,0,0,0.4);
}

/* ── Stats ── */
.stat-chip {
  background: rgba(255,255,255,0.12);
  border: 1px solid rgba(255,255,255,0.25);
  border-radius: 14px;
  backdrop-filter: blur(8px);
  min-width: 110px;
  transition: background 0.3s ease;
}

.stat-chip:hover {
  background: rgba(255,255,255,0.2);
}

/* ── Scroll indicator ── */
.scroll-indicator {
  position: absolute;
  bottom: 24px;
  left: 50%;
  transform: translateX(-50%);
  cursor: pointer;
  z-index: 1;
}

.bounce {
  animation: bounce 2s infinite;
}

@keyframes bounce {
  0%, 100% { transform: translateY(0); }
  50%       { transform: translateY(8px); }
}

/* ── Features ── */
.feature-card {
  transition: transform 0.3s ease, box-shadow 0.3s ease;
  border: 1px solid rgba(0,0,0,0.06);
}

.feature-card:hover {
  transform: translateY(-8px);
  box-shadow: 0 12px 32px rgba(0,0,0,0.12) !important;
}

/* ── How it works ── */
.step-number {
  width: 48px;
  height: 48px;
  border-radius: 50%;
  background: linear-gradient(135deg, #6a1b9a, #1565c0);
  color: white;
  font-size: 20px;
  font-weight: bold;
  display: flex;
  align-items: center;
  justify-content: center;
}
</style>

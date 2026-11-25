<template>
  <div class="landing-page" dir="rtl">

    <!-- ── Hero Section ── -->
    <div class="hero-section">
      <!-- Background image with overlay -->
      <div class="hero-bg">
        <img :src="heroBg" alt="" class="hero-bg-img" loading="eager" decoding="async" fetchpriority="high" />
        <div class="hero-bg-overlay"></div>
      </div>

      <!-- Geometric pattern overlay -->
      <div class="hero-pattern">
        <svg viewBox="0 0 400 400" class="flower-of-life">
          <defs>
            <pattern id="fol" x="0" y="0" width="100" height="100" patternUnits="userSpaceOnUse">
              <circle cx="50" cy="50" r="25" fill="none" stroke="rgba(201,162,39,0.15)" stroke-width="0.5"/>
              <circle cx="25" cy="25" r="25" fill="none" stroke="rgba(201,162,39,0.12)" stroke-width="0.5"/>
              <circle cx="75" cy="25" r="25" fill="none" stroke="rgba(201,162,39,0.12)" stroke-width="0.5"/>
              <circle cx="25" cy="75" r="25" fill="none" stroke="rgba(201,162,39,0.12)" stroke-width="0.5"/>
              <circle cx="75" cy="75" r="25" fill="none" stroke="rgba(201,162,39,0.12)" stroke-width="0.5"/>
              <circle cx="0" cy="50" r="25" fill="none" stroke="rgba(201,162,39,0.1)" stroke-width="0.5"/>
              <circle cx="100" cy="50" r="25" fill="none" stroke="rgba(201,162,39,0.1)" stroke-width="0.5"/>
              <circle cx="50" cy="0" r="25" fill="none" stroke="rgba(201,162,39,0.1)" stroke-width="0.5"/>
              <circle cx="50" cy="100" r="25" fill="none" stroke="rgba(201,162,39,0.1)" stroke-width="0.5"/>
            </pattern>
          </defs>
          <rect width="400" height="400" fill="url(#fol)"/>
        </svg>
      </div>

      <v-container class="hero-content py-0">
        <v-row align="center" justify="center" style="min-height: 88vh">

          <!-- Left: Text + CTA (in RTL = visual right) -->
          <v-col cols="12" md="6" class="hero-text-col text-right">
            <h1 class="hero-title">
              {{ t('Landing_Hero_Title') }}
            </h1>
            <h2 class="hero-title-gold">
              {{ t('Landing_Hero_Subtitle') }}
            </h2>
            <p class="hero-subtitle">
              {{ t('Landing_Hero_Desc') }}
            </p>

            <div class="d-flex flex-wrap ga-4 justify-end mt-8">
              <v-btn
                color="#4A2E6B"
                size="large"
                rounded="pill"
                elevation="2"
                class="hero-cta-primary font-weight-bold"
                @click="router.push('/booking')"
              >
                {{ t('Landing_Start_Diagnosis') }}
                <v-icon end size="18" color="#CFA052">mdi-crown</v-icon>
              </v-btn>
              <v-btn
                variant="outlined"
                color="#4A2E6B"
                size="large"
                rounded="pill"
                class="hero-cta-secondary"
                @click="scrollTo('book-promo')"
              >
                {{ t('Landing_Discover_Book') }}
              </v-btn>
            </div>

            <!-- Stats row -->
            <div class="hero-stats mt-10">
              <div v-for="stat in stats" :key="stat.label" class="stat-item">
                <div class="stat-content">
                  <v-icon size="20" color="rgba(255,255,255,0.7)">{{ stat.icon }}</v-icon>
                  <div class="stat-number">{{ stat.value }}</div>
                  <div class="stat-label">{{ stat.label }}</div>
                </div>
              </div>
            </div>
          </v-col>

          <!-- Left: hero image with floating elements -->
          <v-col cols="12" md="6" class="d-flex justify-center align-center hero-img-col">
            <div class="hero-figure">
              <!-- Woman meditation image -->
              <img :src="heroWoman" alt="" class="hero-woman-img" loading="lazy" decoding="async" />

              <!-- Floating nodes -->
              <div class="floating-node top-right">
                <span class="node-label">{{ t('Body_Label_Body') }}</span>
                <v-icon size="14" color="#CFA052">mdi-human</v-icon>
              </div>
              <div class="floating-node top-left">
                <v-icon size="14" color="#CFA052">mdi-brain</v-icon>
                <span class="node-label">{{ t('Body_Label_Mind') }}</span>
              </div>
              <div class="floating-node mid-right">
                <span class="node-label">{{ t('Body_Label_Emotions') }}</span>
                <v-icon size="14" color="#CFA052">mdi-heart</v-icon>
              </div>
              <div class="floating-node mid-left">
                <v-icon size="14" color="#CFA052">mdi-meditation</v-icon>
                <span class="node-label">{{ t('Body_Label_Energy') }}</span>
              </div>
              <div class="floating-node bottom-right">
                <span class="node-label">{{ t('Body_Label_Relationships') }}</span>
                <v-icon size="14" color="#CFA052">mdi-account-group</v-icon>
              </div>
              <div class="floating-node bottom-left">
                <v-icon size="14" color="#CFA052">mdi-home</v-icon>
                <span class="node-label">{{ t('Body_Label_Family') }}</span>
              </div>
              <div class="floating-node lower-right">
                <span class="node-label">{{ t('Body_Label_Spirit') }}</span>
                <v-icon size="14" color="#CFA052">mdi-leaf</v-icon>
              </div>
              <div class="floating-node lower-left">
                <v-icon size="14" color="#CFA052">mdi-target</v-icon>
                <span class="node-label">{{ t('Body_Label_Purpose') }}</span>
              </div>
            </div>
          </v-col>
        </v-row>
      </v-container>
    </div>

    <!-- ── Search Section ── -->
    <div class="search-section">
      <v-container>
        <div class="search-bar-wrap">
          <v-text-field
            v-model="searchQuery"
            :placeholder="t('Landing_Search_Placeholder')"
            prepend-inner-icon="mdi-magnify"
            variant="outlined"
            rounded="pill"
            hide-details
            bg-color="white"
            class="search-field"
            color="#4A2E6B"
            density="comfortable"
          />
        </div>

        <!-- Symptom tags -->
        <div class="symptom-tags mt-6">
          <v-chip
            v-for="tag in symptomTags"
            :key="tag"
            class="symptom-chip ma-1"
            variant="outlined"
            rounded="pill"
            size="small"
            @click="searchQuery = tag"
          >
            {{ tag }}
          </v-chip>
          <v-chip class="symptom-chip ma-1" variant="outlined" color="#4A2E6B" rounded="pill" size="small">
            <v-icon start size="14">mdi-dots-horizontal</v-icon> {{ t('Landing_More') }}
          </v-chip>
        </div>
      </v-container>
    </div>

    <!-- ── ORKOD Book Promo Banner ── -->
    <v-container id="book-promo" class="py-12">
      <div class="book-promo-banner">
        <v-row align="center">
          <!-- Book image (visual left in RTL) -->
          <v-col cols="12" md="4" class="d-flex justify-center">
            <div class="book-cover-wrap">
              <img :src="theBookCrop" alt="كتاب ORKOD" class="book-image" loading="lazy" decoding="async" />
            </div>
          </v-col>

          <!-- Text (visual center in RTL) -->
          <v-col cols="12" md="4" class="text-right">
            <div class="promo-badge mb-3">
              <v-icon size="14" color="#CFA052">mdi-crown</v-icon>
              <span>{{ t('Landing_Promo_Badge') }}</span>
            </div>
            <h2 class="promo-title">{{ t('Landing_Book_Title') }}</h2>
            <p class="promo-subtitle">{{ t('Landing_Book_Subtitle') }}</p>
            <p class="promo-desc">
              {{ t('Landing_Book_Desc') }}
            </p>
            <div class="promo-features mt-6">
              <div v-for="f in promoFeatures" :key="f.text" class="promo-feature-item">
                <v-icon size="18" color="#CFA052">{{ f.icon }}</v-icon>
                <span>{{ f.text }}</span>
              </div>
            </div>
          </v-col>

          <!-- Diagnosis type selector (visual right in RTL) -->
          <v-col cols="12" md="4">
            <div class="diagnosis-selector">
              <p class="diag-title text-right mb-4">{{ t('Landing_Choose_Diagnosis') }}</p>
              <div
                v-for="diag in diagnosisTypes"
                :key="diag.id"
                class="diag-item"
                :class="{ 'diag-active': selectedDiag === diag.id }"
                @click="selectedDiag = diag.id"
              >
                <div class="diag-item-inner">
                  <div class="diag-icon-wrap">
                    <v-icon size="24" :color="selectedDiag === diag.id ? '#4A2E6B' : '#999'">{{ diag.icon }}</v-icon>
                  </div>
                  <div class="diag-text">
                    <div class="diag-name">{{ diag.name }}</div>
                    <div class="diag-desc">{{ diag.desc }}</div>
                  </div>
                </div>
                <v-icon size="20" class="diag-arrow" color="#999">mdi-chevron-left</v-icon>
              </div>
              <v-btn
                color="#4A2E6B"
                class="mt-5 w-100 font-weight-bold"
                rounded="pill"
                size="large"
                elevation="0"
                @click="router.push('/booking')"
              >
                {{ t('Landing_Start_Now') }}
              </v-btn>
            </div>
          </v-col>
        </v-row>
      </div>
    </v-container>

    <!-- ── Services Grid ── -->
    <div class="services-section py-12">
      <v-container>
        <v-row>
          <v-col
            v-for="service in services"
            :key="service.title"
            cols="6" sm="4" md="2"
          >
            <div class="service-item text-center">
              <div class="service-icon-wrap mx-auto mb-3">
                <img :src="service.image" :alt="service.title" class="service-icon-img" loading="lazy" decoding="async" />
              </div>
              <h3 class="service-title">{{ service.title }}</h3>
              <p class="service-desc">{{ service.desc }}</p>
            </div>
          </v-col>
        </v-row>
      </v-container>
    </div>

    <!-- ── Body Map Section ── -->
    <div class="body-map-section py-16">
      <v-container>
        <v-row align="center">
          <!-- Text + CTA -->
          <v-col cols="12" md="3">
            <h2 class="section-title text-right">{{ t('Landing_Explore_Body') }}</h2>
            <p class="section-sub text-right mt-3">{{ t('Landing_Explore_Body_Desc') }}</p>
            <v-btn
              color="#4A2E6B"
              class="mt-6 font-weight-bold"
              rounded="pill"
              size="large"
              @click="scrollTo('programs')"
            >
              {{ t('Landing_Start_Explore') }}
            </v-btn>
          </v-col>

          <!-- Body diagram -->
          <v-col cols="12" md="5">
            <div class="body-diagram-wrap">
              <div class="body-figure">
                <!-- Back view -->
                <div class="body-view back-view">
                  <v-icon size="220" color="rgba(74,46,107,0.15)">mdi-human-male</v-icon>
                  <div class="body-label right-label" style="top: 5%">
                    <span class="label-dot"></span>
                    <span class="label-text">{{ t('Body_Label_Neck') }}</span>
                  </div>
                  <div class="body-label right-label" style="top: 18%">
                    <span class="label-dot"></span>
                    <span class="label-text">{{ t('Body_Label_Shoulder') }}</span>
                  </div>
                  <div class="body-label right-label" style="top: 31%">
                    <span class="label-dot"></span>
                    <span class="label-text">{{ t('Body_Label_Back') }}</span>
                  </div>
                  <div class="body-label right-label" style="top: 44%">
                    <span class="label-dot"></span>
                    <span class="label-text">{{ t('Body_Label_Lower_Back') }}</span>
                  </div>
                  <div class="body-label right-label" style="top: 55%">
                    <span class="label-dot"></span>
                    <span class="label-text">{{ t('Body_Label_Pelvis') }}</span>
                  </div>
                  <div class="body-label right-label" style="top: 66%">
                    <span class="label-dot"></span>
                    <span class="label-text">{{ t('Body_Label_Leg') }}</span>
                  </div>
                  <div class="body-label right-label" style="top: 76%">
                    <span class="label-dot"></span>
                    <span class="label-text">{{ t('Body_Label_Ankle') }}</span>
                  </div>
                  <div class="body-label right-label" style="top: 87%">
                    <span class="label-dot"></span>
                    <span class="label-text">{{ t('Body_Label_Foot') }}</span>
                  </div>
                </div>
                <!-- Front view -->
                <div class="body-view front-view">
                  <v-icon size="220" color="rgba(74,46,107,0.15)">mdi-human-male</v-icon>
                  <div class="body-label left-label" style="top: 5%">
                    <span class="label-text">{{ t('Body_Label_Head') }}</span>
                    <span class="label-dot"></span>
                  </div>
                  <div class="body-label left-label" style="top: 15%">
                    <span class="label-text">{{ t('Body_Label_Neck') }}</span>
                    <span class="label-dot"></span>
                  </div>
                  <div class="body-label left-label" style="top: 25%">
                    <span class="label-text">{{ t('Body_Label_Chest') }}</span>
                    <span class="label-dot"></span>
                  </div>
                  <div class="body-label left-label" style="top: 36%">
                    <span class="label-text">{{ t('Body_Label_Abdomen') }}</span>
                    <span class="label-dot"></span>
                  </div>
                  <div class="body-label left-label" style="top: 47%">
                    <span class="label-text">{{ t('Body_Label_Pelvis') }}</span>
                    <span class="label-dot"></span>
                  </div>
                  <div class="body-label left-label" style="top: 57%">
                    <span class="label-text">{{ t('Body_Label_Arm') }}</span>
                    <span class="label-dot"></span>
                  </div>
                  <div class="body-label left-label" style="top: 66%">
                    <span class="label-text">{{ t('Body_Label_Thigh') }}</span>
                    <span class="label-dot"></span>
                  </div>
                  <div class="body-label left-label" style="top: 76%">
                    <span class="label-text">{{ t('Body_Label_Knee') }}</span>
                    <span class="label-dot"></span>
                  </div>
                  <div class="body-label left-label" style="top: 84%">
                    <span class="label-text">{{ t('Body_Label_Leg') }}</span>
                    <span class="label-dot"></span>
                  </div>
                  <div class="body-label left-label" style="top: 92%">
                    <span class="label-text">{{ t('Body_Label_Foot') }}</span>
                    <span class="label-dot"></span>
                  </div>
                </div>
              </div>
            </div>
          </v-col>

          <!-- AI Assistant panel -->
          <v-col cols="12" md="4">
            <div class="ai-panel">
              <div class="ai-panel-header">
                <v-icon color="white" size="22">mdi-robot-outline</v-icon>
                <span>{{ t('Landing_AI_Assistant_Title') }}</span>
              </div>
              <div class="ai-panel-body">
                <div class="ai-avatar-row">
                  <img :src="aiAvatar" alt="" class="ai-avatar" loading="lazy" decoding="async" />
                  <div class="ai-chat-bubble">
                    <p>{{ t('Landing_AI_Greeting') }}</p>
                    <p>{{ t('Landing_AI_Help_Question') }}</p>
                  </div>
                </div>
                <div class="ai-suggestions mt-6">
                  <div
                    v-for="s in aiSuggestions"
                    :key="s.text"
                    class="ai-suggestion-chip"
                    @click="aiInput = s.text"
                  >
                    <span>{{ s.text }}</span>
                    <v-icon size="14" color="#4A2E6B">mdi-arrow-left</v-icon>
                  </div>
                </div>
              </div>
              <div class="ai-input-wrap">
                <v-text-field
                  v-model="aiInput"
                  :placeholder="t('Landing_AI_Input_Placeholder')"
                  variant="solo"
                  hide-details
                  rounded="pill"
                  density="compact"
                  class="ai-input"
                  bg-color="white"
                >
                  <template #append-inner>
                    <v-btn icon size="small" color="#4A2E6B" elevation="0">
                      <v-icon size="18">mdi-send</v-icon>
                    </v-btn>
                  </template>
                </v-text-field>
              </div>
            </div>
          </v-col>
        </v-row>
      </v-container>
    </div>

    <!-- ── Programs Carousel ── -->
    <div id="programs" class="programs-section py-16">
      <v-container>
        <v-row class="mb-8" align="center">
          <v-col class="text-right">
            <h2 class="section-title">{{ t('Landing_Programs_Title') }}</h2>
          </v-col>
          <v-col cols="auto">
            <v-btn variant="text" color="#4A2E6B" class="text-caption font-weight-bold">
              {{ t('Landing_View_All_Programs') }} ←
            </v-btn>
          </v-col>
        </v-row>

        <div class="programs-carousel-wrap">
          <v-btn
            icon
            class="carousel-arrow carousel-arrow-prev"
            size="40"
            elevation="2"
            color="white"
            @click="scrollPrograms(1)"
          >
            <v-icon color="#4A2E6B">mdi-chevron-right</v-icon>
          </v-btn>

          <div class="programs-scroll" ref="programsScroll">
            <div class="programs-track">
            <div
              v-for="program in programs"
              :key="program.title"
              class="program-card"
            >
              <div class="program-img">
                <img :src="program.image" :alt="program.title" loading="lazy" decoding="async" />
                <div class="program-badge" :class="program.type === 'برنامج علاجي' ? 'badge-therapy' : 'badge-consult'">
                  {{ program.type }}
                </div>
                <v-btn icon class="play-btn" size="large" color="white">
                  <v-icon color="#4A2E6B">mdi-play</v-icon>
                </v-btn>
              </div>
              <div class="program-info">
                <p class="program-title">{{ program.title }}</p>
                <p class="program-desc">{{ program.desc }}</p>
                <div class="program-rating">
                  <v-icon size="14" color="#CFA052">mdi-star</v-icon>
                  <span>{{ program.rating }}</span>
                </div>
                <v-btn
                  variant="text"
                  color="#CFA052"
                  size="small"
                  class="mt-3 book-link font-weight-bold"
                >
                  {{ t('Landing_Book_Now') }} ←
                </v-btn>
              </div>
            </div>
          </div>
          </div>

          <v-btn
            icon
            class="carousel-arrow carousel-arrow-next"
            size="40"
            elevation="2"
            color="white"
            @click="scrollPrograms(-1)"
          >
            <v-icon color="#4A2E6B">mdi-chevron-left</v-icon>
          </v-btn>
        </div>
      </v-container>
    </div>

    <!-- ── Trust Strip ── -->
    <div class="trust-strip py-10">
      <v-container>
        <v-row justify="center" align="center" class="flex-nowrap">
          <v-col
            v-for="trust in trustItems"
            :key="trust.main"
            cols="auto"
            class="text-center trust-item-col"
            style="flex: 1;"
          >
            <v-icon size="32" color="#D4A853" class="mb-2">{{ trust.icon }}</v-icon>
            <p class="trust-main text-white font-weight-bold">{{ trust.main }}</p>
            <p class="trust-text text-white opacity-60">{{ trust.text }}</p>
          </v-col>
        </v-row>
      </v-container>
    </div>

  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { useRouter } from 'vue-router';
import { useI18n } from 'vue-i18n';

// Image imports
import academyIcon from '@/assets/images/landing/academy_icon.png';
import aiIcon from '@/assets/images/landing/ai_icon.png';
import communityIcon from '@/assets/images/landing/coeur_icon.png';
import program1 from '@/assets/images/landing/couple.png';
import program2 from '@/assets/images/landing/couple_et_famille.png';
import doctorIcon from '@/assets/images/landing/doctor_icon.png';
import heroWoman from '@/assets/images/landing/femme_en_meditation.png';
import program7 from '@/assets/images/landing/femme_qui_regarde_de_la_fenetre.png';
import leafIcon from '@/assets/images/landing/feuille_icon.png';
import sessionIcon from '@/assets/images/landing/guerisseur_icon.png';
import program8 from '@/assets/images/landing/wellness-relax.jpg';
import aiAvatar from '@/assets/images/landing/lady.png';
import heroBg from '@/assets/images/landing/lavender-bg.jpg';
import program6 from '@/assets/images/landing/meditation-calm.jpg';
import program9 from '@/assets/images/landing/plat.png';
import theBookCrop from '@/assets/images/landing/the_book_crop.png';
import program3 from '@/assets/images/landing/therapy-couple.jpg';
import program5 from '@/assets/images/landing/wellness-lifestyle.jpg';
import program4 from '@/assets/images/landing/wellness-relax.jpg';

const { t } = useI18n();
const router = useRouter();

const searchQuery = ref('');
const aiInput = ref('');
const selectedDiag = ref('individual');
const programsScroll = ref<HTMLElement | null>(null);

function scrollPrograms(dir: number) {
  if (programsScroll.value) {
    programsScroll.value.scrollBy({ left: dir * 280, behavior: 'smooth' });
  }
}

const stats = [
  { value: '250+', label: 'خبراء معتمدون', icon: 'mdi-account-check' },
  { value: '100%', label: 'تجربة وسرية', icon: 'mdi-shield-check' },
  { value: '50K+', label: 'مستخدم حوالي', icon: 'mdi-account-group' },
  { value: '24/7', label: 'خبير مقابل', icon: 'mdi-clock-outline' },
];

const symptomTags = [
  'ألم الظهر', 'ألم الرقبة', 'الصداع', 'التوتر والقلق', 'الأرق', 'آلام المفاصل', 'الضغط النفسي', 'فقدان الطاقة',
];

const promoFeatures = [
  { icon: 'mdi-file-document-outline', text: 'تقرير شامل 80-190 صفحة' },
  { icon: 'mdi-target', text: 'توصيات عملية في كل المجالات' },
  { icon: 'mdi-account-cog', text: 'خطة شخصية مخصصة لك' },
  { icon: 'mdi-refresh', text: 'متابعة ودعم دوري' },
];

const diagnosisTypes = [
  { id: 'individual', name: 'التشخيص الفردي', desc: 'تشخيص شامل للحالة الجسدية والنفسية', icon: 'mdi-account' },
  { id: 'couple', name: 'تشخيص العلاقة', desc: 'تحليل التوافق والتواصل العاطفي', icon: 'mdi-heart-multiple' },
  { id: 'family', name: 'التشخيص العائلي', desc: 'تحليل شامل لطاقة العائلة', icon: 'mdi-account-group' },
];

const services = [
   { image: doctorIcon, title: 'أطباء وخبراء موثوقون', desc: 'نخبة من الأطباء والمعالجين المعتمدين' },
   { image: leafIcon, title: 'علاجات متكاملة', desc: 'أفضل العلاجات الطبيعية والكيميائية' },
   { image: aiIcon, title: 'ذكاء اصطناعي ذكي', desc: 'مساعد ذكي يوجهك في كل خطواتك' },
   { image: sessionIcon, title: 'جلسات فردية وجماعية', desc: 'جلسات خاصة أو تفاعلية جماعية' },
   { image: academyIcon, title: 'أكاديمية ORKOD', desc: 'دورات تدريبية ومحتوى تعليمي مستدام' },
   { image: communityIcon, title: 'مجتمع الاستشفاء', desc: 'تبادل الخبرات ودعم الآخرين' },
];

const aiSuggestions = [
  { text: 'أعاني من ألم في أسفل الظهر' },
  { text: 'أريد تحسين طاقتي ونشاطي' },
  { text: 'أبحث عن نظام غذائي مناسب' },
];

const programs = [
  { title: 'جلسات استرخاء عميق', desc: 'جلسات التأمل وتحفيز الطاقة', type: 'برنامج علاجي', rating: '4.9', image: program1 },
  { title: 'استشارة علاقات زوجية', desc: 'تحليل التوافق وبناء أسرة صحية', type: 'استشارة', rating: '4.8', image: program2 },
  { title: 'تحرير المشاعر السلبية', desc: 'تقنيات متقدمة للتخلص من الضغط', type: 'برنامج علاجي', rating: '4.9', image: program3 },
  { title: 'جلسات عائلية متكاملة', desc: 'تحليل ديناميكيات العائلة', type: 'استشارة', rating: '4.7', image: program4 },
  { title: 'توازن الطاقة الحيوية', desc: 'جلسات متخصصة في الطاقة الحيوية', type: 'برنامج علاجي', rating: '4.9', image: program5 },
  { title: 'التأمل والهدوء', desc: 'رحلة نحو السلام الداخلي والسكينة', type: 'برنامج علاجي', rating: '4.9', image: program6 },
  { title: 'نافذة الأمل', desc: 'تجاوز الصعوبات بنظرة إيجابية للحياة', type: 'استشارة', rating: '4.8', image: program7 },
  { title: 'الاستشفاء الروحي', desc: 'تعميق الاتصال بالذات والطاقة الكونيه', type: 'برنامج علاجي', rating: '5.0', image: program8 },
  { title: 'التغذية العلاجية', desc: 'برامج غذائية متكاملة لدعم صحتك', type: 'استشارة', rating: '4.7', image: program9 },
];

const trustItems = [
  { icon: 'mdi-medal', main: 'خبرة موثوقة', text: 'معالجون معتمدون' },
  { icon: 'mdi-currency-usd', main: 'أسعار مناسبة', text: 'ومرنة' },
  { icon: 'mdi-headset', main: 'دعم مستمر 24/7', text: 'فريق متخصص' },
  { icon: 'mdi-security', main: 'أمان تام', text: 'حماية بياناتك' },
  { icon: 'mdi-shield-lock', main: 'خصوصيتك أمانة', text: 'جلسات آمنة ومشفرة' },
];

function scrollTo(id: string) {
  const element = document.getElementById(id);
  if (element) element.scrollIntoView({ behavior: 'smooth' });
}
</script>

<style scoped>
/* ── Global ── */
.landing-page {
  font-family: 'Cairo', 'Segoe UI', sans-serif;
  background: #2E1B4E;
}

/* ── Hero ── */
.hero-section {
  position: relative;
  min-height: 90vh;
  display: flex;
  align-items: center;
  overflow: hidden;
  background: linear-gradient(180deg, #1a0f2e 0%, #2E1B4E 50%, #3d2a5f 100%);
}

.hero-bg {
  position: absolute;
  inset: 0;
  z-index: 0;
}

.hero-bg-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  object-position: center;
  opacity: 0.15;
}

.hero-bg-overlay {
  position: absolute;
  inset: 0;
  background: linear-gradient(135deg, rgba(46,27,78,0.95) 0%, rgba(60,42,107,0.9) 50%, rgba(46,27,78,0.85) 100%);
}

.hero-pattern {
  position: absolute;
  inset: 0;
  z-index: 1;
  opacity: 0.8;
}

.flower-of-life {
  width: 100%;
  height: 100%;
}

.hero-content { position: relative; z-index: 2; }

.hero-text-col { position: relative; }

.hero-title {
  font-size: clamp(2.2rem, 5vw, 3.5rem);
  font-weight: 800;
  color: white;
  line-height: 1.3;
  margin-bottom: 0;
  text-shadow: 0 2px 10px rgba(0,0,0,0.3);
}

.hero-title-gold {
  font-size: clamp(2rem, 4.5vw, 3.2rem);
  font-weight: 800;
  color: #D4A853;
  line-height: 1.3;
  margin-bottom: 16px;
  text-shadow: 0 2px 10px rgba(0,0,0,0.3);
}

.hero-subtitle {
  font-size: 1.05rem;
  color: rgba(255,255,255,0.9);
  line-height: 1.9;
  max-width: 520px;
}

.hero-cta-primary {
  background: #D4A853 !important;
  color: white !important;
  min-width: 200px;
  box-shadow: 0 4px 15px rgba(212,168,83,0.4);
}

.hero-cta-secondary {
  color: white !important;
  border-color: rgba(255,255,255,0.6) !important;
  background: rgba(255,255,255,0.1) !important;
  backdrop-filter: blur(5px);
}

/* Stats */
.hero-stats {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 12px;
  margin-top: 40px;
  flex-wrap: nowrap;
}

.stat-item {
  display: flex;
  align-items: center;
  background: rgba(255,255,255,0.05);
  backdrop-filter: blur(4px);
  border: 1px solid rgba(255,255,255,0.1);
  border-radius: 50px;
  padding: 8px 14px;
  min-width: 100px;
  justify-content: center;
}

.stat-content {
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 2px;
}

.stat-number {
  font-size: 1.05rem;
  font-weight: 800;
  color: #D4A853;
  margin-top: 0;
}

.stat-label {
  font-size: 0.65rem;
  color: rgba(255,255,255,0.7);
  margin-top: 0;
}

/* Hero Figure */
.hero-figure {
  position: relative;
  width: 100%;
  height: 500px;
  max-width: 400px;
}

.hero-woman-img {
  width: auto;
  height: 450px;
  object-fit: cover;
  object-position: right center;
  filter: drop-shadow(10px 10px 30px rgba(74,46,107,0.3));
  border: 1.5px solid rgba(201,162,39,0.4);
  border-radius: 20px;
}

.floating-node {
  position: absolute;
  display: flex;
  align-items: center;
  gap: 6px;
  background: white;
  border: 1.5px solid rgba(201,162,39,0.4);
  border-radius: 20px;
  padding: 6px 12px;
  box-shadow: 0 4px 15px rgba(0,0,0,0.15);
  z-index: 3;
}

.node-label {
  font-size: 0.75rem;
  color: #4A2E6B;
  font-weight: 600;
}

.floating-node.top-right { top: 8%; right: -10%; }
.floating-node.top-left { top: 18%; left: -10%; }
.floating-node.mid-right { top: 42%; right: -10%; }
.floating-node.mid-left { top: 52%; left: -10%; }
.floating-node.bottom-right { bottom: 32%; right: -10%; }
.floating-node.bottom-left { bottom: 22%; left: -5%; }
.floating-node.lower-right { bottom: 8%; right: -10%; }
.floating-node.lower-left { bottom: 8%; left: -10%;}

/* ── Search ── */
.search-section {
  background: #fff;
  padding: 30px 0 20px;
  margin-top: -40px;
  position: relative;
  z-index: 10;
}

.search-bar-wrap {
  max-width: 800px;
  margin: 0 auto;
  box-shadow: 0 10px 30px rgba(0,0,0,0.1);
  border-radius: 50px;
}

.symptom-tags { text-align: center; }

.symptom-chip {
  border-color: #e0e0e0 !important;
  color: #4A2E6B !important;
  cursor: pointer;
  transition: all 0.2s;
}
.symptom-chip:hover {
  background: #f4f1f8;
  border-color: #4A2E6B !important;
}

/* ── Book Promo ── */
.book-promo-banner {
  background: linear-gradient(135deg, #1a0f2e 0%, #2E1B4E 100%);
  border-radius: 24px;
  color: white;
  box-shadow: 0 15px 40px rgba(0,0,0,0.2);
}

.book-image {
  width: auto;
  height: 300px;
  border-radius: 8px;
  box-shadow: 0 10px 25px rgba(0,0,0,0.4);
}

.promo-badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  background: rgba(201,162,39,0.15);
  border-radius: 20px;
  padding: 4px 12px;
  font-size: 0.8rem;
  color: #D4A853;
  font-weight: 700;
}

.promo-title { font-size: 2rem; font-weight: 800; }
.promo-subtitle { font-size: 1.15rem; color: #D4A853; font-weight: 700; }
.promo-desc { font-size: 0.95rem; color: rgba(255,255,255,0.8); line-height: 1.7; }

.promo-feature-item {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 0.9rem;
  color: rgba(255,255,255,0.9);
}

/* Diagnosis selector */
.diagnosis-selector {
  background: white;
  border-radius: 16px;
  padding: 20px;
  box-shadow: 0 8px 25px rgba(0,0,0,0.1);
}

.diag-title { font-size: 1.05rem; font-weight: 800; color: #2E1B4E; }

.diag-item {
  background: #f8f9fa;
  border: 1px solid #eee;
  border-radius: 12px;
  padding: 12px 16px;
  margin-bottom: 10px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: space-between;
  transition: all 0.2s;
}

.diag-item:hover { border-color: #D4A853; }
.diag-active {
  border-color: #D4A853 !important;
  background: #fffdf5 !important;
}

.diag-item-inner { display: flex; align-items: center; gap: 12px; }

.diag-icon-wrap {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  background: white;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 2px 8px rgba(0,0,0,0.05);
}

.diag-name { font-size: 0.95rem; font-weight: 800; color: #2E1B4E; }
.diag-desc { font-size: 0.75rem; color: #666; }

/* ── Services ── */
.services-section { background: #fdfbff; }

.service-item {
  padding: 20px 8px;
  transition: transform 0.2s;
}
.service-item:hover { transform: translateY(-4px); }

.section-title {
  font-size: 2rem;
  font-weight: 800;
  color: #2E1B4E;
}

.section-divider {
  width: 60px;
  height: 4px;
  background: #D4A853;
  border-radius: 2px;
}

.service-card {
  background: #fff;
  border-radius: 16px;
  padding: 30px 20px;
  text-align: center;
  transition: all 0.3s;
  height: 100%;
  border: 1px solid #f0f0f0;
}

.service-card:hover {
  transform: translateY(-5px);
  box-shadow: 0 10px 30px rgba(0,0,0,0.08);
}

.service-icon-wrap {
  width: 68px;
  height: 68px;
  border-radius: 50%;
  background: #f4f1f8;
  display: flex;
  align-items: center;
  justify-content: center;
}

.service-icon-img {
  width: auto;
  height: 44px;
}

.service-title { font-size: 0.88rem; font-weight: 800; color: #2E1B4E; margin-bottom: 4px; }
.service-desc { font-size: 0.78rem; color: #666; line-height: 1.5; }

/* ── Body map ── */
.body-map-section { background: #fff; }

.section-sub {
  font-size: 0.95rem;
  color: #666;
  line-height: 1.7;
}

.body-diagram-wrap {
  position: relative;
  display: flex;
  justify-content: center;
}

.body-figure {
  display: flex;
  gap: 40px;
}

.body-view {
  position: relative;
  background: #f9f9f9;
  border-radius: 20px;
  padding: 20px 10px;
  width: 130px;
  display: flex;
  justify-content: center;
  overflow: visible;
}

.body-label {
  position: absolute;
  display: flex;
  align-items: center;
  gap: 6px;
  white-space: nowrap;
}

.label-dot {
  width: 8px;
  height: 8px;
  background: #4A2E6B;
  border-radius: 50%;
  border: 1.5px solid #D4A853;
  flex-shrink: 0;
}

.label-text {
  font-size: 0.72rem;
  padding: 3px 7px;
  background: white;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.1);
  color: #4A2E6B;
  font-weight: 700;
}

.right-label { right: calc(100% + 4px); }
.left-label { left: calc(100% + 4px); }

/* ── Programs carousel ── */
.programs-carousel-wrap {
  position: relative;
  display: flex;
  align-items: center;
  gap: 8px;
}

.carousel-arrow {
  flex-shrink: 0;
  border: 1px solid #eee !important;
  z-index: 2;
}

.programs-section { background: #fdfbff; }
.ai-panel {
  background: white;
  border-radius: 20px;
  box-shadow: 0 10px 40px rgba(0,0,0,0.1);
  overflow: hidden;
}

.ai-panel-header {
  background: #4A2E6B;
  color: white;
  padding: 16px 20px;
  display: flex;
  align-items: center;
  gap: 10px;
  font-weight: 700;
}

.ai-panel-body { padding: 20px; }

.ai-avatar-row { display: flex; align-items: flex-start; gap: 12px; }

.ai-avatar { width: 40px; height: 40px; border-radius: 50%; object-fit: cover; }

.ai-chat-bubble {
  background: #f4f1f8;
  padding: 12px 16px;
  border-radius: 0 12px 12px 12px;
  font-size: 0.85rem;
  color: #333;
}

.ai-chat-bubble p { margin-bottom: 4px; }

.ai-suggestion-chip {
  background: #fff;
  border: 1px solid #eee;
  padding: 8px 12px;
  border-radius: 10px;
  font-size: 0.8rem;
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
  cursor: pointer;
  transition: all 0.2s;
}

.ai-suggestion-chip:hover { border-color: #4A2E6B; background: #fdfbff; }

.ai-input-wrap { padding: 0 20px 20px; }

/* ── Programs ── */

.programs-scroll {
  overflow-x: auto;
  padding-bottom: 20px;
  flex: 1;
  min-width: 0;
}

.programs-scroll::-webkit-scrollbar { height: 6px; }
.programs-scroll::-webkit-scrollbar-thumb { background: #e0e0e0; border-radius: 10px; }

.programs-track {
  display: flex;
  gap: 20px;
  padding: 10px;
}

.program-card {
  min-width: 260px;
  background: white;
  border-radius: 16px;
  overflow: hidden;
  box-shadow: 0 4px 15px rgba(0,0,0,0.06);
  transition: transform 0.3s;
}

.program-card:hover { transform: translateY(-5px); }

.program-img {
  height: 160px;
  position: relative;
}

.program-img img { width: 100%; height: 100%; object-fit: cover; }

.program-badge {
  position: absolute;
  top: 12px;
  right: 12px;
  padding: 4px 10px;
  border-radius: 20px;
  color: white;
  font-size: 0.75rem;
  font-weight: 700;
}

.badge-therapy { background: #4A2E6B; }
.badge-consult { background: #D4A853; }

.play-btn {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  background: rgba(255,255,255,0.2) !important;
  backdrop-filter: blur(5px);
}

.program-info { padding: 16px; }

.program-title { font-size: 1rem; font-weight: 800; color: #2E1B4E; margin-bottom: 4px; }
.program-desc { font-size: 0.85rem; color: #666; line-height: 1.5; height: 40px; overflow: hidden; }

.program-rating { display: flex; align-items: center; gap: 4px; font-size: 0.8rem; margin-top: 8px; font-weight: 700; color: #333; }

.book-link { text-decoration: none; font-size: 0.85rem; font-weight: 800; }

/* ── Trust strip ── */
.trust-strip { background: #4A2E6B; }

.trust-item-col {
  padding: 0 8px !important;
}

.trust-main { font-size: 0.9rem; margin-bottom: 2px; }
.trust-text { font-size: 0.7rem; }

/* Responsive */
@media (max-width: 899px) {
  .hero-figure { display: none; }
  .hero-stats { margin: 16px auto 0; }
  .floating-node { display: none; }
  .body-label { display: none; }
  .body-figure { gap: 10px; }
  .body-view { width: 110px; padding: 15px 8px; }
}
</style>

<template>
  <main class="q-page">
    <span class="quiz-aurora" aria-hidden="true"></span>
    <PageHero eyebrow="Quiz_Kicker" title="Quiz_Title" subtitle="Quiz_Subtitle" />
    <div class="q-inner">
      <!-- ── Step 1: who is this journey for ─────────────────────────────────── -->
      <div v-if="phase === 'who'" class="q-card" v-reveal>
        <div class="q-step-head">
          <h2 class="q-question">{{ t('Quiz_WhoFor') }}</h2>
          <p class="q-question-note">{{ t('Quiz_Who_Sub') }}</p>
        </div>

        <div class="q-who-pick">
          <button
            type="button"
            class="q-who-card pressable"
            :class="{ active: forWhom === 'self' }"
            :aria-pressed="forWhom === 'self'"
            @click="forWhom = 'self'"
          >
            <span class="q-who-ico"><v-icon size="22">mdi-account-outline</v-icon></span>
            <span class="q-who-meta">
              <strong>{{ t('Quiz_For_Self') }}</strong>
            </span>
            <v-icon v-if="forWhom === 'self'" class="q-who-check" size="20">mdi-check-circle</v-icon>
          </button>

          <button
            v-for="m in familyMembers"
            :key="m.id"
            type="button"
            class="q-who-card pressable"
            :class="{ active: forWhom === m.id }"
            :aria-pressed="forWhom === m.id"
            :data-member="m.id"
            @click="forWhom = m.id"
          >
            <span class="q-who-ico"><v-icon size="22">mdi-account-heart-outline</v-icon></span>
            <span class="q-who-meta">
              <strong>{{ m.name }}</strong>
              <small>{{ t('Family_Relation_' + m.relation) }}</small>
            </span>
            <v-icon v-if="forWhom === m.id" class="q-who-check" size="20">mdi-check-circle</v-icon>
          </button>

          <router-link to="/family" class="q-who-card q-who-card--add pressable">
            <span class="q-who-ico q-who-ico--add"><v-icon size="22">mdi-account-plus-outline</v-icon></span>
            <span class="q-who-meta">
              <strong>{{ t('Quiz_Who_Add') }}</strong>
              <small>{{ t('Quiz_Who_Choose') }}</small>
            </span>
            <v-icon class="q-who-arrow" size="20">mdi-chevron-right</v-icon>
          </router-link>
        </div>

        <p v-if="!familyMembers.length" class="q-empty-note">
          <v-icon size="16" class="q-empty-ico">mdi-information-outline</v-icon>
          {{ t('Quiz_Who_NobodyYet') }}
        </p>

        <div class="q-actions">
          <span class="q-actions-spacer"></span>
          <button type="button" class="q-next q-next--ready pressable" @click="startQuestions">
            {{ t('Quiz_Start') }}
            <v-icon end size="18">mdi-arrow-right</v-icon>
          </button>
        </div>
      </div>

      <!-- ── Step 2: the questions ──────────────────────────────────────────── -->
      <div v-else-if="phase === 'questions'" class="q-card" v-reveal>
        <div class="q-progress" role="progressbar" :aria-valuenow="step + 1" :aria-valuemin="1" :aria-valuemax="questions.length" :aria-label="t('Quiz_Step', { current: step + 1, total: questions.length })">
          <div class="q-progress-bar" :style="{ width: progressPct + '%' }"></div>
        </div>
        <div class="q-step-count">
          <span>{{ t('Quiz_Step', { current: step + 1, total: questions.length }) }}</span>
          <span class="q-step-for">{{ t('Quiz_Plan_For', { name: forTitle }) }}</span>
        </div>

        <div class="q-step-head">
          <p class="q-step-kicker">{{ t('Quiz_Step', { current: step + 1, total: questions.length }) }}</p>
          <h2 class="q-question" :key="'q' + step">{{ questions[step].text }}</h2>
        </div>

        <div class="q-options" :key="'opt' + step" role="radiogroup" :aria-label="questions[step].text">
          <button
            v-for="(opt, i) in questions[step].options"
            :key="opt.value"
            type="button"
            role="radio"
            class="q-option pressable stagger-in-scale"
            :class="{ selected: currentAnswer === opt.value }"
            :aria-checked="currentAnswer === opt.value"
            :style="{ '--i': Math.min(i, 8) }"
            @click="select(opt.value)"
          >
            <span v-if="opt.icon" class="q-option-ico"><v-icon size="20">{{ opt.icon }}</v-icon></span>
            <span class="q-option-label">{{ opt.label }}</span>
            <v-icon v-if="currentAnswer === opt.value" class="q-option-check" size="20">mdi-check-circle</v-icon>
          </button>
        </div>

        <p v-if="showValidation" class="q-error" role="alert">
          <v-icon size="16">mdi-alert-circle-outline</v-icon>
          {{ t('Quiz_PickOne') }}
        </p>

        <div class="q-actions">
          <button type="button" class="q-back pressable" @click="goBack">
            <v-icon :class="{ 'q-flip-rtl': isRtl }" size="16">mdi-arrow-left</v-icon>
            {{ t('Quiz_Back') }}
          </button>
          <button
            type="button"
            class="q-next pressable"
            :class="{ 'q-next--ready': !!currentAnswer }"
            :aria-disabled="!currentAnswer"
            @click="goNext"
          >
            {{ isLastStep ? t('Quiz_See_Suggestion') : t('Quiz_Next') }}
            <v-icon end size="18">mdi-arrow-right</v-icon>
          </button>
        </div>

        <p class="q-saved-note">
          <v-icon size="14">mdi-content-save-outline</v-icon>
          {{ t('Quiz_Who_Saved') }}
        </p>
      </div>

      <!-- ── Step 3: the suggestion ─────────────────────────────────────────── -->
      <div v-else class="q-result" v-reveal>
        <span class="q-result-ico"><v-icon size="36" color="white">mdi-lightbulb-on</v-icon></span>
        <h2 class="q-result-title">{{ t('Quiz_Result_Title') }}</h2>
        <p class="q-result-sub">{{ t('Quiz_Plan_For', { name: forTitle }) }}</p>

        <div class="q-reco">
          <router-link
            v-for="(r, i) in recommendations"
            :key="r.slug"
            :to="`/symptoms/${r.slug}`"
            class="q-reco-item pressable stagger-in"
            :style="{ '--i': i }"
          >
            <v-icon size="18" class="q-reco-ico">{{ r.icon }}</v-icon>
            <div>
              <strong>{{ r.title }}</strong>
              <p>{{ r.summary }}</p>
            </div>
            <v-icon class="q-reco-arrow">mdi-chevron-right</v-icon>
          </router-link>
        </div>

        <div class="q-actions q-actions--center">
          <button type="button" class="q-back pressable" @click="phase = 'questions'; step = questions.length - 1">
            <v-icon :class="{ 'q-flip-rtl': isRtl }" size="16">mdi-arrow-left</v-icon>
            {{ t('Quiz_Back') }}
          </button>
        </div>

        <div class="q-result-actions">
          <v-btn :to="bookTarget" color="primary" elevation="0" size="large" class="pressable">
            {{ t('Quiz_Book') }}
            <v-icon end>mdi-calendar-check</v-icon>
          </v-btn>
          <v-btn to="/body" variant="outlined" color="primary" size="large" class="pressable">
            {{ t('Quiz_ExploreBody') }}
          </v-btn>
          <v-btn variant="text" color="primary" size="large" @click="restart" class="pressable">
            {{ t('Quiz_Restart') }}
          </v-btn>
        </div>
      </div>
    </div>
  </main>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import PageHero from '@/components/layout/PageHero.vue';
import { TOPICS, LangCode } from '@/data/wellness';
import { QUIZ_QUESTIONS, quizRecommendations } from '@/data/quiz';
import { useFamilyStore } from '@/stores/family';

const { t, locale } = useI18n();
const currentLocale = computed(() => (locale.value as LangCode) || 'en');
const isRtl = computed(() => locale.value === 'ar');

const family = useFamilyStore();
const familyMembers = computed(() => family.members);

type Phase = 'who' | 'questions' | 'result';
const STORAGE_KEY = 'orkod-quiz-v1';

interface SavedQuiz {
  phase: Phase;
  step: number;
  answers: Record<string, string>;
  forWhom: string;
}

function loadSaved(): SavedQuiz | null {
  if (typeof localStorage === 'undefined') return null;
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return null;
    const parsed = JSON.parse(raw) as SavedQuiz;
    // Guard against a stale shape from an older build. `answers` is a
    // Record<string, string>, so it must be checked as a plain object.
    if (!parsed || typeof parsed.answers !== 'object' || parsed.answers === null || Array.isArray(parsed.answers)) {
      return null;
    }
    if (!(['who', 'questions', 'result'] as string[]).includes(parsed.phase)) return null;
    if (typeof parsed.step !== 'number' || parsed.step < 0) parsed.step = 0;
    if (parsed.step > QUIZ_QUESTIONS.length - 1) parsed.phase = 'result';
    if (typeof parsed.forWhom !== 'string' || !parsed.forWhom) parsed.forWhom = 'self';
    return parsed;
  } catch {
    return null;
  }
}

const saved = loadSaved();

const phase = ref<Phase>(saved?.phase ?? 'who');
const step = ref<number>(saved?.step ?? 0);
const answers = ref<Record<string, string>>(saved?.answers ?? {});
const forWhom = ref<string>(saved?.forWhom ?? 'self');
const showValidation = ref(false);

watch([phase, step, answers, forWhom], () => {
  if (typeof localStorage === 'undefined') return;
  const payload: SavedQuiz = {
    phase: phase.value,
    step: step.value,
    answers: { ...answers.value },
    forWhom: forWhom.value,
  };
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(payload));
  } catch {
    /* private mode / quota — the quiz still works, it just will not resume */
  }
}, { deep: true });

const forTitle = computed(() => {
  if (forWhom.value === 'self') return t('Quiz_For_Self');
  const member = family.members.find((m) => m.id === forWhom.value);
  return member ? member.name : t('Quiz_For_Self');
});

const bookTarget = computed(() => {
  const slug = recommendations.value[0]?.slug || 'back-pain';
  const query = forWhom.value !== 'self' ? `?for=${encodeURIComponent(forWhom.value)}` : '';
  return `/specialty/${slug}${query}`;
});

interface QOption {
  value: string;
  label: string;
  icon?: string;
}
interface Question {
  text: string;
  options: QOption[];
}

const questions = computed<Question[]>(() =>
  QUIZ_QUESTIONS.map((q) => ({
    text: t(q.textKey),
    options: q.options.map((opt) => ({
      value: opt.value,
      label: t(opt.labelKey),
      icon: opt.icon,
    })),
  }))
);

const currentQuestionId = computed(() => QUIZ_QUESTIONS[step.value]?.id ?? '');
const currentAnswer = computed(() => answers.value[currentQuestionId.value] ?? '');
const isLastStep = computed(() => step.value >= questions.value.length - 1);

/** Counts the question the user is looking at, so the bar is never empty. */
const progressPct = computed(() =>
  Math.round(((step.value + 1) / questions.value.length) * 100)
);

const recommendations = computed(() => {
  const slugs = quizRecommendations(answers.value);
  return slugs
    .map((slug) => {
      const topic = TOPICS.find((tp) => tp.slug === slug);
      if (!topic) return null;
      const content = topic.content[currentLocale.value] || topic.content.en;
      return {
        slug,
        icon: topic.icon,
        title: content.title,
        summary: content.summary,
      };
    })
    .filter((x): x is NonNullable<typeof x> => x !== null);
});

function startQuestions() {
  phase.value = 'questions';
  showValidation.value = false;
}

function select(value: string) {
  answers.value[currentQuestionId.value] = value;
  showValidation.value = false;
}

function goBack() {
  showValidation.value = false;
  if (step.value > 0) {
    step.value--;
  } else {
    phase.value = 'who';
  }
}

function goNext() {
  if (!currentAnswer.value) {
    showValidation.value = true;
    return;
  }
  showValidation.value = false;
  if (isLastStep.value) {
    phase.value = 'result';
  } else {
    step.value++;
  }
}

function restart() {
  answers.value = {};
  step.value = 0;
  forWhom.value = 'self';
  phase.value = 'who';
  showValidation.value = false;
  if (typeof localStorage !== 'undefined') localStorage.removeItem(STORAGE_KEY);
}
</script>

<style scoped lang="scss">
.q-page {
  position: relative;
  background: var(--color-background);
  color: var(--color-text-primary);
  min-height: 70svh;
  padding: 0 0 70px;
}

.q-inner {
  width: min(100% - 48px, 760px);
  margin-inline: auto;
  padding-top: 44px;
}

.q-card {
  background: var(--color-surface);
  border: 1px solid color-mix(in srgb, var(--color-primary-darken) 10%, transparent);
  border-radius: 3px;
  padding: 34px;
}

.q-progress {
  height: 6px;
  border-radius: 999px;
  background: color-mix(in srgb, var(--color-primary-darken) 10%, transparent);
  overflow: hidden;
}

.q-progress-bar {
  height: 100%;
  border-radius: 999px;
  background: linear-gradient(90deg, var(--color-primary), var(--color-primary-darken));
  transition: width 420ms var(--ease-out);
}

.q-step-count {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  justify-content: space-between;
  gap: 6px;
  margin-top: 10px;
  font-size: 12.5px;
  color: var(--color-text-muted);
}

.q-step-for {
  font-weight: 600;
  color: var(--color-primary);
}

.q-step-head {
  margin: 22px 0 18px;
}

.q-step-kicker {
  margin: 0 0 8px;
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: var(--color-primary);
}

html[dir='rtl'] .q-step-kicker { letter-spacing: normal; }

.q-question {
  margin: 0;
  font-size: clamp(21px, 2.5vw, 28px);
  font-weight: 600;
  line-height: 1.25;
  color: var(--color-text-primary);
  text-wrap: balance;
  animation: fade-in-up 420ms var(--ease-out) both;
}

html[dir="ltr"] .q-question {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

.q-question-note {
  margin: 8px 0 0;
  font-size: 14px;
  color: var(--color-text-muted);
  line-height: 1.55;
}

.q-options {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 12px;
}

.q-option {
  display: flex;
  align-items: center;
  gap: 12px;
  min-height: 56px;
  padding: 16px 18px;
  border-radius: 12px;
  border: 1px solid color-mix(in srgb, var(--color-primary-darken) 14%, transparent);
  background: var(--color-surface);
  color: var(--color-text-primary);
  font-size: 15px;
  font-weight: 600;
  cursor: pointer;
  text-align: start;
  transition: border-color 150ms var(--ease-out), background 150ms var(--ease-out),
    transform 150ms var(--ease-out), box-shadow 150ms var(--ease-out);

  &:hover {
    border-color: color-mix(in srgb, var(--color-green) 45%, transparent);
    background: var(--color-background);
  }

  &:focus-visible {
    outline: 2px solid var(--color-primary);
    outline-offset: 2px;
  }

  &.selected {
    border-color: var(--color-primary);
    background: color-mix(in srgb, var(--color-green) 10%, transparent);
    box-shadow: 0 0 0 1px color-mix(in srgb, var(--color-green) 18%, transparent) inset;
  }
}

.q-option-label {
  flex: 1;
  line-height: 1.35;
}

.q-option-ico {
  flex: none;
  width: 40px;
  height: 40px;
  display: grid;
  place-items: center;
  border-radius: 10px;
  background: color-mix(in srgb, var(--color-green) 10%, transparent);
  color: var(--color-primary);
}

.q-option.selected .q-option-ico {
  background: var(--color-primary);
  color: var(--color-surface);
}

.q-option-check {
  flex: none;
  color: var(--color-primary);
}

/* ── who-is-this-for ─────────────────────────────────────────────────────── */
.q-who-pick {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.q-who-card {
  display: flex;
  align-items: center;
  gap: 14px;
  width: 100%;
  padding: 14px 16px;
  border-radius: 3px;
  border: 1px solid color-mix(in srgb, var(--color-primary-darken) 12%, transparent);
  background: transparent;
  text-decoration: none;
  color: var(--color-text-primary);
  cursor: pointer;
  text-align: start;
  transition: border-color 150ms var(--ease-out), background 150ms var(--ease-out),
    transform 150ms var(--ease-out);

  &:hover {
    border-color: var(--color-primary);
    transform: translateY(-1px);
  }

  &:focus-visible {
    outline: 2px solid var(--color-primary);
    outline-offset: 2px;
  }

  &.active {
    border-color: var(--color-primary);
    background: color-mix(in srgb, var(--color-green) 10%, transparent);
  }
}

.q-who-ico {
  flex: none;
  width: 42px;
  height: 42px;
  display: grid;
  place-items: center;
  border-radius: 3px;
  background: linear-gradient(135deg, var(--color-primary-darken), var(--color-primary));
  color: var(--color-surface);
}

.q-who-ico--add {
  background: transparent;
  border: 1px dashed color-mix(in srgb, var(--color-green) 60%, transparent);
  color: var(--color-primary);
}

.q-who-meta {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;

  strong {
    font-size: 15.5px;
  }

  small {
    font-size: 12.5px;
    color: var(--color-text-muted);
  }
}

.q-who-check {
  flex: none;
  color: var(--color-primary);
}

.q-who-arrow {
  flex: none;
  color: var(--color-text-muted);
}

.q-empty-note {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 14px 0 0;
  font-size: 13.5px;
  color: var(--color-text-muted);
}

.q-empty-ico {
  flex: none;
}

/* ── actions ─────────────────────────────────────────────────────────────── */
.q-actions {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-top: 24px;
}

.q-actions--center {
  justify-content: center;
}

.q-actions-spacer {
  flex: 1;
}

.q-back {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 44px;
  padding: 10px 16px;
  border-radius: 2px;
  background: none;
  border: 1px solid transparent;
  color: var(--color-text-secondary);
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: color 150ms var(--ease-out), background 150ms var(--ease-out);

  &:hover {
    color: var(--color-primary);
    background: color-mix(in srgb, var(--color-green) 10%, transparent);
  }

  &:focus-visible {
    outline: 2px solid var(--color-primary);
    outline-offset: 2px;
  }
}

.q-flip-rtl {
  transform: scaleX(-1);
}

.q-next {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  min-height: 48px;
  padding: 12px 24px;
  border-radius: 12px;
  border: none;
  background: transparent;
  color: var(--color-text-secondary);
  font-size: 15px;
  font-weight: 700;
  cursor: pointer;
  opacity: 0.9;
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--color-primary-darken) 16%, transparent);
  transition: background 180ms var(--ease-out), color 180ms var(--ease-out),
    transform 180ms var(--ease-out), box-shadow 180ms var(--ease-out), opacity 180ms var(--ease-out);

  &--ready {
    background: linear-gradient(135deg, var(--color-primary-darken), var(--color-primary));
    color: var(--color-surface);
    cursor: pointer;
    opacity: 1;
    box-shadow: 0 10px 22px -12px color-mix(in srgb, var(--color-forest-deep) 45%, transparent);
  }

  &--ready:hover {
    background: linear-gradient(135deg, var(--color-forest-deep), var(--color-primary-darken));
  }

  &:focus-visible {
    outline: 2px solid var(--color-primary);
    outline-offset: 2px;
  }
}

.q-error {
  display: flex;
  align-items: center;
  gap: 7px;
  margin: 14px 0 0;
  font-size: 13.5px;
  font-weight: 600;
  color: var(--color-error, #C62828);
}

.q-saved-note {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  margin: 18px 0 0;
  font-size: 12.5px;
  color: var(--color-text-muted);
}

/* ── result ──────────────────────────────────────────────────────────────── */
.q-result {
  text-align: center;
}

.q-result-ico {
  width: 76px;
  height: 76px;
  margin: 0 auto;
  display: grid;
  place-items: center;
  border-radius: 50%;
  background: linear-gradient(135deg, var(--color-primary), var(--color-primary));
  box-shadow: 0 16px 40px color-mix(in srgb, var(--color-green) 40%, transparent);
  animation: scale-in 520ms var(--ease-spring) both, float-gentle 5.5s ease-in-out 520ms infinite;
}

.q-result-title {
  margin: 20px 0 6px;
  font-size: 27px;
  font-weight: 500;
}

html[dir="ltr"] .q-result-title {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

.q-result-sub {
  color: var(--color-text-secondary);
  margin: 0 0 26px;
  font-weight: 600;
}

.q-reco {
  display: flex;
  flex-direction: column;
  gap: 12px;
  text-align: start;
}

.q-reco-item {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 18px;
  border-radius: 3px;
  background: var(--color-surface);
  border: 1px solid color-mix(in srgb, var(--color-primary-darken) 10%, transparent);
  text-decoration: none;
  color: var(--color-text-primary);
  transition: border-color 150ms var(--ease-out), transform 150ms var(--ease-out);

  &:hover {
    border-color: color-mix(in srgb, var(--color-green) 50%, transparent);
    transform: translateY(-2px);
  }

  &:focus-visible {
    outline: 2px solid var(--color-primary);
    outline-offset: 2px;
  }

  strong {
    font-size: 16px;
  }

  p {
    margin: 3px 0 0;
    font-size: 13px;
    color: var(--color-text-secondary);
    line-height: 1.5;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }
}

.q-reco-ico {
  flex: none;
  width: 44px;
  height: 44px;
  padding: 11px;
  border-radius: 3px;
  background: color-mix(in srgb, var(--color-green) 12%, transparent);
  color: var(--color-primary);
}

.q-reco-arrow {
  margin-inline-start: auto;
  color: var(--color-text-secondary);
}

.q-result-actions {
  display: flex;
  gap: 12px;
  justify-content: center;
  flex-wrap: wrap;
  margin-top: 26px;
}

@media (max-width: 599px) {
  .q-card {
    padding: 22px 18px;
  }

  .q-options {
    grid-template-columns: 1fr;
  }

  .q-actions {
    flex-direction: column-reverse;
    align-items: stretch;
  }

  .q-back,
  .q-next {
    justify-content: center;
    width: 100%;
  }
}

.quiz-aurora {
  position: absolute;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  opacity: 0.4;
  background: radial-gradient(circle at 20% 30%, var(--color-green), transparent 40%),
    radial-gradient(circle at 80% 70%, var(--color-gold), transparent 40%),
    radial-gradient(circle at 40% 20%, var(--color-lavender), transparent 50%);
  filter: blur(56px);
  animation: drifting 28s ease-in-out infinite alternate;
}

@keyframes drifting {
  from {
    transform: translate(0, 0) scale(1);
  }
  to {
    transform: translate(24px, 36px) scale(1.1);
  }
}

@media (prefers-reduced-motion: reduce) {
  .quiz-aurora {
    animation: none;
  }
}
</style>

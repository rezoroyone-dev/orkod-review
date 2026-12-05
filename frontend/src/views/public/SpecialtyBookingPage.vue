<template>
  <main class="sb-page">
    <PageHero
      :eyebrow="confirmed ? undefined : 'Booking_Kicker'"
      :title-text="topicTitle"
      :subtitle="confirmed ? undefined : 'Booking_Subtitle'"
      back-to="/booking"
      back-label="Nav_Home"
    />

    <div v-if="specialtyInfo && specialtyInfo.healerCount === 0" class="sb-notice">
      <v-icon size="20" color="warning">mdi-account-clock-outline</v-icon>
      <span>{{ t('Booking_NoHealers') }}</span>
    </div>

    <div v-if="!confirmed" class="sb-inner">
      <!-- Progress indicator -->
      <div class="sb-progress">
        <div class="sb-progress-line">
          <div class="sb-progress-fill" :style="{ width: progressPct + '%' }"></div>
        </div>
        <div class="sb-progress-steps">
          <button
            type="button"
            class="sb-progress-step"
            :class="{ active: stepIndex === 0, done: stepIndex > 0 }"
            :aria-current="stepIndex === 0 ? 'step' : undefined"
            disabled
          >
            <span class="sb-progress-num">1</span>
            <span class="sb-progress-label">{{ t('Booking_StepDate_Label') }}</span>
          </button>
          <button
            type="button"
            class="sb-progress-step"
            :class="{ active: stepIndex === 1, done: stepIndex > 1 }"
            :aria-current="stepIndex === 1 ? 'step' : undefined"
            disabled
          >
            <span class="sb-progress-num">2</span>
            <span class="sb-progress-label">{{ t('Booking_StepTime_Label') }}</span>
          </button>
          <button
            type="button"
            class="sb-progress-step"
            :class="{ active: stepIndex === 2, done: stepIndex > 2 }"
            :aria-current="stepIndex === 2 ? 'step' : undefined"
            disabled
          >
            <span class="sb-progress-num">3</span>
            <span class="sb-progress-label">{{ t('Booking_StepForm_Label') }}</span>
          </button>
        </div>
      </div>

      <section class="sb-card" v-if="stepIndex === 0">
        <header class="sb-card-head">
          <span class="sb-step-badge">1</span>
          <div>
            <h2 class="sb-card-title">{{ t('Booking_StepDate_Title') }}</h2>
            <p class="sb-card-note">{{ t('Booking_StepDate_Note') }}</p>
          </div>
        </header>

        <div class="sb-dates">
          <button
            v-for="d in days"
            :key="d.iso"
            type="button"
            class="sb-date"
            :class="{ active: d.iso === date }"
            :aria-selected="d.iso === date"
            @click="onPickDate(d.iso)"
          >
            <span class="sb-date-wd">{{ d.weekday }}</span>
            <span class="sb-date-num">{{ d.day }}</span>
            <span class="sb-date-mon">{{ d.month }}</span>
          </button>
        </div>
      </section>

      <section
        v-if="stepIndex === 1"
        class="sb-card"
      >
        <header class="sb-card-head">
          <span class="sb-step-badge">2</span>
          <div>
            <h2 class="sb-card-title">{{ t('Booking_StepTime_Title') }}</h2>
            <p class="sb-card-note">{{ t('Booking_StepTime_Note') }}</p>
          </div>
        </header>

        <div v-if="!date" class="sb-empty-state">
          <v-icon size="24" color="muted">mdi-calendar-clock-outline</v-icon>
          <p>{{ t('Booking_PickDateFirst') }}</p>
        </div>
        <div v-else-if="loadingSlots" class="sb-empty-state">
          <div class="sb-loader"></div>
          <p>{{ t('Booking_Loading') }}</p>
        </div>
        <div v-else-if="slots.length === 0" class="sb-empty-state">
          <v-icon size="24" color="warning">mdi-clock-outline</v-icon>
          <p>{{ t('Booking_NoSlots') }}</p>
        </div>
        <div v-else class="sb-times">
          <button
            v-for="s in slots"
            :key="s.start"
            type="button"
            class="sb-time"
            :class="{ active: picked?.start === s.start }"
            :aria-selected="picked?.start === s.start"
            @click="picked = s"
          >
            <strong class="sb-time-label">{{ timeLabel(s.start) }}</strong>
            <span class="sb-time-meta">{{ s.healers.length }} {{ t('Booking_Healers') }}</span>
          </button>
        </div>
      </section>

      <section
        v-if="stepIndex === 2"
        class="sb-card sb-card--form"
      >
        <header class="sb-card-head">
          <span class="sb-step-badge">3</span>
          <div>
            <h2 class="sb-card-title">{{ t('Booking_StepForm_Title') }}</h2>
            <p class="sb-card-note">{{ t('Booking_StepForm_Note') }}</p>
          </div>
        </header>

        <form class="sb-form" @submit.prevent="onPrimaryAction">
          <div class="sb-field-group">
            <v-text-field
              v-model="form.firstName"
              :label="t('Booking_FirstName')"
              density="comfortable"
              variant="outlined"
              required
              :rules="[rules.required]"
            />
            <v-text-field
              v-model="form.lastName"
              :label="t('Booking_LastName')"
              density="comfortable"
              variant="outlined"
            />
          </div>

          <div class="sb-field-group">
            <v-text-field
              v-model="form.phone"
              :label="t('Booking_Phone')"
              density="comfortable"
              variant="outlined"
              type="tel"
              :rules="[rules.required]"
            />
            <v-text-field
              v-model="form.email"
              :label="t('Booking_Email_Opt')"
              density="comfortable"
              variant="outlined"
              type="email"
            />
          </div>

          <div class="sb-summary-card">
            <h3 class="sb-summary-title">{{ t('Booking_Summary') }}</h3>
            <div class="sb-sum-row">
              <span>{{ t('Booking_Summary_Session') }}</span>
              <strong>{{ topicTitle }}</strong>
            </div>
            <div class="sb-sum-row">
              <span>{{ t('Booking_Summary_When') }}</span>
              <strong>{{ picked ? `${dateLabel} · ${timeLabel(picked.start)}` : '—' }}</strong>
            </div>
            <div class="sb-sum-row">
              <span>{{ t('Booking_Summary_Assigned') }}</span>
              <strong>{{ t('Booking_Assigned_Auto') }}</strong>
            </div>
            <div v-if="sessionPrice > 0" class="sb-sum-row sb-fee-row">
              <span>{{ t('Booking_Summary_Fee') }}</span>
              <strong>{{ t('Currency') }}{{ sessionPriceToFixed }}</strong>
            </div>
            <div class="sb-sum-row">
              <span>{{ t('Booking_Summary_Payment') }}</span>
              <strong class="sb-muted">{{ t('Booking_Payment_Placeholder') }}</strong>
            </div>
          </div>

          <div class="sb-consent">
            <v-checkbox
              v-model="form.consent"
              :label="t('Booking_Consent')"
              density="comfortable"
              color="primary"
              hide-details
              required
            />
            <p class="sb-consent-note">{{ t('Booking_Consent_Note') }}</p>
          </div>

          <div v-if="payStep" class="sb-pay-panel">
            <span class="sb-pay-title">{{ t('Booking_Pay_Title') }}</span>
            <div class="sb-pay-summary">
              <div class="sb-sum-row">
                <span>{{ t('Booking_Summary_Session') }}</span>
                <strong>{{ topicTitle }}</strong>
              </div>
              <div class="sb-sum-row">
                <span>{{ t('Booking_Summary_When') }}</span>
                <strong>{{ picked ? `${dateLabel} · ${timeLabel(picked.start)}` : '—' }}</strong>
              </div>
              <div v-if="sessionPrice > 0" class="sb-sum-row sb-fee-row">
                <span>{{ t('Booking_Summary_Fee') }}</span>
                <strong>{{ t('Currency') }}{{ sessionPriceToFixed }}</strong>
              </div>
            </div>
            <p class="sb-pay-note">{{ t('Booking_Pay_Note') }}</p>
            <p class="sb-pay-demo">{{ t('Booking_Pay_Demo') }}</p>
            <div v-if="isDemonstrationMode" class="sb-demo-banner">
              <v-icon size="14">mdi-flask-outline</v-icon>
              <span>{{ t('Booking_Pay_Demo') }}</span>
            </div>
          </div>

          <div class="sb-actions">
            <button
              v-if="payStep"
              type="button"
              class="sb-btn sb-btn--ghost"
              @click="payStep = false"
            >
              {{ t('Booking_Pay_Back') }}
            </button>
            <button
              type="submit"
              class="sb-btn sb-btn--primary"
              :disabled="!canSubmit || submitting"
              :class="{ 'sb-btn--gold': payStep }"
            >
              <span v-if="submitting">
                <v-progress-circular indeterminate color="white" size="18" width="2" />
                {{ t('Booking_Processing') }}
              </span>
              <span v-else-if="payStep">
                {{ t('Booking_Pay_Button', { amount: t('Currency') + sessionPriceToFixed }) }}
              </span>
              <span v-else>
                {{ t('Booking_ToPayment') }}
                <v-icon end size="15">mdi-credit-card-outline</v-icon>
              </span>
            </button>
          </div>

          <p v-if="errorMsg" class="sb-error">{{ friendlyError }}</p>
        </form>
      </section>
    </div>

    <div v-else class="sb-done" v-reveal>
      <div class="sb-done-ico">
        <v-icon size="44" color="white">mdi-check</v-icon>
      </div>
      <h2 class="sb-done-title">{{ t('Booking_Done_Title') }}</h2>
      <p class="sb-done-sub">{{ t('Booking_Done_Sub') }}</p>

      <div class="sb-done-card">
        <div class="sb-sum-row">
          <span>{{ t('Booking_Rec_Number') }}</span>
          <strong>#{{ confirmed.id }}</strong>
        </div>
        <div class="sb-sum-row">
          <span>{{ t('Booking_Rec_Healer') }}</span>
          <strong>{{ confirmed.healerName }}</strong>
        </div>
        <div class="sb-sum-row">
          <span>{{ t('Booking_Rec_When') }}</span>
          <strong>{{ confirmed.when }}</strong>
        </div>
        <div class="sb-sum-row">
          <span>{{ t('Booking_Rec_Status') }}</span>
          <strong class="sb-status">{{ confirmed.status }}</strong>
        </div>
      </div>

      <div class="sb-done-actions">
        <button class="sb-btn sb-btn--ghost" @click="router.back()">{{ t('Booking_BackHome') }}</button>
        <router-link to="/body" class="sb-btn sb-btn--primary">{{ t('Booking_Explore') }}</router-link>
      </div>
    </div>
  </main>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';
import PageHero from '@/components/layout/PageHero.vue';
import { TOPICS, LangCode } from '@/data/wellness';
import { useFamilyStore } from '@/stores/family';
import SpecialtyService, {
  PublicSlot,
  PublicSpecialty,
  SpecialtyBookingWithPaymentResult,
} from '@/services/SpecialtyService';
import { paymentProvider } from '@/services/PaymentProvider';

const route = useRoute();
const router = useRouter();
const { t, locale } = useI18n();
const family = useFamilyStore();

const slug = computed(() => String(route.params.slug || ''));
const currentLocale = computed(() => (locale.value as LangCode) || 'en');

const topicTitle = computed(() => {
  const topic = TOPICS.find((tp) => tp.slug === slug.value);
  if (topic) return topic.content[currentLocale.value]?.title || topic.content.en.title;
  return (
    slug.value
      .split(/[-_]+/)
      .filter(Boolean)
      .map((w) => w.charAt(0).toUpperCase() + w.slice(1))
      .join(' ') || slug.value
  );
});

const rules = {
  required: (v: string) => !!String(v || '').trim() || t('Validation_Required'),
};

const specialtyInfo = ref<PublicSpecialty | null>(null);
const date = ref('');
const slots = ref<PublicSlot[]>([]);
const loadingSlots = ref(false);
const picked = ref<PublicSlot | null>(null);
const submitting = ref(false);
const errorMsg = ref('');
const confirmed = ref<{ id: number; healerName: string; when: string; status: string } | null>(null);
const sessionPrice = ref(0);
const sessionPriceToFixed = computed(() => Number(sessionPrice.value).toFixed(2));
const isDemonstrationMode = computed(() => paymentProvider.isDemonstrationMode());

const form = ref({
  firstName: route.query.for ? prefillName(String(route.query.for)) : '',
  lastName: '',
  phone: '',
  email: '',
  consent: false,
});

function prefillName(memberId: string): string {
  const member = family.members.find((m) => m.id === memberId || m.name === memberId);
  return member ? member.name : memberId;
}

const payStep = ref(false);
const stepIndex = computed(() => {
  if (confirmed.value) return 3;
  if (payStep.value) return 2;
  if (!date.value) return 0;
  if (!picked.value) return 1;
  return 2;
});

const progressPct = computed(() => {
  const steps = [date.value ? 1 : 0, picked.value ? 1 : 0, canSubmit.value && !payStep.value ? 1 : 0, payStep.value ? 1 : 0];
  return Math.round((steps.reduce((a, b) => a + b, 0) / 3) * 100);
});

function onPrimaryAction() {
  if (payStep.value) {
    submit();
  } else if (canSubmit.value) {
    payStep.value = true;
  }
}

watch(
  () => [date.value, picked.value, form.value.firstName, form.value.lastName, form.value.phone, form.value.email, form.value.consent],
  () => {
    payStep.value = false;
  }
);

const tzOffset = -new Date().getTimezoneOffset();

const dayNames = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];
const monthNames = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

const days = computed(() => {
  const out: { iso: string; weekday: string; day: string; month: string }[] = [];
  const today = new Date();
  for (let i = 0; i < 14; i++) {
    const d = new Date(today.getFullYear(), today.getMonth(), today.getDate() + i);
    const iso = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
    out.push({
      iso,
      weekday: dayNames[d.getDay()],
      day: String(d.getDate()).padStart(2, '0'),
      month: monthNames[d.getMonth()],
    });
  }
  return out;
});

const dateLabel = computed(() => {
  const d = days.value.find((x) => x.iso === date.value);
  return d ? `${d.weekday} ${d.day} ${d.month}` : date.value;
});

function timeLabel(iso: string): string {
  try {
    return new Date(iso).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
  } catch {
    return iso;
  }
}

const canSubmit = computed(
  () =>
    form.value.firstName.trim() !== '' &&
    form.value.phone.trim() !== '' &&
    form.value.consent &&
    picked.value !== null &&
    date.value !== ''
);

const friendlyError = computed(() => {
  const map: Record<string, string> = {
    No_healers_available: t('Booking_Err_NoHealers'),
    Already_has_upcoming_booking: t('Booking_Err_Duplicate'),
    Contact_required: t('Booking_Err_Contact'),
    Consent_required: t('Booking_Err_Consent'),
    Invalid_booking_times: t('Booking_Err_Times'),
    Invalid_date_range: t('Booking_Err_Times'),
    Slot_already_booked: t('Booking_Err_Taken'),
    Slot_in_the_past: t('Booking_Err_Past'),
    Specialty_required: t('Booking_Err_Specialty'),
  };
  if (map[errorMsg.value]) return map[errorMsg.value];
  if (/^[A-Za-z][A-Za-z0-9_]*$/.test(errorMsg.value)) return t('Booking_Err_Generic');
  return errorMsg.value;
});

async function loadSlots() {
  if (!date.value || !slug.value) return;
  loadingSlots.value = true;
  picked.value = null;
  try {
    const res = await SpecialtyService.getPublicSlots(slug.value, date.value, tzOffset);
    slots.value = res.slots;
  } catch {
    slots.value = [];
  } finally {
    loadingSlots.value = false;
  }
}

function onPickDate(iso: string) {
  date.value = iso;
  loadSlots();
}

async function submit() {
  if (!picked.value || !canSubmit.value) return;
  submitting.value = true;
  errorMsg.value = '';
  try {
    const slot = picked.value;
    const result: SpecialtyBookingWithPaymentResult = await SpecialtyService.bookSpecialtyWithPayment(
      {
        specialty: slug.value,
        title: topicTitle.value,
        start: slot.start,
        end: slot.end,
        attendees: [
          {
            firstName: form.value.firstName.trim(),
            lastName: form.value.lastName.trim(),
            email: form.value.email.trim(),
            phone: form.value.phone.trim(),
          },
        ],
        consent: form.value.consent,
      },
      sessionPrice.value
    );

    if (result.payment.success) {
      confirmed.value = {
        id: result.booking.booking.id,
        healerName: result.booking.healer?.name || '—',
        when: `${dateLabel.value} · ${timeLabel(slot.start)}`,
        status: result.booking.booking.status,
      };
      slots.value = slots.value.filter((s) => s.start !== slot.start);
    } else {
      errorMsg.value = result.payment.error || t('Booking_Err_Generic');
    }
  } catch (err: unknown) {
    const data = (err as { response?: { data?: { error?: string } } })?.response?.data;
    errorMsg.value = data?.error || t('Booking_Err_Generic');
  } finally {
    submitting.value = false;
  }
}

watch(slug, async () => {
  specialtyInfo.value = null;
  confirmed.value = null;
  date.value = '';
  slots.value = [];
  picked.value = null;
  await fetchSpecialty();
});

async function fetchSpecialty() {
  if (!slug.value) return;
  try {
    const list = await SpecialtyService.getPublicSpecialties();
    specialtyInfo.value = list.find((s) => s.specialty === slug.value) || null;
  } catch {
    specialtyInfo.value = null;
  }
}

async function fetchConfig() {
  try {
    const config = await SpecialtyService.getPublicConfig();
    sessionPrice.value = config.sessionPrice || 0;
  } catch {
    sessionPrice.value = 0;
  }
}

onMounted(() => {
  fetchConfig();
  fetchSpecialty();
  date.value = days.value[0]?.iso || '';
  loadSlots();
});
</script>

<style scoped lang="scss">
.sb-page {
  background: var(--color-background);
  color: var(--color-text-primary);
  min-height: 100vh;
  padding-bottom: 40px;
}

.sb-inner {
  width: min(100% - 48px, 1080px);
  margin-inline: auto;
  padding-top: 24px;
}

.sb-progress {
  margin-bottom: 24px;
}

.sb-progress-line {
  height: 2px;
  background: var(--color-border);
  border-radius: 1px;
  position: relative;
  overflow: hidden;
}

.sb-progress-fill {
  height: 100%;
  background: var(--color-primary);
  border-radius: 1px;
  transition: width 300ms ease;
}

.sb-progress-steps {
  display: flex;
  justify-content: space-between;
  margin-top: 10px;
}

.sb-progress-step {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  background: none;
  border: none;
  padding: 0;
  cursor: default;
  color: var(--color-text-muted);
  font-size: 0.75rem;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
}

.sb-progress-step.active {
  color: var(--color-primary);
}

.sb-progress-step.done {
  color: var(--color-primary-darken);
}

.sb-progress-num {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  display: grid;
  place-items: center;
  font-size: 0.8125rem;
  font-weight: 800;
}

.sb-progress-step.active .sb-progress-num,
.sb-progress-step.done .sb-progress-num {
  background: var(--color-primary);
  border-color: transparent;
  color: var(--color-surface);
}

.sb-progress-label {
  text-align: center;
  line-height: 1.3;
}

.sb-notice {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 14px 16px;
  border-radius: 12px;
  background: color-mix(in srgb, var(--color-secondary) 8%, transparent);
  border: 1px solid color-mix(in srgb, var(--color-secondary) 20%, transparent);
  margin-bottom: 20px;
  font-size: 0.875rem;
  color: var(--color-gold-ink);
}

.sb-card {
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: 16px;
  padding: 28px;
  margin-bottom: 20px;
  transition: border-color 180ms ease, box-shadow 180ms ease;
}

.sb-card:hover {
  border-color: color-mix(in srgb, var(--color-primary) 30%, transparent);
}

.sb-card--form {
  padding: 32px;
}

.sb-card-head {
  display: flex;
  gap: 14px;
  align-items: flex-start;
  margin-bottom: 24px;
}

.sb-step-badge {
  flex: none;
  width: 32px;
  height: 32px;
  border-radius: 8px;
  background: color-mix(in srgb, var(--color-primary) 10%, transparent);
  color: var(--color-primary);
  display: grid;
  place-items: center;
  font-weight: 800;
  font-size: 0.9375rem;
}

.sb-card-title {
  margin: 0 0 6px;
  font-size: 1.1875rem;
  font-weight: 800;
  color: var(--color-forest-deep);
  line-height: 1.3;
}

html[dir='ltr'] .sb-card-title {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

html[dir='rtl'] .sb-card-title {
  font-family: var(--font-family-arabic);
  letter-spacing: 0;
}

.sb-card-note {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: 0.875rem;
  line-height: 1.55;
}

.sb-dates {
  display: flex;
  gap: 10px;
  overflow-x: auto;
  padding-bottom: 8px;
  scrollbar-width: none;
}

.sb-dates::-webkit-scrollbar {
  display: none;
}

.sb-date {
  flex: none;
  width: 72px;
  height: 96px;
  border-radius: 12px;
  border: 1px solid var(--color-border);
  background: var(--color-surface);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  cursor: pointer;
  transition: all 160ms ease;
  padding: 10px 6px;
}

.sb-date:hover {
  border-color: var(--color-primary);
}

.sb-date:focus-visible {
  outline: 2px solid var(--color-primary);
  outline-offset: 2px;
}

.sb-date.active {
  background: var(--color-primary);
  border-color: transparent;
  color: var(--color-surface);
}

.sb-date-wd {
  font-size: 0.75rem;
  font-weight: 700;
  opacity: 0.8;
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

.sb-date-num {
  font-size: 1.25rem;
  font-weight: 800;
}

.sb-date-mon {
  font-size: 0.75rem;
  font-weight: 600;
  opacity: 0.8;
}

.sb-times {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
  gap: 10px;
}

.sb-time {
  padding: 14px 12px;
  border-radius: 12px;
  border: 1px solid var(--color-border);
  background: var(--color-surface);
  display: flex;
  flex-direction: column;
  gap: 5px;
  cursor: pointer;
  transition: all 160ms ease;
}

.sb-time:hover {
  border-color: var(--color-primary);
}

.sb-time:focus-visible {
  outline: 2px solid var(--color-primary);
  outline-offset: 2px;
}

.sb-time.active {
  background: var(--color-primary);
  border-color: transparent;
  color: var(--color-surface);
}

.sb-time.active .sb-time-meta {
  color: color-mix(in srgb, var(--color-surface) 70%, transparent);
}

.sb-time-label {
  font-size: 1rem;
  font-weight: 700;
  line-height: 1.3;
}

.sb-time-meta {
  font-size: 0.75rem;
  color: var(--color-text-secondary);
}

.sb-empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 10px;
  padding: 40px 20px;
  color: var(--color-text-secondary);
  text-align: center;
  border-radius: 12px;
  background: color-mix(in srgb, var(--color-border) 10%, transparent);
}

.sb-loader {
  width: 32px;
  height: 32px;
}

.sb-field-group {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
  margin-bottom: 20px;
}

.sb-summary-card {
  margin: 20px 0;
  padding: 20px;
  border-radius: 12px;
  background: var(--color-surface-sage-soft);
  border: 1px solid var(--color-border);
}

.sb-summary-title {
  margin: 0 0 14px;
  font-size: 0.9375rem;
  font-weight: 800;
  color: var(--color-forest-deep);
  text-transform: uppercase;
  letter-spacing: 0.1em;
}

.sb-sum-row {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  padding: 8px 0;
  font-size: 0.875rem;
}

.sb-sum-row span {
  color: var(--color-text-secondary);
}

.sb-sum-row strong {
  color: var(--color-text-primary);
}

.sb-fee-row strong {
  color: var(--color-primary-darken);
  font-weight: 800;
}

.sb-muted {
  color: var(--color-text-secondary);
}

.sb-consent {
  margin: 20px 0;
}

.sb-consent-note {
  margin: 8px 0 0;
  font-size: 0.8125rem;
  color: var(--color-text-secondary);
  line-height: 1.55;
}

.sb-pay-panel {
  margin-top: 24px;
  padding: 20px;
  border-radius: 12px;
  background: color-mix(in srgb, var(--color-secondary) 6%, transparent);
  border: 1px solid color-mix(in srgb, var(--color-secondary) 15%, transparent);
}

.sb-pay-title {
  display: block;
  font-size: 0.8125rem;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.1em;
  color: var(--color-primary-darken);
  margin-bottom: 12px;
}

.sb-pay-summary {
  margin-bottom: 12px;
}

.sb-pay-note {
  margin: 8px 0 4px;
  font-size: 0.8125rem;
  color: var(--color-text-secondary);
}

.sb-pay-demo {
  margin: 0;
  font-size: 0.8125rem;
  font-weight: 600;
  color: var(--color-primary-darken);
}

.sb-demo-banner {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-top: 12px;
  padding: 8px 12px;
  border-radius: 6px;
  background: color-mix(in srgb, var(--color-info) 12%, transparent);
  border: 1px solid color-mix(in srgb, var(--color-info) 30%, transparent);
  color: var(--color-info);
  font-size: 0.75rem;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
}

.sb-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  justify-content: flex-end;
  margin-top: 24px;
}

.sb-btn {
  min-height: 48px;
  padding-inline: 24px;
  border-radius: 10px;
  border: none;
  font: inherit;
  font-size: 0.9375rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 160ms ease;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  text-decoration: none;
  justify-content: center;
}

.sb-btn--primary {
  background: var(--color-primary);
  color: var(--color-surface);
}

.sb-btn--primary:hover:not(:disabled) {
  background: var(--color-primary-darken);
}

.sb-btn--gold {
  background: var(--color-secondary);
  color: var(--color-gold-text);
}

.sb-btn--gold:hover:not(:disabled) {
  background: var(--color-secondary-dark);
}

.sb-btn--ghost {
  border: 1px solid var(--color-border);
  background: transparent;
  color: var(--color-text-primary);
}

.sb-btn--ghost:hover:not(:disabled) {
  border-color: var(--color-primary);
  color: var(--color-primary);
}

.sb-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.sb-btn:focus-visible {
  outline: 2px solid var(--color-primary);
  outline-offset: 2px;
}

.sb-error {
  margin: 12px 0 0;
  font-size: 0.875rem;
  color: var(--color-error);
  line-height: 1.5;
}

.sb-done {
  text-align: center;
  padding: 60px 24px;
}

.sb-done-ico {
  width: 80px;
  height: 80px;
  margin: 0 auto 24px;
  display: grid;
  place-items: center;
  border-radius: 50%;
  background: var(--color-primary);
}

.sb-done-title {
  margin: 0 0 10px;
  font-size: 1.875rem;
  font-weight: 800;
  color: var(--color-forest-deep);
  line-height: 1.25;
}

html[dir='ltr'] .sb-done-title {
  font-family: var(--font-family-display);
  font-optical-sizing: auto;
}

html[dir='rtl'] .sb-done-title {
  font-family: var(--font-family-arabic);
  letter-spacing: 0;
}

.sb-done-sub {
  margin: 0 auto 32px;
  max-width: 460px;
  font-size: 1rem;
  color: var(--color-text-secondary);
  line-height: 1.65;
}

.sb-done-card {
  max-width: 460px;
  margin: 0 auto 32px;
  padding: 24px;
  border-radius: 14px;
  background: var(--color-surface-sage-soft);
  border: 1px solid var(--color-border);
  text-align: left;
}

.sb-done-actions {
  display: flex;
  gap: 12px;
  justify-content: center;
  flex-wrap: wrap;
}

.sb-status {
  text-transform: capitalize;
  color: var(--color-primary-darken);
  font-weight: 700;
}

@media (max-width: 599px) {
  .sb-inner {
    padding: 0 16px 24px;
    width: 100%;
  }

  .sb-card {
    padding: 20px;
    margin-bottom: 16px;
  }

  .sb-card--form {
    padding: 24px;
  }

  .sb-card-head {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }

  .sb-field-group {
    grid-template-columns: 1fr;
  }

  .sb-date {
    width: 64px;
    height: 88px;
  }

  .sb-date-num {
    font-size: 1.125rem;
  }

  .sb-times {
    grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
  }

  .sb-actions {
    justify-content: center;
  }

  .sb-btn {
    width: 100%;
    justify-content: center;
  }

  .sb-done {
    padding: 40px 16px;
  }

  .sb-done-card {
    padding: 20px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .sb-card {
    transition: none;
  }
  .sb-progress-fill {
    transition: none;
  }
}
</style>

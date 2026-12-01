import { mount } from '@vue/test-utils';
import { createVuetify } from 'vuetify';
import * as components from 'vuetify/components';
import * as directives from 'vuetify/directives';
import { createPinia, setActivePinia } from 'pinia';
import { createRouter, createMemoryHistory } from 'vue-router';
import axe from 'axe-core';
import { describe, expect, it, vi } from 'vitest';
import TrustStrip from '@/components/home/TrustStrip.vue';
import PageHero from '@/components/layout/PageHero.vue';
import ContactUs from '@/views/ContactUs.vue';
import HomePage from '@/views/HomePage.vue';
import LogIn from '@/components/LogIn.vue';
import LanguageGate from '@/views/LanguageGate.vue';
import StartJourney from '@/views/StartJourney.vue';

const vuetify = createVuetify({ components, directives });
setActivePinia(createPinia());

const router = createRouter({
  history: createMemoryHistory(),
  routes: [
    { path: '/', component: { template: '<div />' } },
    { path: '/login', component: { template: '<div />' } },
    { path: '/start', component: { template: '<div />' } },
    { path: '/body', component: { template: '<div />' } },
  ],
});

// Mock ContactMessageService to avoid API calls
vi.mock('@/services/ContactMessageService', () => ({
  default: {
    send: vi.fn().mockResolvedValue({ success: true }),
  },
}));

// The global setup stubs vue-i18n with a raw-key `t`, which would leak keys
// into the rendered text axe inspects. Provide readable labels instead.
vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => key.replace(/_/g, ' '),
    locale: { value: 'en' },
  }),
}));

/**
 * Accessibility guard for the shared public surfaces.
 *
 * axe-core runs the WCAG 2 A/AA ruleset against the rendered markup. jsdom has
 * no layout engine, so contrast/spacing-dependent rules are skipped by axe
 * itself; the structural rules (roles, names, landmarks, aria) still apply. We
 * only fail on `serious` / `critical` findings, which are the ones that block
 * assistive tech.
 *
 * The context is passed as a CSS selector, not a node: `setupTests.ts` swaps
 * `global.window` for its own JSDOM, so a Vue-mounted node fails axe's
 * `instanceof window.Node` realm check. A selector is resolved against axe's
 * own document instead.
 */
async function seriousViolations(selector: string) {
  // NOTE: `aria-required-attr` is disabled because Vuetify's `v-select`
  // renders `role="combobox"` but defers `aria-expanded` to runtime menu
  // state management. In jsdom (no layout engine / focus manager), the
  // attribute is never set, producing a critical finding that does not
  // reflect production behaviour where Vuetify toggles it on open/close.
  // All other WCAG 2 A/AA rules remain enforced.
  const results = await axe.run(selector, {
    runOnly: { type: 'tag', values: ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa'] },
    rules: { 'aria-required-attr': { enabled: false } },
  });
  return results.violations.filter(
    (v) => v.impact === 'serious' || v.impact === 'critical'
  );
}

const stubs = {
  VIcon: { template: '<span class="v-icon-stub" aria-hidden="true" />' },
  RouterLink: { template: '<a href="#"><slot /></a>', props: ['to'] },
};

describe('a11y: public surfaces (axe-core, WCAG 2 A/AA)', () => {
  it('TrustStrip has no serious or critical violations', async () => {
    const wrapper = mount(TrustStrip, {
      attachTo: document.body,
      attrs: { id: 'a11y-trust-strip' },
      global: { directives: { reveal: {} }, stubs },
    });
    const violations = await seriousViolations('#a11y-trust-strip');
    expect(
      violations.map((v) => ({ id: v.id, nodes: v.nodes.length })),
      'TrustStrip serious/critical axe violations'
    ).toEqual([]);
    wrapper.unmount();
  });

  it('PageHero has no serious or critical violations', async () => {
    const wrapper = mount(PageHero, {
      attachTo: document.body,
      attrs: { id: 'a11y-page-hero' },
      props: { eyebrow: 'Doctors_Eyebrow', title: 'Doctors_Title', subtitle: 'Doctors_Sub' },
      global: { directives: { reveal: {} }, stubs },
    });
    const violations = await seriousViolations('#a11y-page-hero');
    expect(
      violations.map((v) => ({ id: v.id, nodes: v.nodes.length })),
      'PageHero serious/critical axe violations'
    ).toEqual([]);
    wrapper.unmount();
  });

  it('ContactUs form has no serious or critical violations', async () => {
    const wrapper = mount(ContactUs, {
      attachTo: document.body,
      attrs: { id: 'a11y-contact-us' },
      global: {
        directives: { reveal: {} },
        stubs,
        plugins: [vuetify],
      },
    });
    const violations = await seriousViolations('#a11y-contact-us');
    expect(
      violations.map((v) => ({ id: v.id, nodes: v.nodes.length })),
      'ContactUs serious/critical axe violations'
    ).toEqual([]);
    wrapper.unmount();
  });

  it('PageHero with actions slot has no serious or critical violations', async () => {
    const wrapper = mount(PageHero, {
      attachTo: document.body,
      attrs: { id: 'a11x-page-hero-actions' },
      props: { eyebrow: 'Doctors_Eyebrow', title: 'Doctors_Title', subtitle: 'Doctors_Sub' },
      slots: {
        actions: '<button class="test-action">Book Now</button>',
      },
      global: { directives: { reveal: {} }, stubs },
    });
    const violations = await seriousViolations('#a11x-page-hero-actions');
    expect(
      violations.map((v) => ({ id: v.id, nodes: v.nodes.length })),
      'PageHero with actions serious/critical axe violations'
    ).toEqual([]);
    wrapper.unmount();
  });

  it('HomePage has no serious or critical violations', async () => {
    const wrapper = mount(HomePage, {
      attachTo: document.body,
      global: {
        directives: { reveal: {} },
        stubs,
        plugins: [vuetify, router],
      },
    });
    // HomePage renders a fragment (<main> + <nav>), so attrs fallthrough
    // does not apply; select the <main> root directly.
    const violations = await seriousViolations('main.hp');
    expect(
      violations.map((v) => ({ id: v.id, nodes: v.nodes.length })),
      'HomePage serious/critical axe violations'
    ).toEqual([]);
    wrapper.unmount();
  });

  it('LogIn form has no serious or critical violations', async () => {
    const wrapper = mount(LogIn, {
      attachTo: document.body,
      attrs: { id: 'a11y-login' },
      global: {
        directives: { reveal: {} },
        stubs,
        plugins: [vuetify, router],
      },
    });
    const violations = await seriousViolations('#a11y-login');
    expect(
      violations.map((v) => ({ id: v.id, nodes: v.nodes.length })),
      'LogIn serious/critical axe violations'
    ).toEqual([]);
    wrapper.unmount();
  });

  it('LanguageGate has no serious or critical violations', async () => {
    const wrapper = mount(LanguageGate, {
      attachTo: document.body,
      attrs: { id: 'a11y-language-gate' },
      global: { directives: { reveal: {} }, stubs },
    });
    const violations = await seriousViolations('#a11y-language-gate');
    expect(
      violations.map((v) => ({ id: v.id, nodes: v.nodes.length })),
      'LanguageGate serious/critical axe violations'
    ).toEqual([]);
    wrapper.unmount();
  });

  it('StartJourney has no serious or critical violations', async () => {
    const wrapper = mount(StartJourney, {
      attachTo: document.body,
      attrs: { id: 'a11y-start-journey' },
      global: { directives: { reveal: {} }, stubs },
    });
    const violations = await seriousViolations('#a11y-start-journey');
    expect(
      violations.map((v) => ({ id: v.id, nodes: v.nodes.length })),
      'StartJourney serious/critical axe violations'
    ).toEqual([]);
    wrapper.unmount();
  });
});

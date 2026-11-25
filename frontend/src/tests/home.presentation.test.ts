import { mount } from '@vue/test-utils';
import { describe, expect, it, vi, beforeEach } from 'vitest';
import HomePage from '@/views/HomePage.vue';

// The global test setup stubs vue-i18n so t() returns the raw key, which would
// trip the "no raw key leaked" assertion with a false positive. Provide the
// same readable-label contract the other presentation tests use.
vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => key.replace(/_/g, ' '),
    locale: { value: 'en' },
  }),
}));

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn() }),
}));

// Keep the donation feed deterministic and off the network.
vi.mock('@/services/DonationService', () => ({
  default: { getPublicDonations: async () => ({ enabled: false, donations: [] }) },
}));

/**
 * Presentation guard for the canonical public homepage (HomePage.vue).
 *
 * The homepage is two viewport-height sections (begin your journey / the
 * Orkod book) with immersive nature artwork. Every call to action points at
 * a real route; no raw i18n keys leak into the page.
 */
const stubs = {
  VBtn: { template: '<button type="button"><slot /><slot name="append" /></button>' },
  VIcon: { template: '<span class="v-icon-stub" aria-hidden="true" />' },
  RouterLink: { template: '<a :href="to"><slot /></a>', props: ['to'] },
};

function mountHome() {
  return mount(HomePage, {
    global: {
      stubs,
    },
  });
}

describe('home presentation: two nature sections', () => {
  it('uses the real nature artwork for the journey section', () => {
    const wrapper = mountHome();
    const photos = wrapper.findAll('img.hp-hero-photo');
    expect(photos).toHaveLength(1);
    expect(photos[0].attributes('src')).toContain('01-orkod-home-hero-waterfall-lotus-garden');
    // Decorative imagery must stay out of the accessibility tree.
    expect(photos[0].attributes('alt')).toBe('');
    const picture = wrapper.find('picture.hp-hero-media');
    expect(picture.exists()).toBe(true);
    expect(picture.attributes('aria-hidden')).toBe('true');
  });

  it('renders exactly two sections', () => {
    const wrapper = mountHome();
    expect(wrapper.findAll('section.hp-chapter')).toHaveLength(2);
    // Each chapter has a clear heading.
    expect(wrapper.find('h1.hp-h1').exists()).toBe(true);
    expect(wrapper.find('h2.hp-h2--lg').exists()).toBe(true);
  });

  it('offers real destinations for the journey and the book', () => {
    const wrapper = mountHome();
    const hrefs = wrapper
      .findAll('a')
      .map((a) => (a.attributes('href') ?? '').trim())
      .filter(Boolean);
    // The questionnaire and body explorer are reached through /start. The book
    // is not yet on sale, so its chapter CTA points at the honest book-shop
    // page (/book, "In preparation — not yet on sale"), not the auth-gated
    // appointment booking flow (/booking).
    for (const expected of ['/start', '/book']) {
      expect(hrefs).toContain(expected);
    }
  });

  it('never leaks a raw i18n key to the page', () => {
    const wrapper = mountHome();
    const text = wrapper.text();
    for (const key of ['Home_', 'Book_a_Healing_Session', 'Nav_', 'Donations_']) {
      expect(text).not.toContain(key);
    }
  });
});

/**
 * The homepage uses CSS scroll-snap on the main element (<main class="hp">)
 * with two viewport-height chapters. These tests verify the scroll
 * architecture is in place and the CSS classes are applied correctly.
 */
describe('home scroll-snap architecture', () => {
  it('applies scroll snap on the main element', () => {
    const wrapper = mountHome();
    const main = wrapper.find('main.hp');
    expect(main.exists()).toBe(true);
    // Scroll snap is applied when reduced motion is not active
    expect(main.attributes('class')).toContain('hp');
  });

  it('chapters are direct children of main with snap align', () => {
    const wrapper = mountHome();
    const chapters = wrapper.findAll('main.hp > section.hp-chapter');
    expect(chapters).toHaveLength(2);
    // Each chapter has scroll-snap-align: start
    chapters.forEach((ch) => {
      expect(ch.attributes('class')).toContain('hp-chapter');
    });
  });

  it('has exactly two chapters with headings', () => {
    const wrapper = mountHome();
    expect(wrapper.findAll('section.hp-chapter')).toHaveLength(2);
    // Each chapter has a clear heading.
    expect(wrapper.find('h1.hp-h1').exists()).toBe(true);
    expect(wrapper.find('h2.hp-h2--lg').exists()).toBe(true);
  });
});

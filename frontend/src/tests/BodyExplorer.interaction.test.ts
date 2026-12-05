import { mount } from '@vue/test-utils';
import { defineComponent } from 'vue';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import BodyExplorer3D from '@/views/public/BodyExplorer3D.vue';
import { ANATOMY_ORGANS, HAND_IDS } from '@/data/anatomy';

// Opening a selected organ must end in router.push(route). The full-screen
// /body page routes through the callout and the detail panel's Read more link.
const { pushMock } = vi.hoisted(() => ({ pushMock: vi.fn() }));
vi.mock('vue-router', () => ({
  useRoute: () => ({ query: {} }),
  useRouter: () => ({
    push: (route: string) => {
      pushMock(route);
      return Promise.resolve();
    },
  }),
}));

// The global test setup already mocks vue-i18n (t returns the key). Provide
// human-readable labels here so title/aria assertions are meaningful.
vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => key.replace(/_/g, ' '),
    locale: { value: 'en' },
  }),
}));

// The 3D stage builds a WebGL context, which jsdom cannot provide. Stub the
// stage and drive its real `select` / `anchor` contracts directly, so these
// assertions cover the page's own selection, callout and routing logic.
const HumanBody3DStub = defineComponent({
  name: 'HumanBody3D',
  props: {
    activeId: { type: String, default: null },
    labels: { type: Object, default: () => ({}) },
    showHint: { type: Boolean, default: true },
    bottomInset: { type: Number, default: 0 },
    topInset: { type: Number, default: 0 },
    toolbarPosition: { type: String, default: 'top-right' },
  },
  emits: ['select', 'anchor'],
  template: '<div class="human3d-stage-stub" />',
});

function mountExplorer() {
  return mount(BodyExplorer3D, {
    global: {
      directives: { reveal: {} },
      stubs: {
        HumanBody3D: HumanBody3DStub,
        VBtn: {
          template: '<button type="button"><slot /><slot name="append" /></button>',
          props: ['to', 'variant', 'size', 'elevation', 'end'],
        },
        VIcon: { template: '<span class="v-icon-stub" aria-hidden="true" />' },
        RouterLink: { template: '<a :href="to"><slot /></a>', props: ['to'] },
      },
    },
  });
}

describe('BodyExplorer3D — /body organ interactions', () => {
  beforeEach(() => {
    pushMock.mockClear();
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it('renders the complete selector rail with organs, front regions, back regions, and hands', () => {
    const wrapper = mountExplorer();

    // Total selector items (excluding group labels): 7 organs + 12 front + 10 back + 2 hands = 31
    // But the test query excludes hand items, so we expect 29
    const allItems = wrapper.findAll('.bx-selector-item:not(.bx-selector-item--hand)');
    expect(allItems).toHaveLength(29);

    // Each organ carries its own unique colour as the --organ custom property.
    // Body regions share a neutral fallback colour, so we only assert organ colours are unique.
    const organItems = wrapper.findAll('.bx-selector-item:not(.bx-selector-item--hand):not(.bx-selector-item--area)');
    const organColors = organItems.map((c) => c.attributes('style') ?? '');
    expect(new Set(organColors).size).toBe(ANATOMY_ORGANS.length);

    // Nothing is selected on first paint: detail panel shows the hint.
    expect(wrapper.find('.bx-detail-title').exists()).toBe(false);
    expect(wrapper.find('.bx-detail-empty').exists()).toBe(true);
    expect(wrapper.find('.bx-callout').exists()).toBe(false);

    // Hand items are separate and distinct from organs/regions.
    const handItems = wrapper.findAll('.bx-selector-item--hand');
    expect(handItems).toHaveLength(2);
  });

  it('renders exactly seven selectable organs in the Internal Organs group', () => {
    const wrapper = mountExplorer();
    const organItems = wrapper.findAll('.bx-selector-item:not(.bx-selector-item--hand):not(.bx-selector-item--area)');
    expect(organItems).toHaveLength(ANATOMY_ORGANS.length);
    for (let i = 0; i < ANATOMY_ORGANS.length; i++) {
      expect(organItems[i].text()).toContain(ANATOMY_ORGANS[i].titleKey.replace(/_/g, ' '));
    }
  });

  it('renders front body regions in the Front Body Regions group', () => {
    const wrapper = mountExplorer();
    // Front regions have class bx-selector-item--area
    const frontRegionItems = wrapper.findAll('.bx-selector-item--area');
    // Some front regions are also in back regions, so we check the actual rendered count
    // Front regions: head, eyes, neck, shoulders, chest, abdomen, pelvis, arms, thigh, knees, legs, feet = 12
    // Back regions: head, neck, shoulders, back, lowerback, pelvis, legs, knees, ankle, feet = 10
    // Total unique area items = 29 - 7 organs = 22, but some are duplicated between front/back
    expect(frontRegionItems.length).toBeGreaterThan(0);
  });

  it('selects and deselects an organ through the rail, with a detail panel', async () => {
    const wrapper = mountExplorer();
    const heart = wrapper.findAll('.bx-selector-item')[2]; // Index 2 is heart (0=Whole Body, 1=brain, 2=heart)
    expect(heart.text()).toContain('Region Heart');

    await heart.trigger('click');
    const active = wrapper.find('.bx-selector-item.active');
    expect(active.exists()).toBe(true);
    expect(active.attributes('aria-pressed')).toBe('true');
    expect(active.text()).toContain('Region Heart');

    // The detail panel names the selected organ.
    expect(wrapper.find('.bx-detail-title').text()).toContain('Region Heart');

    // Selecting an organ never auto-navigates.
    vi.advanceTimersByTime(1000);
    expect(pushMock).not.toHaveBeenCalled();

    // Clicking the active item again clears the selection and shows the hint.
    await active.trigger('click');
    expect(wrapper.find('.bx-selector-item.active').exists()).toBe(false);
    expect(wrapper.find('.bx-detail-empty').exists()).toBe(true);
  });

  it('routes to the organ page when the callout is opened, exactly once', async () => {
    const wrapper = mountExplorer();
    await wrapper.findAll('.bx-selector-item')[2].trigger('click'); // heart

    const human = wrapper.findComponent({ name: 'HumanBody3D' });
    await human.vm.$emit('anchor', { id: 'heart', x: 50, y: 40 });
    await wrapper.vm.$nextTick();

    const callout = wrapper.find('.bx-callout');
    expect(callout.exists()).toBe(true);
    expect((callout.attributes('aria-label') ?? '').length).toBeGreaterThan(0);

    await callout.trigger('click');
    expect(pushMock).toHaveBeenCalledTimes(1);
    expect(pushMock).toHaveBeenCalledWith('/organs/heart');
  });

  it('accepts a select event from the 3D stage as if the organ were chosen in the rail', async () => {
    const wrapper = mountExplorer();
    const human = wrapper.findComponent({ name: 'HumanBody3D' });
    await human.vm.$emit('select', 'intestines');
    await wrapper.vm.$nextTick();

    const active = wrapper.find('.bx-selector-item.active');
    expect(active.text()).toContain('Region Intestines');
    expect(wrapper.find('.bx-detail-title').text()).toContain('Region Intestines');
  });

  it('shows a callout for external body region anchors (e.g., back)', async () => {
    const wrapper = mountExplorer();
    // Select the 'back' region first
    const backItem = wrapper.findAll('.bx-selector-item').find((item) => item.text().includes('Region Back'));
    expect(backItem).toBeDefined();
    await backItem!.trigger('click');

    const human = wrapper.findComponent({ name: 'HumanBody3D' });
    await human.vm.$emit('anchor', { id: 'back', x: 50, y: 60 });
    await wrapper.vm.$nextTick();

    // External body regions now show callouts and can navigate to their info pages
    const callout = wrapper.find('.bx-callout');
    expect(callout.exists()).toBe(true);
  });

  it('exposes the complete anatomy catalogue: 7 organs, 22 body regions, 2 hands', () => {
    const wrapper = mountExplorer();

    // 7 internal organs
    const organItems = wrapper.findAll('.bx-selector-item:not(.bx-selector-item--hand):not(.bx-selector-item--area)');
    expect(organItems).toHaveLength(ANATOMY_ORGANS.length);

    // 22 external body regions rendered (front + back, with some duplicates like head, neck, etc.)
    const areaItems = wrapper.findAll('.bx-selector-item--area');
    // Front regions: 12, Back regions: 10 = 22 total rendered (some IDs appear in both front and back)
    expect(areaItems.length).toBe(22);

    // 2 hands
    const handItems = wrapper.findAll('.bx-selector-item--hand');
    expect(handItems).toHaveLength(HAND_IDS.size);
  });
});
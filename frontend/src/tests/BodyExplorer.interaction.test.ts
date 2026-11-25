import { mount } from '@vue/test-utils';
import { defineComponent } from 'vue';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import BodyExplorer3D from '@/views/public/BodyExplorer3D.vue';
import { ANATOMY_ORGANS } from '@/data/anatomy';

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

  it('renders exactly the seven selectable organs in the selector rail', () => {
    const wrapper = mountExplorer();
    const organItems = wrapper.findAll('.bx-selector-item:not(.bx-selector-item--hand)');
    expect(organItems).toHaveLength(7);
    expect(organItems.map((c) => c.attributes('aria-pressed'))).toEqual(
      Array(7).fill('false')
    );
    // Each organ item carries its own organ colour as the --organ custom property.
    const colors = organItems.map((c) => c.attributes('style') ?? '');
    expect(new Set(colors).size).toBe(7);
    // Nothing is selected on first paint: detail panel shows the hint.
    expect(wrapper.find('.bx-detail-title').exists()).toBe(false);
    expect(wrapper.find('.bx-detail-empty').exists()).toBe(true);
    expect(wrapper.find('.bx-callout').exists()).toBe(false);
  });

  it('selects and deselects an organ through the rail, with a detail panel', async () => {
    const wrapper = mountExplorer();
    const heart = wrapper.findAll('.bx-selector-item')[2];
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

  it('never shows an organ callout for a non-organ anchor', async () => {
    const wrapper = mountExplorer();
    await wrapper.findAll('.bx-selector-item')[2].trigger('click');
    const human = wrapper.findComponent({ name: 'HumanBody3D' });
    await human.vm.$emit('anchor', { id: 'back', x: 50, y: 60 });
    await wrapper.vm.$nextTick();
    expect(wrapper.find('.bx-callout').exists()).toBe(false);
  });

  it('exposes exactly the seven organ catalogue entries (no extras)', () => {
    const wrapper = mountExplorer();
    const organItems = wrapper.findAll('.bx-selector-item:not(.bx-selector-item--hand)');
    expect(organItems).toHaveLength(ANATOMY_ORGANS.length);
    for (let i = 0; i < ANATOMY_ORGANS.length; i++) {
      expect(organItems[i].text()).toContain(
        ANATOMY_ORGANS[i].titleKey.replace(/_/g, ' ')
      );
    }
    // Two hand entries are also present, distinct from organs.
    const handItems = wrapper.findAll('.bx-selector-item--hand');
    expect(handItems).toHaveLength(2);
  });
});

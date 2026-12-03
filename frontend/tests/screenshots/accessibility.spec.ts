import { test, expect } from '@playwright/test';
import * as fs from 'fs';

import AxeBuilder from '@axe-core/playwright';

const ACCESSIBILITY_ROUTES = [
  { path: '/', name: 'LanguageGate' },
  { path: '/home', name: 'HomePage' },
  { path: '/login', name: 'LogIn' },
  { path: '/contact', name: 'ContactUs' },
  { path: '/conditions', name: 'Conditions' },
  { path: '/doctors', name: 'Doctors' },
  { path: '/practitioners', name: 'Practitioners' },
  { path: '/academy', name: 'Academy' },
  { path: '/community', name: 'Community' },
  { path: '/donations', name: 'Donations' },
  { path: '/book', name: 'BookShop' },
  { path: '/body', name: 'BodyExplorer' },
];

test.describe('Accessibility: axe-core WCAG 2.2 AA (real browser)', () => {
  test.describe.configure({ timeout: 60000 });
  for (const route of ACCESSIBILITY_ROUTES) {
    test(`route ${route.path} has no serious/critical violations`, async ({ page }, _testInfo) => {
      await page.goto(route.path, { waitUntil: 'networkidle', timeout: 30000 });

      const results = await new AxeBuilder({ page })
        .withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa'])
        .analyze();

      const seriousCritical = results.violations.filter(
        (v) => v.impact === 'serious' || v.impact === 'critical'
      );

      if (seriousCritical.length > 0) {
        fs.writeFileSync(
          `C:\\tmp\\a11y-violations-${route.path.replace(/[^a-zA-Z0-9]/g, '_')}.json`,
          JSON.stringify(seriousCritical.map((v) => ({ id: v.id, impact: v.impact, description: v.description, help: v.help, nodes: v.nodes.map((n) => ({ html: n.html, target: n.target })) })), null, 2)
        );
      }

      expect(
        seriousCritical.map((v) => ({ id: v.id, nodes: v.nodes.length, description: v.description })),
        `Accessibility violations on ${route.path}`
      ).toEqual([]);
    });
  }
});

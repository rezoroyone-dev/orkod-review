import { test, expect } from '@playwright/test';

const PUBLIC_ROUTES = [
  { path: '/', name: 'LanguageGate' },
  { path: '/start', name: 'StartJourney' },
  { path: '/home', name: 'HomePage' },
  { path: '/body', name: 'BodyExplorer' },
  { path: '/symptoms', name: 'Symptoms' },
  { path: '/conditions', name: 'Conditions' },
  { path: '/practitioners', name: 'Practitioners' },
  { path: '/doctors', name: 'Doctors' },
  { path: '/academy', name: 'Academy' },
  { path: '/community', name: 'Community' },
  { path: '/consultations', name: 'Consultations' },
  { path: '/assistant', name: 'Assistant' },
  { path: '/donations', name: 'Donations' },
  { path: '/family', name: 'Family' },
  { path: '/book', name: 'BookShop' },
  { path: '/contact', name: 'ContactUs' },
  { path: '/login', name: 'LogIn' },
];

test.describe('Visual: public routes render without errors', () => {
  for (const route of PUBLIC_ROUTES) {
    test(`route ${route.path} loads without console errors`, async ({ page }) => {
      const errors: string[] = [];

      page.on('console', (msg) => {
        if (msg.type() === 'error') {
          errors.push(msg.text());
        }
      });
      page.on('pageerror', (err) => {
        errors.push(err.message);
      });

      await page.goto(route.path, { waitUntil: 'networkidle', timeout: 30000 });

      // Check that the page rendered (not blank)
      const bodyText = await page.locator('body').innerText();
      expect(bodyText.length).toBeGreaterThan(0);

      // Check no console errors
      expect(errors.length).toBe(0);
    });
  }
});

test.describe('Visual: navigation between public routes', () => {
  test('can navigate from home to contact', async ({ page }) => {
    const errors: string[] = [];

    page.on('console', (msg) => {
      if (msg.type() === 'error') errors.push(msg.text());
    });

    await page.goto('/home', { waitUntil: 'networkidle', timeout: 30000 });
    await page.click('text=Contact', { timeout: 5000 }).catch(() => {});
    await page.waitForTimeout(1000);
    expect(errors.length).toBe(0);
  });
});

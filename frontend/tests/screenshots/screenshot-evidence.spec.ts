import { test, expect } from '@playwright/test';
import * as fs from 'fs';
import * as path from 'path';
import { fileURLToPath } from 'url';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

const SCREENSHOT_DIR = path.join(__dirname, '../test-results/screenshots');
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

const VIEWPORTS = [
  { name: 'desktop', width: 1280, height: 800 },
  { name: 'mobile', width: 390, height: 844 },
];

test.describe('Screenshot: capture visual evidence for all public routes', () => {
  test.beforeAll(async () => {
    if (!fs.existsSync(SCREENSHOT_DIR)) {
      fs.mkdirSync(SCREENSHOT_DIR, { recursive: true });
    }
  });

  for (const route of PUBLIC_ROUTES) {
    for (const vp of VIEWPORTS) {
      test(`screenshot ${route.name} ${vp.name}`, async ({ page }) => {
        await page.setViewportSize({ width: vp.width, height: vp.height });
        await page.goto(route.path, { waitUntil: 'networkidle', timeout: 30000 });

        const filename = `${route.name}-${vp.name}.png`;
        const filepath = path.join(SCREENSHOT_DIR, filename);
        await page.screenshot({ path: filepath, fullPage: true });

        // Verify page is not blank
        const bodyText = await page.locator('body').innerText();
        expect(bodyText.length).toBeGreaterThan(0);
      });
    }
  }
});

import { test, expect } from '@playwright/test';
import * as fs from 'fs';
import * as path from 'path';
import { fileURLToPath } from 'url';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

const SCREENSHOT_DIR = path.join(__dirname, '../test-results/screenshots/body-explorer-viewports');

const VIEWPORTS = [
  { name: 'desktop-1280', width: 1280, height: 800 },
  { name: 'tablet-768', width: 768, height: 1024 },
  { name: 'mobile-lg-428', width: 428, height: 926 },
  { name: 'mobile-md-390', width: 390, height: 844 },
  { name: 'mobile-sm-320', width: 320, height: 568 },
];

const BODY_EXPLORER_ROUTES = [
  { path: '/body', name: 'BodyExplorer-Main', waitForWebGL: true },
  { path: '/organs/heart', name: 'OrganInfoPage-Heart', waitForWebGL: false },
  { path: '/organs/brain', name: 'OrganInfoPage-Brain', waitForWebGL: false },
  { path: '/organs/lungs', name: 'OrganInfoPage-Lungs', waitForWebGL: false },
  { path: '/organs/liver', name: 'OrganInfoPage-Liver', waitForWebGL: false },
  { path: '/organs/stomach', name: 'OrganInfoPage-Stomach', waitForWebGL: false },
  { path: '/organs/intestines', name: 'OrganInfoPage-Intestines', waitForWebGL: false },
  { path: '/organs/kidneys', name: 'OrganInfoPage-Kidneys', waitForWebGL: false },
];

test.describe('Body Explorer: 5-viewport visual evidence', () => {
  test.beforeAll(async () => {
    if (!fs.existsSync(SCREENSHOT_DIR)) {
      fs.mkdirSync(SCREENSHOT_DIR, { recursive: true });
    }
  });

  for (const route of BODY_EXPLORER_ROUTES) {
    for (const vp of VIEWPORTS) {
      test(`screenshot ${route.name} @ ${vp.name}`, async ({ page }) => {
        await page.setViewportSize({ width: vp.width, height: vp.height });
        await page.goto(route.path, { waitUntil: 'networkidle', timeout: 60000 });

        // Wait for WebGL canvas to be ready (BodyExplorer3D) - with generous timeout
        if (route.waitForWebGL) {
          await page.waitForSelector('.human3d--ready', { timeout: 60000 }).catch(() => {
            // WebGL may not initialize in headless; capture what we have
            console.log('[test] WebGL ready selector not found, proceeding with screenshot');
          });
          await page.waitForTimeout(3000); // Allow Three.js to render a frame
        }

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
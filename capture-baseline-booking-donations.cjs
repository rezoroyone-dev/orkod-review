const { chromium } = require('playwright-core');
const EDGE_PATH = "C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe";
const path = require('path');
const fs = require('fs');

const SCREENSHOT_DIR = path.join(__dirname, 'booking-donations-baseline-screenshots');
fs.mkdirSync(SCREENSHOT_DIR, { recursive: true });

const LOCALES = ['en', 'fr', 'ar', 'id'];
const THEMES = ['light', 'dark', 'purple'];
const BASE_URL = "http://localhost:5174";

async function main() {
  const browser = await chromium.launch({ executablePath: EDGE_PATH, headless: true, args: ['--disable-gpu', '--no-sandbox'] });

  // ── Donations page (public, no auth) ──
  console.log('\n=== BASELINE: Donations page ===');
  for (const locale of LOCALES) {
    for (const theme of THEMES) {
      const context = await browser.newContext({ ignoreHTTPSErrors: true });
      const page = await context.newPage();
      await page.addInitScript(({ locale, theme }) => {
        localStorage.setItem('orkod.locale', locale);
        localStorage.setItem('orkod.theme', theme);
      }, { locale, theme });

      // Desktop
      await page.setViewportSize({ width: 1440, height: 900 });
      await page.goto(`${BASE_URL}/donations`, { waitUntil: 'networkidle', timeout: 30000 });
      await page.waitForTimeout(2000);
      await page.screenshot({ path: path.join(SCREENSHOT_DIR, `donations-${locale}-${theme}-desktop.png`), fullPage: true });
      console.log(`  [OK] donations/${locale}/${theme}/desktop`);

      // Mobile
      await page.setViewportSize({ width: 390, height: 844 });
      await page.reload({ waitUntil: 'networkidle' });
      await page.waitForTimeout(2000);
      await page.screenshot({ path: path.join(SCREENSHOT_DIR, `donations-${locale}-${theme}-mobile.png`), fullPage: true });
      console.log(`  [OK] donations/${locale}/${theme}/mobile`);

      await context.close();
    }
  }

  // ── Booking landing page (requires auth - try anyway) ──
  console.log('\n=== BASELINE: Booking landing page ===');
  for (const locale of ['en']) {
    for (const theme of ['light']) {
      const context = await browser.newContext({ ignoreHTTPSErrors: true });
      const page = await context.newPage();
      await page.addInitScript(() => {
        localStorage.setItem('orkod.locale', 'en');
        localStorage.setItem('orkod.theme', 'light');
      });

      await page.setViewportSize({ width: 1440, height: 900 });
      await page.goto(`${BASE_URL}/booking`, { waitUntil: 'networkidle', timeout: 30000 });
      await page.waitForTimeout(2000);
      const url = page.url();
      console.log(`  Booking landing URL: ${url}`);
      await page.screenshot({ path: path.join(SCREENSHOT_DIR, `booking-landing-en-light-desktop.png`), fullPage: true });
      console.log(`  [OK] booking-landing/en/light/desktop (URL: ${url})`);

      await context.close();
    }
  }

  await browser.close();
  console.log('\n[BASELINE] Done');
}

main().catch(console.error);

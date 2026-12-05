const { chromium } = require('playwright-core');
const EDGE_PATH = "C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe";
const path = require('path');
const fs = require('fs');

const SCREENSHOT_DIR = path.join(__dirname, 'conditions-baseline-screenshots');
fs.mkdirSync(SCREENSHOT_DIR, { recursive: true });

const LOCALES = ['en', 'fr', 'ar', 'id'];
const THEMES = ['light', 'dark', 'purple'];
const VIEWPORTS = [
  { name: '320x800', width: 320, height: 800 },
  { name: '390x844', width: 390, height: 844 },
  { name: '768x1024', width: 768, height: 1024 },
  { name: '1440x900', width: 1440, height: 900 },
];

const BASE_URL = "http://localhost:5174";

async function main() {
  const browser = await chromium.launch({ executablePath: EDGE_PATH, headless: true, args: ['--disable-gpu', '--no-sandbox'] });

  for (const locale of LOCALES) {
    for (const theme of THEMES) {
      const context = await browser.newContext({ ignoreHTTPSErrors: true });
      const page = await context.newPage();

      // Set locale and theme via localStorage before navigation
      await page.addInitScript(({ locale, theme }) => {
        localStorage.setItem('orkod.locale', locale);
        localStorage.setItem('orkod.theme', theme);
      }, { locale, theme });

      // Use desktop viewport for baseline
      await page.setViewportSize({ width: 1440, height: 900 });
      await page.goto(`${BASE_URL}/conditions`, { waitUntil: 'networkidle', timeout: 30000 });
      await page.waitForTimeout(2000);

      const shotPath = path.join(SCREENSHOT_DIR, `baseline-conditions-${locale}-${theme}-desktop.png`);
      await page.screenshot({ path: shotPath, fullPage: true });
      console.log(`[BASELINE] ${locale}/${theme}/desktop saved`);

      await context.close();
    }
  }

  // Mobile baseline (en/light only)
  const mobileContext = await browser.newContext({ ignoreHTTPSErrors: true });
  const mobilePage = await mobileContext.newPage();
  await mobilePage.addInitScript(() => {
    localStorage.setItem('orkod.locale', 'en');
    localStorage.setItem('orkod.theme', 'light');
  });
  await mobilePage.setViewportSize({ width: 390, height: 844 });
  await mobilePage.goto(`${BASE_URL}/conditions`, { waitUntil: 'networkidle', timeout: 30000 });
  await mobilePage.waitForTimeout(2000);
  await mobilePage.screenshot({ path: path.join(SCREENSHOT_DIR, 'baseline-conditions-en-light-mobile.png'), fullPage: true });
  console.log('[BASELINE] en/light/mobile saved');
  await mobileContext.close();

  await browser.close();
  console.log('[BASELINE] Done');
}

main().catch(console.error);

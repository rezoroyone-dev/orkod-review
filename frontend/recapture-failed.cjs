const { chromium } = require('playwright');
const fs = require('fs');
const path = require('path');

const GALLERY_DIR = path.join(__dirname, 'frontend/orkod-visual-gallery');
const BASE_URL = 'http://localhost:5173';

async function main() {
  const browser = await chromium.launch({ headless: true });
  try {
    const targets = [
      { path: '/doctors', name: 'Doctors', locale: 'en', theme: 'light', viewport: { width: 1440, height: 900 } },
      { path: '/donations', name: 'Donations', locale: 'en', theme: 'light', viewport: { width: 1440, height: 900 } },
    ];
    for (const t of targets) {
      const context = await browser.newContext({ viewport: t.viewport, ignoreHTTPSErrors: true });
      const page = await context.newPage();
      const errors = [];
      page.on('console', msg => { if (msg.type() === 'error') errors.push('CONSOLE: ' + msg.text()); });
      page.on('pageerror', err => { errors.push('PAGEERROR: ' + err.message); });
      page.on('requestfailed', req => { errors.push('REQUESTFAILED: ' + req.url() + ' ' + (req.failure ? req.failure.errorText : '')); });
      await page.addInitScript(({ locale, theme }) => {
        localStorage.setItem('orkod.locale', locale);
        localStorage.setItem('orkod.theme', theme);
      }, { locale: t.locale, theme: t.theme });
      const fileName = `${t.name}_${t.locale}_${t.theme}_desktop.png`;
      const filePath = path.join(GALLERY_DIR, fileName);
      await page.goto(`${BASE_URL}${t.path}`, { waitUntil: 'domcontentloaded', timeout: 15000 });
      await page.waitForTimeout(1000);
      await page.screenshot({ path: filePath, fullPage: true });
      console.log(`${t.name} desktop: ${errors.length === 0 ? 'CLEAN' : 'ERRORS: ' + errors.join('; ')}`);
      await page.close();
      await context.close();
    }
  } finally {
    await browser.close();
  }
}

main().catch(e => { console.error(e); process.exit(1); });

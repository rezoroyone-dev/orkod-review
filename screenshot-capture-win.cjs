const { chromium } = require('playwright-core');
const fs = require('fs');
const path = require('path');

const BASE_URL = 'https://localhost';
const SCREENSHOTS_DIR = 'C:\\MyProjects\\pranichealing\\screenshots-review';

const routes = [
  { path: '/start', name: 'start' },
  { path: '/home', name: 'home' },
  { path: '/body', name: 'body' },
  { path: '/conditions', name: 'conditions' },
  { path: '/book', name: 'book' },
  { path: '/donations', name: 'donations' },
  { path: '/doctors', name: 'doctors' },
  { path: '/practitioners', name: 'practitioners' },
];

const locales = [
  { code: 'en', name: 'english' },
  { code: 'fr', name: 'french' },
  { code: 'ar', name: 'arabic' },
  { code: 'id', name: 'indonesian' },
];

const viewports = [
  { width: 1440, height: 900, name: 'desktop' },
  { width: 390, height: 844, name: 'mobile' },
];

async function waitForContent(page, routeName) {
  await page.waitForLoadState('networkidle');
  await page.waitForTimeout(2000);

  if (routeName === 'body') {
    await page.waitForSelector('canvas, [data-testid="body-explorer"], .body-explorer, .three-canvas', { timeout: 15000 }).catch(() => {});
    await page.waitForTimeout(3000);
  }

  if (routeName === 'home') {
    await page.waitForSelector('h1, .hero, .welcome, [data-testid="hero"]', { timeout: 10000 }).catch(() => {});
    await page.waitForTimeout(1000);
  }
}

async function captureScreenshots(page, locale, route, viewport) {
  const localeDir = path.join(SCREENSHOTS_DIR, locale.name, viewport.name);
  fs.mkdirSync(localeDir, { recursive: true });

  await page.setViewportSize({ width: viewport.width, height: viewport.height });
  await page.goto(`${BASE_URL}${route.path}`, { waitUntil: 'networkidle', timeout: 30000 });
  await waitForContent(page, route.name);

  const filename = `${route.name}-${viewport.name}.png`;
  const filepath = path.join(localeDir, filename);
  await page.screenshot({ path: filepath, fullPage: true });
  console.log(`Captured: ${locale.name}/${viewport.name}/${filename}`);

  if (viewport.name === 'desktop') {
    const scrollFilename = `${route.name}-${viewport.name}-scrolled.png`;
    const scrollPath = path.join(localeDir, scrollFilename);
    await page.evaluate(() => window.scrollTo(0, document.body.scrollHeight / 2));
    await page.waitForTimeout(1000);
    await page.screenshot({ path: scrollPath, fullPage: false });
    console.log(`Captured scrolled: ${locale.name}/${viewport.name}/${scrollFilename}`);
  }
}

async function main() {
  fs.mkdirSync(SCREENSHOTS_DIR, { recursive: true });

  const executablePath = 'C:\\Users\\abdol\\AppData\\Local\\ms-playwright\\chromium_headless_shell-1255\\chrome-headless-shell-win64\\chrome-headless-shell.exe';

  const browser = await chromium.launch({
    headless: true,
    executablePath: executablePath,
    ignoreDefaultArgs: ['--disable-extensions'],
    args: ['--ignore-certificate-errors', '--ignore-ssl-errors', '--ignore-certificate-errors-spki-list'],
  });

  const context = await browser.newContext({
    ignoreHTTPSErrors: true,
    viewport: { width: 1440, height: 900 },
  });

  const page = await context.newPage();

  for (const locale of locales) {
    console.log(`\n=== Capturing for locale: ${locale.name} (${locale.code}) ===`);

    await page.goto(BASE_URL, { waitUntil: 'networkidle' });
    await page.evaluate((loc) => {
      localStorage.setItem('orkod.locale', loc);
    }, locale.code);
    await page.reload({ waitUntil: 'networkidle' });
    await page.waitForTimeout(1500);

    for (const route of routes) {
      for (const viewport of viewports) {
        try {
          await captureScreenshots(page, locale, route, viewport);
        } catch (error) {
          console.error(`Error capturing ${locale.name}/${viewport.name}/${route.name}:`, error.message);
        }
      }
    }
  }

  await browser.close();
  console.log('\n=== All screenshots captured ===');
}

main().catch(console.error);
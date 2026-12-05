const { chromium } = require('playwright');
const path = require('path');
const fs = require('fs');

const SCREENSHOT_DIR = path.join(__dirname, 'orkod-visual-gallery');
fs.mkdirSync(SCREENSHOT_DIR, { recursive: true });

const MANIFEST_PATH = path.join(SCREENSHOT_DIR, 'manifest.json');

const ROUTES = [
  { path: '/home', name: 'Home' },
  { path: '/body', name: 'BodyExplorer' },
  { path: '/conditions', name: 'Conditions' },
  { path: '/symptoms', name: 'Symptoms' },
  { path: '/doctors', name: 'Doctors' },
  { path: '/practitioners', name: 'Practitioners' },
  { path: '/academy', name: 'Academy' },
  { path: '/community', name: 'Community' },
  { path: '/consultations', name: 'Consultations' },
  { path: '/assistant', name: 'Assistant' },
  { path: '/donations', name: 'Donations' },
  { path: '/family', name: 'Family' },
  { path: '/book', name: 'BookShop' },
  { path: '/contact', name: 'Contact' },
  { path: '/login', name: 'Login' },
];

const LOCALES = ['en', 'fr', 'ar', 'id'];
const THEMES = ['light', 'dark', 'purple'];

const DESKTOP = { width: 1440, height: 900 };
const MOBILE = { width: 390, height: 844 };

const BASE_URL = 'http://localhost:5173';

// Load existing manifest if present (for resume support)
let manifest = { total: 0, routes: [], screenshots: [] };
if (fs.existsSync(MANIFEST_PATH)) {
  try {
    manifest = JSON.parse(fs.readFileSync(MANIFEST_PATH, 'utf8'));
  } catch (e) {
    manifest = { total: 0, routes: [], screenshots: [] };
  }
}

// Build set of already-captured screenshot keys
const captured = new Set();
for (const s of manifest.screenshots) {
  captured.add(`${s.route}|${s.locale}|${s.theme}|${s.viewport}`);
}

// Ensure every route exists in manifest
for (const route of ROUTES) {
  if (!manifest.routes.find(r => r.path === route.path)) {
    manifest.routes.push({ path: route.path, name: route.name, screenshots: [] });
  }
}

const errors = [];

function screenshotFile(routeName, locale, theme, viewport) {
  return `${routeName}_${locale}_${theme}_${viewport}.png`;
}

function screenshotExists(routeName, locale, theme, viewport) {
  const f = path.join(SCREENSHOT_DIR, screenshotFile(routeName, locale, theme, viewport));
  return fs.existsSync(f) && fs.statSync(f).size > 0;
}

async function captureBatch(locale, theme) {
  const browser = await chromium.launch({ headless: true });
  let batchSuccess = 0;
  let batchFailed = 0;

  try {
    for (const route of ROUTES) {
      for (const [vpName, viewport] of [['desktop', DESKTOP], ['mobile', MOBILE]]) {
        const key = `${route.path}|${locale}|${theme}|${vpName}`;
        if (captured.has(key)) {
          continue; // skip already captured
        }

        let context = null;
        let page = null;
        try {
          context = await browser.newContext({ viewport, ignoreHTTPSErrors: true });
          page = await context.newPage();

          // Collect console/page errors and failed requests
          const routeErrors = [];
          page.on('console', msg => { if (msg.type() === 'error') routeErrors.push('CONSOLE: ' + msg.text()); });
          page.on('pageerror', err => { routeErrors.push('PAGEERROR: ' + err.message); });
          page.on('requestfailed', req => { routeErrors.push('REQUESTFAILED: ' + req.url() + ' ' + (req.failure ? req.failure.errorText : '')); });

          await page.addInitScript(({ locale, theme }) => {
            localStorage.setItem('orkod.locale', locale);
            localStorage.setItem('orkod.theme', theme);
          }, { locale, theme });

          const fileName = screenshotFile(route.name, locale, theme, vpName);
          const filePath = path.join(SCREENSHOT_DIR, fileName);

          await page.goto(`${BASE_URL}${route.path}`, { waitUntil: 'domcontentloaded', timeout: 15000 });
          await page.waitForTimeout(1000);
          await page.screenshot({ path: filePath, fullPage: true });

          // Record in manifest
          const entry = manifest.routes.find(r => r.path === route.path);
          if (entry) {
            entry.screenshots.push({ locale, theme, viewport: vpName, file: fileName, errors: routeErrors });
          }
          manifest.screenshots.push({ route: route.path, locale, theme, viewport: vpName, file: fileName, errors: routeErrors });
          manifest.total = manifest.screenshots.length;
          captured.add(key);

          fs.writeFileSync(MANIFEST_PATH, JSON.stringify({ total: manifest.total, routes: manifest.routes, screenshots: manifest.screenshots }, null, 2));

          if (routeErrors.length > 0) {
            errors.push({ route: route.path, locale, theme, viewport: vpName, errors: routeErrors });
            batchFailed++;
          } else {
            batchSuccess++;
          }

          console.log(`  OK ${route.name}_${locale}_${theme}_${vpName}`);
        } catch (err) {
          console.log(`  FAIL ${route.name}_${locale}_${theme}_${vpName}: ${err.message}`);
          errors.push({ route: route.path, locale, theme, viewport: vpName, errors: [err.message] });
          batchFailed++;
        } finally {
          if (page) { try { await page.close(); } catch (e) {} }
          if (context) { try { await context.close(); } catch (e) {} }
        }
      }
    }
  } finally {
    try { await browser.close(); } catch (e) {}
  }

  return { batchSuccess, batchFailed };
}

async function main() {
  const locale = process.argv[2] || 'en';
  const theme = process.argv[3] || 'light';

  if (!LOCALES.includes(locale)) {
    console.error(`Invalid locale: ${locale}. Use one of: ${LOCALES.join(', ')}`);
    process.exit(1);
  }
  if (!THEMES.includes(theme)) {
    console.error(`Invalid theme: ${theme}. Use one of: ${THEMES.join(', ')}`);
    process.exit(1);
  }

  console.log(`=== Capturing batch: locale=${locale}, theme=${theme} ===`);
  const result = await captureBatch(locale, theme);

  // Write error summary
  fs.writeFileSync(path.join(SCREENSHOT_DIR, 'errors.json'), JSON.stringify({ errors }, null, 2));

  console.log(`\nBatch complete: ${result.batchSuccess} succeeded, ${result.batchFailed} failed`);
  console.log(`Total screenshots: ${manifest.total}`);
  console.log(`Errors: ${errors.length}`);

  if (errors.length > 0) {
    console.log('\n--- Failed screenshots ---');
    for (const e of errors) {
      console.log(`${e.route} ${e.locale}/${e.theme} ${e.viewport}: ${e.errors.join('; ')}`);
    }
  }
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});

const { chromium } = require('playwright-core');
const EDGE_PATH = "C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe";
const path = require('path');
const fs = require('fs');

const SCREENSHOT_DIR = path.join(__dirname, 'conditions-final-screenshots');
fs.mkdirSync(SCREENSHOT_DIR, { recursive: true });

const LOCALES = ['en', 'fr', 'ar', 'id'];
const THEMES = ['light', 'dark', 'purple'];
const VIEWPORTS = [
  { name: '320x800', width: 320, height: 800 },
  { name: '360x800', width: 360, height: 800 },
  { name: '390x844', width: 390, height: 844 },
  { name: '414x896', width: 414, height: 896 },
  { name: '768x1024', width: 768, height: 1024 },
  { name: '1024x768', width: 1024, height: 768 },
  { name: '1440x900', width: 1440, height: 900 },
  { name: '1920x1080', width: 1920, height: 1080 },
];

const BASE_URL = "http://localhost:5174";

const results = {
  screenshots: [],
  interactions: [],
  errors: [],
};

async function main() {
  const browser = await chromium.launch({ executablePath: EDGE_PATH, headless: true, args: ['--disable-gpu', '--no-sandbox'] });

  // ── Phase 1: All locale/theme combos at desktop and key mobile viewports ──
  console.log('\n=== PHASE 1: Locale × Theme screenshots ===');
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
      await page.goto(`${BASE_URL}/conditions`, { waitUntil: 'networkidle', timeout: 30000 });
      await page.waitForTimeout(2000);
      const desktopPath = path.join(SCREENSHOT_DIR, `conditions-${locale}-${theme}-desktop.png`);
      await page.screenshot({ path: desktopPath, fullPage: true });
      results.screenshots.push({ locale, theme, viewport: '1440x900', path: desktopPath });
      console.log(`  [OK] ${locale}/${theme}/desktop`);

      // Mobile
      await page.setViewportSize({ width: 390, height: 844 });
      await page.reload({ waitUntil: 'networkidle' });
      await page.waitForTimeout(2000);
      const mobilePath = path.join(SCREENSHOT_DIR, `conditions-${locale}-${theme}-mobile.png`);
      await page.screenshot({ path: mobilePath, fullPage: true });
      results.screenshots.push({ locale, theme, viewport: '390x844', path: mobilePath });
      console.log(`  [OK] ${locale}/${theme}/mobile`);

      await context.close();
    }
  }

  // ── Phase 2: All 8 viewports at en/light ──
  console.log('\n=== PHASE 2: Responsive viewports ===');
  for (const vp of VIEWPORTS) {
    const context = await browser.newContext({ ignoreHTTPSErrors: true });
    const page = await context.newPage();
    await page.addInitScript(() => {
      localStorage.setItem('orkod.locale', 'en');
      localStorage.setItem('orkod.theme', 'light');
    });
    await page.setViewportSize({ width: vp.width, height: vp.height });
    await page.goto(`${BASE_URL}/conditions`, { waitUntil: 'networkidle', timeout: 30000 });
    await page.waitForTimeout(2000);
    const vpPath = path.join(SCREENSHOT_DIR, `conditions-en-light-${vp.name}.png`);
    await page.screenshot({ path: vpPath, fullPage: true });
    results.screenshots.push({ locale: 'en', theme: 'light', viewport: vp.name, path: vpPath });
    console.log(`  [OK] ${vp.name}`);

    // Check for horizontal overflow
    const overflow = await page.evaluate(() => {
      return document.documentElement.scrollWidth > window.innerWidth;
    });
    if (overflow) {
      results.errors.push({ type: 'horizontal-overflow', viewport: vp.name });
      console.log(`  [WARN] Horizontal overflow at ${vp.name}`);
    }

    await context.close();
  }

  // ── Phase 3: Functional verification ──
  console.log('\n=== PHASE 3: Functional verification ===');
  const testContext = await browser.newContext({ ignoreHTTPSErrors: true });
  const testPage = await testContext.newPage();
  await testPage.addInitScript(() => {
    localStorage.setItem('orkod.locale', 'en');
    localStorage.setItem('orkod.theme', 'light');
  });
  await testPage.setViewportSize({ width: 1440, height: 900 });
  await testPage.goto(`${BASE_URL}/conditions`, { waitUntil: 'networkidle', timeout: 30000 });
  await testPage.waitForTimeout(2000);

  // Test 1: Click on a system chip (Digestive)
  try {
    const digestiveChip = testPage.locator('.conditions-system-chip').filter({ hasText: 'Digestive system' }).first();
    await digestiveChip.click();
    await testPage.waitForTimeout(1000);
    const isActive = await testPage.locator('.conditions-system-chip.active').filter({ hasText: 'Digestive system' }).count() > 0;
    results.interactions.push({ action: 'click Digestive system chip', passed: isActive });
    console.log(`  [${isActive ? 'OK' : 'FAIL'}] Click Digestive system chip`);
  } catch (e) {
    results.interactions.push({ action: 'click Digestive system chip', passed: false, error: e.message });
    console.log(`  [FAIL] Click Digestive system chip: ${e.message}`);
  }

  // Test 2: Click on an organ (Mouth)
  try {
    const mouthOrgan = testPage.locator('.conditions-organ-title').filter({ hasText: 'Mouth' }).first();
    await mouthOrgan.click();
    await testPage.waitForTimeout(1000);
    results.interactions.push({ action: 'click Mouth organ', passed: true });
    console.log(`  [OK] Click Mouth organ`);
  } catch (e) {
    results.interactions.push({ action: 'click Mouth organ', passed: false, error: e.message });
    console.log(`  [FAIL] Click Mouth organ: ${e.message}`);
  }

  // Test 3: Click on a condition (Canker sores) - navigate to detail page
  try {
    // First navigate to conditions page with digestive system
    await testPage.goto(`${BASE_URL}/conditions?system=digestive`, { waitUntil: 'networkidle', timeout: 30000 });
    await testPage.waitForTimeout(2000);
    const cankerSores = testPage.locator('.conditions-condition-link').filter({ hasText: 'Canker sores' }).first();
    await cankerSores.waitFor({ state: 'visible', timeout: 5000 });
    await cankerSores.click();
    await testPage.waitForTimeout(1000);
    const onDetail = testPage.url().includes('/conditions/digestive/bouche/');
    results.interactions.push({ action: 'click Canker sores condition detail', passed: onDetail });
    console.log(`  [${onDetail ? 'OK' : 'FAIL'}] Click Canker sores condition detail`);
  } catch (e) {
    results.interactions.push({ action: 'click Canker sores condition detail', passed: false, error: e.message });
    console.log(`  [FAIL] Click Canker sores condition detail: ${e.message}`);
  }

  // Test 4: Search for a condition
  try {
    await testPage.goto(`${BASE_URL}/conditions`, { waitUntil: 'networkidle', timeout: 30000 });
    await testPage.waitForTimeout(1000);
    const searchInput = testPage.locator('.conditions-search-input');
    await searchInput.fill('asthma');
    await testPage.waitForTimeout(1000);
    const hasResults = await testPage.locator('.conditions-condition-link').count() > 0;
    results.interactions.push({ action: 'search asthma', passed: hasResults });
    console.log(`  [${hasResults ? 'OK' : 'FAIL'}] Search asthma`);
  } catch (e) {
    results.interactions.push({ action: 'search asthma', passed: false, error: e.message });
    console.log(`  [FAIL] Search asthma: ${e.message}`);
  }

  // Test 5: Clear filters
  try {
    const clearBtn = testPage.locator('.conditions-clear').first();
    await clearBtn.click();
    await testPage.waitForTimeout(1000);
    const isCleared = await testPage.locator('.conditions-system-chip.active').filter({ hasText: 'All systems' }).count() > 0;
    results.interactions.push({ action: 'clear filters', passed: isCleared });
    console.log(`  [${isCleared ? 'OK' : 'FAIL'}] Clear filters`);
  } catch (e) {
    results.interactions.push({ action: 'clear filters', passed: false, error: e.message });
    console.log(`  [FAIL] Clear filters: ${e.message}`);
  }

  // Test 6: Mobile interaction at 390x844
  try {
    await testPage.setViewportSize({ width: 390, height: 844 });
    await testPage.reload({ waitUntil: 'networkidle' });
    await testPage.waitForTimeout(2000);
    const mobileChip = testPage.locator('.conditions-system-chip').filter({ hasText: 'All systems' }).first();
    await mobileChip.click();
    await testPage.waitForTimeout(1000);
    const mobileActive = await testPage.locator('.conditions-system-chip.active').filter({ hasText: 'All systems' }).count() > 0;
    results.interactions.push({ action: 'mobile click All systems chip', passed: mobileActive });
    console.log(`  [${mobileActive ? 'OK' : 'FAIL'}] Mobile click All systems chip`);
  } catch (e) {
    results.interactions.push({ action: 'mobile click All systems chip', passed: false, error: e.message });
    console.log(`  [FAIL] Mobile click All systems chip: ${e.message}`);
  }

  await testContext.close();
  await browser.close();

  // ── Summary ──
  console.log('\n=== SUMMARY ===');
  console.log(`Screenshots: ${results.screenshots.length}`);
  console.log(`Interactions: ${results.interactions.filter((i) => i.passed).length}/${results.interactions.length} passed`);
  console.log(`Errors: ${results.errors.length}`);

  for (const interaction of results.interactions) {
    console.log(`  ${interaction.passed ? 'OK' : 'FAIL'} ${interaction.action}`);
  }

  for (const error of results.errors) {
    console.log(`  [ERROR] ${error.type} at ${error.viewport}`);
  }
}

main().catch(console.error);

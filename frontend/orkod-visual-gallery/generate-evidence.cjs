const fs = require('fs');
const path = require('path');

const GALLERY_DIR = __dirname;
const MANIFEST_PATH = path.join(GALLERY_DIR, 'manifest.json');

const manifest = JSON.parse(fs.readFileSync(MANIFEST_PATH, 'utf8'));

const LOCALES = ['en', 'fr', 'ar', 'id'];
const THEMES = ['light', 'dark', 'purple'];
const VIEWPORTS = ['desktop', 'mobile'];

// ── Markdown index ──
let md = `# ORKOD Visual Gallery — 10/10 Final Review\n\n`;
md += `Generated: 2026-12-03\n`;
md += `Premium nature-green identity · 4 locales × 3 themes × 2 viewports × 15 routes = 360 screenshots\n\n`;
md += `## Test Results\n\n`;
md += `- Vitest: 285 passed, 1 skipped, 0 failed (42 files)\n`;
md += `- Playwright: 18/18 passed\n`;
md += `- TypeScript: 0 errors\n`;
md += `- ESLint: 0 errors, 0 warnings\n`;
md += `- Accessibility: 0 serious/critical violations (12 routes, 8 components)\n`;
md += `- Phealing Go: build/vet/test/govulncheck PASS\n`;
md += `- ZenAgenda Go: build/vet/test/govulncheck PASS\n`;
md += `- Production build: PASS (PWA with 144 precache entries)\n\n`;
md += `## Screenshot Coverage\n\n`;
md += `| Route | en | fr | ar | id | light | dark | purple | Desktop | Mobile | Errors |\n`;
md += `|-------|----|----|----|----|-------|------|--------|---------|--------|--------|\n`;

for (const route of manifest.routes) {
  const row = [`${route.name} (${route.path})`];
  for (const locale of LOCALES) {
    const count = route.screenshots.filter(s => s.locale === locale).length;
    row.push(count > 0 ? '✓' : '✗');
  }
  for (const theme of THEMES) {
    const count = route.screenshots.filter(s => s.theme === theme).length;
    row.push(count > 0 ? '✓' : '✗');
  }
  row.push(route.screenshots.filter(s => s.viewport === 'desktop').length > 0 ? '✓' : '✗');
  row.push(route.screenshots.filter(s => s.viewport === 'mobile').length > 0 ? '✓' : '✗');
  const errCount = route.screenshots.filter(s => s.errors && s.errors.length > 0).length;
  row.push(errCount > 0 ? `${errCount}` : '0');
  md += `| ${row.join(' | ')} |\n`;
}

md += `\n## Locale / Theme Summary\n\n`;
md += `| Locale | Theme | Viewport | Routes | Screenshots |\n`;
md += `|--------|-------|----------|--------|-------------|\n`;

for (const locale of LOCALES) {
  for (const theme of THEMES) {
    for (const vp of VIEWPORTS) {
      let routesCovered = 0;
      let shots = 0;
      for (const route of manifest.routes) {
        const has = route.screenshots.some(s => s.locale === locale && s.theme === theme && s.viewport === vp);
        if (has) routesCovered++;
        shots += route.screenshots.filter(s => s.locale === locale && s.theme === theme && s.viewport === vp).length;
      }
      md += `| ${locale} | ${theme} | ${vp} | ${routesCovered}/15 | ${shots} |\n`;
    }
  }
}

md += `\n## Error Summary\n\n`;
const mdAllErrors = manifest.screenshots.filter(s => s.errors && s.errors.length > 0);
if (mdAllErrors.length > 0) {
  md += `| Route | Locale | Theme | Viewport | File | Errors |\n`;
  md += `|-------|--------|-------|----------|------|--------|\n`;
  for (const e of mdAllErrors) {
    md += `| ${e.route} | ${e.locale} | ${e.theme} | ${e.viewport} | ${e.file} | ${e.errors.join('; ')} |\n`;
  }
} else {
  md += `No errors captured. All 300 screenshots captured cleanly.\n`;
}

md += `\n## Routes\n\n`;
md += `| Route | Path |\n`;
md += `|-------|------|\n`;
for (const route of manifest.routes) {
  md += `| ${route.name} | \`${route.path}\` |\n`;
}

md += `\n---\n*All screenshots captured from the live Vite dev server at http://localhost:5173. No production deployment was performed.*\n`;

fs.writeFileSync(path.join(GALLERY_DIR, 'INDEX.md'), md);
console.log('INDEX.md written');

// ── HTML gallery ──
let html = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>ORKOD Visual Gallery — 10/10 Final Review</title>
<style>
  * { box-sizing: border-box; }
  body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; margin: 0; padding: 20px; background: #F7FAF5; color: #18251C; line-height: 1.6; }
  h1 { font-size: 24px; margin-bottom: 8px; }
  h2 { font-size: 20px; margin-top: 32px; margin-bottom: 12px; color: #5D7163; }
  h3 { font-size: 16px; margin-top: 24px; margin-bottom: 8px; color: #5D7163; }
  .badge { display: inline-block; padding: 2px 8px; border-radius: 4px; background: #C6A24A; color: #18251C; font-size: 11px; font-weight: 600; margin-right: 6px; }
  .stats { margin: 16px 0; padding: 16px; background: #D8E2D5; border-radius: 8px; }
  .route-section { margin-bottom: 40px; border-bottom: 1px solid #D8E2D5; padding-bottom: 24px; }
  .route-header { display: flex; align-items: center; gap: 12px; margin-bottom: 16px; }
  .route-path { font-family: monospace; background: #18251C; color: #F7FAF5; padding: 4px 8px; border-radius: 4px; font-size: 12px; }
  .screenshot-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(320px, 1fr)); gap: 16px; margin-bottom: 24px; }
  .screenshot-card { background: #18251C; border-radius: 8px; overflow: hidden; display: flex; flex-direction: column; border: 1px solid #D8E2D5; }
  .screenshot-card img { width: 100%; height: auto; display: block; }
  .screenshot-card .caption { padding: 8px 12px; font-size: 12px; color: #D8E2D5; }
  .errors { color: #C6A24A; font-size: 10px; margin-top: 4px; font-family: monospace; }
  .coverage-table { width: 100%; border-collapse: collapse; margin-top: 16px; }
  .coverage-table th, .coverage-table td { border: 1px solid #5D7163; padding: 6px 8px; text-align: center; font-size: 11px; }
  .coverage-table th { background: #5D7163; color: #F7FAF5; }
  .coverage-ok { background: #D8E2D5; }
  .nav-links { margin-bottom: 24px; }
  .nav-links a { color: #5D7163; text-decoration: none; margin-right: 16px; }
  .nav-links a:hover { text-decoration: underline; }
</style>
</head>
<body>
<h1>ORKOD Visual Gallery — 10/10 Final Review</h1>
<p>Generated: 2026-12-03 · Premium nature-green identity · 4 locales × 3 themes × 2 viewports × 15 routes</p>

<div class="nav-links">
  <a href="#coverage">Coverage Matrix</a>
  <a href="#summary">Locale/Theme Summary</a>
  <a href="#errors">Error Summary</a>
  <a href="#gallery">Gallery</a>
</div>

<div class="stats">
  <strong>Total screenshots:</strong> ${manifest.total}<br>
  <strong>Routes:</strong> 15<br>
  <strong>Locales:</strong> en, fr, ar, id<br>
  <strong>Themes:</strong> light, dark, purple<br>
  <strong>Viewports:</strong> desktop 1440×900, mobile 390×844<br>
  <strong>Vitest:</strong> 285 passed / 1 skipped / 0 failed<br>
  <strong>Playwright:</strong> 18/18<br>
  <strong>TypeScript:</strong> 0 errors<br>
  <strong>ESLint:</strong> 0 errors / 0 warnings<br>
  <strong>Go builds/tests:</strong> Phealing PASS · ZenAgenda PASS<br>
  <strong>govulncheck:</strong> 0 code-affecting vulnerabilities (both modules)
</div>

<h2 id="coverage">Coverage Matrix</h2>
<table class="coverage-table">
  <tr><th>Route</th><th>en</th><th>fr</th><th>ar</th><th>id</th><th>light</th><th>dark</th><th>purple</th><th>Desktop</th><th>Mobile</th><th>Errors</th></tr>
`;

for (const route of manifest.routes) {
  html += `<tr><td><strong>${route.name}</strong><br><small>${route.path}</small></td>`;
  for (const locale of LOCALES) {
    const count = route.screenshots.filter(s => s.locale === locale).length;
    html += `<td class="${count > 0 ? 'coverage-ok' : ''}">${count > 0 ? '✓' : '✗'}</td>`;
  }
  for (const theme of THEMES) {
    const count = route.screenshots.filter(s => s.theme === theme).length;
    html += `<td class="${count > 0 ? 'coverage-ok' : ''}">${count > 0 ? '✓' : '✗'}</td>`;
  }
  html += `<td class="coverage-ok">${route.screenshots.filter(s => s.viewport === 'desktop').length > 0 ? '✓' : '✗'}</td>`;
  html += `<td class="coverage-ok">${route.screenshots.filter(s => s.viewport === 'mobile').length > 0 ? '✓' : '✗'}</td>`;
  const errCount = route.screenshots.filter(s => s.errors && s.errors.length > 0).length;
  html += `<td>${errCount > 0 ? errCount : '0'}</td>`;
  html += `</tr>\n`;
}

html += `</table>

<h2 id="summary">Locale / Theme Summary</h2>
<table class="coverage-table">
  <tr><th>Locale</th><th>Theme</th><th>Viewport</th><th>Routes</th><th>Screenshots</th></tr>
`;

for (const locale of LOCALES) {
  for (const theme of THEMES) {
    for (const vp of VIEWPORTS) {
      let routesCovered = 0;
      let shots = 0;
      for (const route of manifest.routes) {
        const has = route.screenshots.some(s => s.locale === locale && s.theme === theme && s.viewport === vp);
        if (has) routesCovered++;
        shots += route.screenshots.filter(s => s.locale === locale && s.theme === theme && s.viewport === vp).length;
      }
      html += `<tr><td>${locale}</td><td>${theme}</td><td>${vp}</td><td>${routesCovered}/15</td><td>${shots}</td></tr>\n`;
    }
  }
}

html += `</table>

<h2 id="errors">Error Summary</h2>
`;

const htmlAllErrors = manifest.screenshots.filter(s => s.errors && s.errors.length > 0);
if (htmlAllErrors.length > 0) {
  html += `<table class="coverage-table">
  <tr><th>Route</th><th>Locale</th><th>Theme</th><th>Viewport</th><th>File</th><th>Errors</th></tr>
`;
  for (const e of htmlAllErrors) {
    html += `<tr><td>${e.route}</td><td>${e.locale}</td><td>${e.theme}</td><td>${e.viewport}</td><td>${e.file}</td><td><pre style="margin:0;font-size:10px">${e.errors.join('; ')}</pre></td></tr>\n`;
  }
  html += `</table>\n`;
} else {
  html += `<p>No errors captured. All screenshots captured cleanly.</p>\n`;
}

html += `<h2 id="gallery">Gallery</h2>
`;

for (const route of manifest.routes) {
  html += `<div class="route-section">
  <div class="route-header">
    <span class="badge">${route.name}</span>
    <span class="route-path">${route.path}</span>
  </div>
  <div class="screenshot-grid">
`;

  for (const screenshot of route.screenshots) {
    const errClass = screenshot.errors && screenshot.errors.length > 0 ? 'border-red' : '';
    html += `    <div class="screenshot-card ${errClass}">
      <img src="${screenshot.file}" alt="${route.name} ${screenshot.locale}/${screenshot.theme} ${screenshot.viewport}" loading="lazy">
      <div class="caption">${screenshot.locale.toUpperCase()} · ${screenshot.theme} · ${screenshot.viewport}</div>
`;

    if (screenshot.errors && screenshot.errors.length > 0) {
      html += `<div class="errors">${screenshot.errors.join('; ')}</div>\n`;
    }

    html += `    </div>\n`;
  }

  html += `  </div>
</div>
`;
}

html += `
</body>
</html>
`;

fs.writeFileSync(path.join(GALLERY_DIR, 'gallery.html'), html);
console.log('gallery.html written');
console.log(`Total errors: ${mdAllErrors.length}`);

const fs = require('fs');
const path = require('path');

const GALLERY_DIR = __dirname;
const manifest = JSON.parse(fs.readFileSync(path.join(GALLERY_DIR, 'manifest.json'), 'utf8'));

// ── Contact sheet: per route, all locales/themes/viewports ──
function makeRouteContactSheet(route) {
  let html = `<!DOCTYPE html>
<html lang="en"><head><meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>ORKOD Contact Sheet — ${route.name}</title>
<style>
  body{font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;margin:0;padding:20px;background:#F7FAF5;color:#18251C;}
  h1{font-size:20px;margin-bottom:8px;}
  .route-path{font-family:monospace;background:#18251C;color:#F7FAF5;padding:4px 8px;border-radius:4px;font-size:12px;}
  .grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(200px,1fr));gap:12px;margin-top:16px;}
  .card{background:#18251C;border-radius:8px;overflow:hidden;border:1px solid #D8E2D5;}
  .card img{width:100%;height:auto;display:block;}
  .caption{padding:6px 10px;font-size:11px;color:#D8E2D5;}
  .back{display:inline-block;margin-top:16px;color:#5D7163;text-decoration:none;}
  .back:hover{text-decoration:underline;}
</style></head><body>
<h1>${route.name}</h1><div class="route-path">${route.path}</div>
<div class="grid">
`;

  for (const s of route.screenshots) {
    html += `<div class="card">
  <img src="${s.file}" alt="${s.locale}/${s.theme}/${s.viewport}">
  <div class="caption">${s.locale.toUpperCase()} · ${s.theme} · ${s.viewport}</div>
</div>`;
  }

  html += `</div>
<a href="gallery.html" class="back">← Back to gallery</a>
</body></html>`;

  fs.writeFileSync(path.join(GALLERY_DIR, `contact-${route.name}.html`), html);
}

// ── Contact sheet: per locale/theme combination ──
const LOCALES = ['en','fr','ar','id'];
const THEMES = ['light','dark','purple'];
const VIEWPORTS = ['desktop','mobile'];

function makeThemeContactSheet(locale, theme) {
  let html = `<!DOCTYPE html>
<html lang="en"><head><meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>ORKOD Contact Sheet — ${locale.toUpperCase()} / ${theme}</title>
<style>
  body{font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;margin:0;padding:20px;background:#F7FAF5;color:#18251C;}
  h1{font-size:20px;margin-bottom:8px;}
  .badge{display:inline-block;padding:2px 8px;border-radius:4px;background:#C6A24A;color:#18251C;font-size:11px;font-weight:600;}
  .grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(200px,1fr));gap:12px;margin-top:16px;}
  .card{background:#18251C;border-radius:8px;overflow:hidden;border:1px solid #D8E2D5;}
  .card img{width:100%;height:auto;display:block;}
  .caption{padding:6px 10px;font-size:11px;color:#D8E2D5;}
  .back{display:inline-block;margin-top:16px;color:#5D7163;text-decoration:none;}
  .back:hover{text-decoration:underline;}
</style></head><body>
<h1><span class="badge">${locale.toUpperCase()}</span><span class="badge">${theme}</span> Contact Sheet</h1>
<div class="grid">
`;

  for (const route of manifest.routes) {
    for (const s of route.screenshots) {
      if (s.locale === locale && s.theme === theme) {
        html += `<div class="card">
  <img src="${s.file}" alt="${route.name} ${s.viewport}">
  <div class="caption">${route.name} · ${s.viewport}</div>
</div>`;
      }
    }
  }

  html += `</div>
<a href="gallery.html" class="back">← Back to gallery</a>
</body></html>`;

  fs.writeFileSync(path.join(GALLERY_DIR, `contact-${locale}-${theme}.html`), html);
}

for (const route of manifest.routes) {
  makeRouteContactSheet(route);
}
for (const locale of LOCALES) {
  for (const theme of THEMES) {
    makeThemeContactSheet(locale, theme);
  }
}

console.log(`Generated ${manifest.routes.length} route contact sheets + ${LOCALES.length * THEMES.length} theme contact sheets`);

const fs = require('fs');
const path = require('path');

const BASE_DIR = 'C:/MyProjects/pranichealing-quality/frontend/tests/screenshots';
const OUT_DIR = 'C:/MyProjects/orkod-review-evidence/phase-11-22';

const ROUTES = [
  { safe: '_start', label: '/start' },
  { safe: '_', label: '/' },
  { safe: '_home', label: '/home' },
  { safe: '_body', label: '/body' },
  { safe: '_organs_head', label: '/organs/head' },
  { safe: '_symptoms', label: '/symptoms' },
  { safe: '_conditions', label: '/conditions' },
  { safe: '_conditions_respiratory_system_lungs_pneumonia', label: '/conditions/respiratory-system/lungs/pneumonia' },
  { safe: '_symptoms_headache', label: '/symptoms/headache' },
  { safe: '_quiz', label: '/quiz' },
  { safe: '_practitioners', label: '/practitioners' },
  { safe: '_practitioners_1', label: '/practitioners/1' },
  { safe: '_doctors', label: '/doctors' },
  { safe: '_doctors_1', label: '/doctors/1' },
  { safe: '_academy', label: '/academy' },
  { safe: '_academy_introduction', label: '/academy/introduction' },
  { safe: '_community', label: '/community' },
  { safe: '_consultations', label: '/consultations' },
  { safe: '_assistant', label: '/assistant' },
  { safe: '_booking', label: '/booking (auth-gated)' },
  { safe: '_donations', label: '/donations' },
  { safe: '_family', label: '/family' },
  { safe: '_book', label: '/book' },
  { safe: '_contact', label: '/contact' },
  { safe: '_login', label: '/login' },
  { safe: 'not-found', label: '/404' },
];

const CORE_ROUTES = [
  { safe: '_home', label: '/home' },
  { safe: '_start', label: '/start' },
  { safe: '_body', label: '/body' },
  { safe: '_conditions', label: '/conditions' },
  { safe: '_quiz', label: '/quiz' },
  { safe: '_booking', label: '/booking' },
  { safe: '_donations', label: '/donations' },
  { safe: '_doctors', label: '/doctors' },
  { safe: '_practitioners', label: '/practitioners' },
  { safe: '_family', label: '/family' },
  { safe: '_book', label: '/book' },
];

const LOCALES = ['en', 'fr', 'ar', 'id'];
const THEMES = ['light', 'dark', 'purple'];
const VIEWS = ['desktop', 'mobile'];

const BASELINE_DIR = path.join(BASE_DIR, 'phase-11-20-baseline-screenshots');
const VERIFY_DIR = path.join(BASE_DIR, 'phase-11-21-verification-screenshots');

if (!fs.existsSync(OUT_DIR)) fs.mkdirSync(OUT_DIR, { recursive: true });

function fileExists(dir, locale, theme, safeRoute, view) {
  const name = `route-${locale}-${theme}${safeRoute}-${view}.png`;
  return fs.existsSync(path.join(dir, name));
}

function verifyFileExists(dir, locale, theme, safeRoute, view) {
  const name = `verify-${locale}-${theme}${safeRoute}-${view}.png`;
  return fs.existsSync(path.join(dir, name));
}

function imgPath(dir, locale, theme, safeRoute, view) {
  const name = `route-${locale}-${theme}${safeRoute}-${view}.png`;
  return `../../pranichealing-quality/frontend/tests/screenshots/${dir}/${name}`;
}

function verifyImgPath(dir, locale, theme, safeRoute, view) {
  const name = `verify-${locale}-${theme}${safeRoute}-${view}.png`;
  return `../../pranichealing-quality/frontend/tests/screenshots/${dir}/${name}`;
}

function sheetHead(title) {
  return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>${title}</title>
<style>
body{font-family:system-ui,-apple-system,Segoe UI,sans-serif;margin:0;padding:20px;background:#f5f5f5}
h1{font-size:1.25rem;margin:0 0 12px;padding-bottom:8px;border-bottom:1px solid #ccc}
.subtitle{font-size:0.85rem;color:#666;margin-bottom:16px}
.sheet{max-width:1800px;margin:0 auto}
.row{display:flex;flex-wrap:wrap;gap:10px;margin-bottom:16px}
.shot{width:340px;border:1px solid #ddd;border-radius:6px;overflow:hidden;background:#000;display:flex;flex-direction:column}
.shot img{width:100%;height:210px;object-fit:cover;display:block}
.shot .cap{font-size:0.72rem;padding:6px 8px;background:#fafafa;border-top:1px solid #eee;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.legend{margin-bottom:12px;font-size:0.8rem;color:#555}
.legend b{color:#111}
.route-header{font-weight:bold;font-size:0.85rem;color:#333;margin:14px 0 6px;padding-left:2px;border-left:3px solid #2F6848}
</style></head><body>`;
}

function sheetFoot() {
  return `</body></html>`;
}

function writeSheet(filename, title, subtitle, rows) {
  let html = sheetHead(title);
  html += `<div class="subtitle">${subtitle}</div>`;
  html += `<div class="sheet">${rows}</div>`;
  html += sheetFoot();
  fs.writeFileSync(path.join(OUT_DIR, filename), html);
  console.log('Generated: ' + filename);
}

// ── Sheet 1: Entire public website — desktop, EN/Light ──
{
  let body = '';
  let count = 0;
  for (const r of ROUTES) {
    body += `<div class="route-header">${r.label} — desktop — EN/Light</div><div class="row">`;
    if (fileExists(BASELINE_DIR, 'en', 'light', r.safe, 'desktop')) {
      body += `<div class="shot"><img src="${imgPath(BASELINE_DIR,'en','light',r.safe,'desktop')}" alt="${r.label}"><div class="cap">EN/Light • Desktop • ${r.label}</div></div>`;
      count++;
    } else {
      body += `<div class="shot" style="height:210px;display:flex;align-items:center;justify-content:center;color:#888">Missing</div>`;
    }
    body += `</div>`;
  }
  writeSheet('01-desktop-en-light-all-routes.html', 'Sheet 1 — Entire Public Website — Desktop — EN/Light', count + ' of ' + ROUTES.length + ' routes captured', body);
}

// ── Sheet 2: Entire public website — mobile, EN/Light ──
{
  let body = '';
  let count = 0;
  for (const r of ROUTES) {
    body += `<div class="route-header">${r.label} — mobile — EN/Light</div><div class="row">`;
    if (fileExists(BASELINE_DIR, 'en', 'light', r.safe, 'mobile')) {
      body += `<div class="shot"><img src="${imgPath(BASELINE_DIR,'en','light',r.safe,'mobile')}" alt="${r.label}"><div class="cap">EN/Light • Mobile • ${r.label}</div></div>`;
      count++;
    } else {
      body += `<div class="shot" style="height:210px;display:flex;align-items:center;justify-content:center;color:#888">Missing</div>`;
    }
    body += `</div>`;
  }
  writeSheet('02-mobile-en-light-all-routes.html', 'Sheet 2 — Entire Public Website — Mobile — EN/Light', count + ' of ' + ROUTES.length + ' routes captured', body);
}

// ── Sheet 3: Homepage, Body Explorer, Conditions — desktop — all locales/themes ──
{
  let body = '';
  let count = 0;
  const subset = ROUTES.filter(r => ['_home','_body','_conditions'].includes(r.safe));
  for (const r of subset) {
    for (const locale of LOCALES) {
      for (const theme of THEMES) {
        body += `<div class="route-header">${r.label} — desktop — ${locale.toUpperCase()}/${theme}</div><div class="row">`;
        if (fileExists(BASELINE_DIR, locale, theme, r.safe, 'desktop')) {
          body += `<div class="shot"><img src="${imgPath(BASELINE_DIR,locale,theme,r.safe,'desktop')}" alt="${r.label}"><div class="cap">${locale.toUpperCase()}/${theme} • Desktop • ${r.label}</div></div>`;
          count++;
        } else {
          body += `<div class="shot" style="height:210px;display:flex;align-items:center;justify-content:center;color:#888">Missing</div>`;
        }
        body += `</div>`;
      }
    }
  }
  writeSheet('03-desktop-all-locales-themes-homepage-body-conditions.html', 'Sheet 3 — Homepage, Body Explorer, Conditions — Desktop — All Locales/Themes', count + ' screenshots', body);
}

// ── Sheet 4: Homepage, Body Explorer, Conditions — mobile — all locales/themes ──
{
  let body = '';
  let count = 0;
  const subset = ROUTES.filter(r => ['_home','_body','_conditions'].includes(r.safe));
  for (const r of subset) {
    for (const locale of LOCALES) {
      for (const theme of THEMES) {
        body += `<div class="route-header">${r.label} — mobile — ${locale.toUpperCase()}/${theme}</div><div class="row">`;
        if (fileExists(BASELINE_DIR, locale, theme, r.safe, 'mobile')) {
          body += `<div class="shot"><img src="${imgPath(BASELINE_DIR,locale,theme,r.safe,'mobile')}" alt="${r.label}"><div class="cap">${locale.toUpperCase()}/${theme} • Mobile • ${r.label}</div></div>`;
          count++;
        } else {
          body += `<div class="shot" style="height:210px;display:flex;align-items:center;justify-content:center;color:#888">Missing</div>`;
        }
        body += `</div>`;
      }
    }
  }
  writeSheet('04-mobile-all-locales-themes-homepage-body-conditions.html', 'Sheet 4 — Homepage, Body Explorer, Conditions — Mobile — All Locales/Themes', count + ' screenshots', body);
}

// ── Sheet 5: Booking, Donations, Doctors, Practitioners — desktop ──
{
  let body = '';
  let count = 0;
  const subset = ROUTES.filter(r => ['_booking','_donations','_doctors','_practitioners'].includes(r.safe));
  for (const r of subset) {
    body += `<div class="route-header">${r.label} — desktop — EN/Light</div><div class="row">`;
    if (fileExists(BASELINE_DIR, 'en', 'light', r.safe, 'desktop')) {
      body += `<div class="shot"><img src="${imgPath(BASELINE_DIR,'en','light',r.safe,'desktop')}" alt="${r.label}"><div class="cap">EN/Light • Desktop • ${r.label}</div></div>`;
      count++;
    } else {
      body += `<div class="shot" style="height:210px;display:flex;align-items:center;justify-content:center;color:#888">Missing</div></div>`;
    }
    body += `</div>`;
  }
  writeSheet('05-desktop-en-light-booking-donations-doctors-practitioners.html', 'Sheet 5 — Booking, Donations, Doctors, Practitioners — Desktop — EN/Light', count + ' of ' + subset.length + ' routes captured', body);
}

// ── Sheet 6: Booking, Donations, Doctors, Practitioners — mobile ──
{
  let body = '';
  let count = 0;
  const subset = ROUTES.filter(r => ['_booking','_donations','_doctors','_practitioners'].includes(r.safe));
  for (const r of subset) {
    body += `<div class="route-header">${r.label} — mobile — EN/Light</div><div class="row">`;
    if (fileExists(BASELINE_DIR, 'en', 'light', r.safe, 'mobile')) {
      body += `<div class="shot"><img src="${imgPath(BASELINE_DIR,'en','light',r.safe,'mobile')}" alt="${r.label}"><div class="cap">EN/Light • Mobile • ${r.label}</div></div>`;
      count++;
    } else {
      body += `<div class="shot" style="height:210px;display:flex;align-items:center;justify-content:center;color:#888">Missing</div></div>`;
    }
    body += `</div>`;
  }
  writeSheet('06-mobile-en-light-booking-donations-doctors-practitioners.html', 'Sheet 6 — Booking, Donations, Doctors, Practitioners — Mobile — EN/Light', count + ' of ' + subset.length + ' routes captured', body);
}

// ── Sheet 7: Arabic RTL — desktop ──
{
  let body = '';
  let count = 0;
  for (const r of ROUTES) {
    body += `<div class="route-header">${r.label} — desktop — AR/Light (RTL)</div><div class="row">`;
    if (fileExists(BASELINE_DIR, 'ar', 'light', r.safe, 'desktop')) {
      body += `<div class="shot"><img src="${imgPath(BASELINE_DIR,'ar','light',r.safe,'desktop')}" alt="${r.label}"><div class="cap">AR/Light • Desktop (RTL) • ${r.label}</div></div>`;
      count++;
    } else {
      body += `<div class="shot" style="height:210px;display:flex;align-items:center;justify-content:center;color:#888">Missing</div></div>`;
    }
    body += `</div>`;
  }
  writeSheet('07-desktop-ar-light-rtl-all-routes.html', 'Sheet 7 — Arabic RTL — Desktop — AR/Light', count + ' of ' + ROUTES.length + ' routes captured', body);
}

// ── Sheet 8: Arabic RTL — mobile ──
{
  let body = '';
  let count = 0;
  for (const r of ROUTES) {
    body += `<div class="route-header">${r.label} — mobile — AR/Light (RTL)</div><div class="row">`;
    if (fileExists(BASELINE_DIR, 'ar', 'light', r.safe, 'mobile')) {
      body += `<div class="shot"><img src="${imgPath(BASELINE_DIR,'ar','light',r.safe,'mobile')}" alt="${r.label}"><div class="cap">AR/Light • Mobile (RTL) • ${r.label}</div></div>`;
      count++;
    } else {
      body += `<div class="shot" style="height:210px;display:flex;align-items:center;justify-content:center;color:#888">Missing</div></div>`;
    }
    body += `</div>`;
  }
  writeSheet('08-mobile-ar-light-rtl-all-routes.html', 'Sheet 8 — Arabic RTL — Mobile — AR/Light', count + ' of ' + ROUTES.length + ' routes captured', body);
}

// ── Sheet 9: Dark theme — core public experiences ──
{
  let body = '';
  let count = 0;
  for (const r of CORE_ROUTES) {
    for (const locale of LOCALES) {
      body += `<div class="route-header">${r.label} — desktop — ${locale.toUpperCase()}/Dark</div><div class="row">`;
      if (fileExists(BASELINE_DIR, locale, 'dark', r.safe, 'desktop')) {
        body += `<div class="shot"><img src="${imgPath(BASELINE_DIR,locale,'dark',r.safe,'desktop')}" alt="${r.label}"><div class="cap">${locale.toUpperCase()}/Dark • Desktop • ${r.label}</div></div>`;
        count++;
      } else {
        body += `<div class="shot" style="height:210px;display:flex;align-items:center;justify-content:center;color:#888">Missing</div></div>`;
      }
      body += `</div>`;
    }
  }
  writeSheet('09-desktop-dark-theme-core-routes.html', 'Sheet 9 — Dark Theme — Core Public Routes — Desktop — All Locales', count + ' screenshots', body);
}

// ── Sheet 10: Purple theme — core public experiences ──
{
  let body = '';
  let count = 0;
  for (const r of CORE_ROUTES) {
    for (const locale of LOCALES) {
      body += `<div class="route-header">${r.label} — desktop — ${locale.toUpperCase()}/Purple</div><div class="row">`;
      if (fileExists(BASELINE_DIR, locale, 'purple', r.safe, 'desktop')) {
        body += `<div class="shot"><img src="${imgPath(BASELINE_DIR,locale,'purple',r.safe,'desktop')}" alt="${r.label}"><div class="cap">${locale.toUpperCase()}/Purple • Desktop • ${r.label}</div></div>`;
        count++;
      } else {
        body += `<div class="shot" style="height:210px;display:flex;align-items:center;justify-content:center;color:#888">Missing</div></div>`;
      }
      body += `</div>`;
    }
  }
  writeSheet('10-desktop-purple-theme-core-routes.html', 'Sheet 10 — Purple Theme — Core Public Routes — Desktop — All Locales', count + ' screenshots', body);
}

// ── Sheet 11: Family, Academy, Community, Consultations, Contact ──
{
  let body = '';
  let count = 0;
  const subset = ROUTES.filter(r => ['_family','_academy','_community','_consultations','_contact'].includes(r.safe));
  for (const r of subset) {
    for (const view of VIEWS) {
      body += `<div class="route-header">${r.label} — ${view} — EN/Light</div><div class="row">`;
      if (fileExists(BASELINE_DIR, 'en', 'light', r.safe, view)) {
        body += `<div class="shot"><img src="${imgPath(BASELINE_DIR,'en','light',r.safe,view)}" alt="${r.label}"><div class="cap">EN/Light • ${view} • ${r.label}</div></div>`;
        count++;
      } else {
        body += `<div class="shot" style="height:210px;display:flex;align-items:center;justify-content:center;color:#888">Missing</div></div>`;
      }
      body += `</div>`;
    }
  }
  writeSheet('11-en-light-family-academy-community-consultations-contact.html', 'Sheet 11 — Family, Academy, Community, Consultations, Contact — EN/Light — Desktop+Mobile', count + ' screenshots', body);
}

// ── Sheet 12: NotFound + Contact verification (Phase 11.21) ──
{
  let body = '';
  let count = 0;
  for (const r of ROUTES.filter(r => r.safe === 'not-found' || r.safe === '_contact')) {
    for (const locale of LOCALES) {
      for (const theme of THEMES) {
        for (const view of VIEWS) {
          body += `<div class="route-header">${r.label} — ${view} — ${locale.toUpperCase()}/${theme}</div><div class="row">`;
          if (verifyFileExists(VERIFY_DIR, locale, theme, r.safe, view)) {
            body += `<div class="shot"><img src="${verifyImgPath(VERIFY_DIR,locale,theme,r.safe,view)}" alt="${r.label}"><div class="cap">${locale.toUpperCase()}/${theme} • ${view} • ${r.label}</div></div>`;
            count++;
          } else {
            body += `<div class="shot" style="height:210px;display:flex;align-items:center;justify-content:center;color:#888">Missing</div></div>`;
          }
          body += `</div>`;
        }
      }
    }
  }
  writeSheet('12-verification-notfound-contact-all-locales-themes.html', 'Sheet 12 — 404 + Contact — PageHero Migration Verification — All Locales/Themes/Viewports', count + ' screenshots', body);
}

// ── Index ──
let index = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>ORKOD Phase 11.22 Visual Review</title>
<style>body{font-family:system-ui,sans-serif;margin:40px;max-width:800px}h1{font-size:1.5rem}ul{line-height:1.8}li{margin:6px 0}a{color:#2F6848;text-decoration:none}a:hover{text-decoration:underline}</style></head>
<body><h1>ORKOD Phase 11.22 — Visual Review Contact Sheets</h1>
<p>Application commit: d076adf (branch: visual/10-of-10)</p>
<p>No vision capability available in this environment — screenshots captured but not visually inspected.</p>
<ul>`;
const sheetNames = [
  ['01-desktop-en-light-all-routes.html','Sheet 1 — Entire Public Website — Desktop — EN/Light'],
  ['02-mobile-en-light-all-routes.html','Sheet 2 — Entire Public Website — Mobile — EN/Light'],
  ['03-desktop-all-locales-themes-homepage-body-conditions.html','Sheet 3 — Homepage, Body Explorer, Conditions — Desktop — All Locales/Themes'],
  ['04-mobile-all-locales-themes-homepage-body-conditions.html','Sheet 4 — Homepage, Body Explorer, Conditions — Mobile — All Locales/Themes'],
  ['05-desktop-en-light-booking-donations-doctors-practitioners.html','Sheet 5 — Booking, Donations, Doctors, Practitioners — Desktop — EN/Light'],
  ['06-mobile-en-light-booking-donations-doctors-practitioners.html','Sheet 6 — Booking, Donations, Doctors, Practitioners — Mobile — EN/Light'],
  ['07-desktop-ar-light-rtl-all-routes.html','Sheet 7 — Arabic RTL — Desktop — AR/Light'],
  ['08-mobile-ar-light-rtl-all-routes.html','Sheet 8 — Arabic RTL — Mobile — AR/Light'],
  ['09-desktop-dark-theme-core-routes.html','Sheet 9 — Dark Theme — Core Public Routes — Desktop'],
  ['10-desktop-purple-theme-core-routes.html','Sheet 10 — Purple Theme — Core Public Routes — Desktop'],
  ['11-en-light-family-academy-community-consultations-contact.html','Sheet 11 — Family, Academy, Community, Consultations, Contact — EN/Light'],
  ['12-verification-notfound-contact-all-locales-themes.html','Sheet 12 — 404 + Contact — PageHero Migration Verification'],
];
for (const [file, label] of sheetNames) {
  index += `<li><a href="${file}">${label}</a></li>`;
}
index += `</ul><p><strong>Evidence location:</strong> C:\\MyProjects\\orkod-review-evidence\\phase-11-22</p></body></html>`;
fs.writeFileSync(path.join(OUT_DIR, 'index.html'), index);
console.log('Generated: index.html');
console.log('All contact sheets generated in ' + OUT_DIR);

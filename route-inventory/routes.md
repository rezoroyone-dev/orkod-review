ORKOD Public Website — Route Inventory
Application commit: d076adf (branch: visual/10-of-10)
Review branch: visual-review/orkod-final-10-of-10-2026-11-29
Generated: 2026-11-29

──────────────────────────────────────────────────────────────
PUBLIC ROUTES (23 routes, chrome: public or none)
──────────────────────────────────────────────────────────────

CLASS A — Public & accessible (no auth required):
  /start              StartJourney              chrome: none
  /                   LanguageGate              chrome: none
  /home               Home                      chrome: public
  /body               BodyExplorer              chrome: public, stage: true
  /organs/:region     OrganInfo                 chrome: public
  /symptoms           Symptoms                  chrome: public
  /conditions         Conditions                chrome: public
  /conditions/:cat/:org/:slug  ConditionDetail  chrome: public
  /symptoms/:slug     SymptomDetail             chrome: public
  /practitioners      Practitioners             chrome: public
  /practitioners/:id  PractitionerDetail        chrome: public
  /doctors            Doctors                   chrome: public
  /doctors/:id        DoctorDetail              chrome: public
  /academy            Academy                   chrome: public
  /academy/:slug      AcademyCourse             chrome: public
  /community          Community                 chrome: public
  /consultations      Consultations             chrome: public
  /assistant          Assistant                 chrome: public
  /donations          Donations                 chrome: public
  /family             Family                    chrome: public
  /book               BookShop                  chrome: public
  /contact            ContactUs                 chrome: public

CLASS B — Authentication-gated:
  /quiz               Quiz                      chrome: public, requiresAuth: true
  /booking            BookingLandingPage        chrome: public, requiresAuth: true
  /specialty/:slug    SpecialtyBookingPage      chrome: public, requiresAuth: true

CLASS C — Backend-dependent (shows offline state without backend):
  /donations, /booking, /specialty/:slug, /quiz

CLASS D — Redirect:
  /donate → /donations

CLASS E — Error/fallback:
  /:pathMatch(.*)*    NotFound                  chrome: none

──────────────────────────────────────────────────────────────
ADMIN ROUTES (19 routes, chrome: admin — excluded from public audit)
──────────────────────────────────────────────────────────────
/admin/Dashboard, /admin/Profile, /admin/Scheduler, /admin/People,
/admin/bill, /admin/healers, /admin/sms, /admin/license, /admin/ToolBar,
/admin/report, /admin/Meditations, /admin/Center, /admin/ToolBox,
/admin/Help, /admin/Roles, /admin/Users, /admin/Availability,
/admin/Inbox, /admin/AuditLogs

──────────────────────────────────────────────────────────────
SCREENSHOT COVERAGE
──────────────────────────────────────────────────────────────
Phase 11.20 baseline: 552 screenshots
  23 routes × 4 locales (en, fr, ar, id) × 3 themes (light, dark, purple) × 2 viewports (1440×900, 390×844)

Phase 11.21 verification: 48 screenshots
  2 modified routes (/contact, /404) × 4 locales × 3 themes × 2 viewports

Phase 11.22 contact sheets: 12 HTML sheets + index.html
  All sheets reference existing screenshot PNGs (no new captures needed)

──────────────────────────────────────────────────────────────
VIEWPORTS TESTED
──────────────────────────────────────────────────────────────
All public routes: 1440×900 (desktop), 390×844 (mobile)
Core routes (all 8 viewports): 320×800, 360×800, 390×844, 414×896,
  768×1024, 1024×768, 1440×900, 1920×1080

──────────────────────────────────────────────────────────────
LOCALE / THEME COVERAGE
──────────────────────────────────────────────────────────────
Locales: en, fr, ar, id
Themes: light, dark, purple
Total combinations: 4 × 3 = 12 per route per viewport

──────────────────────────────────────────────────────────────
EVIDENCE LOCATION
──────────────────────────────────────────────────────────────
Contact sheets: contact-sheets/
Selected screenshots: selected-screenshots/
Route inventory: route-inventory/
Full-resolution screenshots: C:\MyProjects\pranichealing-quality\frontend\tests\screenshots\
  phase-11-20-baseline-screenshots/ (552 PNGs)
  phase-11-21-verification-screenshots/ (48 PNGs)

──────────────────────────────────────────────────────────────
VISUAL INSPECTION STATUS
──────────────────────────────────────────────────────────────
No vision capability available in this environment.
Screenshots captured but NOT visually inspected.
Contact sheets published for independent human review.

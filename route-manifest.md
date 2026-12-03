# Route Coverage Manifest

**ORKOD / Pranic Healing — Visual Review**  
Generated: 2026-12-03  
Total routes captured: 17  
Desktop screenshots: 17  
Mobile screenshots: 17

## Routes

| Route | Desktop | Mobile | Status |
|-------|---------|--------|--------|
| / | ✅ | ✅ | LanguageGate — renders correctly |
| /start | ✅ | ✅ | StartJourney — renders correctly |
| /home | ✅ | ✅ | HomePage — renders correctly |
| /body | ✅ | ✅ | BodyExplorer — renders correctly |
| /symptoms | ✅ | ✅ | Symptoms — renders correctly |
| /conditions | ✅ | ✅ | Conditions — renders correctly |
| /practitioners | ✅ | ✅ | Practitioners — renders correctly |
| /doctors | ✅ | ✅ | Doctors — renders correctly |
| /academy | ✅ | ✅ | Academy — renders correctly |
| /community | ✅ | ✅ | Community — renders correctly |
| /consultations | ✅ | ✅ | Consultations — previously failed, now fixed |
| /assistant | ✅ | ✅ | Assistant — previously failed, now fixed |
| /donations | ✅ | ✅ | Donations — previously failed, now fixed |
| /family | ✅ | ✅ | Family — previously failed, now fixed |
| /book | ✅ | ✅ | BookShop — renders correctly |
| /contact | ✅ | ✅ | ContactUs — renders correctly |
| /login | ✅ | ✅ | LogIn — renders correctly |

## Previously Failing Routes (Fixed)

All four desktop routes that were previously failing in Playwright now render successfully:

1. **/consultations** — Desktop page was blank (body text length 0). Now renders with content.
2. **/assistant** — Desktop page was blank (body text length 0). Now renders with content.
3. **/donations** — Two browser console errors. Now renders without console errors.
4. **/family** — Two browser console errors. Now renders without console errors.

## Coverage Limitations

- **Locales:** English only. French, Arabic, Indonesian not captured.
- **Themes:** Default nature-green only. Dark and Purple themes not captured.
- **Mobile viewports:** 390×844 only. Other mobile sizes not tested.

## Screenshot URLs

Raw image URLs will be available after pushing to `rezoroyone-dev/orkod-review` at:
- Desktop: `https://raw.githubusercontent.com/rezoroyone-dev/orkod-review/visual-review/orkod-final-day-2026-12-03/screenshots/desktop/{Route}-desktop.png`
- Mobile: `https://raw.githubusercontent.com/rezoroyone-dev/orkod-review/visual-review/orkod-final-day-2026-12-03/screenshots/mobile/{Route}-mobile.png`

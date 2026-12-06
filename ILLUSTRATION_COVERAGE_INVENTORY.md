# ORKOD Read More Illustration Coverage Inventory
*Phase 29.2 Area 3 — External Body Parts & Hands*

## Current State: OrganInfoPage.vue
- **Route**: `/organs/:id` (only for internal organs via `isOrgan()` check)
- **Illustrations**: 7 SVG files for brain, heart, lungs, liver, stomach, intestines, kidneys
- **Component**: `src/views/public/OrganInfoPage.vue`

## Gap Analysis: Missing Illustrations (17 Total)

### External Body Regions (15) — NO Illustrations
| Region | Title Key | Symptom Slug | Current Route | Illustration Needed |
|--------|-----------|--------------|---------------|---------------------|
| head | Region_Head | headache | /symptoms/headache | ❌ |
| eyes | Region_Eyes | eye-strain | /symptoms/eye-strain | ❌ |
| neck | Region_Neck | neck-pain | /symptoms/neck-pain | ❌ |
| shoulders | Region_Shoulder | shoulder-tension | /symptoms/shoulder-tension | ❌ |
| chest | Region_Chest | stress-anxiety | /symptoms/stress-anxiety | ❌ |
| abdomen | Region_Abdomen | digestive-discomfort | /symptoms/digestive-discomfort | ❌ |
| pelvis | Region_Pelvis | digestive-discomfort | /symptoms/digestive-discomfort | ❌ |
| arms | Region_Arms | joint-pain | /symptoms/joint-pain | ❌ |
| back | Region_Back | back-pain | /symptoms/back-pain | ❌ |
| lowerback | Region_LowerBack | back-pain | /symptoms/back-pain | ❌ |
| thigh | Region_Thigh | knee-pain | /symptoms/knee-pain | ❌ |
| knees | Region_Knees | knee-pain | /symptoms/knee-pain | ❌ |
| legs | Region_Legs | knee-pain | /symptoms/knee-pain | ❌ |
| ankle | Region_Ankle | joint-pain | /symptoms/joint-pain | ❌ |
| feet | Region_Feet | joint-pain | /symptoms/joint-pain | ❌ |

### Hands (2) — NO Illustrations
| Region | Title Key | Symptom Slug | Current Route | Illustration Needed |
|--------|-----------|--------------|---------------|---------------------|
| leftHand | Region_LeftHand | joint-pain | /symptoms/joint-pain | ❌ |
| rightHand | Region_RightHand | joint-pain | /symptoms/joint-pain | ❌ |

## Implementation Options

### Option A: Extend OrganInfoPage.vue
- Modify `isOrgan()` check to also accept external regions
- Add illustration mapping for 17 new regions
- Single component, single route pattern

### Option B: Create BodyAreaInfoPage.vue
- New component for external regions and hands
- Route: `/body-area/:id` or extend `/organs/:id` to handle both
- Separate concerns, cleaner architecture

### Option C: Embed in SymptomGuidePage.vue
- Add illustration section to existing symptom guide pages
- Route remains `/symptoms/:slug`
- No new routes, but symptom pages are data-driven

## Recommended: Option A (Extend OrganInfoPage)
**Rationale**:
- Minimal code change
- Consistent "Read More" UX from BodyExplorer3D callout
- Single illustration pattern (SVG + i18n title/desc)
- Route `/organs/:id` already exists and is wired to callout anchor

**Changes Required**:
1. `src/views/public/OrganInfoPage.vue`: Accept external region IDs
2. `src/data/anatomy.ts`: Export external region metadata (or import from body-regions.ts)
3. Add 17 SVG illustration files to `public/images/anatomy/illustrations/`
4. Update `OrganInfoPage.vue` illustration mapping

## SVG Illustration Specifications
- **Format**: SVG (scalable, small file size)
- **ViewBox**: 0 0 200 200 (consistent with existing organ SVGs)
- **Style**: Medical illustration, single-color path, matches REGION_COLORS
- **Naming**: `{region-id}.svg` (e.g., `head.svg`, `leftHand.svg`)
- **Location**: `public/images/anatomy/illustrations/`

## Existing Organ SVGs Reference (OrganInfoPage.vue lines 200-400)
```vue
<!-- Example: brain -->
<svg viewBox="0 0 200 200" fill="none" xmlns="http://www.w3.org/2000/svg">
  <path d="..." fill="currentColor" fill-opacity="0.22" stroke="currentColor" stroke-width="0.9" />
  <!-- ... -->
</svg>
```

## i18n Keys Already Present (All 17)
All title/description keys exist in en/fr/ar/id:
- `Region_{Id}`, `Region_{Id}_desc` for each of the 17 regions

## Effort Estimate
| Task | Effort |
|------|--------|
| Create 17 SVG illustrations | ~4-6 hours (medical illustration) |
| Extend OrganInfoPage.vue | ~30 min |
| Add illustration mapping | ~15 min |
| Test all 24 regions | ~30 min |
| **Total** | **~5-7 hours** |

## Acceptance Criteria
- [ ] All 24 anatomical regions (7 organs + 15 external + 2 hands) have "Read More" illustrations
- [ ] BodyExplorer3D callout "Read More" navigates to illustration page for all regions
- [ ] Illustrations render correctly at all 5 mobile viewports
- [ ] i18n titles/descriptions display in all 4 languages
- [ ] Visual regression snapshots pass
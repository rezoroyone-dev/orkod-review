# ORKOD Canonical Anatomy Inventory
*Generated for Phase 29.2 Final Acceptance Audit*

## Source Data
- **GLB Model**: `/public/models/orkod/orkod-human-body.8521db4e.glb` (Mandrake Male body base mesh, CC BY 4.0)
- **Anatomy Manifest**: `/public/models/anatomy/anatomy.json` (BodyParts3D curated)
- **Selector Configuration**: `src/data/body-regions.ts`, `src/data/anatomy.ts`
- **Selector UI**: `src/views/public/BodyExplorer3D.vue`

---

## 1. Internal Organs (7) — From Anatomy Manifest
*Selectable via organ layer; anchor to their own geometry centre*

| # | ID | Title Key | Description Key | Color (Hex) | Color (Three.js) | Manifest Region | Illustrations |
|---|----|-----------|-----------------|-------------|------------------|-----------------|---------------|
| 1 | brain | Region_Brain | Region_Brain_desc | #a89aa2 | 0xa89aa2 | ✅ | ✅ SVG |
| 2 | lungs | Region_Lungs | Region_Lungs_desc | #f2a6c0 | 0xf2a6c0 | ✅ | ✅ SVG |
| 3 | heart | Region_Heart | Region_Heart_desc | #d93a3f | 0xd93a3f | ✅ | ✅ SVG |
| 4 | liver | Region_Liver | Region_Liver_desc | #8f2f2f | 0x8f2f2f | ✅ | ✅ SVG |
| 5 | stomach | Region_Stomach | Region_Stomach_desc | #f2b03c | 0xf2b03c | ✅ | ✅ SVG |
| 6 | intestines | Region_Intestines | Region_Intestines_desc | #c98d86 | 0xc98d86 | ✅ | ✅ SVG |
| 7 | kidneys | Region_Kidneys | Region_Kidneys_desc | #c0572e | 0xc0572e | ✅ | ✅ SVG |

**Notes**:
- All 7 organs have SVG illustrations in `OrganInfoPage.vue`
- All 7 have manifest anchors in `anatomy.json` (22 total anchors include these 7)
- Route: `/organs/{id}`

---

## 2. External Body Regions (15) — From GLB Manifest Anchors
*Selectable via landmark dots on body shell; anchor points baked in manifest*

| # | ID | Title Key | Description Key | Manifest Anchor | Selector Group | Illustrations |
|---|----|-----------|-----------------|-----------------|----------------|---------------|
| 1 | head | Region_Head | Region_Head_desc | ✅ | Front + Back | ❌ |
| 2 | eyes | Region_Eyes | Region_Eyes_desc | ✅ | Front | ❌ |
| 3 | neck | Region_Neck | Region_Neck_desc | ✅ | Front + Back | ❌ |
| 4 | shoulders | Region_Shoulder | Region_Shoulder_desc | ✅ | Front + Back | ❌ |
| 5 | chest | Region_Chest | Region_Chest_desc | ✅ | Front | ❌ |
| 6 | abdomen | Region_Abdomen | Region_Abdomen_desc | ✅ | Front | ❌ |
| 7 | pelvis | Region_Pelvis | Region_Pelvis_desc | ✅ | Front + Back | ❌ |
| 8 | arms | Region_Arms | Region_Arms_desc | ✅ | Front | ❌ |
| 9 | back | Region_Back | Region_Back_desc | ✅ | Back | ❌ |
| 10 | lowerback | Region_LowerBack | Region_LowerBack_desc | ✅ | Back | ❌ |
| 11 | thigh | Region_Thigh | Region_Thigh_desc | ✅ | Front | ❌ |
| 12 | knees | Region_Knees | Region_Knees_desc | ✅ | Front + Back | ❌ |
| 13 | legs | Region_Legs | Region_Legs_desc | ✅ | Front + Back | ❌ |
| 14 | ankle | Region_Ankle | Region_Ankle_desc | ✅ | Back | ❌ |
| 15 | feet | Region_Feet | Region_Feet_desc | ✅ | Front + Back | ❌ |

**Notes**:
- 15 unique anchor keys in manifest (22 total - 7 organs = 15 external)
- All have i18n keys in en/fr/ar/id
- Route: `/symptoms/{regionSymptomSlug(id)}` (symptom guide)
- **NO SVG illustrations exist for any external region** (Area 3 gap)

---

## 3. Hand Regions (2) — Selectable Areas Without Manifest Anchors
*Selectable via landmark dots; mesh-based anchors (not in manifest)*

| # | ID | Title Key | Description Key | Manifest Anchor | Selector Group | Illustrations |
|---|----|-----------|-----------------|-----------------|----------------|---------------|
| 1 | leftHand | Region_LeftHand | Region_LeftHand_desc | ❌ | Hands | ❌ |
| 2 | rightHand | Region_RightHand | Region_RightHand_desc | ❌ | Hands | ❌ |

**Notes**:
- Not present in `anatomy.json` anchors (only 22 keys)
- Hand meshes loaded separately from body shell GLB
- Have REGION_COLORS entries (0xb8c4b8 sage)
- Have i18n keys in en/fr/ar/id
- Route: `/symptoms/joint-pain` (shared symptom slug)
- **NO SVG illustrations exist** (Area 3 gap)

---

## 4. BodyExplorer3D Selector Structure (29 Items Total)

### Group 1: Internal Organs (7)
```
brain, lungs, heart, liver, stomach, intestines, kidneys
```

### Group 2: Front Body Regions (12)
*From FRONT_BODY_REGIONS excluding 7 organs + 2 hands = 13, but 'head' duplicates with back → 12 unique front items*
```
head, eyes, neck, shoulders, chest, abdomen, pelvis, arms, thigh, knees, legs, feet
```

### Group 3: Back Body Regions (10)
*From BACK_BODY_REGIONS excluding 2 hands = 10*
```
head, neck, shoulders, back, lowerback, pelvis, legs, knees, ankle, feet
```

### Group 4: Hands (2)
```
leftHand, rightHand
```

**Total Selector Items**: 7 + 12 + 10 + 2 = **31 UI items** (but 29 unique anatomical regions since head/neck/shoulders/pelvis/legs/knees/feet appear in both front and back groups)

**Unique Anatomical Regions**: 7 organs + 15 external + 2 hands = **24 regions**

**Manifest Anchor Coverage**: 22/24 (missing: leftHand, rightHand)

---

## 5. i18n Key Coverage (en/fr/ar/id)

### Organs (7) — Complete
- Region_Brain, Region_Brain_desc ✅
- Region_Lungs, Region_Lungs_desc ✅
- Region_Heart, Region_Heart_desc ✅
- Region_Liver, Region_Liver_desc ✅
- Region_Stomach, Region_Stomach_desc ✅
- Region_Intestines, Region_Intestines_desc ✅
- Region_Kidneys, Region_Kidneys_desc ✅

### External Regions (15) — Complete
- Region_Head, Region_Head_desc ✅
- Region_Eyes, Region_Eyes_desc ✅
- Region_Neck, Region_Neck_desc ✅
- Region_Shoulder, Region_Shoulder_desc ✅
- Region_Chest, Region_Chest_desc ✅
- Region_Abdomen, Region_Abdomen_desc ✅
- Region_Pelvis, Region_Pelvis_desc ✅
- Region_Arms, Region_Arms_desc ✅
- Region_Back, Region_Back_desc ✅
- Region_LowerBack, Region_LowerBack_desc ✅
- Region_Thigh, Region_Thigh_desc ✅
- Region_Knees, Region_Knees_desc ✅
- Region_Legs, Region_Legs_desc ✅
- Region_Ankle, Region_Ankle_desc ✅
- Region_Feet, Region_Feet_desc ✅

### Hands (2) — Complete
- Region_LeftHand, Region_LeftHand_desc ✅
- Region_RightHand, Region_RightHand_desc ✅

---

## 6. REGION_COLORS Coverage (Three.js Materials)

| Region | Color (Hex) | Color (Int) | Source |
|--------|-------------|-------------|--------|
| brain | #a89aa2 | 0xa89aa2 | ANATOMY_ORGANS |
| lungs | #f2a6c0 | 0xf2a6c0 | ANATOMY_ORGANS |
| heart | #d93a3f | 0xd93a3f | ANATOMY_ORGANS |
| liver | #8f2f2f | 0x8f2f2f | ANATOMY_ORGANS |
| stomach | #f2b03c | 0xf2b03c | ANATOMY_ORGANS |
| intestines | #c98d86 | 0xc98d86 | ANATOMY_ORGANS |
| kidneys | #c0572e | 0xc0572e | ANATOMY_ORGANS |
| leftHand | #b8c4b8 | 0xb8c4b8 | REGION_COLORS |
| rightHand | #b8c4b8 | 0xb8c4b8 | REGION_COLORS |
| skin | #e9cbb0 | 0xe9cbb0 | REGION_COLORS (unused) |
| skeleton | #d6d0e4 | 0xd6d0e4 | REGION_COLORS (toggle layer) |
| *external regions* | *fallback 0xcccccc* | *0xcccccc* | REGION_COLORS fallback |

**Note**: External body regions (15) and hands (2) use `REGION_COLORS[region] ?? 0xcccccc` fallback since they're not explicitly defined in REGION_COLORS (only organs + hands + skin + skeleton are).

---

## 7. Illustration Coverage Summary

| Category | Total | With SVG Illustration | Missing |
|----------|-------|----------------------|---------|
| Internal Organs | 7 | 7 (100%) | 0 |
| External Body Regions | 15 | 0 (0%) | **15** |
| Hands | 2 | 0 (0%) | **2** |
| **TOTAL** | **24** | **7 (29%)** | **17** |

**Critical Gap**: All 17 non-organ regions lack "Read More" SVG illustrations in `OrganInfoPage.vue` (which currently only handles organ routes).

---

## 8. Routing Mapping

| Region Type | Route Pattern | Component |
|-------------|---------------|-----------|
| Internal Organs | `/organs/{id}` | `OrganInfoPage.vue` |
| External Regions | `/symptoms/{slug}` | `SymptomGuidePage.vue` (via `regionSymptomSlug`) |
| Hands | `/symptoms/joint-pain` | `SymptomGuidePage.vue` |

**Note**: `OrganInfoPage.vue` currently only renders for organ IDs (checked via `isOrgan()`). External regions and hands route to symptom guides instead.

---

## 9. Recommendations for Phase 29.2 Completion

### Area 3: Illustration Coverage
1. Create SVG illustrations for 15 external regions + 2 hands = **17 new illustrations**
2. Extend `OrganInfoPage.vue` or create `BodyAreaInfoPage.vue` for external regions
3. Add "Read More" CTA in BodyExplorer3D callout for external regions

### Area 4: Mobile Viewport Testing
Test at 5 viewport sizes: 320px, 375px, 428px, 768px, 1024px

### Area 5: Visual Evidence
Capture screenshots for:
- BodyExplorer3D selector (all 4 groups)
- OrganInfoPage (7 organs)
- Symptom guide for external regions
- Mobile viewports
- Demonstration payment banners

### Area 6: Regression Suite
- Vitest: 287 pass (including new PaymentProvider tests)
- TypeScript: 0 errors
- ESLint: source clean
- Build: PASS with PWA (145 entries)
- Playwright: BodyExplorer snapshots pass
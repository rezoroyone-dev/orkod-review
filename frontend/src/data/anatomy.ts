/**
 * Shared anatomy metadata for the 3D body explorer.
 *
 * Kept in one place so the rendered organ colours and the organ chips in the UI
 * can never drift apart.
 *
 * Geometry: BodyParts3D (c) Database Center for Life Science, CC BY 4.0,
 * curated by frontend/scripts/build-anatomy.mjs. See
 * /public/models/anatomy/ATTRIBUTION.md.
 */

export interface AnatomyOrgan {
  id: string;
  titleKey: string;
  descKey: string;
  /** CSS colour, matching the Three.js material colour below. */
  color: string;
}

/**
 * The individually selectable internal organs, in torso order.
 *
 * These are medical-illustration colours chosen to read against a near-black
 * void. Two of them were corrected because they fought the page:
 *
 *   intestines  was `#86b96b`, a grass green. It is the single largest organ
 *               mass on screen (it fills the whole lower abdomen), so a green
 *               bowel turned the stage green. Real bowel is a pinkish-tan
 *               tube, so this is now a muted clay-rose — anatomically closer
 *               and it no longer recolours the page.
 *   liver       was `#7d3a24`, a dark rust that read as brown. Liver is dark
 *               *red*, not brown; this deepens it toward crimson so it stays
 *               medically legible without dragging the palette warm.
 *   kidneys     was `#9d6bd6`, a leftover violet from the purple era. It was
 *               off-palette and, on the dark stage, too close in luminance to
 *               the dimmed neighbours to read as the active organ (the kidneys
 *               are also the smallest organ set and sit behind the bowel).
 *               Real kidneys are a warm reddish-brown, so this is now a
 *               saturated terracotta that stands apart from every other organ.
 *
 * The remaining colours (lungs, heart, stomach) are unchanged: they were
 * already correct and already on-palette.
 *
 *   brain       was `#cfe0ea`, a near-white ice blue. It is the only organ that
 *               sits immediately behind the face shell, so when selected it
 *               composited through the translucent cranium as a bright white
 *               mass smeared across the forehead (Round 14 defect). Real brain
 *               tissue/dura is a desaturated warm grey-mauve, so this is now
 *               `#a89aa2` — clearly distinguishable from every neighbour and
 *               from the pearl shell, but no longer luminous white.
 */
export const ANATOMY_ORGANS: AnatomyOrgan[] = [
  { id: 'brain', titleKey: 'Region_Brain', descKey: 'Region_Brain_desc', color: '#a89aa2' },
  { id: 'lungs', titleKey: 'Region_Lungs', descKey: 'Region_Lungs_desc', color: '#f2a6c0' },
  { id: 'heart', titleKey: 'Region_Heart', descKey: 'Region_Heart_desc', color: '#d93a3f' },
  { id: 'liver', titleKey: 'Region_Liver', descKey: 'Region_Liver_desc', color: '#8f2f2f' },
  { id: 'stomach', titleKey: 'Region_Stomach', descKey: 'Region_Stomach_desc', color: '#f2b03c' },
  { id: 'intestines', titleKey: 'Region_Intestines', descKey: 'Region_Intestines_desc', color: '#c98d86' },
  { id: 'kidneys', titleKey: 'Region_Kidneys', descKey: 'Region_Kidneys_desc', color: '#c0572e' },
];

export const ORGAN_IDS = new Set(ANATOMY_ORGANS.map((o) => o.id));

/** Selectable body-area hand regions — distinct from the seven organs. */
export const HAND_IDS = new Set(['leftHand', 'rightHand']);

/** Selectable external body-area regions (from GLB anchors) — distinct from organs and hands. */
export const AREA_IDS = new Set([
  'head', 'eyes', 'neck', 'shoulders', 'chest', 'abdomen', 'pelvis', 'arms',
  'back', 'lowerback', 'thigh', 'knees', 'legs', 'ankle', 'feet',
]);

export function isOrgan(id: string | null | undefined): boolean {
  return !!id && ORGAN_IDS.has(id);
}

/** Three.js colour per anatomical region (organs + the two surface layers). */
export const REGION_COLORS: Record<string, number> = {
  ...Object.fromEntries(ANATOMY_ORGANS.map((o) => [o.id, parseInt(o.color.slice(1), 16)])),
  // Dead entries, kept so the manifest's region names still resolve. `skin` is
  // filtered out of the bundle before anything is built or drawn — the human
  // body GLB is the only external shell. `skeleton` is the optional toggle layer
  // and is recoloured for the dark stage below.
  skin: 0xe9cbb0,
  skeleton: 0xd6d0e4,
  // Hand regions are selectable anatomical areas, distinct from the seven organs.
  // They use a neutral sage that sits between the pearl shell and the organ
  // palette, so a highlighted hand reads clearly without competing with organs.
  leftHand: 0xb8c4b8,
  rightHand: 0xb8c4b8,
};

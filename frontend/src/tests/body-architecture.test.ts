/**
 * Source and asset contract for the /body architecture.
 *
 * These assertions are deliberately about *source text and asset bytes*, not
 * about rendering. jsdom cannot create a WebGL context, so nothing here (or in
 * BodyExplorer.interaction.test.ts) proves that pixels reach the screen.
 * Visual and interactive verification requires a real browser.
 */
import { describe, it, expect } from 'vitest';
import { readFileSync, existsSync, statSync } from 'node:fs';
import { resolve } from 'node:path';

const SRC = resolve(process.cwd(), 'src/components/body/HumanBody3D.vue');
const PAGE = resolve(process.cwd(), 'src/views/public/BodyExplorer3D.vue');
const GLB = resolve(process.cwd(), 'public/models/orkod/orkod-human-body.8521db4e.glb');
const MODELS = resolve(process.cwd(), 'public/models');

const src = readFileSync(SRC, 'utf8');
const page = readFileSync(PAGE, 'utf8');

/**
 * Strips comments so colour assertions test live code, not documentation.
 *
 * These files deliberately name the retired values in their comments (e.g.
 * "`--color-gold-strong` is the brand bronze", "intestines was `#86b96b`") so the
 * next reader knows what was replaced and why. Asserting against the raw source
 * would fail on that explanation, which is the opposite of what a regression
 * guard should do.
 */
function stripComments(text: string): string {
  return text
    // HTML comments (used in the non-scoped <style> block's prose)
    .replace(/<!--[\s\S]*?-->/g, ' ')
    // C-style block comments
    .replace(/\/\*[\s\S]*?\*\//g, ' ')
    // Line comments, skipping the `://` in a URL
    .replace(/(^|[^:])\/\/[^\n]*/g, '$1');
}

/** The same file with comments removed — the surface colour rules apply to. */
const srcCode = stripComments(src);
const pageCode = stripComments(page);

/** Decodes the shipped GLB's JSON chunk. */
function glbJson(path: string) {
  const buf = readFileSync(path);
  expect(buf.readUInt32LE(0), 'GLB magic').toBe(0x46546c67);
  expect(buf.readUInt32LE(4), 'GLB version').toBe(2);
  expect(buf.readUInt32LE(8), 'GLB declared length').toBe(buf.length);
  const jsonLen = buf.readUInt32LE(12);
  return {
    bytes: buf.length,
    json: JSON.parse(buf.subarray(20, 20 + jsonLen).toString('utf8')),
  };
}

describe('body shell architecture', () => {
  it('loads the human body GLB and nothing else', () => {
    expect(src).toContain('GLTFLoader');
    expect(src).toMatch(/\/models\/orkod\/orkod-human-body\.[0-9a-f]{8}\.glb/);
    expect(src).toContain('loadBodyShell');
  });

  it('has removed every previous body implementation', () => {
    const forbidden = [
      // procedural mannequin
      'createMannequin',
      'CapsuleGeometry',
      'MANNEQUIN_OPACITY',
      // the retired civilian shell, its clothing and its sanitising hooks
      'orkod-civilian-body',
      'OxiHuman',
      'Quaternius',
      'human.glb',
      'shellMat',
      // the retired photo backdrop
      'hubble',
      'Hubble',
      // genital filtering, masking and debug hooks
      'helper-genital',
      'isGenital',
      'suppressGenital',
      'privacyMesh',
      'privacyPlane',
      '__orkodDebugSkinRegion',
      'sanitize-skin',
    ];
    for (const token of forbidden) {
      expect(src, `found forbidden token "${token}"`).not.toContain(token);
    }
  });

  it('never builds or renders the BodyParts3D skin region', () => {
    // The skin region is filtered out before any buffer is parsed.
    expect(src).toMatch(/filter\(\(p\) => p\.region !== 'skin'\)/);
    // And no code path adds a 'body' layer mesh.
    expect(src).not.toMatch(/buildScene\([^)]*'body'/);
    expect(src).not.toMatch(/'body:skin'/);
  });

  it('keeps a single external shell, translucent with its own materials', () => {
    // The primitive keeps its original colour and has a translucent variant
    // made the same way, so the body stays recognisable while the organs read
    // through it. The material is preserved, not flattened to a single tint.
    expect(src).toMatch(/function makeTranslucent\(mat: THREE\.Material\)/);
    expect(src).toMatch(/createdMaterials\.push\(tm\)/);
    expect(src).toMatch(/mesh\.material = newMaterials\.length === 1 \? newMaterials\[0\] : newMaterials/);
    expect(src).toMatch(/materialCount = createdMaterials\.length/);
    // The shell must never occlude the organs.
    expect(src).toMatch(/depthWrite: false/);
    // Transparent enough for the organs to be the subject but solid enough for
    // the figure to read as a person: 0.55.
    const opacity = src.match(/const BODY_SHELL_OPACITY = ([\d.]+)/);
    expect(opacity, 'BODY_SHELL_OPACITY is declared').not.toBeNull();
    const value = Number(opacity![1]);
    expect(value).toBeGreaterThanOrEqual(0.1);
    expect(value).toBeLessThanOrEqual(0.9);
    // No expensive PBR stack: no transmission, no clearcoat, no IBL, no
    // post-processing. Just matte and translucent.
    const mat = src.slice(src.indexOf('function makeTranslucent'));
    expect(mat.slice(0, 900)).not.toMatch(/transmission|clearcoat|envMap|ior|iridescence/);
    expect(src).not.toMatch(/EffectComposer|RenderPass|UnrealBloomPass/);
  });

  it('colours the shell from a named pearl constant, not a purple albedo', () => {
    expect(srcCode).toMatch(/const SHELL_COLOR = 0xded9e8;/);
    expect(srcCode).toMatch(/const SHELL_EMISSIVE = 0xf3ede2;/);
    // The shell is a flat cool-pearl surface. The sculpted relief comes from the
    // normal map; the muscle base-colour map is deliberately not carried on the
    // shell, because multiplied through at shell opacity it read as a dim,
    // muddy maroon mass rather than skin or glass.
    expect(srcCode).toMatch(/color: new THREE\.Color\(SHELL_COLOR\)/);
    const matFn = srcCode.slice(srcCode.indexOf('function makeTranslucent'));
    expect(matFn.slice(0, 900)).not.toMatch(/map:\s*base\.map/);
    expect(srcCode).toMatch(/emissive: new THREE\.Color\(SHELL_EMISSIVE\)/);
    // The old saturated lavender albedo must not creep back in.
    expect(srcCode).not.toMatch(/color:\s*0xb9a7e8/i);
  });

  it('gates ready on a real render, not a timeout or object creation', () => {
    // Exactly one transition into ready, and it sits next to firstFrameDone.
    const readyHits = src.match(/state\.value = 'ready'/g) ?? [];
    expect(readyHits).toHaveLength(1);
    expect(src).toMatch(/firstFrameDone = true;[\s\S]{0,120}state\.value = 'ready'/);
    // The render call must happen in the same guarded block.
    expect(src).toMatch(/renderer\.render\(scene, camera\)/);
    // No timer is used as the readiness mechanism.
    expect(src).not.toMatch(/setTimeout\([^)]*8000/);
    expect(src).not.toMatch(/state\.value = 'ready';\s*\}\s*,\s*8000/);
  });

  it('has an honest error state with a working retry', () => {
    expect(src).toMatch(/state\.value = 'error'/);
    expect(src).toMatch(/function retry\(\)/);
    expect(src).toMatch(/@click="retry"/);
    // Retry must stop the running loop before rebuilding, or an orphaned
    // animation loop keeps rescheduling against a disposed renderer.
    expect(src).toMatch(/function retry\(\)[\s\S]{0,320}caf\(rafId\)/);
  });

  it('loads organs progressively, critical first, and never blocks the body', () => {
    expect(src).toMatch(/critical = \['heart', 'lungs', 'liver', 'brain'\]/);
    // One organ per scheduled tick, yielding between each.
    expect(src).toMatch(/const step = \(\) => \{/);
    expect(src).toMatch(/buildScene\(geometries, 'organs', \[region\]\)/);
    expect(src).toMatch(/raf\(step\)/);
    // Organs must not be part of the readiness path.
    expect(src).toMatch(/void loadAnatomyProgressive\(\)/);
    // A failed organ must not abort the rest, nor un-ready the body.
    expect(src).toMatch(/organ "\$\{region\}" failed to build/);
    expect(src).toMatch(/body shell remains usable/);
  });

  it('keeps the body shell out of the raycast target set', () => {
    expect(src).toMatch(/function refreshPickTargets\(\)/);
    // Only organs and landmark dots are ever added as pick targets.
    const body = src.slice(src.indexOf('function refreshPickTargets'));
    const fn = body.slice(0, body.indexOf('\n}'));
    expect(fn).toContain('organs');
    expect(fn).toContain('dots');
    expect(fn).not.toContain('bodyShell');
    // Stable array, no per-pointermove allocation.
    expect(src).toMatch(/pickTargets\.length = 0/);
    expect(src).toMatch(/ndcScratch = new THREE\.Vector2\(\)/);
    expect(src).not.toMatch(/new THREE\.Vector2\(\s*\n?\s*\(\(e\.clientX/);
  });

  it('keeps the matrixWorld callout anchoring', () => {
    expect(src).toMatch(/applyMatrix4\(organ\.mesh\.matrixWorld\)/);
  });

  it('frames the camera from the loaded body bounds, not hardcoded numbers', () => {
    expect(src).toMatch(/new THREE\.Box3\(\)\.setFromObject\(shell\)/);
    expect(src).toMatch(/bodyBounds\.getSize/);
    expect(src).toMatch(/bodyBounds\.getCenter/);
    expect(src).toMatch(/2 \* Math\.atan\(Math\.tan\(vFov \/ 2\) \* Math\.max\(0\.1, camera\.aspect\)\)/);
    // The margin is a named constant that check-framing.mjs mirrors.
    expect(src).toMatch(/const FRAME_MARGIN = ([\d.]+)/);
    expect(src).toMatch(/const margin = FRAME_MARGIN;/);
    // No hardcoded camera coordinates for any previous body may remain.
    expect(src).not.toMatch(/controls\.target\.set\(0, 0\.87, 0\)/);
    expect(src).not.toMatch(/camera\?\.position\.set\(0, 0\.92, 2\.5\)/);
  });

  it('records the shell cost it publishes', () => {
    expect(src).toMatch(/bodyStats = \{ meshes, triangles, vertices, materials: materialCount \}/);
    expect(src).toMatch(/reportPerformance\(\)/);
    expect(src).toMatch(/organs \$\{organTriangles\} tris/);
    expect(src).toMatch(/raycast targets \$\{pickTargets\.length\} meshes/);
    // The published figures must be accumulated from the scene rather than read
    // from renderer.info.render, which is a last-render snapshot and previously
    // under-reported the page by the ~20 landmark markers it had not yet built.
    expect(src).toMatch(/scene \$\{drawObjects\} visible drawables/);
    expect(src).toMatch(/scene\.traverse\(\(obj\) =>/);
    expect(src).toMatch(/renderer last frame: \$\{renderer\.info\.render\.calls\} calls/);
  });

  it('does not draw invisible landmark glows in the steady state', () => {
    // ~20 additively-blended glow quads at 10% alpha cost 20 draw calls a frame
    // to render something that could not be seen. They are toggled with
    // `visible`, so they cost nothing until hover or selection.
    expect(srcCode).toMatch(/dot\.sprite\.visible = false/);
    expect(srcCode).toMatch(/dot\.sprite\.visible = true/);
    expect(srcCode).toMatch(/\(obj as THREE\.Sprite\)\.isSprite/);
  });
});

describe('shipped assets', () => {
  it('ships exactly one body GLB, the Mandrake male body', () => {
    expect(existsSync(GLB)).toBe(true);
    const { bytes, json } = glbJson(GLB);

    // The decimated 300k-triangle male body, Meshopt-compressed (with vertex
    // quantisation) for transport: 7.2 MB raw -> 1.1 MB shipped. No textures.
    expect(statSync(GLB).size).toBe(bytes);
    expect(bytes).toBeGreaterThan(800_000);
    expect(bytes).toBeLessThan(3_000_000);

    // Static and unrigged: no skeleton and no animation. Geometry is Meshopt-
    // compressed, so the loader MUST install the Meshopt decoder — and still
    // must not fall back to a Draco decoder.
    expect(json.skins).toBeUndefined();
    expect(json.animations).toBeUndefined();
    expect(json.extensionsUsed).toContain('EXT_meshopt_compression');
    expect(json.extensionsUsed).toContain('KHR_mesh_quantization');
    expect(src).toMatch(/setMeshoptDecoder\(MeshoptDecoder\)/);
    // The body loader must not pull in a Draco decoder, even though the repo
    // still ships one for other assets.
    expect(src).not.toMatch(/DRACOLoader|draco_decoder|setDecoderPath/);

    // Geometry-only: no textures at all. The relief comes from the mesh shaded
    // by vertex normals, not from a baked normal map.
    expect(json.images).toBeUndefined();
    expect(json.textures).toBeUndefined();

    // 150,002 vertices on a single merged primitive in one material group.
    let triangles = 0;
    let vertices = 0;
    for (const mesh of json.meshes) {
      for (const prim of mesh.primitives) {
        expect(prim.mode).toBe(4); // TRIANGLES
        expect(prim.attributes.NORMAL).toBeDefined(); // shaded from real normals
        const acc = json.accessors[prim.indices ?? prim.attributes.POSITION];
        triangles += acc.count / 3;
        vertices += json.accessors[prim.attributes.POSITION].count;
      }
    }
    expect(vertices).toBe(150002);
    expect(triangles).toBe(300000);
    expect(json.materials.length).toBe(1);
    expect(json.materials[0].name).toBe('skin');
  });

  it('does not ship the retired body assets', () => {
    expect(existsSync(resolve(MODELS, 'orkod-civilian-body.glb'))).toBe(false);
    expect(existsSync(resolve(MODELS, '../assets/space/hubble-ultra-deep-field.jpg'))).toBe(false);
  });

  it('documents the body asset provenance', () => {
    const doc = readFileSync(resolve(MODELS, 'ORKOD-ASSETS.md'), 'utf8');
    expect(doc).toContain('Mandrake');
    expect(doc).toContain('CC BY 4.0');
    expect(doc).not.toContain('Low Poly Civilian');
    expect(doc).not.toContain('3DAssets.dev');
    expect(doc).toContain('300,000');
    expect(doc).toContain('8521DB4ED793923C7CF49127C71685127F16C48D23B1920EDEC8950CF15462BD');
    // CC BY 4.0 requires attribution, so the record states the obligation.
    expect(doc).toMatch(/attribution/i);
  });
});

describe('full-screen light stage', () => {
  it('is full-bleed with no card, border or platform', () => {
    // The studio page owns the whole viewport through .bx-page/.bx-studio.
    expect(page).toMatch(/\.bx-page\s*\{[^}]*height:\s*calc\(100svh/);
    expect(page).not.toMatch(/\.bx-page\s*\{[^}]*border-radius/);
    expect(page).not.toMatch(/\.bx-page\s*\{[^}]*box-shadow:/);
    // The component shell likewise has no decorative frame.
    const shell = src.slice(src.indexOf('.human3d {'));
    expect(shell.slice(0, 900)).not.toMatch(/border-radius:\s*22px/);
    expect(shell.slice(0, 900)).not.toMatch(/box-shadow:/);
    // The page owns the whole viewport and never scrolls or clips sideways.
    expect(page).toMatch(/height:\s*calc\(100svh - var\(--bx-chrome-top/);
    expect(page).toMatch(/\.bx-page\s*\{[^}]*overflow:\s*hidden/);
  });

  it('is light ivory stage with green accents and no photograph', () => {
    // Light ivory base on the stage page, matching the public site palette.
    expect(page).toMatch(/\.bx-page\s*\{[^}]*background:\s*(var\(--color-surface\)|#FFFFFF)/);
    // The canvas wrap has a soft border-radius and a thin green-toned border.
    expect(page).toMatch(/\.bx-canvas-wrap\s*\{[^}]*border-radius:\s*24px/);
    expect(page).toMatch(/\.bx-canvas-wrap\s*\{[^}]*border:\s*1px solid (var\(--color-surface-alt\)|#E8F0E9)/);
    // No photograph on the stage — pure 3D model only.
    expect(page).not.toMatch(/url\(/);
    expect(src).not.toMatch(/url\(/);
    // Green accents throughout (var(--color-primary) / #2F6848), gold reserved for booking.
    expect(page).toMatch(/var\(--color-primary\)|#2F6848/);
    // No deep-green-black void on the stage page.
    expect(pageCode).not.toMatch(/#04120B/);
  });

  it('contains no purple, no bright green and no brown', () => {
    // No purple anywhere on the stage.
    const purpleLiterals =
      /#6d28d9|#8b5cf6|#c4b5fd|#170[Bb]2[Bb]|rgba\(109,\s*40,\s*217|rgba\(146,\s*112,\s*224|rgba\(22,\s*13,\s*43|#0[Bb]0718|#05050[Aa]|#020204/i;
    expect(pageCode, 'page styling still contains purple').not.toMatch(purpleLiterals);
    expect(srcCode, 'component styling still contains purple').not.toMatch(purpleLiterals);

    // No cream background.
    expect(pageCode).not.toMatch(/#faf6ef/i);

    // Vuetify's theme colour must not be used on this page.
    expect(pageCode).not.toMatch(/color="primary"/);
    expect(srcCode).not.toMatch(/color="primary"/);

    // No bright/lime green literal anywhere in the body page's styling: the
    // stage is light ivory with restrained green accents, not neon.
    const brightGreen =
      /\b(lime|emerald)\b|#0f0\b|#00ff|#4ade80|#22c55e|#16a34a|0f0\b|52,\s*211|34,\s*197|16,\s*185/i;
    expect(pageCode, 'page styling contains bright green').not.toMatch(brightGreen);
    expect(srcCode, 'component styling contains bright green').not.toMatch(brightGreen);

    // The shell is a light neutral pearl, not a coloured albedo.
    expect(srcCode).toMatch(/const SHELL_COLOR = 0x([0-9a-f]{6});/);
    const shellHex = srcCode.match(/const SHELL_COLOR = 0x([0-9a-f]{6});/)![1];
    const sr = parseInt(shellHex.slice(0, 2), 16);
    const sg = parseInt(shellHex.slice(2, 4), 16);
    const sb = parseInt(shellHex.slice(4, 6), 16);
    // Light: clearly a pearl, not a dark tint.
    expect(Math.min(sr, sg, sb)).toBeGreaterThan(190);
    // Near-neutral: no channel dominates.
    expect(Math.max(sr, sg, sb) - Math.min(sr, sg, sb)).toBeLessThan(30);
  });

  it('keeps the organ palette medical and free of green and brown', () => {
    const anatomyRaw = readFileSync(resolve(process.cwd(), 'src/data/anatomy.ts'), 'utf8');
    const anatomy = stripComments(anatomyRaw);

    // The intestines were grass green and turned the stage green; the liver was
    // a rust brown. Both are corrected. See ORKOD-ASSETS.md.
    expect(anatomy, 'intestines are still green').not.toMatch(/#86b96b/i);
    expect(anatomy, 'liver is still brown').not.toMatch(/#7d3a24/i);
    // The skeleton toggle layer was cream over the whole figure.
    expect(anatomy, 'skeleton is still cream').not.toMatch(/skeleton:\s*0xcfc4a8/i);
    expect(anatomy).toMatch(/skeleton:\s*0xd6d0e4/i);

    // Every organ colour must be unambiguous about its hue family: no organ may
    // land in the green band or the muddy brown band.
    const greens = /^#[0-9a-f]{6}$/i;
    for (const m of anatomy.matchAll(/color: '(#[0-9a-f]{6})'/gi)) {
      const hex = m[1];
      expect(hex).toMatch(greens);
      const r = parseInt(hex.slice(1, 3), 16);
      const g = parseInt(hex.slice(3, 5), 16);
      const b = parseInt(hex.slice(5, 7), 16);
      // Green-dominant means g is the largest channel by a clear margin.
      expect(
        g <= Math.max(r, b) + 6,
        `organ colour ${hex} reads green (r${r} g${g} b${b})`
      ).toBe(true);
      // Muddy brown: all three channels low-mid and very close together, which
      // is what made the liver and the buttons look like brown.
      const spread = Math.max(r, g, b) - Math.min(r, g, b);
      expect(
        !(spread <= 40 && Math.max(r, g, b) < 160),
        `organ colour ${hex} reads brown (r${r} g${g} b${b})`
      ).toBe(true);
    }
  });

  it('keeps the ivory page shell and brown footer off the stage route', () => {
    // /body is a true full-bleed stage: the app shell is black and the warm brown
    // footer is suppressed, so no cream or brown sits around the canvas.
    const router = readFileSync(resolve(process.cwd(), 'src/router.ts'), 'utf8');
    expect(router).toMatch(/stage:\s*true/);

    const app = readFileSync(resolve(process.cwd(), 'src/App.vue'), 'utf8');
    expect(app).toMatch(/route\.meta\.stage === true/);
    expect(app).toMatch(/v-application\.app-stage/);
    expect(app).toMatch(/showPublicChrome && !isStageRoute/);

    // The header recolours itself on stage routes rather than sitting on the
    // void as a white bar with bronze links.
    const header = readFileSync(resolve(process.cwd(), 'src/components/layout/PublicHeader.vue'), 'utf8');
    expect(header).toMatch(/public-header--stage/);
    expect(header).toMatch(/route\.meta\.stage === true/);
  });
});
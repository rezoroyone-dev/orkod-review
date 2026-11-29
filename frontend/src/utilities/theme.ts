import { langsEnum } from '@/enumerators/enums';

export type ThemeName = 'light' | 'dark' | 'purple';

/**
 * The single localStorage key that remembers the visitor's theme choice.
 * Written by `persistTheme()` whenever the active theme changes, and read
 * once by the App shell *before* the first render.
 */
export const THEME_STORAGE_KEY = 'orkod.theme';

const SUPPORTED = new Set<ThemeName>(['light', 'dark', 'purple']);

/**
 * The stored theme name, or null when nothing valid was saved.
 */
export function readStoredTheme(): ThemeName | null {
  if (typeof localStorage === 'undefined') return null;
  try {
    const raw = localStorage.getItem(THEME_STORAGE_KEY);
    return raw && SUPPORTED.has(raw as ThemeName) ? (raw as ThemeName) : null;
  } catch {
    return null;
  }
}

/**
 * Remember the visitor's theme choice.
 * Unknown codes are ignored, and a storage failure is swallowed.
 */
export function persistTheme(theme: ThemeName): void {
  if (typeof localStorage === 'undefined') return;
  if (!SUPPORTED.has(theme)) return;
  try {
    localStorage.setItem(THEME_STORAGE_KEY, theme);
  } catch {
    /* storage disabled — the session still works, it just won't be remembered */
  }
}

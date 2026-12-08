declare global {
  interface Window {
    /** Written by the web container at start (public/config.js, docker/40-guest-manager.sh). */
    __GM_CONFIG__?: { brandTitle?: string }
  }
}

/**
 * Product title shown in the sidebar and on the sign-in page. In Docker it comes
 * from the web container's BRAND_TITLE variable at start; in development from
 * VITE_BRAND_TITLE.
 */
export const BRAND_TITLE: string =
  (typeof window !== 'undefined' ? window.__GM_CONFIG__?.brandTitle?.trim() : '') ||
  (import.meta.env.VITE_BRAND_TITLE as string | undefined)?.trim() ||
  'Guest Manager'

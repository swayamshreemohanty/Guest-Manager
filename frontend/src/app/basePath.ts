/**
 * URL prefix the app is served under, e.g. "/guest_manager" (no trailing
 * slash), or "" when it lives at the root. Set at build time through
 * VITE_BASE_PATH (see vite.config.ts and the web Dockerfile).
 */
export const BASE_PATH = import.meta.env.BASE_URL.replace(/\/+$/, '')

/** Prefix an absolute server path ("/api/v1/...") with the base path. */
export const withBase = (p: string) => `${BASE_PATH}${p}`

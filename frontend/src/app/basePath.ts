/**
 * URL prefix the app is served under, e.g. "/guest_manager" (no trailing
 * slash), or "" when it lives at the root. In development it comes from
 * VITE_BASE_PATH (vite.config.ts). The Docker image is built with a placeholder
 * base that the container replaces with its BASE_PATH variable at start.
 */
export const BASE_PATH = import.meta.env.BASE_URL.replace(/\/+$/, '')

/** Prefix an absolute server path ("/api/v1/...") with the base path. */
export const withBase = (p: string) => `${BASE_PATH}${p}`

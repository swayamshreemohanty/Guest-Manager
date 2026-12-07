/** Product title shown in the sidebar and on the sign-in page. Set VITE_BRAND_TITLE at build time to customise. */
export const BRAND_TITLE: string = (import.meta.env.VITE_BRAND_TITLE as string | undefined)?.trim() || 'Guest Manager'

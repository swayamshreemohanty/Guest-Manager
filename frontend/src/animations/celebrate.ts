import confetti from 'canvas-confetti'
import { prefersReducedMotion } from './usePrefersReducedMotion'

const COLORS = ['#F4A300', '#F7B733', '#C9A227', '#7A1F2B', '#E08A00']

/** A short marigold-petal + confetti burst. Does nothing when reduced motion is requested. */
export function celebrate() {
  if (prefersReducedMotion() || typeof window === 'undefined') return
  try {
    const petal = confetti.shapeFromPath({ path: 'M5 0C8 3 10 7 5 14 0 7 2 3 5 0z' })
    const base = { disableForReducedMotion: true, colors: COLORS, ticks: 160, zIndex: 120 }
    confetti({ ...base, particleCount: 50, spread: 70, origin: { y: 0.6 }, shapes: [petal], scalar: 1.4 })
    confetti({ ...base, particleCount: 40, spread: 100, startVelocity: 35, origin: { y: 0.6 } })
  } catch {
    // Canvas unavailable (e.g. tests) — the toast is enough.
  }
}

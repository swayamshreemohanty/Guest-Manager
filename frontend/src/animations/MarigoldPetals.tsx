import { useEffect, useMemo, useRef } from 'react'
import gsap from 'gsap'
import { usePrefersReducedMotion } from './usePrefersReducedMotion'
import { cn } from '@/lib/utils'

const COLORS = ['#F4A300', '#F7B733', '#E08A00', '#C9A227']

/** Marigold petals drifting across a hero (GSAP). Renders nothing animated when reduced motion is requested. */
export function MarigoldPetals({ count = 14, className }: { count?: number; className?: string }) {
  const containerRef = useRef<HTMLDivElement>(null)
  const reduced = usePrefersReducedMotion()

  const petals = useMemo(
    () =>
      Array.from({ length: count }, (_, i) => ({
        id: i,
        left: Math.random() * 100,
        size: 8 + Math.random() * 10,
        color: COLORS[i % COLORS.length],
      })),
    [count],
  )

  useEffect(() => {
    const el = containerRef.current
    if (reduced || !el) return
    const ctx = gsap.context(() => {
      const height = el.clientHeight || 240
      gsap.utils.toArray<HTMLElement>('.petal').forEach((petal) => {
        const fall = () => {
          gsap.fromTo(
            petal,
            { y: -30, x: 0, rotation: gsap.utils.random(0, 360), opacity: 0 },
            {
              y: height + 30,
              x: gsap.utils.random(-60, 60),
              rotation: `+=${gsap.utils.random(180, 540)}`,
              opacity: 0.9,
              duration: gsap.utils.random(6, 12),
              ease: 'none',
              delay: gsap.utils.random(0, 6),
              onComplete: fall,
            },
          )
        }
        fall()
      })
    }, el)
    return () => ctx.revert()
  }, [reduced, petals])

  if (reduced) return null

  return (
    <div ref={containerRef} className={cn('pointer-events-none absolute inset-0 overflow-hidden', className)} aria-hidden="true">
      {petals.map((p) => (
        <svg
          key={p.id}
          className="petal absolute top-0 opacity-0"
          style={{ left: `${p.left}%`, width: p.size, height: p.size * 1.4 }}
          viewBox="0 0 10 14"
        >
          <path d="M5 0C8 3 10 7 5 14 0 7 2 3 5 0z" fill={p.color} />
        </svg>
      ))}
    </div>
  )
}

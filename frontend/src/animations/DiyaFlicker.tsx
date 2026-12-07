import { useEffect, useRef } from 'react'
import gsap from 'gsap'
import { usePrefersReducedMotion } from './usePrefersReducedMotion'
import { cn } from '@/lib/utils'

/** A small brass diya whose flame flickers (GSAP). Static when reduced motion is requested. */
export function DiyaFlicker({ className }: { className?: string }) {
  const flameRef = useRef<SVGGElement>(null)
  const glowRef = useRef<SVGCircleElement>(null)
  const reduced = usePrefersReducedMotion()

  useEffect(() => {
    if (reduced || !flameRef.current || !glowRef.current) return
    const ctx = gsap.context(() => {
      gsap.to(flameRef.current, {
        scaleY: 1.12,
        scaleX: 0.92,
        skewX: 3,
        transformOrigin: '50% 100%',
        duration: 0.18,
        ease: 'sine.inOut',
        repeat: -1,
        yoyo: true,
        repeatRefresh: true,
      })
      gsap.to(glowRef.current, {
        opacity: 0.35,
        scale: 1.15,
        transformOrigin: '50% 50%',
        duration: 1.1,
        ease: 'sine.inOut',
        repeat: -1,
        yoyo: true,
      })
    })
    return () => ctx.revert()
  }, [reduced])

  return (
    <svg viewBox="0 0 80 80" className={cn('h-16 w-16', className)} aria-hidden="true">
      <defs>
        <radialGradient id="diya-glow" cx="50%" cy="50%" r="50%">
          <stop offset="0%" stopColor="#F4A300" stopOpacity="0.55" />
          <stop offset="100%" stopColor="#F4A300" stopOpacity="0" />
        </radialGradient>
        <linearGradient id="diya-flame" x1="0" y1="1" x2="0" y2="0">
          <stop offset="0%" stopColor="#F4A300" />
          <stop offset="60%" stopColor="#FFD36B" />
          <stop offset="100%" stopColor="#FFF8EC" />
        </linearGradient>
        <linearGradient id="diya-bowl" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stopColor="#E0C665" />
          <stop offset="100%" stopColor="#9A7A17" />
        </linearGradient>
      </defs>
      <circle ref={glowRef} cx="40" cy="34" r="24" fill="url(#diya-glow)" opacity="0.6" />
      <g ref={flameRef}>
        <path d="M40 14c4 7 7 11 7 16a7 7 0 0 1-14 0c0-5 3-9 7-16z" fill="url(#diya-flame)" />
        <path d="M40 24c1.8 3 3 5 3 7a3 3 0 0 1-6 0c0-2 1.2-4 3-7z" fill="#7A1F2B" opacity="0.25" />
      </g>
      <path d="M14 46h52c-2 10-12 16-26 16S16 56 14 46z" fill="url(#diya-bowl)" />
      <path d="M14 46h52" stroke="#7A1F2B" strokeWidth="1.5" strokeLinecap="round" opacity="0.5" />
    </svg>
  )
}

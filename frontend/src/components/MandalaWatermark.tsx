import { cn } from '@/lib/utils'

/** Subtle gold mandala used as a background watermark. */
export function MandalaWatermark({ className }: { className?: string }) {
  const petals = Array.from({ length: 16 }, (_, i) => i * 22.5)
  const dots = Array.from({ length: 32 }, (_, i) => i * 11.25)
  return (
    <svg
      viewBox="0 0 400 400"
      className={cn('pointer-events-none select-none text-gold', className)}
      aria-hidden="true"
      fill="none"
      stroke="currentColor"
      strokeWidth="1"
    >
      <circle cx="200" cy="200" r="190" />
      <circle cx="200" cy="200" r="170" strokeDasharray="2 6" />
      {dots.map((a) => (
        <circle key={`d${a}`} cx="200" cy="22" r="3" transform={`rotate(${a} 200 200)`} fill="currentColor" stroke="none" />
      ))}
      {petals.map((a) => (
        <path key={`p${a}`} d="M200 200 C 225 150, 225 90, 200 40 C 175 90, 175 150, 200 200 Z" transform={`rotate(${a} 200 200)`} />
      ))}
      {petals.map((a) => (
        <path
          key={`s${a}`}
          d="M200 200 C 212 170, 212 140, 200 110 C 188 140, 188 170, 200 200 Z"
          transform={`rotate(${a + 11.25} 200 200)`}
        />
      ))}
      <circle cx="200" cy="200" r="60" />
      <circle cx="200" cy="200" r="40" strokeDasharray="3 3" />
      <circle cx="200" cy="200" r="14" fill="currentColor" fillOpacity="0.4" />
    </svg>
  )
}

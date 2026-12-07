import type { LucideIcon } from 'lucide-react'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { MandalaWatermark } from './MandalaWatermark'

/** Themed empty state for pages that are filled in after Day 1. */
export function ComingNext({
  icon: Icon,
  title,
  description,
  bullets,
}: {
  icon: LucideIcon
  title: string
  description: string
  bullets: string[]
}) {
  return (
    <Card className="relative overflow-hidden">
      <MandalaWatermark className="absolute -right-24 -top-24 h-80 w-80 opacity-[0.08]" />
      <CardHeader className="relative">
        <div className="flex items-center gap-3">
          <span className="flex h-11 w-11 items-center justify-center rounded-full bg-gold-50 text-maroon ring-1 ring-gold/50">
            <Icon className="h-5 w-5" />
          </span>
          <div>
            <Badge variant="marigold">Coming next</Badge>
            <CardTitle className="mt-1">{title}</CardTitle>
          </div>
        </div>
        <CardDescription className="pt-2 text-base">{description}</CardDescription>
      </CardHeader>
      <CardContent className="relative">
        <div className="gold-hairline mb-4" />
        <ul className="space-y-2 text-sm text-maroon-900/80">
          {bullets.map((b) => (
            <li key={b} className="flex gap-2">
              <span className="mt-1.5 h-1.5 w-1.5 shrink-0 rounded-full bg-marigold" />
              {b}
            </li>
          ))}
        </ul>
      </CardContent>
    </Card>
  )
}

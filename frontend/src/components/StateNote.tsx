import type { LucideIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import { errorMessage } from '@/api/errors'
import { cn } from '@/lib/utils'

/** Muted "Loading…" / hint line for list and card bodies. */
export function LoadingNote({ children = 'Loading…', padded = true }: { children?: ReactNode; padded?: boolean }) {
  return <p className={cn('text-sm text-muted-foreground', padded && 'p-6')}>{children}</p>
}

/** Red error line for a failed request. */
export function ErrorNote({ error, fallback, padded = true }: { error: unknown; fallback?: string; padded?: boolean }) {
  return <p className={cn('text-sm text-destructive', padded && 'p-6')}>{errorMessage(error, fallback)}</p>
}

/** Centered icon + title + hint (+ optional action) for an empty list. */
export function EmptyState({ icon: Icon, title, description, children }: { icon: LucideIcon; title: string; description?: string; children?: ReactNode }) {
  return (
    <div className="flex flex-col items-center gap-2 p-10 text-center">
      <Icon className="h-10 w-10 text-gold-700" />
      <p className="font-display text-lg text-maroon">{title}</p>
      {description && <p className="text-sm text-muted-foreground">{description}</p>}
      {children}
    </div>
  )
}

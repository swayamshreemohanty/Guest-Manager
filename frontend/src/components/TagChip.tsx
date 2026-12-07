import type { ReactNode } from 'react'
import type { Tag } from '@/api/types'
import { cn } from '@/lib/utils'

/** Small rounded chip in the tag's colour (falls back to gold). */
export function TagChip({ tag, className, children }: { tag: Pick<Tag, 'name' | 'colour'>; className?: string; children?: ReactNode }) {
  const colour = /^#[0-9a-fA-F]{6}$/.test(tag.colour ?? '') ? tag.colour : '#C9A227'
  return (
    <span
      className={cn('inline-flex max-w-[10rem] items-center gap-1 truncate rounded-full border px-2 py-0.5 text-xs font-medium', className)}
      style={{ backgroundColor: `${colour}1F`, borderColor: `${colour}80`, color: '#431018' }}
      title={tag.name}
    >
      <span className="h-1.5 w-1.5 shrink-0 rounded-full" style={{ backgroundColor: colour }} />
      <span className="truncate">{tag.name}</span>
      {children}
    </span>
  )
}

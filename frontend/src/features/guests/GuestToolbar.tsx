import { Search } from 'lucide-react'
import type { Tag } from '@/api/types'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import type { InvitedFilter } from './guestFilter'

const ALL_TAGS = 'all'

export function GuestToolbar({
  search,
  onSearch,
  tagId,
  onTagId,
  invited,
  onInvited,
  tags,
  filteredCount,
  onSelectAll,
  onClear,
}: {
  search: string
  onSearch: (v: string) => void
  tagId: string | null
  onTagId: (v: string | null) => void
  invited: InvitedFilter
  onInvited: (v: InvitedFilter) => void
  tags: Tag[]
  filteredCount: number
  onSelectAll: () => void
  onClear: () => void
}) {
  return (
    <div className="mb-4 space-y-3">
      <div className="flex flex-col gap-3 md:flex-row md:items-center">
        <div className="relative flex-1">
          <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
          <Input className="pl-9" placeholder="Search name or phone" value={search} onChange={(e) => onSearch(e.target.value)} aria-label="Search contacts" />
        </div>
        <Select value={tagId ?? ALL_TAGS} onValueChange={(v) => onTagId(v === ALL_TAGS ? null : v)}>
          <SelectTrigger className="md:w-52" aria-label="Filter by tag">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value={ALL_TAGS}>All tags</SelectItem>
            {tags.map((t) => (
              <SelectItem key={t.id} value={t.id}>
                {t.name}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <div className="inline-flex rounded-md border border-gold/60 p-0.5" role="group" aria-label="Invitation filter">
          {(
            [
              ['all', 'All'],
              ['invited', 'Invited'],
              ['not_invited', 'Not invited'],
            ] as const
          ).map(([value, label]) => (
            <Button
              key={value}
              size="sm"
              variant={invited === value ? 'default' : 'ghost'}
              className="h-8"
              aria-pressed={invited === value}
              onClick={() => onInvited(value)}
            >
              {label}
            </Button>
          ))}
        </div>
      </div>
      <div className="flex flex-wrap items-center gap-2 text-sm">
        <span className="mr-auto text-muted-foreground">{filteredCount} shown</span>
        <Button size="sm" variant="outline" onClick={onSelectAll} disabled={!filteredCount}>
          Select all filtered
        </Button>
        <Button size="sm" variant="ghost" onClick={onClear} disabled={!filteredCount}>
          Clear
        </Button>
      </div>
    </div>
  )
}

import type { Contact } from '@/api/types'
import { InvitationStatusBadge } from '@/components/InvitationStatusBadge'
import { Badge } from '@/components/ui/badge'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { TableCell, TableRow } from '@/components/ui/table'
import { flagEmoji } from '@/lib/regions'
import { cn } from '@/lib/utils'

export interface GuestRowProps {
  contact: Contact
  checked: boolean
  displayName: string
  changed: boolean
  onToggle: (checked: boolean) => void
  onDisplayName: (value: string) => void
  onHistory: () => void
  index: number
  measureRef: (el: HTMLTableRowElement | null) => void
}

export function GuestRow({ contact, checked, displayName, changed, onToggle, onDisplayName, onHistory, index, measureRef }: GuestRowProps) {
  const others = contact.also_invited_by ?? []
  return (
    <TableRow ref={measureRef} data-index={index} data-state={checked ? 'selected' : undefined} className={cn(changed && 'bg-marigold-100/40')}>
      <TableCell className="w-11 py-2">
        <Checkbox checked={checked} onCheckedChange={(v) => onToggle(v === true)} aria-label={`Invite ${contact.full_name}`} />
      </TableCell>
      <TableCell className="py-2">
        <button type="button" className="text-left font-medium text-maroon-900" onClick={() => onToggle(!checked)}>
          {contact.full_name}
        </button>
        {others.length > 0 && (
          <Badge variant="marigold" className="ml-2 align-middle" title="Another family member has invited this number too">
            Also invited by {others.join(', ')}
          </Badge>
        )}
      </TableCell>
      <TableCell data-label="Phone" className="whitespace-nowrap py-2 text-muted-foreground">
        <span aria-hidden="true">{flagEmoji(contact.phone_region)}</span> {contact.international}
      </TableCell>
      <TableCell data-label="Display name" className="py-2">
        {checked ? (
          <Input
            className="h-10 min-w-[9rem] md:h-8"
            value={displayName}
            placeholder="Display name"
            onChange={(e) => onDisplayName(e.target.value)}
            aria-label={`Display name for ${contact.full_name}`}
          />
        ) : (
          <span className="text-xs text-muted-foreground">Not invited</span>
        )}
      </TableCell>
      <TableCell data-label="Status" className="py-2">
        {contact.invitation && (
          <button
            type="button"
            onClick={onHistory}
            title="View history or resend"
            className="rounded-full focus-visible:outline focus-visible:outline-2 focus-visible:outline-maroon"
          >
            <InvitationStatusBadge status={contact.invitation.status} />
          </button>
        )}
      </TableCell>
    </TableRow>
  )
}

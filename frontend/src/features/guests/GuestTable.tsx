import type { Contact } from '@/api/types'
import { TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { useVirtualRows } from '@/lib/useVirtualRows'
import { displayNameValue, isChecked, suggestedDisplayName, type GuestEdit, type GuestEdits } from './guestDiff'
import { GuestRow } from './GuestRow'

function rowChanged(c: Contact, edits: GuestEdits): boolean {
  const checked = isChecked(c, edits)
  if (checked !== !!c.invitation) return true
  if (!checked || !c.invitation) return false
  const name = displayNameValue(c, edits).trim() || suggestedDisplayName({ ...c, invitation: null })
  return name !== c.invitation.display_name
}

/** Virtualised invite list: tick to invite, type the display name inline. */
export function GuestTable({
  contacts,
  edits,
  onEdit,
  onHistory,
}: {
  contacts: Contact[]
  edits: GuestEdits
  onEdit: (contact: Contact, patch: GuestEdit) => void
  onHistory: (contact: Contact) => void
}) {
  const { parentRef, items, paddingTop, paddingBottom, virtualizer } = useVirtualRows(contacts.length, 53)

  return (
    <div ref={parentRef} className="max-h-[calc(100dvh-22rem)] min-h-[16rem] overflow-auto">
      <table className="rtable w-full caption-bottom text-sm md:min-w-[720px]">
        <TableHeader className="sticky top-0 z-10 bg-ivory-50 shadow-[0_1px_0_rgba(201,162,39,0.4)]">
          <TableRow className="hover:bg-transparent">
            <TableHead className="w-11" />
            <TableHead>Name</TableHead>
            <TableHead>Phone</TableHead>
            <TableHead>Display name</TableHead>
            <TableHead>Status</TableHead>
          </TableRow>
        </TableHeader>
        <tbody>
          {paddingTop > 0 && (
            <tr className="rtable-spacer">
              <td style={{ height: paddingTop }} colSpan={5} />
            </tr>
          )}
          {items.map((vi) => {
            const c = contacts[vi.index]
            return (
              <GuestRow
                key={c.id}
                index={vi.index}
                measureRef={virtualizer.measureElement}
                contact={c}
                checked={isChecked(c, edits)}
                displayName={displayNameValue(c, edits)}
                changed={rowChanged(c, edits)}
                onToggle={(checked) => onEdit(c, { checked })}
                onDisplayName={(displayName) => onEdit(c, { displayName })}
                onHistory={() => onHistory(c)}
              />
            )
          })}
          {paddingBottom > 0 && (
            <tr className="rtable-spacer">
              <td style={{ height: paddingBottom }} colSpan={5} />
            </tr>
          )}
        </tbody>
      </table>
    </div>
  )
}

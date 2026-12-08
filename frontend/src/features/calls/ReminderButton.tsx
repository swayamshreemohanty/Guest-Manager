import { useState } from 'react'
import { BellRing } from 'lucide-react'
import { useListInvitationsQuery } from '@/api/invitations'
import { Button } from '@/components/ui/button'
import { SendDialog } from '@/features/campaigns/SendDialog'
import { isInvited } from './callUtils'

/** Sends a reminder, only to guests already invited; never-invited guests are not offered. */
export function ReminderButton({ eventId, className }: { eventId: string; className?: string }) {
  const [open, setOpen] = useState(false)
  const { data: invitations = [] } = useListInvitationsQuery(eventId, { skip: !eventId })
  const count = invitations.filter((i) => isInvited(i.status)).length
  return (
    <>
      <Button
        variant="gold"
        className={className}
        onClick={() => setOpen(true)}
        disabled={!eventId || count === 0}
        title={count === 0 ? 'Send invites first: reminders only go to guests already invited' : 'Remind guests who were already invited'}
      >
        <BellRing /> Reminder{count > 0 ? ` (${count})` : ''}
      </Button>
      <SendDialog open={open} onOpenChange={setOpen} eventId={eventId} lockedKind="reminder" />
    </>
  )
}

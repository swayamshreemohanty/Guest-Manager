import { History, Send } from 'lucide-react'
import { useListMessagesQuery } from '@/api/campaigns'
import type { Contact } from '@/api/types'
import { MessageStatusBadge } from '@/features/campaigns/MessageStatusBadge'
import { InvitationStatusBadge } from '@/components/InvitationStatusBadge'
import { EmptyState, ErrorNote, LoadingNote } from '@/components/StateNote'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { formatShortDateTime } from '@/lib/datetime'

/** Every message sent to one guest, newest first, with a guarded Resend. */
export function GuestHistoryDialog({
  contact,
  onOpenChange,
  onResend,
}: {
  contact: Contact | null
  onOpenChange: (open: boolean) => void
  onResend: (invitationId: string) => void
}) {
  const invitation = contact?.invitation
  const { data: logs = [], isLoading, error } = useListMessagesQuery({ invitation_id: invitation?.id }, { skip: !invitation })

  return (
    <Dialog open={!!contact} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-xl">
        <DialogHeader>
          <DialogTitle>{contact?.full_name}</DialogTitle>
          <DialogDescription className="flex items-center gap-2">
            {contact?.international}
            {invitation && <InvitationStatusBadge status={invitation.status} />}
          </DialogDescription>
        </DialogHeader>

        {isLoading ? (
          <LoadingNote>Loading history…</LoadingNote>
        ) : error ? (
          <ErrorNote error={error} />
        ) : logs.length === 0 ? (
          <EmptyState icon={History} title="Nothing sent yet" description="Messages to this guest will be listed here." />
        ) : (
          <ul className="max-h-72 divide-y divide-gold/30 overflow-y-auto rounded-md border border-gold/40 text-sm">
            {logs.map((l) => (
              <li key={l.id} className="flex items-center gap-3 px-3 py-2">
                <span className="w-20 capitalize">{l.kind}</span>
                <MessageStatusBadge status={l.status} />
                <span className="mr-auto text-xs text-muted-foreground">
                  {l.read_at
                    ? `read ${formatShortDateTime(l.read_at)}`
                    : l.delivered_at
                      ? `delivered ${formatShortDateTime(l.delivered_at)}`
                      : l.sent_at
                        ? `sent ${formatShortDateTime(l.sent_at)}`
                        : formatShortDateTime(l.created_at)}
                  {l.error && <span className="block text-destructive">{l.error}</span>}
                </span>
              </li>
            ))}
          </ul>
        )}

        {invitation && invitation.status !== 'queued' && (
          <div className="flex justify-end">
            <Button
              variant="gold"
              onClick={() => {
                onResend(invitation.id)
                onOpenChange(false)
              }}
            >
              <Send /> {invitation.status === 'draft' ? 'Send invite' : 'Resend invite…'}
            </Button>
          </div>
        )}
      </DialogContent>
    </Dialog>
  )
}

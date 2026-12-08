import { useMemo, useState } from 'react'
import { ArrowLeft, Send, Users } from 'lucide-react'
import { Link, useParams } from 'react-router-dom'
import { useListContactsQuery } from '@/api/contacts'
import { useGetEventQuery } from '@/api/events'
import { useSaveGuestsMutation } from '@/api/invitations'
import { useListTagsQuery } from '@/api/tags'
import type { Contact } from '@/api/types'
import { celebrate } from '@/animations/celebrate'
import { EmptyState, ErrorNote, LoadingNote } from '@/components/StateNote'
import { PageHeader } from '@/components/PageHeader'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { formatEventDate } from '@/lib/datetime'
import { useDebouncedValue } from '@/lib/useDebouncedValue'
import { useAppDispatch } from '@/store'
import { pushToast, errorToast } from '@/store/uiSlice'
import { computeGuestDiff, displayNameValue, type GuestEdit, type GuestEdits } from './guestDiff'
import { filterGuests, type InvitedFilter } from './guestFilter'
import { ReminderButton } from '@/features/calls/ReminderButton'
import { SendDialog } from '@/features/campaigns/SendDialog'
import { GuestHistoryDialog } from './GuestHistoryDialog'
import { eligibleForKind } from '@/features/campaigns/eta'
import { GuestTable } from './GuestTable'
import { GuestToolbar } from './GuestToolbar'
import { useUnsavedChangesWarning } from './useUnsavedChangesWarning'

const plural = (n: number, word: string) => `${n} ${word}${n === 1 ? '' : 's'}`

export default function GuestListPage() {
  const { id: eventId = '' } = useParams()
  const dispatch = useAppDispatch()
  const { data: event, error: eventError } = useGetEventQuery(eventId, { skip: !eventId })
  const { data, isLoading, error, refetch } = useListContactsQuery({ event_id: eventId, page_size: 1000 }, { skip: !eventId })
  const { data: tags = [] } = useListTagsQuery()
  const [saveGuests, { isLoading: saving }] = useSaveGuestsMutation()

  const [edits, setEdits] = useState<GuestEdits>({})
  const [search, setSearch] = useState('')
  const [tagId, setTagId] = useState<string | null>(null)
  const [invitedChoice, setInvitedChoice] = useState<InvitedFilter | null>(null)
  const [sendOpen, setSendOpen] = useState(false)
  const [sendPreset, setSendPreset] = useState<'failed' | undefined>()
  const [historyFor, setHistoryFor] = useState<Contact | null>(null)
  const [resendIds, setResendIds] = useState<string[] | undefined>()
  const q = useDebouncedValue(search, 200)

  const contacts = useMemo(() => data?.items ?? [], [data])
  // Default view: the people already invited. With nobody invited yet, show all contacts so there is something to pick.
  const hasInvited = contacts.some((c) => c.invitation)
  const invited: InvitedFilter = invitedChoice ?? (hasInvited ? 'invited' : 'all')
  const setInvited = setInvitedChoice
  const filtered = useMemo(() => filterGuests(contacts, { q, tagId, invited }), [contacts, q, tagId, invited])
  const diff = useMemo(() => computeGuestDiff(contacts, edits), [contacts, edits])

  useUnsavedChangesWarning(diff.changes > 0 && !saving)

  const onEdit = (c: Contact, patch: GuestEdit) =>
    setEdits((prev) => {
      const next = { ...prev[c.id], ...patch }
      // Keep the typed / suggested name when ticking so the input does not jump.
      if (patch.checked && next.displayName === undefined) next.displayName = displayNameValue(c, prev)
      return { ...prev, [c.id]: next }
    })

  const setCheckedForFiltered = (checked: boolean) =>
    setEdits((prev) => {
      const next = { ...prev }
      for (const c of filtered) next[c.id] = { ...prev[c.id], checked }
      return next
    })

  const onSave = async (): Promise<boolean> => {
    try {
      const res = await saveGuests({
        event_id: eventId,
        guests: diff.guests,
        remove_contact_ids: diff.removeContactIds.length ? diff.removeContactIds : undefined,
      }).unwrap()
      await refetch()
      setEdits({})
      const parts = [`${res.added} added`, `${res.updated} updated`, `${res.removed} removed`]
      dispatch(
        pushToast({
          title: 'Guest list saved',
          description:
            parts.join(' · ') +
            (res.kept_not_draft > 0
              ? `. ${plural(res.kept_not_draft, 'guest')} already messaged ${res.kept_not_draft === 1 ? 'was' : 'were'} kept on the list.`
              : ''),
          variant: 'success',
        }),
      )
      if (res.added > 0) celebrate()
      return true
    } catch (e) {
      dispatch(errorToast('Could not save guest list', e))
      return false
    }
  }

  // Guests who still need the invitation (not messaged yet, or failed): drives the main Send button.
  const toSend = contacts.filter((c) => c.invitation && eligibleForKind('invite', c.invitation.status)).length
  const hasGuests = diff.selected > 0

  // Saves pending changes first, so Send never sits disabled behind an unsaved list.
  const startSend = async () => {
    if (diff.changes > 0 && !(await onSave())) return
    setSendPreset(undefined)
    setResendIds(undefined)
    setSendOpen(true)
  }
  const failedCount = contacts.filter((c) => c.invitation?.status === 'failed').length

  const title = event ? `${event.name} · guest list` : 'Guest list'

  return (
    <>
      <PageHeader
        title={title}
        description={
          event
            ? `${formatEventDate(event.starts_at, event.timezone)}${event.venue_name ? ` · ${event.venue_name}` : ''}. Tick who you are inviting and set the name they will see.`
            : 'Tick who you are inviting and set the name they will see.'
        }
        actions={
          <>
            {failedCount > 0 && (
              <Button
                variant="outline"
                onClick={() => {
                  setSendPreset('failed')
                  setResendIds(undefined)
                  setSendOpen(true)
                }}
                disabled={diff.changes > 0}
              >
                Resend to failed ({failedCount})
              </Button>
            )}
            <Button variant="gold" onClick={() => void startSend()} disabled={!hasGuests || saving}>
              <Send /> {saving ? 'Saving…' : toSend > 0 ? `Send invites (${toSend})` : 'Send…'}
            </Button>
            <ReminderButton eventId={eventId} />
            <Button variant="outline" asChild>
              <Link to="/events">
                <ArrowLeft /> Events
              </Link>
            </Button>
          </>
        }
      />

      {eventError ? (
        <ErrorNote error={eventError} fallback={'This event could not be found.'} padded={false} />
      ) : (
        <>
          <GuestToolbar
            search={search}
            onSearch={setSearch}
            tagId={tagId}
            onTagId={setTagId}
            invited={invited}
            onInvited={setInvited}
            tags={tags}
            filteredCount={filtered.length}
            onSelectAll={() => setCheckedForFiltered(true)}
            onClear={() => setCheckedForFiltered(false)}
          />

          <Card>
            <CardContent className="p-0">
              {isLoading ? (
                <LoadingNote>Loading your contacts…</LoadingNote>
              ) : error ? (
                <ErrorNote error={error} />
              ) : contacts.length === 0 ? (
                <EmptyState icon={Users} title="No contacts yet" description="Import your contacts first, then come back to pick your guests.">
                  <Button asChild variant="gold">
                    <Link to="/contacts">Import contacts</Link>
                  </Button>
                </EmptyState>
              ) : filtered.length === 0 ? (
                <p className="p-6 text-sm text-muted-foreground">No contacts match these filters.</p>
              ) : (
                <GuestTable contacts={filtered} edits={edits} onEdit={onEdit} onHistory={setHistoryFor} />
              )}
            </CardContent>
          </Card>
          {data && data.total > contacts.length && (
            <p className="mt-2 text-xs text-muted-foreground">
              Showing the first {contacts.length} of {data.total} contacts.
            </p>
          )}

          <div className="sticky bottom-[calc(3.5rem+env(safe-area-inset-bottom))] z-20 -mx-4 mt-4 border-t border-gold/50 bg-ivory/95 px-4 py-3 backdrop-blur sm:-mx-8 sm:px-8 lg:bottom-0">
            <div className="flex flex-wrap items-center gap-3">
              <p className="mr-auto text-sm text-maroon-900">
                <span className="font-display text-lg text-maroon">{diff.selected}</span> selected ·{' '}
                <span className={diff.changes ? 'font-semibold text-marigold-700' : 'text-muted-foreground'}>{plural(diff.changes, 'change')}</span>
              </p>
              <Button variant="ghost" onClick={() => setEdits({})} disabled={!diff.changes || saving}>
                Discard changes
              </Button>
              <Button onClick={onSave} disabled={!diff.changes || saving || !contacts.length}>
                {saving ? 'Saving…' : 'Save guest list'}
              </Button>
              <Button variant="gold" onClick={() => void startSend()} disabled={!hasGuests || saving}>
                <Send /> {diff.changes > 0 ? 'Save & send…' : 'Send…'}
              </Button>
            </div>
          </div>
          <SendDialog open={sendOpen} onOpenChange={setSendOpen} eventId={eventId} preset={sendPreset} invitationIds={resendIds} />
          <GuestHistoryDialog
            contact={historyFor}
            onOpenChange={(o) => !o && setHistoryFor(null)}
            onResend={(id) => {
              setSendPreset(undefined)
              setResendIds([id])
              setSendOpen(true)
            }}
          />
        </>
      )}
    </>
  )
}

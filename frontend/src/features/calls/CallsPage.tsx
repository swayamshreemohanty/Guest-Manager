import { useMemo, useState } from 'react'
import { Check, Copy, History, Phone, Search } from 'lucide-react'
import { useSearchParams } from 'react-router-dom'
import { useListCallGuestsQuery, useListGuestCallsQuery, useLogCallMutation, useUndoCallMutation } from '@/api/calls'
import type { CallGuest, CallOutcome } from '@/api/types'
import { EventSelect } from '@/components/EventSelect'
import { PageHeader } from '@/components/PageHeader'
import { ErrorNote, LoadingNote } from '@/components/StateNote'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { formatShortDateTime } from '@/lib/datetime'
import { useEventSelection } from '@/lib/useEventSelection'
import { cn } from '@/lib/utils'
import { useAppDispatch } from '@/store'
import { errorToast, pushToast } from '@/store/uiSlice'
import { filterCallGuests, OUTCOMES, outcomeLabel, splitCallGuests, telHref, type CallTab } from './callUtils'
import { ReminderButton } from './ReminderButton'

/** Pick what happened on the call; one tap logs it. */
function LogCallDialog({ guest, onOpenChange }: { guest: CallGuest | null; onOpenChange: (o: boolean) => void }) {
  const dispatch = useAppDispatch()
  const [logCall, { isLoading }] = useLogCallMutation()
  const [note, setNote] = useState('')

  const log = async (outcome: CallOutcome) => {
    if (!guest) return
    try {
      await logCall({ invitation_id: guest.invitation_id, outcome, note: note.trim() || undefined }).unwrap()
      dispatch(pushToast({ title: `Logged: ${guest.display_name || guest.full_name}`, description: outcomeLabel(outcome), variant: 'success' }))
      setNote('')
      onOpenChange(false)
    } catch (e) {
      dispatch(errorToast('Could not log the call', e))
    }
  }

  return (
    <Dialog open={!!guest} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Log call</DialogTitle>
          <DialogDescription>{guest ? `${guest.display_name || guest.full_name} · ${guest.international}` : ''} How did it go?</DialogDescription>
        </DialogHeader>
        <div className="grid gap-2">
          {OUTCOMES.map((o, i) => (
            <Button key={o.value} variant={i === 0 ? 'default' : 'outline'} className="h-12 justify-between" disabled={isLoading} onClick={() => void log(o.value)}>
              <span>{o.label}</span>
              <span className="text-xs font-normal opacity-70">{o.hint}</span>
            </Button>
          ))}
        </div>
        <Input value={note} onChange={(e) => setNote(e.target.value)} maxLength={500} placeholder="Note (optional), e.g. coming with 3 people" aria-label="Call note" />
      </DialogContent>
    </Dialog>
  )
}

function HistoryDialog({ guest, onOpenChange }: { guest: CallGuest | null; onOpenChange: (o: boolean) => void }) {
  const dispatch = useAppDispatch()
  const { data: calls = [], isLoading } = useListGuestCallsQuery(guest?.invitation_id ?? '', { skip: !guest })
  const [undo] = useUndoCallMutation()
  const remove = async (id: string) => {
    try {
      await undo(id).unwrap()
    } catch (e) {
      dispatch(errorToast('Could not remove the entry', e))
    }
  }
  return (
    <Dialog open={!!guest} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Call history</DialogTitle>
          <DialogDescription>{guest?.display_name || guest?.full_name}</DialogDescription>
        </DialogHeader>
        {isLoading ? (
          <LoadingNote>Loading…</LoadingNote>
        ) : calls.length === 0 ? (
          <p className="text-sm text-muted-foreground">No calls logged yet.</p>
        ) : (
          <ul className="max-h-[50dvh] divide-y divide-gold/20 overflow-y-auto text-sm">
            {calls.map((c) => (
              <li key={c.id} className="flex items-center gap-3 py-2">
                <div className="mr-auto">
                  <p className="font-medium">{outcomeLabel(c.outcome)}</p>
                  <p className="text-xs text-muted-foreground">
                    {formatShortDateTime(c.called_at)}
                    {c.note && ` · ${c.note}`}
                  </p>
                </div>
                <Button size="sm" variant="ghost" className="text-destructive" onClick={() => void remove(c.id)}>
                  Remove
                </Button>
              </li>
            ))}
          </ul>
        )}
      </DialogContent>
    </Dialog>
  )
}

function CallCard({ guest, onLog, onHistory }: { guest: CallGuest; onLog: () => void; onHistory: () => void }) {
  const dispatch = useAppDispatch()
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(guest.international)
      dispatch(pushToast({ title: 'Number copied', description: guest.international, variant: 'success' }))
    } catch {
      dispatch(pushToast({ title: guest.international }))
    }
  }
  return (
    <Card>
      <CardContent className="space-y-3 p-4">
        <div className="flex items-start gap-2">
          <div className="mr-auto min-w-0">
            <p className="truncate font-display text-lg text-maroon">{guest.display_name || guest.full_name}</p>
            {guest.display_name && guest.display_name !== guest.full_name && <p className="truncate text-xs text-muted-foreground">{guest.full_name}</p>}
            <p className="mt-0.5 text-sm text-muted-foreground">{guest.international}</p>
          </div>
          {guest.call_count > 0 ? (
            <Badge variant={guest.needs_call ? 'marigold' : 'leaf'}>{guest.needs_call ? outcomeLabel(guest.last_outcome) : 'Done'}</Badge>
          ) : (
            <Badge variant="muted">Not called</Badge>
          )}
        </div>
        {guest.call_count > 0 && (
          <p className="text-xs text-muted-foreground">
            Called {guest.call_count}× · last {formatShortDateTime(guest.last_called_at)}
          </p>
        )}
        <div className="grid grid-cols-[1fr_auto_auto] gap-2">
          <Button asChild className="h-12 md:h-10">
            <a href={telHref(guest.phone_e164)} aria-label={`Call ${guest.display_name || guest.full_name}`}>
              <Phone /> Call
            </a>
          </Button>
          <Button variant="outline" size="icon" className="h-12 w-12 md:h-10 md:w-10" onClick={() => void copy()} aria-label="Copy number" title="Copy number">
            <Copy />
          </Button>
          <Button variant="outline" size="icon" className="h-12 w-12 md:h-10 md:w-10" onClick={onHistory} aria-label="Call history" title="Call history">
            <History />
          </Button>
        </div>
        <Button variant={guest.call_count === 0 ? 'gold' : 'secondary'} className="h-11 w-full" onClick={onLog}>
          <Check /> {guest.call_count === 0 ? 'I called: log it' : 'Log another call'}
        </Button>
      </CardContent>
    </Card>
  )
}

export default function CallsPage() {
  const [params] = useSearchParams()
  const [eventId, setEventId] = useEventSelection(params.get('event') ?? '')
  const { data: guests = [], isLoading, error } = useListCallGuestsQuery(eventId, { skip: !eventId })
  const [tab, setTab] = useState<CallTab>('to_call')
  const [query, setQuery] = useState('')
  const [logFor, setLogFor] = useState<CallGuest | null>(null)
  const [historyFor, setHistoryFor] = useState<CallGuest | null>(null)

  const split = useMemo(() => splitCallGuests(guests), [guests])
  const shown = useMemo(() => filterCallGuests(split[tab], query), [split, tab, query])

  return (
    <>
      <PageHeader
        title="Calls"
        description="Phone the guests you invited, then log the call so nobody is called twice."
        actions={<ReminderButton eventId={eventId} className="w-full sm:w-auto" />}
      />
      <div className="mb-4 space-y-3">
        <EventSelect value={eventId} onChange={setEventId} className="w-full sm:w-72" />
        <div className="relative">
          <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
          <Input className="pl-9" placeholder="Search name or phone" value={query} onChange={(e) => setQuery(e.target.value)} aria-label="Search guests" />
        </div>
        <div className="grid grid-cols-2 rounded-md border border-gold/60 p-0.5 sm:inline-grid" role="group" aria-label="Call list">
          {(
            [
              ['to_call', 'To call'],
              ['called', 'Called'],
            ] as const
          ).map(([value, label]) => (
            <Button key={value} variant={tab === value ? 'default' : 'ghost'} className={cn('h-10 sm:min-w-32')} aria-pressed={tab === value} onClick={() => setTab(value)}>
              {label} ({split[value].length})
            </Button>
          ))}
        </div>
      </div>

      {isLoading ? (
        <LoadingNote>Loading…</LoadingNote>
      ) : error ? (
        <ErrorNote error={error} />
      ) : shown.length === 0 ? (
        <p className="rounded-md border border-dashed border-gold/50 p-6 text-center text-sm text-muted-foreground">
          {guests.length === 0
            ? 'No invited guests yet. Send invites from the event’s guest list and they will appear here to call.'
            : query
              ? 'No guests match your search.'
              : tab === 'to_call'
                ? 'Everyone has been called. Well done!'
                : 'No calls logged yet.'}
        </p>
      ) : (
        <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
          {shown.map((g) => (
            <CallCard key={g.invitation_id} guest={g} onLog={() => setLogFor(g)} onHistory={() => setHistoryFor(g)} />
          ))}
        </div>
      )}

      <LogCallDialog guest={logFor} onOpenChange={(o) => !o && setLogFor(null)} />
      <HistoryDialog guest={historyFor} onOpenChange={(o) => !o && setHistoryFor(null)} />
    </>
  )
}

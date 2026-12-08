import { useEffect, useMemo, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { CalendarClock, History, Play, XCircle } from 'lucide-react'
import { useCancelCampaignMutation, useListCampaignsQuery, useRescheduleCampaignMutation } from '@/api/campaigns'
import { useGetEventQuery } from '@/api/events'
import { useGetSettingsQuery } from '@/api/settings'
import type { Campaign } from '@/api/types'
import { ConfirmDialog } from '@/components/ConfirmDialog'
import { EventSelect } from '@/components/EventSelect'
import { PageHeader } from '@/components/PageHeader'
import { ErrorNote, LoadingNote } from '@/components/StateNote'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Checkbox } from '@/components/ui/checkbox'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { DEFAULT_TIMEZONE, utcToZonedLocal, zonedLocalToUtc } from '@/lib/datetime'
import { useEventSelection } from '@/lib/useEventSelection'
import { useAppDispatch } from '@/store'
import { errorToast, pushToast } from '@/store/uiSlice'

const UPCOMING = new Set(['scheduled', 'running'])

/** "Thu, 10 Dec, 10:00 am" in the event's zone. */
function formatWhen(iso: string, timeZone: string) {
  return new Intl.DateTimeFormat('en-IN', {
    timeZone,
    weekday: 'short',
    day: 'numeric',
    month: 'short',
    hour: 'numeric',
    minute: '2-digit',
  }).format(new Date(iso))
}

/** "in 2 h 15 min" / "in 3 days" until a future time. */
function relative(iso: string, now: number) {
  const mins = Math.round((new Date(iso).getTime() - now) / 60000)
  if (mins <= 0) return 'due now'
  if (mins < 60) return `in ${mins} min`
  const h = Math.floor(mins / 60)
  if (h < 48) return `in ${h} h${mins % 60 ? ` ${mins % 60} min` : ''}`
  return `in ${Math.round(h / 24)} days`
}

function stateBadge(state: Campaign['state']) {
  const variant = state === 'running' ? 'marigold' : state === 'done' ? 'leaf' : state === 'scheduled' ? 'gold' : 'muted'
  return (
    <Badge variant={variant} className="capitalize">
      {state}
    </Badge>
  )
}

export default function SchedulePage() {
  const dispatch = useAppDispatch()
  const [params] = useSearchParams()
  const [eventId, setEventId] = useEventSelection(params.get('event') ?? '')
  const { data: event } = useGetEventQuery(eventId, { skip: !eventId })
  const { data: settings } = useGetSettingsQuery()
  const tz = event?.timezone ?? settings?.timezone ?? DEFAULT_TIMEZONE

  const { data: campaigns = [], isLoading, error } = useListCampaignsQuery({ event_id: eventId }, { skip: !eventId, pollingInterval: 15000 })
  const upcoming = useMemo(
    () => campaigns.filter((c) => UPCOMING.has(c.state)).sort((a, b) => a.scheduled_at.localeCompare(b.scheduled_at)),
    [campaigns],
  )
  const past = useMemo(() => campaigns.filter((c) => !UPCOMING.has(c.state)), [campaigns])

  // Re-render every 30 s so "in 2 h" stays current.
  const [now, setNow] = useState(() => Date.now())
  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 30000)
    return () => clearInterval(t)
  }, [])

  const [reschedule, { isLoading: moving }] = useRescheduleCampaignMutation()
  const [cancel, { isLoading: cancelling }] = useCancelCampaignMutation()
  const [editing, setEditing] = useState<Campaign | null>(null)
  const [confirm, setConfirm] = useState<{ campaign: Campaign; action: 'run' | 'cancel' } | null>(null)

  const runConfirmed = async () => {
    if (!confirm) return
    const { campaign, action } = confirm
    try {
      if (action === 'run') {
        await reschedule({ id: campaign.id, run_now: true }).unwrap()
        dispatch(pushToast({ title: `${campaign.kind === 'invite' ? 'Invite' : 'Reminder'} started`, description: 'One message every 8–20 s. Follow it on Activity.', variant: 'success' }))
      } else {
        await cancel(campaign.id).unwrap()
        dispatch(pushToast({ title: 'Campaign cancelled', variant: 'success' }))
      }
      setConfirm(null)
    } catch (e) {
      dispatch(errorToast(action === 'run' ? 'Could not start it' : 'Could not cancel it', e))
    }
  }

  return (
    <>
      <PageHeader title="Schedule" description={`Upcoming and past campaigns. Times are shown in ${tz}.`} />
      <EventSelect value={eventId} onChange={setEventId} />

      {isLoading ? (
        <LoadingNote>Loading…</LoadingNote>
      ) : error ? (
        <ErrorNote error={error} />
      ) : (
        <div className="mt-4 space-y-8">
          <section aria-labelledby="upcoming-h" className="space-y-3">
            <h2 id="upcoming-h" className="font-display text-xl text-maroon">
              Upcoming
            </h2>
            {upcoming.length === 0 ? (
              <Card>
                <CardContent className="flex items-center gap-3 p-6 text-sm text-muted-foreground">
                  <CalendarClock className="size-5 text-gold" aria-hidden />
                  <span>
                    Nothing scheduled. Schedule an invite or reminder from an event's{' '}
                    <Link className="text-maroon underline" to={eventId ? `/events/${eventId}/guests` : '/events'}>
                      guest list
                    </Link>
                    .
                  </span>
                </CardContent>
              </Card>
            ) : (
              <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
                {upcoming.map((c) => (
                  <Card key={c.id}>
                    <CardContent className="space-y-3 p-4 text-sm">
                      <div className="flex items-center gap-2">
                        <span className="mr-auto font-display text-lg capitalize text-maroon">{c.kind}</span>
                        {stateBadge(c.state)}
                      </div>
                      <div>
                        <p className="font-medium">{formatWhen(c.scheduled_at, tz)}</p>
                        <p className="text-xs text-muted-foreground">
                          {c.state === 'scheduled' ? relative(c.scheduled_at, now) : `${c.counts.recipients - c.counts.queued} of ${c.counts.recipients} processed`}
                        </p>
                      </div>
                      <p className="text-xs text-muted-foreground">
                        {c.counts.recipients} guest{c.counts.recipients === 1 ? '' : 's'}
                        {c.media_ids.length > 0 && ` · ${c.media_ids.length} attachment${c.media_ids.length === 1 ? '' : 's'}`}
                        {c.ignore_quiet_hours ? ' · sends during quiet hours' : ' · waits out quiet hours'}
                      </p>
                      <div className="flex flex-wrap gap-2">
                        {c.state === 'scheduled' && (
                          <>
                            <Button size="sm" variant="outline" onClick={() => setEditing(c)}>
                              <CalendarClock /> Reschedule
                            </Button>
                            <Button size="sm" variant="outline" onClick={() => setConfirm({ campaign: c, action: 'run' })}>
                              <Play /> Run now
                            </Button>
                          </>
                        )}
                        {c.state === 'running' && (
                          <Button size="sm" variant="outline" asChild>
                            <Link to={`/activity?event=${c.event_id}`}>
                              <History /> Watch progress
                            </Link>
                          </Button>
                        )}
                        <Button size="sm" variant="ghost" className="text-destructive" onClick={() => setConfirm({ campaign: c, action: 'cancel' })}>
                          <XCircle /> Cancel
                        </Button>
                      </div>
                    </CardContent>
                  </Card>
                ))}
              </div>
            )}
          </section>

          <section aria-labelledby="past-h" className="space-y-3">
            <h2 id="past-h" className="font-display text-xl text-maroon">
              Past
            </h2>
            <Card>
              <CardContent className="p-0">
                {past.length === 0 ? (
                  <p className="p-6 text-sm text-muted-foreground">No finished campaigns yet.</p>
                ) : (
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead>Kind</TableHead>
                        <TableHead>Ran / was due</TableHead>
                        <TableHead>State</TableHead>
                        <TableHead className="text-right">Guests</TableHead>
                        <TableHead className="text-right">Sent</TableHead>
                        <TableHead className="text-right">Read</TableHead>
                        <TableHead className="text-right">Failed</TableHead>
                        <TableHead className="text-right">Cancelled</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {past.map((c) => (
                        <TableRow key={c.id}>
                          <TableCell data-label="Kind" className="capitalize">{c.kind}</TableCell>
                          <TableCell data-label="Ran / was due">{formatWhen(c.scheduled_at, tz)}</TableCell>
                          <TableCell data-label="State">{stateBadge(c.state)}</TableCell>
                          <TableCell data-label="Guests" className="text-right">{c.counts.recipients}</TableCell>
                          <TableCell data-label="Sent" className="text-right">{c.counts.sent + c.counts.delivered + c.counts.read}</TableCell>
                          <TableCell data-label="Read" className="text-right">{c.counts.read}</TableCell>
                          <TableCell data-label="Failed" className={`text-right ${c.counts.failed ? 'text-destructive' : ''}`}>{c.counts.failed}</TableCell>
                          <TableCell data-label="Cancelled" className="text-right">{c.counts.cancelled}</TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                )}
              </CardContent>
            </Card>
            {past.some((c) => c.counts.failed > 0) && (
              <p className="text-sm text-muted-foreground">
                Retry failed messages or open them in WhatsApp on{' '}
                <Link className="text-maroon underline" to={`/activity?event=${eventId}`}>
                  Activity
                </Link>
                .
              </p>
            )}
          </section>
        </div>
      )}

      <RescheduleDialog
        campaign={editing}
        timeZone={tz}
        busy={moving}
        onClose={() => setEditing(null)}
        onSave={async (scheduledAt, ignoreQuiet) => {
          if (!editing) return
          try {
            await reschedule({ id: editing.id, scheduled_at: scheduledAt, ignore_quiet_hours: ignoreQuiet }).unwrap()
            dispatch(pushToast({ title: 'Rescheduled', description: formatWhen(scheduledAt, tz), variant: 'success' }))
            setEditing(null)
          } catch (e) {
            dispatch(errorToast('Could not reschedule', e))
          }
        }}
      />

      <ConfirmDialog
        open={!!confirm}
        onOpenChange={(o) => !o && setConfirm(null)}
        title={confirm?.action === 'run' ? `Send this ${confirm.campaign.kind} now?` : 'Cancel this campaign?'}
        description={
          confirm?.action === 'run'
            ? `${confirm.campaign.counts.recipients} guest(s) will be messaged starting now, one every 8–20 s.${confirm.campaign.ignore_quiet_hours ? '' : ' Messages wait if it is quiet hours (21:30–08:00 IST).'}`
            : 'Messages not yet sent are cancelled. Guests who were waiting for this invite go back to not invited.'
        }
        confirmLabel={confirm?.action === 'run' ? 'Send now' : 'Cancel campaign'}
        destructive={confirm?.action === 'cancel'}
        busy={moving || cancelling}
        onConfirm={() => void runConfirmed()}
      />
    </>
  )
}

function RescheduleDialog({
  campaign,
  timeZone,
  busy,
  onClose,
  onSave,
}: {
  campaign: Campaign | null
  timeZone: string
  busy: boolean
  onClose: () => void
  onSave: (scheduledAtUtc: string, ignoreQuiet: boolean) => void
}) {
  const [local, setLocal] = useState('')
  const [ignoreQuiet, setIgnoreQuiet] = useState(false)
  useEffect(() => {
    if (campaign) {
      setLocal(utcToZonedLocal(campaign.scheduled_at, timeZone))
      setIgnoreQuiet(campaign.ignore_quiet_hours)
    }
  }, [campaign, timeZone])

  const utc = local ? zonedLocalToUtc(local, timeZone) : ''
  const inPast = !!utc && new Date(utc).getTime() < Date.now()

  return (
    <Dialog open={!!campaign} onOpenChange={(o) => !o && onClose()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Reschedule {campaign?.kind}</DialogTitle>
          <DialogDescription>
            {campaign?.counts.recipients} guest(s). Messages go out one every 8–20 s from the chosen time.
          </DialogDescription>
        </DialogHeader>
        <div className="space-y-4">
          <div className="space-y-1">
            <input
              type="datetime-local"
              value={local}
              onChange={(e) => setLocal(e.target.value)}
              aria-label="Send at"
              className="h-9 rounded-md border border-input bg-background px-3 text-sm"
            />
            <p className={`text-xs ${inPast ? 'text-destructive' : 'text-muted-foreground'}`}>
              Time in {timeZone}.{inPast ? ' Pick a time in the future, or use Run now.' : ''}
            </p>
          </div>
          <label className="flex items-start gap-2 text-sm">
            <Checkbox checked={ignoreQuiet} onCheckedChange={(v) => setIgnoreQuiet(v === true)} className="mt-0.5" />
            <span>
              Send during quiet hours too <span className="text-muted-foreground">(normally nothing goes out 21:30–08:00 IST)</span>
            </span>
          </label>
        </div>
        <DialogFooter>
          <Button variant="ghost" onClick={onClose}>
            Close
          </Button>
          <Button disabled={!utc || inPast || busy} onClick={() => onSave(utc, ignoreQuiet)}>
            Save
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

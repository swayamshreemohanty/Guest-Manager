import { useEffect, useMemo, useState } from 'react'
import { ExternalLink, RotateCcw, XCircle } from 'lucide-react'
import { useSearchParams } from 'react-router-dom'
import { useCancelCampaignMutation, useListCampaignsQuery, useListMessagesQuery, useRetryMessageMutation } from '@/api/campaigns'
import { EventSelect } from '@/components/EventSelect'
import { useEventSelection } from '@/lib/useEventSelection'
import { ErrorNote, LoadingNote } from '@/components/StateNote'
import { PageHeader } from '@/components/PageHeader'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { useAppDispatch } from '@/store'
import { pushToast, errorToast } from '@/store/uiSlice'
import { formatShortDateTime } from '@/lib/datetime'
import { useOpenWhatsApp } from './useOpenWhatsApp'
import { MessageStatusBadge } from './MessageStatusBadge'

const fmt = (iso: string | null) => formatShortDateTime(iso)

export default function ActivityPage() {
  const dispatch = useAppDispatch()
  const [params] = useSearchParams()
  const [eventId, setEventId] = useEventSelection(params.get('event') ?? '')

  const [poll, setPoll] = useState(5000)
  const { data: campaigns = [] } = useListCampaignsQuery({ event_id: eventId }, { skip: !eventId, pollingInterval: poll })
  const { data: messages = [], isLoading, error } = useListMessagesQuery({ event_id: eventId }, { skip: !eventId, pollingInterval: poll })
  const active = useMemo(() => campaigns.some((c) => c.state === 'scheduled' || c.state === 'running'), [campaigns])
  // Poll quickly while something is sending; receipts still trickle in afterwards, so keep a slow poll.
  useEffect(() => setPoll(active ? 5000 : 30000), [active])

  const [retry] = useRetryMessageMutation()
  const [cancel, { isLoading: cancelling }] = useCancelCampaignMutation()
  const openWhatsApp = useOpenWhatsApp()

  const act = async (p: Promise<unknown>, ok: string) => {
    try {
      await p
      dispatch(pushToast({ title: ok, variant: 'success' }))
    } catch (e) {
      dispatch(errorToast('Something went wrong', e))
    }
  }

  const failedMessages = messages.filter((m) => m.status === 'failed')
  const retryAll = async () => {
    try {
      await Promise.all(failedMessages.map((m) => retry(m.id).unwrap()))
      dispatch(pushToast({ title: `${failedMessages.length} retries queued`, variant: 'success' }))
    } catch (e) {
      dispatch(errorToast('Some retries failed', e))
    }
  }

  return (
    <>
      <PageHeader title="Activity" description="Every message and its delivery status. Updates every few seconds while sending." />
      <div className="mb-6">
        <EventSelect value={eventId} onChange={setEventId} />
      </div>

      {campaigns.length > 0 && (
        <div className="mb-6 grid gap-3 md:grid-cols-2 xl:grid-cols-3">
          {campaigns.slice(0, 6).map((c) => (
            <Card key={c.id}>
              <CardContent className="space-y-2 p-4 text-sm">
                <div className="flex items-center gap-2">
                  <span className="mr-auto font-display text-lg capitalize text-maroon">{c.kind}</span>
                  <Badge variant={c.state === 'running' ? 'marigold' : c.state === 'done' ? 'leaf' : 'muted'} className="capitalize">
                    {c.state}
                  </Badge>
                </div>
                <p className="text-xs text-muted-foreground">
                  {c.state === 'scheduled' ? 'Scheduled for' : 'Started'} {fmt(c.scheduled_at)}
                </p>
                <div
                  className="h-2 overflow-hidden rounded-full bg-ivory-200"
                  role="progressbar"
                  aria-valuemin={0}
                  aria-valuemax={c.counts.recipients}
                  aria-valuenow={c.counts.recipients - c.counts.queued}
                >
                  <div
                    className="h-full bg-leaf transition-all"
                    style={{ width: `${c.counts.recipients ? ((c.counts.recipients - c.counts.queued) / c.counts.recipients) * 100 : 0}%` }}
                  />
                </div>
                <p className="text-xs">
                  {c.counts.recipients - c.counts.queued} of {c.counts.recipients} processed
                </p>
                <p>
                  {c.counts.sent + c.counts.delivered + c.counts.read} sent · {c.counts.delivered + c.counts.read} delivered · {c.counts.read} read
                  {c.counts.queued > 0 && <> · {c.counts.queued} queued</>}
                  {c.counts.failed > 0 && <span className="text-destructive"> · {c.counts.failed} failed</span>}
                </p>
                {(c.state === 'running' || c.state === 'scheduled') && (
                  <Button
                    size="sm"
                    variant="ghost"
                    className="text-destructive"
                    disabled={cancelling}
                    onClick={() => act(cancel(c.id).unwrap(), 'Campaign cancelled')}
                  >
                    <XCircle /> Cancel unsent
                  </Button>
                )}
              </CardContent>
            </Card>
          ))}
        </div>
      )}

      {failedMessages.length > 0 && (
        <div className="mb-3 flex items-center gap-3 rounded-md border border-destructive/40 bg-destructive/5 p-3 text-sm">
          <span className="mr-auto text-destructive">{failedMessages.length} message(s) failed.</span>
          <Button size="sm" variant="outline" onClick={() => void retryAll()}>
            <RotateCcw /> Retry all failed
          </Button>
        </div>
      )}

      <Card>
        <CardContent className="p-0">
          {isLoading ? (
            <LoadingNote>Loading…</LoadingNote>
          ) : error ? (
            <ErrorNote error={error} />
          ) : messages.length === 0 ? (
            <p className="p-6 text-sm text-muted-foreground">No messages yet. Send invites from an event's guest list.</p>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Guest</TableHead>
                  <TableHead>Kind</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead>Sent</TableHead>
                  <TableHead>Read</TableHead>
                  <TableHead className="text-right">Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {messages.map((m) => (
                  <TableRow key={m.id}>
                    <TableCell>
                      <p className="font-medium">{m.display_name}</p>
                      <p className="text-xs text-muted-foreground">
                        {m.full_name} · {m.international}
                      </p>
                    </TableCell>
                    <TableCell data-label="Kind" className="capitalize">{m.kind}</TableCell>
                    <TableCell data-label="Status">
                      <MessageStatusBadge status={m.status} />
                      {m.error && <p className="mt-1 max-w-xs text-xs text-destructive">{m.error}</p>}
                    </TableCell>
                    <TableCell data-label="Sent" className="whitespace-nowrap text-xs">{fmt(m.sent_at)}</TableCell>
                    <TableCell data-label="Read" className="whitespace-nowrap text-xs">{fmt(m.read_at)}</TableCell>
                    <TableCell className="text-right">
                      <div className="flex flex-wrap justify-end gap-1">
                        {(m.status === 'failed' || m.status === 'cancelled') && (
                          <Button size="sm" variant="outline" onClick={() => act(retry(m.id).unwrap(), 'Retry queued')}>
                            <RotateCcw /> Retry
                          </Button>
                        )}
                        <Button
                          size="sm"
                          variant="ghost"
                          title="Open in WhatsApp (text only, you tap Send)"
                          onClick={() => void openWhatsApp(m.invitation_id, m.kind)}
                        >
                          <ExternalLink /> WhatsApp
                        </Button>
                      </div>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>
    </>
  )
}

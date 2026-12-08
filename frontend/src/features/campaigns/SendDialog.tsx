import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { ArrowLeft, ExternalLink, ImageIcon, Send, Upload, Video } from 'lucide-react'
import { useCreateCampaignMutation, useListMessagesQuery } from '@/api/campaigns'
import { useGetEventQuery } from '@/api/events'
import { useGetSettingsQuery } from '@/api/settings'
import { zonedLocalToUtc } from '@/lib/datetime'
import { useListInvitationsQuery } from '@/api/invitations'
import { mediaFileUrl, useListMediaQuery, useUploadMediaMutation } from '@/api/media'
import type { TemplateKind } from '@/api/types'
import { useListDevicesQuery } from '@/api/whatsapp'
import { cn } from '@/lib/utils'
import { celebrate } from '@/animations/celebrate'
import { InvitationStatusBadge } from '@/components/InvitationStatusBadge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { useAppDispatch } from '@/store'
import { pushToast, errorToast } from '@/store/uiSlice'
import { eligibleForKind, estimateMinutes, inSegment, isAlreadyMessaged, SEGMENTS, selectableForKind, type Segment } from './eta'
import { formatShortDateTime } from '@/lib/datetime'
import { newestAddedFirst } from '@/features/guests/guestFilter'
import { MessagePreview } from '@/components/whatsapp/MessagePreview'
import { useOpenWhatsApp } from './useOpenWhatsApp'
import { buildPreflight, PreflightChecklist } from './Preflight'

type Step = 'message' | 'recipients' | 'review'
const STEPS: { id: Step; label: string }[] = [
  { id: 'message', label: 'Message' },
  { id: 'recipients', label: 'Recipients' },
  { id: 'review', label: 'Review & send' },
]

export function SendDialog({
  open,
  onOpenChange,
  eventId,
  preset,
  invitationIds,
  lockedKind,
}: {
  open: boolean
  onOpenChange: (o: boolean) => void
  eventId: string
  /** 'failed' pre-selects only guests whose last send failed. */
  preset?: 'failed'
  /** Resend to exactly these guests (e.g. one guest from the history dialog). */
  invitationIds?: string[]
  /** Fix the message kind (the Reminder button locks it to 'reminder': only already-invited guests). */
  lockedKind?: TemplateKind
}) {
  const dispatch = useAppDispatch()
  const navigate = useNavigate()
  const { data: invitations } = useListInvitationsQuery(eventId, { skip: !open })
  // Newest-added guests first, so the people you just added are at the top of Recipients.
  const guests = useMemo(() => newestAddedFirst(invitations ?? [], (g) => g.created_at), [invitations])
  const { data: logs = [] } = useListMessagesQuery({ event_id: eventId }, { skip: !open })
  const { data: media = [] } = useListMediaQuery(undefined, { skip: !open })
  const { data: devices } = useListDevicesQuery(undefined, { skip: !open })
  const [upload, { isLoading: uploading }] = useUploadMediaMutation()
  const [create, { isLoading: sending }] = useCreateCampaignMutation()
  const openWhatsApp = useOpenWhatsApp()
  const fileRef = useRef<HTMLInputElement>(null)

  const [kind, setKind] = useState<TemplateKind>('invite')
  const [selected, setSelected] = useState<Set<string>>(new Set())
  const [imageId, setImageId] = useState<string | null>(null)
  const [videoId, setVideoId] = useState<string | null>(null)
  const [deviceId, setDeviceId] = useState<string>('')
  const [ignoreQuiet, setIgnoreQuiet] = useState(false)
  const [step, setStep] = useState<Step>('message')
  const [confirmResend, setConfirmResend] = useState(false)
  const [when, setWhen] = useState<'now' | 'later'>('now')
  const [whenLocal, setWhenLocal] = useState('')
  const { data: event } = useGetEventQuery(eventId, { skip: !open || !eventId })
  const { data: settings } = useGetSettingsQuery(undefined, { skip: !open })
  const [previewPick, setPreviewPick] = useState('')
  const [tooLong, setTooLong] = useState(false)

  const usable = useMemo(() => (devices?.items ?? []).filter((d) => d.status === 'linked' || d.status === 'paused'), [devices])
  const eligible = useMemo(() => guests.filter((g) => eligibleForKind(kind, g.status)), [guests, kind])

  useEffect(() => {
    if (!open) return
    const pick = invitationIds
      ? guests.filter((g) => invitationIds.includes(g.id) && selectableForKind(kind, g.status))
      : preset === 'failed'
        ? eligible.filter((g) => g.status === 'failed')
        : eligible
    setSelected(new Set(pick.map((g) => g.id)))
  }, [open, eligible, preset, invitationIds, guests, kind])
  useEffect(() => {
    if (open) {
      setStep('message')
      setWhen('now')
      setKind(lockedKind ?? 'invite')
    }
  }, [open, invitationIds, lockedKind])
  // Preview any guest being messaged; defaults to the first ticked one. Searches all guests (not only
  // never-messaged ones) so resends and reminders preview the right person.
  const previewGuests = useMemo(() => {
    const ticked = guests.filter((g) => selected.has(g.id))
    return ticked.length ? ticked : guests
  }, [guests, selected])
  const previewGuestId = previewGuests.some((g) => g.id === previewPick) ? previewPick : (previewGuests[0]?.id ?? '')
  useEffect(() => {
    if (!deviceId && usable.length) setDeviceId((usable.find((d) => d.is_default) ?? usable[0]).id)
  }, [usable, deviceId])
  useEffect(() => {
    if (open && kind === 'invite' && !imageId) {
      const img = media.find((m) => m.kind === 'image')
      if (img) setImageId(img.id)
    }
  }, [open, kind, media, imageId])

  // Newest send time per guest (logs come newest first), and who in the selection would be messaged again.
  const lastSent = useMemo(() => {
    const m = new Map<string, string>()
    for (const l of logs) if (l.kind === 'invite' && l.sent_at && !m.has(l.invitation_id)) m.set(l.invitation_id, l.sent_at)
    return m
  }, [logs])
  const resendIds = useMemo(
    () => (kind === 'invite' ? guests.filter((g) => selected.has(g.id) && isAlreadyMessaged(g.status)).map((g) => g.id) : []),
    [guests, selected, kind],
  )
  const resendCount = resendIds.length
  const lastResendSent = resendIds
    .map((id) => lastSent.get(id))
    .filter((x): x is string => !!x)
    .sort()
    .at(-1)
  useEffect(() => setConfirmResend(false), [resendCount, open])
  const pickSegment = (seg: Segment) =>
    setSelected(new Set(guests.filter((g) => selectableForKind(kind, g.status) && inSegment(seg, g.status, lastSent.get(g.id))).map((g) => g.id)))
  const segments = kind === 'invite' ? SEGMENTS : SEGMENTS.filter((x) => x.id === 'unread' || x.id === 'everyone')
  const segmentCount = (seg: Segment) => guests.filter((g) => selectableForKind(kind, g.status) && inSegment(seg, g.status, lastSent.get(g.id))).length

  const toggle = (id: string, on: boolean) =>
    setSelected((prev) => {
      const next = new Set(prev)
      if (on) next.add(id)
      else next.delete(id)
      return next
    })

  const onUpload = async (f: File | undefined) => {
    if (!f) return
    try {
      const a = await upload(f).unwrap()
      if (a.kind === 'image') setImageId(a.id)
      else setVideoId(a.id)
    } catch (e) {
      dispatch(errorToast('Upload failed', e))
    }
  }

  const onRendered = useCallback((r?: { too_long: boolean }) => setTooLong(!!r?.too_long), [])

  const tz = event?.timezone ?? settings?.timezone ?? 'Asia/Kolkata'
  const scheduledAt = when === 'later' && whenLocal ? zonedLocalToUtc(whenLocal, tz) : undefined
  const laterInvalid = when === 'later' && (!scheduledAt || new Date(scheduledAt).getTime() < Date.now())

  const onSend = async () => {
    try {
      const res = await create({
        event_id: eventId,
        kind,
        invitation_ids: [...selected],
        media_ids: [imageId, videoId].filter((x): x is string => !!x),
        sender_device_id: deviceId || undefined,
        ignore_quiet_hours: ignoreQuiet || undefined,
        allow_resend: resendCount > 0 || undefined,
        scheduled_at: scheduledAt,
      }).unwrap()
      const n = res.campaign.counts.recipients
      dispatch(
        pushToast({
          title: `${n} ${kind === 'invite' ? 'invite' : 'reminder'}${n === 1 ? '' : 's'} queued`,
          description: `${scheduledAt ? 'Scheduled' : 'Sending now'}, one every 8–20 s${res.skipped ? `. ${res.skipped} skipped (already sent or not eligible).` : '.'}`,
          variant: 'success',
        }),
      )
      celebrate()
      onOpenChange(false)
      navigate(`/activity?event=${eventId}`)
    } catch (e) {
      dispatch(errorToast('Could not start sending', e))
    }
  }

  const enabled = devices?.enabled ?? false
  const images = media.filter((m) => m.kind === 'image')
  const videos = media.filter((m) => m.kind === 'video')
  const minutes = estimateMinutes(selected.size)
  const preflight = buildPreflight({ devices, settings, kind, hasImage: !!imageId, ignoreQuiet, scheduled: when === 'later' })
  const stepIdx = STEPS.findIndex((x) => x.id === step)
  const canSend = enabled && usable.length > 0 && selected.size > 0 && !sending && !(when === 'later' && laterInvalid) && (resendCount === 0 || confirmResend)

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[92dvh] max-w-3xl overflow-y-auto">
        <DialogHeader>
          <DialogTitle>Send {kind === 'invite' ? 'invites' : 'reminders'}</DialogTitle>
          <DialogDescription>Each guest gets the image with their personalised message as the caption, sent from your WhatsApp.</DialogDescription>
        </DialogHeader>

        <ol className="flex items-center gap-2 text-sm" aria-label="Steps">
          {STEPS.map((x, i) => (
            <li key={x.id} className="flex items-center gap-2">
              <span
                className={`flex h-6 w-6 items-center justify-center rounded-full text-xs font-semibold ${i <= stepIdx ? 'bg-maroon text-ivory' : 'bg-ivory-200 text-maroon/60'}`}
                aria-current={i === stepIdx ? 'step' : undefined}
              >
                {i + 1}
              </span>
              <span className={i === stepIdx ? 'font-semibold text-maroon' : 'text-muted-foreground'}>{x.label}</span>
              {i < STEPS.length - 1 && <span className="h-px w-6 bg-gold/60" />}
            </li>
          ))}
        </ol>

        <PreflightChecklist items={preflight} />

        {step === 'message' && (
          <div className="grid gap-5 md:grid-cols-2">
            <div className="space-y-4">
              <div className={cn('inline-flex rounded-md border border-gold/60 p-0.5', lockedKind && 'hidden')} role="group" aria-label="Message kind">
                {(['invite', 'reminder'] as const).map((k) => (
                  <Button
                    key={k}
                    size="sm"
                    className="h-8 capitalize"
                    variant={kind === k ? 'default' : 'ghost'}
                    aria-pressed={kind === k}
                    onClick={() => setKind(k)}
                  >
                    {k}
                  </Button>
                ))}
              </div>

              <div className="space-y-2">
                <Label>Image</Label>
                <div className="flex flex-wrap gap-2">
                  <button
                    type="button"
                    onClick={() => setImageId(null)}
                    className={`flex h-16 w-16 items-center justify-center rounded-md border text-xs ${!imageId ? 'border-maroon ring-2 ring-maroon' : 'border-gold/60'}`}
                  >
                    None
                  </button>
                  {images.map((m) => (
                    <button
                      key={m.id}
                      type="button"
                      title={m.name}
                      onClick={() => setImageId(m.id)}
                      className={`h-16 w-16 overflow-hidden rounded-md border ${imageId === m.id ? 'border-maroon ring-2 ring-maroon' : 'border-gold/60'}`}
                    >
                      <img src={mediaFileUrl(m.id)} alt={m.name} className="h-full w-full object-cover" />
                    </button>
                  ))}
                </div>
                {videos.length > 0 && (
                  <div className="space-y-1">
                    <Label>Video (sent after the image)</Label>
                    <Select value={videoId ?? 'none'} onValueChange={(v) => setVideoId(v === 'none' ? null : v)}>
                      <SelectTrigger aria-label="Video">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="none">No video</SelectItem>
                        {videos.map((m) => (
                          <SelectItem key={m.id} value={m.id}>
                            {m.name}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  </div>
                )}
                <input ref={fileRef} type="file" accept=".jpg,.jpeg,.png,.mp4" hidden onChange={(e) => void onUpload(e.target.files?.[0])} />
                <Button size="sm" variant="outline" disabled={uploading} onClick={() => fileRef.current?.click()}>
                  <Upload /> {uploading ? 'Uploading…' : 'Upload image or video'}
                </Button>
                <p className="flex items-center gap-1 text-xs text-muted-foreground">
                  <ImageIcon className="h-3 w-3" /> JPEG/PNG ≤16 MB (sent in original quality) · <Video className="h-3 w-3" /> MP4 ≤16 MB
                </p>
              </div>

              {enabled ? (
                usable.length ? (
                  <div className="space-y-1">
                    <Label>Send from</Label>
                    <Select value={deviceId} onValueChange={setDeviceId}>
                      <SelectTrigger aria-label="Sender number">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        {usable.map((d) => (
                          <SelectItem key={d.id} value={d.id}>
                            {d.label} {d.phone ? `(${d.phone})` : ''} {d.status === 'paused' ? '· paused' : d.connected ? '' : '· not connected'}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  </div>
                ) : (
                  <p className="rounded-md border border-gold/50 bg-ivory-200/50 p-3 text-sm">
                    No WhatsApp linked yet.{' '}
                    <Link to="/settings" className="font-semibold text-maroon underline">
                      Link your number in Settings
                    </Link>
                    , or use Open in WhatsApp per guest.
                  </p>
                )
              ) : (
                <p className="rounded-md border border-gold/50 bg-ivory-200/50 p-3 text-sm">
                  Automatic sending is off on this server. Use <strong>Open in WhatsApp</strong> next to each guest and tap Send.
                </p>
              )}
            </div>
            <div className="space-y-2">
              <MessagePreview
                eventId={eventId}
                kind={kind}
                guests={previewGuests}
                previewFor={previewGuestId}
                onPreviewFor={setPreviewPick}
                imageUrl={imageId ? mediaFileUrl(imageId) : null}
                onRendered={onRendered}
              />
              {tooLong && imageId && <p className="text-xs text-destructive">The caption is over 1024 characters; WhatsApp may cut it.</p>}
              <p className="text-xs text-muted-foreground">
                Edit the wording in{' '}
                <Link to="/templates" className="font-semibold text-maroon underline">
                  Templates
                </Link>
                .
              </p>
            </div>
          </div>
        )}

        {step === 'recipients' && (
          <div className="space-y-2">
            <div className="flex items-center gap-2 text-sm">
              <span className="mr-auto font-medium text-maroon-900">
                {selected.size} of {guests.length} guests
              </span>
              <Button size="sm" variant="ghost" onClick={() => setSelected(new Set())}>
                None
              </Button>
            </div>
            <div className="flex flex-wrap gap-1.5" role="group" aria-label="Recipient groups">
              {segments.map((x) => (
                <Button
                  key={x.id}
                  size="sm"
                  variant="outline"
                  className="h-8"
                  title={x.hint}
                  onClick={() => pickSegment(x.id)}
                  disabled={segmentCount(x.id) === 0}
                >
                  {x.label} ({segmentCount(x.id)})
                </Button>
              ))}
            </div>
            <ul className="max-h-80 divide-y divide-gold/30 overflow-y-auto rounded-md border border-gold/40">
              {guests.length === 0 && <li className="p-3 text-sm text-muted-foreground">Save your guest list first.</li>}
              {guests.map((g) => {
                const ok = selectableForKind(kind, g.status)
                return (
                  <li key={g.id} className="flex items-center gap-2 px-3 py-2 text-sm">
                    <Checkbox
                      checked={selected.has(g.id)}
                      disabled={!ok}
                      onCheckedChange={(v) => toggle(g.id, v === true)}
                      aria-label={`Select ${g.display_name}`}
                    />
                    <div className="mr-auto min-w-0">
                      <p className="truncate font-medium">{g.display_name}</p>
                      <p className="truncate text-xs text-muted-foreground">
                        {g.full_name} · {g.international}
                        {kind === 'invite' && lastSent.has(g.id) && <> · last sent {formatShortDateTime(lastSent.get(g.id))}</>}
                      </p>
                    </div>
                    <InvitationStatusBadge status={g.status} />
                    <Button size="icon" variant="ghost" className="h-8 w-8" title="Open in WhatsApp" onClick={() => void openWhatsApp(g.id, kind)}>
                      <ExternalLink />
                    </Button>
                  </li>
                )
              })}
            </ul>
          </div>
        )}

        {step === 'review' && (
          <div className="space-y-4 text-sm">
            <dl className="grid grid-cols-[8rem_1fr] gap-y-2">
              <dt className="text-muted-foreground">Message</dt>
              <dd className="capitalize">
                {kind}
                {imageId ? ' with image' : ' (text only)'}
                {videoId ? ' + video' : ''}
              </dd>
              <dt className="text-muted-foreground">Recipients</dt>
              <dd>
                {selected.size} guest{selected.size === 1 ? '' : 's'}
              </dd>
              <dt className="text-muted-foreground">Sent from</dt>
              <dd>{usable.find((d) => d.id === deviceId)?.phone ?? usable.find((d) => d.id === deviceId)?.label ?? '—'}</dd>
              <dt className="text-muted-foreground">Takes about</dt>
              <dd>{minutes > 0 ? `${minutes} min (8–20 s between messages, a break after every 50)` : 'under a minute'}</dd>
            </dl>
            {resendCount > 0 && (
              <div className="space-y-2 rounded-md border border-marigold-700/50 bg-marigold-100/50 p-3">
                <p className="font-medium text-maroon-900">
                  {resendCount} of these {resendCount === 1 ? 'guest has' : 'guests have'} already received this invite
                  {lastResendSent ? ` (latest on ${formatShortDateTime(lastResendSent)})` : ''}.
                </p>
                <p className="text-xs text-muted-foreground">
                  Sending the same message twice can annoy guests and raises the risk of your number being reported. Resend only if it is really needed.
                </p>
                <label className="flex items-start gap-2">
                  <Checkbox checked={confirmResend} onCheckedChange={(v) => setConfirmResend(v === true)} className="mt-0.5" />
                  <span>
                    Yes, send the invite again to these {resendCount} guest{resendCount === 1 ? '' : 's'}.
                  </span>
                </label>
              </div>
            )}
            <div className="space-y-2">
              <Label>When</Label>
              <div className="inline-flex rounded-md border border-gold/60 p-0.5" role="group" aria-label="When to send">
                <Button size="sm" className="h-8" variant={when === 'now' ? 'default' : 'ghost'} aria-pressed={when === 'now'} onClick={() => setWhen('now')}>
                  Send now
                </Button>
                <Button
                  size="sm"
                  className="h-8"
                  variant={when === 'later' ? 'default' : 'ghost'}
                  aria-pressed={when === 'later'}
                  onClick={() => setWhen('later')}
                >
                  Schedule
                </Button>
              </div>
              {when === 'later' && (
                <div className="space-y-1">
                  <input
                    type="datetime-local"
                    value={whenLocal}
                    onChange={(e) => setWhenLocal(e.target.value)}
                    aria-label="Send at"
                    className="h-9 rounded-md border border-input bg-background px-3 text-sm"
                  />
                  <p className="text-xs text-muted-foreground">
                    Time in {tz}.{laterInvalid && whenLocal ? ' Pick a time in the future.' : ''}
                  </p>
                </div>
              )}
            </div>
            <label className="flex items-start gap-2 text-sm">
              <Checkbox checked={ignoreQuiet} onCheckedChange={(v) => setIgnoreQuiet(v === true)} className="mt-0.5" />
              <span>
                Send during quiet hours too <span className="text-muted-foreground">(normally nothing goes out 21:30–08:00 IST)</span>
              </span>
            </label>
          </div>
        )}

        <DialogFooter className="items-center gap-2">
          <Button variant="ghost" className="mr-auto" onClick={() => (stepIdx === 0 ? onOpenChange(false) : setStep(STEPS[stepIdx - 1].id))}>
            {stepIdx === 0 ? (
              'Close'
            ) : (
              <>
                <ArrowLeft /> Back
              </>
            )}
          </Button>
          {step !== 'review' ? (
            <Button onClick={() => setStep(STEPS[stepIdx + 1].id)} disabled={step === 'recipients' && selected.size === 0}>
              Next
            </Button>
          ) : (
            <Button onClick={onSend} disabled={!canSend}>
              <Send /> {sending ? 'Starting…' : when === 'later' ? `Schedule for ${selected.size}` : `Send now to ${selected.size}`}
            </Button>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

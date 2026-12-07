import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { Save } from 'lucide-react'
import { EventSelect } from '@/components/EventSelect'
import { useEventSelection } from '@/lib/useEventSelection'
import { useListInvitationsQuery } from '@/api/invitations'
import { mediaFileUrl, useListMediaQuery } from '@/api/media'
import { useGetTemplateQuery, useSaveTemplateMutation } from '@/api/templates'
import type { PreviewResult, TemplateKind } from '@/api/types'
import { PageHeader } from '@/components/PageHeader'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { useDebouncedValue } from '@/lib/useDebouncedValue'
import { useAppDispatch, useAppSelector } from '@/store'
import { loadDraft, setBody } from '@/store/composerSlice'
import { pushToast, errorToast } from '@/store/uiSlice'
import { MessagePreview, SAMPLE_GUEST } from '@/components/whatsapp/MessagePreview'

export const PLACEHOLDERS = ['display_name', 'event_name', 'date', 'time', 'venue', 'map_link', 'calendar_link'] as const
const MAX = 1024
const NO_IMAGE = 'none'

export default function TemplatesPage() {
  const dispatch = useAppDispatch()
  const [eventId, setEventId] = useEventSelection()
  const [kind, setKind] = useState<TemplateKind>('invite')
  const [previewFor, setPreviewFor] = useState<string>(SAMPLE_GUEST)
  const [sampleName, setSampleName] = useState('Mausi')
  const [imageId, setImageId] = useState<string>(NO_IMAGE)
  const textRef = useRef<HTMLTextAreaElement>(null)

  const { data: template, isFetching } = useGetTemplateQuery({ event_id: eventId, kind }, { skip: !eventId })
  const { data: guests = [] } = useListInvitationsQuery(eventId, { skip: !eventId })
  const { data: media = [] } = useListMediaQuery()
  const images = useMemo(() => media.filter((m) => m.kind === 'image'), [media])
  const [save, { isLoading: saving }] = useSaveTemplateMutation()
  const [rendered, setRendered] = useState<PreviewResult>()
  const onRendered = useCallback((r: PreviewResult | undefined) => setRendered(r), [])
  const composer = useAppSelector((s) => s.composer)
  const body = composer.eventId === eventId && composer.kind === kind ? composer.body : (template?.body ?? '')
  const debouncedBody = useDebouncedValue(body, 350)

  useEffect(() => {
    if (template && eventId) dispatch(loadDraft({ eventId, kind, body: template.body }))
  }, [template, eventId, kind, dispatch])

  useEffect(() => {
    if (images.length && imageId === NO_IMAGE && kind === 'invite') setImageId(images[0].id)
  }, [images, imageId, kind])

  const insert = (p: string) => {
    const el = textRef.current
    const token = `{{${p}}}`
    const start = el?.selectionStart ?? body.length
    const end = el?.selectionEnd ?? body.length
    dispatch(setBody(body.slice(0, start) + token + body.slice(end)))
    requestAnimationFrame(() => {
      el?.focus()
      el?.setSelectionRange(start + token.length, start + token.length)
    })
  }

  const onSave = async () => {
    if (!template) return
    try {
      await save({ event_id: eventId, kind, body, include_image: template.include_image, include_calendar: template.include_calendar }).unwrap()
      dispatch(loadDraft({ eventId, kind, body }))
      dispatch(pushToast({ title: `${kind === 'invite' ? 'Invite' : 'Reminder'} template saved`, variant: 'success' }))
    } catch (e) {
      dispatch(errorToast('Could not save template', e))
    }
  }

  const length = rendered?.length ?? 0
  const dirty = composer.dirty && composer.eventId === eventId && composer.kind === kind

  return (
    <>
      <PageHeader title="Templates" description="Invite and reminder wording, personalised for every guest. Use *bold* and _italic_ like in WhatsApp." />
      <div className="mb-4 flex flex-wrap items-end gap-3">
        <EventSelect value={eventId} onChange={setEventId} />
        <div className="inline-flex rounded-md border border-gold/60 p-0.5" role="group" aria-label="Template kind">
          {(['invite', 'reminder'] as const).map((k) => (
            <Button
              key={k}
              size="sm"
              className="h-9 capitalize"
              variant={kind === k ? 'default' : 'ghost'}
              aria-pressed={kind === k}
              onClick={() => setKind(k)}
            >
              {k}
            </Button>
          ))}
        </div>
      </div>

      {!eventId ? (
        <p className="text-sm text-muted-foreground">Create an event first.</p>
      ) : (
        <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_340px]">
          <Card>
            <CardHeader>
              <div className="flex flex-wrap items-center gap-2">
                <CardTitle className="mr-auto capitalize">{kind} message</CardTitle>
                {template?.is_default && <Badge variant="muted">Built-in default</Badge>}
                {dirty && <Badge variant="marigold">Unsaved</Badge>}
              </div>
              <CardDescription>Click a chip to insert it at the cursor. Each guest sees their own display name.</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="flex flex-wrap gap-2" aria-label="Placeholders">
                {PLACEHOLDERS.map((p) => (
                  <button
                    key={p}
                    type="button"
                    onClick={() => insert(p)}
                    className="rounded-full border border-gold/60 bg-gold-50 px-3 py-1 font-mono text-xs text-maroon transition hover:bg-gold-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                  >
                    {`{{${p}}}`}
                  </button>
                ))}
              </div>
              <textarea
                ref={textRef}
                aria-label="Template text"
                value={body}
                disabled={isFetching && !body}
                onChange={(e) => dispatch(setBody(e.target.value))}
                rows={16}
                className="w-full rounded-md border border-input bg-white/80 p-3 font-mono text-sm leading-relaxed focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
              />
              <div className="flex flex-wrap items-center gap-3 text-sm">
                <span className={length > MAX ? 'font-semibold text-destructive' : 'text-muted-foreground'}>
                  {length} / {MAX} characters after filling in{length > MAX ? ' — too long for an image caption' : ''}
                </span>
                <div className="ml-auto flex gap-2">
                  <Button variant="ghost" disabled={!dirty || saving} onClick={() => template && dispatch(loadDraft({ eventId, kind, body: template.body }))}>
                    Discard
                  </Button>
                  <Button onClick={onSave} disabled={saving || !body.trim() || length > MAX || (!dirty && !template?.is_default)}>
                    <Save /> {saving ? 'Saving…' : 'Save template'}
                  </Button>
                </div>
              </div>
            </CardContent>
          </Card>

          <div className="space-y-4">
            <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-1">
              <div className="space-y-1">
                <Label>Image</Label>
                <Select value={imageId} onValueChange={setImageId}>
                  <SelectTrigger aria-label="Preview image">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value={NO_IMAGE}>No image (text only)</SelectItem>
                    {images.map((m) => (
                      <SelectItem key={m.id} value={m.id}>
                        {m.name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            </div>
            <MessagePreview
              eventId={eventId}
              kind={kind}
              guests={guests}
              previewFor={previewFor}
              onPreviewFor={setPreviewFor}
              body={debouncedBody || undefined}
              imageUrl={imageId !== NO_IMAGE ? mediaFileUrl(imageId) : null}
              sampleName={sampleName}
              onSampleName={setSampleName}
              emptyText={body}
              onRendered={onRendered}
            />
          </div>
        </div>
      )}
    </>
  )
}

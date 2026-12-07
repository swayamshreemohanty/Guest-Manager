import { useEffect } from 'react'
import { errorMessage } from '@/api/errors'
import { usePreviewTemplateMutation } from '@/api/templates'
import type { PreviewResult, TemplateKind } from '@/api/types'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { PhonePreview } from './PhonePreview'

export const SAMPLE_GUEST = 'sample'

export interface PreviewGuest {
  id: string
  display_name: string
  full_name: string
}

/**
 * The message exactly as one guest will see it: a "Preview for" picker plus the WhatsApp phone.
 * Renders through the server so placeholders, dates and links match what is really sent.
 * Used by the Templates page (with an optional sample name and unsaved text) and the send dialog.
 */
export function MessagePreview({
  eventId,
  kind,
  guests,
  previewFor,
  onPreviewFor,
  imageUrl,
  body,
  sampleName,
  onSampleName,
  emptyText = 'Save your guest list to see a preview.',
  onRendered,
}: {
  eventId: string
  kind: TemplateKind
  guests: PreviewGuest[]
  /** A guest id, or SAMPLE_GUEST when `sampleName` is supplied. */
  previewFor: string
  onPreviewFor: (id: string) => void
  imageUrl?: string | null
  /** Unsaved template text to render instead of the saved template. */
  body?: string
  /** Offers a "Sample name" choice when set. */
  sampleName?: string
  onSampleName?: (name: string) => void
  emptyText?: string
  onRendered?: (result: PreviewResult | undefined, error: unknown) => void
}) {
  const [preview, { data, isLoading, error }] = usePreviewTemplateMutation()
  const sample = previewFor === SAMPLE_GUEST && sampleName !== undefined

  useEffect(() => {
    if (!eventId || (!sample && !previewFor)) return
    void preview({
      event_id: eventId,
      kind,
      ...(body !== undefined ? { body } : {}),
      ...(sample ? { display_name: sampleName } : { invitation_id: previewFor }),
    })
  }, [eventId, kind, body, previewFor, sample, sampleName, preview])

  useEffect(() => onRendered?.(data, error), [data, error, onRendered])

  const recipient = data?.recipient || (sample ? sampleName : guests.find((g) => g.id === previewFor)?.display_name)
  const text = data?.text ?? (body || emptyText)

  return (
    <div className="space-y-3">
      <div className="space-y-1">
        <Label>Preview for</Label>
        <Select value={previewFor} onValueChange={onPreviewFor}>
          <SelectTrigger aria-label="Preview for">
            <SelectValue placeholder="Choose a guest" />
          </SelectTrigger>
          <SelectContent>
            {sampleName !== undefined && <SelectItem value={SAMPLE_GUEST}>Sample name</SelectItem>}
            {guests.map((g) => (
              <SelectItem key={g.id} value={g.id}>
                {g.display_name} ({g.full_name})
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        {sample && onSampleName && (
          <Input aria-label="Sample display name" value={sampleName} onChange={(e) => onSampleName(e.target.value)} className="mt-2" />
        )}
      </div>
      <PhonePreview text={text} imageUrl={imageUrl} recipient={recipient} loading={isLoading} />
      {error ? <p className="text-xs text-destructive">{errorMessage(error)}</p> : null}
    </div>
  )
}

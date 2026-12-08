import { useState } from 'react'
import { ArrowLeft, Contact, Upload } from 'lucide-react'
import { useCommitImportMutation, useImportContactsMutation } from '@/api/contacts'
import { useGetSettingsQuery } from '@/api/settings'
import type { ImportPreview } from '@/api/types'
import { celebrate } from '@/animations/celebrate'
import { RegionSelect } from '@/components/RegionSelect'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from '@/components/ui/dialog'
import { Label } from '@/components/ui/label'
import { useAppDispatch } from '@/store'
import { pushToast, errorToast } from '@/store/uiSlice'
import { validateImportFile } from './importFile'
import { ImportFilePicker } from './ImportFilePicker'
import { ImportPreviewTable } from './ImportPreviewTable'
import { contactsToVcf, isContactPickerSupported, pickPhoneContacts } from './phoneContacts'
import { buildOverrides, countToSave, type RowEdit, type RowEdits } from './importOverrides'
import { TagNamesInput } from './TagNamesInput'

function SummaryStat({ label, value, className }: { label: string; value: number; className?: string }) {
  return (
    <div className="rounded-md border border-gold/40 bg-white/60 px-3 py-2 text-center">
      <p className={`font-display text-xl ${className ?? 'text-maroon'}`}>{value}</p>
      <p className="text-[11px] uppercase tracking-wide text-muted-foreground">{label}</p>
    </div>
  )
}

function isNotFound(e: unknown) {
  return typeof e === 'object' && e !== null && 'status' in e && (e as { status: unknown }).status === 404
}

export function ImportDialog({ onImported }: { onImported?: () => void }) {
  const dispatch = useAppDispatch()
  const { data: settings } = useGetSettingsQuery()
  const [open, setOpen] = useState(false)
  const [file, setFile] = useState<File | null>(null)
  const [fileError, setFileError] = useState<string | null>(null)
  const [regionChoice, setRegionChoice] = useState<string>()
  const [preview, setPreview] = useState<ImportPreview | null>(null)
  const [edits, setEdits] = useState<RowEdits>({})
  const [tagNames, setTagNames] = useState<string[]>([])
  const [upload, { isLoading: uploading }] = useImportContactsMutation()
  const [commit, { isLoading: committing }] = useCommitImportMutation()

  const [picking, setPicking] = useState(false)
  const canPickFromPhone = isContactPickerSupported()

  const region = regionChoice ?? settings?.default_region ?? 'IN'

  const reset = () => {
    setFile(null)
    setFileError(null)
    setRegionChoice(undefined)
    setPreview(null)
    setEdits({})
    setTagNames([])
  }

  const onFile = (f: File) => {
    const err = validateImportFile(f)
    setFileError(err)
    setFile(err ? null : f)
  }

  const onPickFromPhone = async () => {
    setPicking(true)
    try {
      const picked = await pickPhoneContacts()
      if (picked.length === 0) return // cancelled
      const vcf = contactsToVcf(picked)
      if (!vcf) {
        dispatch(pushToast({ title: 'No phone numbers', description: 'None of the chosen contacts has a phone number.', variant: 'error' }))
        return
      }
      const withNumber = vcf.split('BEGIN:VCARD').length - 1
      onFile(new File([vcf], `phone-contacts-${withNumber}.vcf`, { type: 'text/vcard' }))
    } catch (e) {
      dispatch(errorToast('Could not open your contacts', e))
    } finally {
      setPicking(false)
    }
  }

  const onUpload = async () => {
    if (!file) return
    try {
      const res = await upload({ file, region }).unwrap()
      setPreview(res)
      setEdits({})
    } catch (e) {
      dispatch(errorToast('Could not read the file', e))
    }
  }

  const onEdit = (index: number, patch: RowEdit) => setEdits((prev) => ({ ...prev, [index]: { ...prev[index], ...patch } }))

  const toSave = preview ? countToSave(preview.rows, edits) : 0

  const onCommit = async () => {
    if (!preview) return
    try {
      const res = await commit({
        import_id: preview.import_id,
        overrides: buildOverrides(preview.rows, edits),
        tag_names: tagNames.length ? tagNames : undefined,
      }).unwrap()
      const parts = [`${res.created} new`, `${res.updated} updated`, `${res.skipped} skipped`]
      if (res.invalid) parts.push(`${res.invalid} invalid`)
      dispatch(pushToast({ title: 'Contacts saved', description: parts.join(' · '), variant: 'success' }))
      celebrate()
      reset()
      setOpen(false)
      onImported?.()
    } catch (e) {
      if (isNotFound(e)) {
        setPreview(null)
        dispatch(pushToast({ title: 'Preview expired', description: 'Previews last 30 minutes. Please upload the file again.', variant: 'error' }))
      } else {
        dispatch(errorToast('Could not save contacts', e))
      }
    }
  }

  return (
    <Dialog
      open={open}
      onOpenChange={(o) => {
        setOpen(o)
        if (!o) reset()
      }}
    >
      <DialogTrigger asChild>
        <Button variant="gold">
          <Upload /> Import contacts
        </Button>
      </DialogTrigger>
      <DialogContent className={preview ? 'max-h-[92dvh] max-w-4xl overflow-y-auto' : 'max-w-lg'}>
        <DialogHeader>
          <DialogTitle>{preview ? `Preview · ${preview.filename}` : 'Import contacts'}</DialogTitle>
          <DialogDescription>
            {preview
              ? 'Check names and numbers. Fix a name inline, skip rows you do not want, or pick a country for numbers that could not be read.'
              : 'Export contacts from your phone (.vcf) or use a spreadsheet (.csv / .xlsx). Nothing is saved until you confirm the preview.'}
          </DialogDescription>
        </DialogHeader>

        {!preview ? (
          <div className="space-y-4">
            {canPickFromPhone && (
              <>
                <Button variant="gold" className="w-full" onClick={onPickFromPhone} disabled={picking || uploading}>
                  <Contact /> {picking ? 'Opening contacts…' : 'Pick from phone contacts'}
                </Button>
                <p className="text-center text-xs uppercase tracking-wide text-muted-foreground">or upload a file</p>
              </>
            )}
            <ImportFilePicker file={file} onFile={onFile} />
            {fileError && <p className="text-sm text-destructive">{fileError}</p>}
            <div className="space-y-2">
              <Label htmlFor="import-region">Numbers without a country code are from:</Label>
              <RegionSelect id="import-region" value={region} onValueChange={setRegionChoice} />
            </div>
            <DialogFooter>
              <Button variant="outline" onClick={() => setOpen(false)}>
                Cancel
              </Button>
              <Button onClick={onUpload} disabled={!file || uploading}>
                {uploading ? 'Reading file…' : 'Upload and preview'}
              </Button>
            </DialogFooter>
          </div>
        ) : (
          <div className="min-w-0 space-y-4">
            <div className="grid grid-cols-2 gap-2 sm:grid-cols-5">
              <SummaryStat label="Rows" value={preview.summary.total} />
              <SummaryStat label="Valid" value={preview.summary.valid} className="text-leaf" />
              <SummaryStat label="Invalid" value={preview.summary.invalid} className="text-destructive" />
              <SummaryStat label="Duplicates" value={preview.summary.duplicates} className="text-marigold-700" />
              <SummaryStat label="Already saved" value={preview.summary.existing} className="text-gold-700" />
            </div>
            <ImportPreviewTable rows={preview.rows} edits={edits} onEdit={onEdit} />
            <div className="space-y-2">
              <Label htmlFor="import-tags">Tag all imported contacts (optional)</Label>
              <TagNamesInput id="import-tags" value={tagNames} onChange={setTagNames} />
            </div>
            <DialogFooter className="items-center">
              <Button variant="ghost" className="sm:mr-auto" onClick={() => setPreview(null)} disabled={committing}>
                <ArrowLeft /> Choose another file
              </Button>
              <Button onClick={onCommit} disabled={committing || toSave === 0}>
                {committing ? 'Saving…' : `Save ${toSave} contact${toSave === 1 ? '' : 's'}`}
              </Button>
            </DialogFooter>
          </div>
        )}
      </DialogContent>
    </Dialog>
  )
}

import { useState } from 'react'
import { useBulkTagContactsMutation } from '@/api/contacts'
import { useCreateTagMutation, useListTagsQuery } from '@/api/tags'
import type { Tag } from '@/api/types'
import { TagChip } from '@/components/TagChip'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { useAppDispatch } from '@/store'
import { pushToast, errorToast } from '@/store/uiSlice'

const PALETTE = ['#7A1F2B', '#C9A227', '#F4A300', '#2F6B3A', '#8E2633', '#9A7A17', '#B87900', '#214C29']

/** Add or remove one tag on many contacts. In "add" mode a new tag can be created inline. */
export function BulkTagDialog({
  mode,
  contactIds,
  open,
  onOpenChange,
}: {
  mode: 'add' | 'remove'
  contactIds: string[]
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const dispatch = useAppDispatch()
  const { data: tags = [], isLoading } = useListTagsQuery()
  const [bulkTag, { isLoading: applying }] = useBulkTagContactsMutation()
  const [createTag, { isLoading: creating }] = useCreateTagMutation()
  const [newName, setNewName] = useState('')
  const busy = applying || creating
  const n = contactIds.length

  const apply = async (tag: Tag) => {
    try {
      const res = await bulkTag({ contact_ids: contactIds, tag_id: tag.id, action: mode }).unwrap()
      dispatch(
        pushToast({
          title: mode === 'add' ? `Tagged “${tag.name}”` : `Removed “${tag.name}”`,
          description: `${res.affected} contact${res.affected === 1 ? '' : 's'} changed.`,
          variant: 'success',
        }),
      )
      setNewName('')
      onOpenChange(false)
    } catch (e) {
      dispatch(errorToast('Could not update tags', e))
    }
  }

  const createAndApply = async () => {
    const name = newName.trim()
    if (!name) return
    const existing = tags.find((t) => t.name.toLowerCase() === name.toLowerCase())
    if (existing) return apply(existing)
    try {
      const tag = await createTag({ name, colour: PALETTE[tags.length % PALETTE.length] }).unwrap()
      await apply(tag)
    } catch (e) {
      dispatch(errorToast('Could not create tag', e))
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{mode === 'add' ? 'Add a tag' : 'Remove a tag'}</DialogTitle>
          <DialogDescription>
            {mode === 'add' ? 'Pick a tag for' : 'Pick the tag to remove from'} {n} selected contact{n === 1 ? '' : 's'}.
          </DialogDescription>
        </DialogHeader>
        {isLoading ? (
          <p className="text-sm text-muted-foreground">Loading tags…</p>
        ) : tags.length ? (
          <div className="flex flex-wrap gap-2">
            {tags.map((t) => (
              <button
                key={t.id}
                type="button"
                disabled={busy}
                onClick={() => apply(t)}
                className="rounded-full focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:opacity-50"
              >
                <TagChip tag={t} className="cursor-pointer px-3 py-1 text-sm hover:brightness-95" />
              </button>
            ))}
          </div>
        ) : (
          <p className="text-sm text-muted-foreground">No tags yet.</p>
        )}
        {mode === 'add' && (
          <form
            className="space-y-2"
            onSubmit={(e) => {
              e.preventDefault()
              void createAndApply()
            }}
          >
            <Label htmlFor="new-tag">Or create a new tag</Label>
            <div className="flex gap-2">
              <Input id="new-tag" value={newName} onChange={(e) => setNewName(e.target.value)} placeholder="e.g. Friends" />
              <Button type="submit" disabled={busy || !newName.trim()}>
                {creating ? 'Creating…' : 'Create & add'}
              </Button>
            </div>
          </form>
        )}
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            Close
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

import { useState } from 'react'
import { AnimatePresence, motion, useReducedMotion } from 'framer-motion'
import { Tag as TagIcon, TagsIcon, Trash2, X } from 'lucide-react'
import { useDeleteContactsMutation } from '@/api/contacts'
import { ConfirmDialog } from '@/components/ConfirmDialog'
import { Button } from '@/components/ui/button'
import { useAppDispatch } from '@/store'
import { clearSelection, deselectContacts } from '@/store/selectionSlice'
import { pushToast, errorToast } from '@/store/uiSlice'
import { BulkTagDialog } from './BulkTagDialog'

/** Floating bar shown while contacts are selected: add/remove tag, delete, clear. */
export function BulkActionBar({ selectedIds }: { selectedIds: string[] }) {
  const dispatch = useAppDispatch()
  const reduce = useReducedMotion()
  const [tagMode, setTagMode] = useState<'add' | 'remove' | null>(null)
  const [confirmDelete, setConfirmDelete] = useState(false)
  const [deleteContacts, { isLoading: deleting }] = useDeleteContactsMutation()
  const n = selectedIds.length

  const onDelete = async () => {
    try {
      const ids = [...selectedIds]
      const res = await deleteContacts(ids).unwrap()
      dispatch(deselectContacts(ids))
      dispatch(
        pushToast({
          title: `Deleted ${res.deleted} contact${res.deleted === 1 ? '' : 's'}`,
          description: res.failed ? `${res.failed} could not be deleted.` : undefined,
          variant: res.failed ? 'default' : 'success',
        }),
      )
      setConfirmDelete(false)
    } catch (e) {
      dispatch(errorToast('Could not delete contacts', e))
    }
  }

  return (
    <>
      <AnimatePresence>
        {n > 0 && (
          <motion.div
            initial={reduce ? false : { opacity: 0, y: 12 }}
            animate={{ opacity: 1, y: 0 }}
            exit={reduce ? { opacity: 0 } : { opacity: 0, y: 12 }}
            className="sticky top-[4.25rem] z-20 mb-3 flex flex-wrap items-center gap-2 rounded-lg border border-gold/50 bg-maroon px-4 py-2.5 text-ivory shadow-card"
            role="toolbar"
            aria-label="Bulk actions"
          >
            <span className="mr-auto text-sm font-medium">
              <span className="font-display text-lg text-gold-300">{n}</span> selected
            </span>
            <Button size="sm" variant="gold" onClick={() => setTagMode('add')}>
              <TagIcon /> Add tag
            </Button>
            <Button size="sm" variant="secondary" onClick={() => setTagMode('remove')}>
              <TagsIcon /> Remove tag
            </Button>
            <Button size="sm" variant="destructive" onClick={() => setConfirmDelete(true)}>
              <Trash2 /> Delete
            </Button>
            <Button size="sm" variant="ghost" className="text-ivory hover:bg-ivory/10 hover:text-ivory" onClick={() => dispatch(clearSelection())}>
              <X /> Clear
            </Button>
          </motion.div>
        )}
      </AnimatePresence>
      {tagMode && (
        <BulkTagDialog mode={tagMode} contactIds={selectedIds} open={!!tagMode} onOpenChange={(o) => !o && setTagMode(null)} />
      )}
      <ConfirmDialog
        open={confirmDelete}
        onOpenChange={setConfirmDelete}
        title={`Delete ${n} contact${n === 1 ? '' : 's'}?`}
        description="They are removed from your contacts, along with any draft invitations. This cannot be undone."
        confirmLabel="Delete"
        destructive
        busy={deleting}
        onConfirm={onDelete}
      />
    </>
  )
}

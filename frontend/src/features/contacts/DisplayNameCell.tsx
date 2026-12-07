import { useState } from 'react'
import { Pencil } from 'lucide-react'
import { useUpdateContactMutation } from '@/api/contacts'
import type { Contact } from '@/api/types'
import { Input } from '@/components/ui/input'
import { useAppDispatch } from '@/store'
import { errorToast } from '@/store/uiSlice'

/** Click to edit the contact's default display name; Enter/blur saves, Escape cancels. */
export function DisplayNameCell({ contact }: { contact: Contact }) {
  const dispatch = useAppDispatch()
  const [editing, setEditing] = useState(false)
  const [value, setValue] = useState('')
  const [update, { isLoading }] = useUpdateContactMutation()
  const current = contact.default_display_name ?? ''

  const save = async () => {
    setEditing(false)
    const next = value.trim()
    if (next === current) return
    try {
      await update({ id: contact.id, default_display_name: next }).unwrap()
    } catch (e) {
      dispatch(errorToast('Could not save display name', e))
    }
  }

  if (editing) {
    return (
      <Input
        autoFocus
        className="h-8 min-w-[8rem]"
        value={value}
        onChange={(e) => setValue(e.target.value)}
        onBlur={save}
        onKeyDown={(e) => {
          if (e.key === 'Enter') e.currentTarget.blur()
          if (e.key === 'Escape') setEditing(false)
        }}
        aria-label={`Display name for ${contact.full_name}`}
      />
    )
  }

  return (
    <button
      type="button"
      disabled={isLoading}
      onClick={() => {
        setValue(current)
        setEditing(true)
      }}
      className="group flex items-center gap-1.5 rounded px-1 py-0.5 text-left hover:bg-gold-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
      aria-label={`Edit display name for ${contact.full_name}`}
    >
      {current ? <span>{current}</span> : <span className="text-muted-foreground" title="Not set: the full name is used">{contact.full_name}</span>}
      <Pencil className="h-3 w-3 text-gold-700 opacity-0 transition-opacity group-hover:opacity-100" />
    </button>
  )
}

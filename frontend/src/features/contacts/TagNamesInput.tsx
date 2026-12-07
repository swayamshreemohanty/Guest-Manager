import { useState, type KeyboardEvent } from 'react'
import { X } from 'lucide-react'
import { useListTagsQuery } from '@/api/tags'
import { TagChip } from '@/components/TagChip'
import { Input } from '@/components/ui/input'

/** Comma/Enter separated tag names shown as removable chips. Suggests existing tags. */
export function TagNamesInput({ value, onChange, id }: { value: string[]; onChange: (names: string[]) => void; id?: string }) {
  const [draft, setDraft] = useState('')
  const { data: tags = [] } = useListTagsQuery()

  const add = (raw: string) => {
    const names = raw
      .split(',')
      .map((n) => n.trim())
      .filter(Boolean)
    const next = [...value]
    for (const n of names) if (!next.some((v) => v.toLowerCase() === n.toLowerCase())) next.push(n)
    onChange(next)
    setDraft('')
  }

  const onKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === 'Enter' || e.key === ',') {
      e.preventDefault()
      if (draft.trim()) add(draft)
    } else if (e.key === 'Backspace' && !draft && value.length) {
      onChange(value.slice(0, -1))
    }
  }

  const colourOf = (name: string) => tags.find((t) => t.name.toLowerCase() === name.toLowerCase())?.colour ?? ''

  return (
    <div className="space-y-2">
      <Input
        id={id}
        list={`${id ?? 'tag-names'}-options`}
        value={draft}
        placeholder="e.g. Family — Groom side, Office"
        onChange={(e) => (e.target.value.includes(',') ? add(e.target.value) : setDraft(e.target.value))}
        onKeyDown={onKeyDown}
        onBlur={() => draft.trim() && add(draft)}
      />
      <datalist id={`${id ?? 'tag-names'}-options`}>
        {tags.map((t) => (
          <option key={t.id} value={t.name} />
        ))}
      </datalist>
      {value.length > 0 && (
        <div className="flex flex-wrap gap-1.5">
          {value.map((name) => (
            <TagChip key={name} tag={{ name, colour: colourOf(name) }}>
              <button
                type="button"
                className="ml-0.5 rounded-full text-maroon/60 hover:text-maroon"
                onClick={() => onChange(value.filter((v) => v !== name))}
                aria-label={`Remove ${name}`}
              >
                <X className="h-3 w-3" />
              </button>
            </TagChip>
          ))}
        </div>
      )}
    </div>
  )
}

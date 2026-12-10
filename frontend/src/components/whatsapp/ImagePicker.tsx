import { mediaFileUrl } from '@/api/media'
import type { MediaAsset } from '@/api/types'
import { cn } from '@/lib/utils'

/**
 * Single-select image grid shared by invites and reminders. Clicking the selected image (or "None")
 * clears the selection; the parent owns the state.
 */
export function ImagePicker({ images, value, onChange }: { images: MediaAsset[]; value: string | null; onChange: (id: string | null) => void }) {
  const tile = (selected: boolean) => cn('h-16 w-16 overflow-hidden rounded-md border', selected ? 'border-maroon ring-2 ring-maroon' : 'border-gold/60')
  return (
    <div className="flex flex-wrap gap-2" role="group" aria-label="Image">
      <button type="button" aria-pressed={!value} onClick={() => onChange(null)} className={cn(tile(!value), 'flex items-center justify-center text-xs')}>
        None
      </button>
      {images.map((m) => (
        <button
          key={m.id}
          type="button"
          title={m.name}
          aria-pressed={value === m.id}
          onClick={() => onChange(value === m.id ? null : m.id)}
          className={tile(value === m.id)}
        >
          <img src={mediaFileUrl(m.id)} alt={m.name} className="h-full w-full object-cover" />
        </button>
      ))}
    </div>
  )
}

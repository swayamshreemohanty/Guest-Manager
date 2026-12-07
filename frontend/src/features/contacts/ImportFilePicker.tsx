import { useRef, useState, type DragEvent } from 'react'
import { FileSpreadsheet, UploadCloud } from 'lucide-react'
import { cn } from '@/lib/utils'
import { ACCEPTED_IMPORT_EXTENSIONS } from './importFile'

/** Drag-and-drop zone that also opens the file picker on click / Enter. */
export function ImportFilePicker({ file, onFile }: { file: File | null; onFile: (file: File) => void }) {
  const inputRef = useRef<HTMLInputElement>(null)
  const [dragging, setDragging] = useState(false)

  const onDrop = (e: DragEvent<HTMLDivElement>) => {
    e.preventDefault()
    setDragging(false)
    const f = e.dataTransfer.files?.[0]
    if (f) onFile(f)
  }

  return (
    <div
      role="button"
      tabIndex={0}
      onClick={() => inputRef.current?.click()}
      onKeyDown={(e) => (e.key === 'Enter' || e.key === ' ') && inputRef.current?.click()}
      onDragOver={(e) => {
        e.preventDefault()
        setDragging(true)
      }}
      onDragLeave={() => setDragging(false)}
      onDrop={onDrop}
      className={cn(
        'flex cursor-pointer flex-col items-center justify-center gap-2 rounded-lg border-2 border-dashed px-6 py-10 text-center transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
        dragging ? 'border-marigold bg-marigold-100/50' : 'border-gold/60 bg-gold-50/40 hover:bg-gold-50',
      )}
    >
      {file ? <FileSpreadsheet className="h-10 w-10 text-gold-700" /> : <UploadCloud className="h-10 w-10 text-gold-700" />}
      {file ? (
        <>
          <p className="font-medium text-maroon-900">{file.name}</p>
          <p className="text-xs text-muted-foreground">{(file.size / 1024).toFixed(0)} KB · click to choose another file</p>
        </>
      ) : (
        <>
          <p className="font-medium text-maroon-900">Drop your contacts file here, or click to choose</p>
          <p className="text-xs text-muted-foreground">.vcf (phone export), .csv or .xlsx · up to 10 MB</p>
        </>
      )}
      <input
        ref={inputRef}
        type="file"
        accept={ACCEPTED_IMPORT_EXTENSIONS.join(',')}
        className="hidden"
        onChange={(e) => {
          const f = e.target.files?.[0]
          if (f) onFile(f)
          e.target.value = ''
        }}
      />
    </div>
  )
}

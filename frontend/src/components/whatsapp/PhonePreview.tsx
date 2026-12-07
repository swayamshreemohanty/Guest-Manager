import { CheckCheck, ImageIcon } from 'lucide-react'
import { formatWhatsApp } from './whatsappFormat'

/** A phone frame showing the message as a WhatsApp chat bubble. */
export function PhonePreview({
  text,
  imageUrl,
  showImageSlot,
  recipient,
  loading,
}: {
  text: string
  imageUrl?: string | null
  showImageSlot?: boolean
  recipient?: string
  loading?: boolean
}) {
  return (
    <div className="mx-auto w-full max-w-[320px] rounded-[2.2rem] border-[10px] border-maroon-900 bg-maroon-900 shadow-xl" aria-label="Message preview">
      <div className="overflow-hidden rounded-[1.6rem] bg-[#efeae2]">
        <div className="flex items-center gap-2 bg-[#075e54] px-4 py-3 text-white">
          <span className="flex h-8 w-8 items-center justify-center rounded-full bg-white/20 text-sm font-semibold">
            {(recipient || 'G').slice(0, 1).toUpperCase()}
          </span>
          <div className="min-w-0">
            <p className="truncate text-sm font-semibold">{recipient || 'Guest'}</p>
            <p className="text-[11px] text-white/70">{loading ? 'typing…' : 'online'}</p>
          </div>
        </div>
        <div className="max-h-[480px] min-h-[360px] overflow-y-auto p-3">
          <div className="ml-auto max-w-[92%] rounded-lg rounded-tr-none bg-[#d9fdd3] p-1.5 text-[13px] leading-snug text-[#111b21] shadow-sm">
            {imageUrl ? (
              <img src={imageUrl} alt="" className="mb-1 max-h-56 w-full rounded-md object-cover" />
            ) : showImageSlot ? (
              <div className="mb-1 flex h-32 items-center justify-center rounded-md bg-black/10 text-xs text-black/50">
                <ImageIcon className="mr-1 h-4 w-4" /> Invitation image
              </div>
            ) : null}
            <p className="whitespace-pre-wrap break-words px-1">{formatWhatsApp(text)}</p>
            <p className="mt-0.5 flex items-center justify-end gap-1 px-1 text-[10px] text-black/45">
              10:00 <CheckCheck className="h-3.5 w-3.5 text-[#53bdeb]" />
            </p>
          </div>
        </div>
      </div>
    </div>
  )
}

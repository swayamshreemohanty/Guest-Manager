import type { ReactNode } from 'react'

const TOKEN = /(\*[^*\n]+\*|_[^_\n]+_|~[^~\n]+~|https?:\/\/[^\s]+)/g

/** Renders WhatsApp's *bold*, _italic_, ~strike~ and links as React nodes (no HTML injection). */
export function formatWhatsApp(text: string): ReactNode[] {
  const out: ReactNode[] = []
  let last = 0
  let key = 0
  for (const m of text.matchAll(TOKEN)) {
    const tok = m[0]
    const at = m.index ?? 0
    if (at > last) out.push(text.slice(last, at))
    const inner = tok.slice(1, -1)
    if (tok.startsWith('http')) {
      out.push(
        <a key={key++} href={tok} target="_blank" rel="noreferrer" className="break-all text-[#027eb5] underline">
          {tok}
        </a>,
      )
    } else if (tok[0] === '*') out.push(<strong key={key++}>{inner}</strong>)
    else if (tok[0] === '_') out.push(<em key={key++}>{inner}</em>)
    else out.push(<s key={key++}>{inner}</s>)
    last = at + tok.length
  }
  if (last < text.length) out.push(text.slice(last))
  return out
}

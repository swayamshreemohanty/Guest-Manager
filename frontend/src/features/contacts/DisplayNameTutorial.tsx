import { useState } from 'react'
import { CheckSquare, Pencil, Send } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'

const SEEN_KEY = 'gm_display_name_tutorial_seen'

export function hasSeenDisplayNameTutorial(): boolean {
  try {
    return localStorage.getItem(SEEN_KEY) === '1'
  } catch {
    return false
  }
}

function markSeen() {
  try {
    localStorage.setItem(SEEN_KEY, '1')
  } catch {
    // private mode: the tutorial simply shows again next time
  }
}

const STEPS = [
  {
    icon: Pencil,
    title: 'Change it once on the Contacts page',
    body: 'Click the Display name cell of any row, type how you call that person, and press Enter (grey means it still uses the full name). It is remembered for every event.',
  },
  {
    icon: CheckSquare,
    title: 'Adjust it per event on the guest list',
    body: 'When you tick guests for an event, each row has its own name box. It starts from the name saved here (the full name until you change it).',
  },
  {
    icon: Send,
    title: 'It fills {{display_name}} in the message',
    body: 'The invite and reminder say “Namaskar {{display_name}}”. Whatever is in that box when you send is what the guest sees.',
  },
]

/** Explains display names, with a live preview. Shown after an import and from the Contacts page help button. */
export function DisplayNameTutorial({ open, onOpenChange }: { open: boolean; onOpenChange: (open: boolean) => void }) {
  const [name, setName] = useState('Sahil Kumar Mohanty')
  const shown = name.trim() || 'Sahil Kumar Mohanty'

  const close = () => {
    markSeen()
    onOpenChange(false)
  }

  return (
    <Dialog open={open} onOpenChange={(o) => (o ? onOpenChange(true) : close())}>
      <DialogContent className="max-h-[92dvh] max-w-lg overflow-y-auto">
        <DialogHeader>
          <DialogTitle>Display names: how you greet each guest</DialogTitle>
          <DialogDescription>
            Every contact starts with their phone-book name as the display name, like “Sahil Kumar Mohanty”. Change it to the short, friendly name you
            use for them, which is what appears in the WhatsApp message: “Sahil Bhaiya”, “Mausi”, “Uncle”.
          </DialogDescription>
        </DialogHeader>

        <div className="space-y-2 rounded-lg border border-gold/40 bg-gold-50/40 p-3">
          <Label htmlFor="tutorial-display-name">Try it: type a display name</Label>
          <Input id="tutorial-display-name" value={name} onChange={(e) => setName(e.target.value)} maxLength={40} autoComplete="off" />
          <div className="rounded-md bg-white p-3 text-sm shadow-sm" aria-live="polite">
            <p className="text-xs uppercase tracking-wide text-muted-foreground">The guest receives</p>
            <p className="mt-1">
              Namaskar <span className="rounded bg-marigold-100 px-1 font-medium text-maroon-900">{shown}</span> 🙏
            </p>
          </div>
        </div>

        <ol className="space-y-3">
          {STEPS.map((s, i) => (
            <li key={s.title} className="flex gap-3">
              <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-maroon text-ivory">
                <s.icon className="h-4 w-4" aria-hidden="true" />
              </span>
              <div>
                <p className="font-medium text-maroon-900">
                  {i + 1}. {s.title}
                </p>
                <p className="text-sm text-muted-foreground">{s.body}</p>
              </div>
            </li>
          ))}
        </ol>

        <DialogFooter>
          <Button onClick={close}>Got it</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

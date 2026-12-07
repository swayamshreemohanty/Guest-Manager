import { useEffect, useRef, useState } from 'react'
import { QRCodeSVG } from 'qrcode.react'
import { Loader2, RefreshCw, Smartphone } from 'lucide-react'
import type { PairEvent, WhatsAppDevice } from '@/api/types'
import { pairStreamUrl, useCreateDeviceMutation, useUnlinkDeviceMutation, whatsappApi } from '@/api/whatsapp'
import { celebrate } from '@/animations/celebrate'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { useAppDispatch } from '@/store'
import { pushToast, errorToast } from '@/store/uiSlice'

type Phase = 'label' | 'waiting' | 'code' | 'timeout' | 'error'

/**
 * Links a WhatsApp number: creates a pending device (or re-links `relink`),
 * then shows QR codes streamed over Server-Sent Events until the phone scans one.
 */
export function LinkDeviceDialog({
  open,
  onOpenChange,
  relink,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  relink?: WhatsAppDevice | null
}) {
  const dispatch = useAppDispatch()
  const [createDevice, { isLoading: creating }] = useCreateDeviceMutation()
  const [unlinkDevice] = useUnlinkDeviceMutation()
  const [label, setLabel] = useState('My WhatsApp')
  const [phase, setPhase] = useState<Phase>('label')
  const [code, setCode] = useState('')
  const [error, setError] = useState('')
  const [deviceId, setDeviceId] = useState<string | null>(null)
  const sourceRef = useRef<EventSource | null>(null)
  const linkedRef = useRef(false)
  const createdRef = useRef(false)

  const stop = () => {
    sourceRef.current?.close()
    sourceRef.current = null
  }

  const listen = (id: string) => {
    stop()
    setPhase('waiting')
    setCode('')
    setError('')
    const es = new EventSource(pairStreamUrl(id), { withCredentials: true })
    sourceRef.current = es
    const parse = (e: MessageEvent): PairEvent => JSON.parse(e.data as string) as PairEvent
    es.addEventListener('code', (e) => {
      setCode(parse(e as MessageEvent).code ?? '')
      setPhase('code')
    })
    es.addEventListener('success', () => {
      linkedRef.current = true
      stop()
      dispatch(whatsappApi.util.invalidateTags([{ type: 'Devices', id: 'LIST' }]))
      dispatch(pushToast({ title: 'WhatsApp linked', description: 'You can now send invites from this number.', variant: 'success' }))
      celebrate()
      onOpenChange(false)
    })
    es.addEventListener('timeout', () => {
      stop()
      setPhase('timeout')
    })
    es.addEventListener('error', (e) => {
      // Either a pairing error sent by the server or a broken connection.
      const data = (e as MessageEvent).data as string | undefined
      stop()
      setError(data ? (JSON.parse(data) as PairEvent).error ?? 'Linking failed' : 'Could not start linking. Is the server running in whatsmeow mode?')
      setPhase('error')
    })
  }

  useEffect(() => {
    if (!open) return
    linkedRef.current = false
    createdRef.current = false
    if (relink) {
      setDeviceId(relink.id)
      listen(relink.id)
    } else {
      setDeviceId(null)
      setPhase('label')
    }
    return stop
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, relink?.id])

  const start = async () => {
    try {
      const d = await createDevice({ label }).unwrap()
      createdRef.current = true
      setDeviceId(d.id)
      listen(d.id)
    } catch (e) {
      dispatch(errorToast('Could not start linking', e))
    }
  }

  const close = (next: boolean) => {
    if (!next) {
      stop()
      // Abandoned a brand-new link: remove the empty pending row.
      if (createdRef.current && !linkedRef.current && deviceId) void unlinkDevice(deviceId)
    }
    onOpenChange(next)
  }

  return (
    <Dialog open={open} onOpenChange={close}>
      <DialogContent className="max-w-md">
        <DialogHeader>
          <DialogTitle>{relink ? `Link “${relink.label}” again` : 'Link your WhatsApp'}</DialogTitle>
          <DialogDescription>
            On your phone open WhatsApp → <strong>Settings → Linked devices → Link a device</strong> and scan the code.
          </DialogDescription>
        </DialogHeader>

        {phase === 'label' && (
          <div className="space-y-2">
            <Label htmlFor="device-label">Name this number</Label>
            <Input id="device-label" value={label} maxLength={60} onChange={(e) => setLabel(e.target.value)} placeholder="e.g. Mum's phone" />
            <p className="text-xs text-muted-foreground">Only you see this name. Messages go out from your own WhatsApp number.</p>
          </div>
        )}

        {(phase === 'waiting' || phase === 'code') && (
          <div className="flex flex-col items-center gap-3 py-2">
            <div className="flex h-64 w-64 items-center justify-center rounded-lg border border-gold/60 bg-white p-3">
              {phase === 'code' && code ? (
                <QRCodeSVG value={code} size={232} level="L" aria-label="WhatsApp link QR code" />
              ) : (
                <Loader2 className="h-8 w-8 animate-spin text-gold-700" aria-label="Waiting for QR code" />
              )}
            </div>
            <p className="flex items-center gap-2 text-sm text-muted-foreground">
              <Smartphone className="h-4 w-4" /> The code refreshes automatically. Keep this window open.
            </p>
          </div>
        )}

        {(phase === 'timeout' || phase === 'error') && (
          <div className="space-y-3 rounded-md border border-gold/50 bg-ivory-200/50 p-4 text-sm">
            <p className={phase === 'error' ? 'text-destructive' : 'text-maroon-900'}>
              {phase === 'timeout' ? 'The QR code expired before it was scanned.' : error}
            </p>
            {deviceId && (
              <Button size="sm" variant="outline" onClick={() => listen(deviceId)}>
                <RefreshCw /> Show a new code
              </Button>
            )}
          </div>
        )}

        <DialogFooter>
          <Button variant="ghost" onClick={() => close(false)}>
            Cancel
          </Button>
          {phase === 'label' && (
            <Button onClick={start} disabled={creating || !label.trim()}>
              {creating ? 'Starting…' : 'Show QR code'}
            </Button>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

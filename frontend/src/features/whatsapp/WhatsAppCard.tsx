import { ErrorNote } from '@/components/StateNote'
import { useState } from 'react'
import { CirclePause, CirclePlay, Link2, OctagonX, Plus, Smartphone, Star, Unlink } from 'lucide-react'
import type { DeviceStatus, WhatsAppDevice } from '@/api/types'
import {
  useListDevicesQuery,
  useSetDevicePausedMutation,
  useSetKillSwitchMutation,
  useUnlinkDeviceMutation,
  useUpdateDeviceMutation,
} from '@/api/whatsapp'
import { ConfirmDialog } from '@/components/ConfirmDialog'
import { Badge, type BadgeProps } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { useAppDispatch, useAppSelector } from '@/store'
import { pushToast, errorToast } from '@/store/uiSlice'
import { LinkDeviceDialog } from './LinkDeviceDialog'

const STATUS: Record<DeviceStatus, { label: string; variant: BadgeProps['variant'] }> = {
  pending: { label: 'Not linked', variant: 'muted' },
  linked: { label: 'Linked', variant: 'leaf' },
  paused: { label: 'Paused', variant: 'marigold' },
  logged_out: { label: 'Logged out', variant: 'outline' },
}

export function KillSwitch({ paused }: { paused: boolean }) {
  const dispatch = useAppDispatch()
  const isAdmin = useAppSelector((s) => s.auth.user?.role === 'admin')
  const [setKill, { isLoading }] = useSetKillSwitchMutation()
  const [confirm, setConfirm] = useState(false)
  const toggle = async (next: boolean) => {
    try {
      await setKill(next).unwrap()
      dispatch(pushToast({ title: next ? 'All sending paused' : 'Sending resumed', variant: next ? 'default' : 'success' }))
    } catch (e) {
      dispatch(errorToast('Could not change the kill switch', e))
    }
    setConfirm(false)
  }
  return (
    <div
      className={`flex flex-wrap items-center gap-3 rounded-md border p-3 text-sm ${paused ? 'border-destructive/50 bg-destructive/5' : 'border-gold/50 bg-ivory-200/40'}`}
      role="status"
    >
      <OctagonX className={`h-5 w-5 ${paused ? 'text-destructive' : 'text-gold-700'}`} />
      <p className="mr-auto">
        {paused ? (
          <>
            <strong className="text-destructive">All sending is paused.</strong> Queued messages wait until an admin resumes.
          </>
        ) : (
          <>Kill switch: pauses every queued message for all users immediately.</>
        )}
      </p>
      {isAdmin &&
        (paused ? (
          <Button size="sm" onClick={() => toggle(false)} disabled={isLoading}>
            <CirclePlay /> Resume sending
          </Button>
        ) : (
          <Button size="sm" variant="destructive" onClick={() => setConfirm(true)} disabled={isLoading}>
            <CirclePause /> Pause all sending
          </Button>
        ))}
      <ConfirmDialog
        open={confirm}
        onOpenChange={setConfirm}
        title="Pause all sending?"
        description="Every queued invite and reminder, for every user, stops before its next message. Nothing is lost; resume to continue."
        confirmLabel="Pause all sending"
        destructive
        busy={isLoading}
        onConfirm={() => toggle(true)}
      />
    </div>
  )
}

function DeviceRow({ d, onRelink }: { d: WhatsAppDevice; onRelink: (d: WhatsAppDevice) => void }) {
  const dispatch = useAppDispatch()
  const [setPaused, { isLoading: pausing }] = useSetDevicePausedMutation()
  const [update, { isLoading: updating }] = useUpdateDeviceMutation()
  const [unlink, { isLoading: unlinking }] = useUnlinkDeviceMutation()
  const [confirm, setConfirm] = useState(false)
  const run = async (p: Promise<unknown>, ok: string) => {
    try {
      await p
      dispatch(pushToast({ title: ok, variant: 'success' }))
    } catch (e) {
      dispatch(errorToast('Something went wrong', e))
    }
  }
  const s = STATUS[d.status]
  const usable = d.status === 'linked' || d.status === 'paused'
  return (
    <li className="flex flex-wrap items-center gap-3 py-3">
      <span className="relative flex h-10 w-10 items-center justify-center rounded-full bg-gold-50 ring-1 ring-gold/50">
        <Smartphone className="h-5 w-5 text-maroon" />
        {usable && (
          <span
            className={`absolute -right-0.5 -top-0.5 h-3 w-3 rounded-full ring-2 ring-white ${d.connected ? 'bg-leaf' : 'bg-muted-foreground/50'}`}
            title={d.connected ? 'Connected' : 'Not connected right now'}
          />
        )}
      </span>
      <div className="mr-auto min-w-0">
        <p className="flex flex-wrap items-center gap-2 font-medium text-maroon-900">
          {d.label}
          <Badge variant={s.variant}>{s.label}</Badge>
          {d.is_default && (
            <Badge variant="gold">
              <Star className="mr-1 h-3 w-3" /> Default
            </Badge>
          )}
        </p>
        <p className="text-xs text-muted-foreground">
          {d.phone ?? 'No number yet'}
          {usable && (d.connected ? ' · connected' : ' · connecting…')}
        </p>
      </div>
      <div className="flex flex-wrap gap-2">
        {usable && !d.is_default && (
          <Button size="sm" variant="ghost" disabled={updating} onClick={() => run(update({ id: d.id, is_default: true }).unwrap(), 'Default sender changed')}>
            <Star /> Make default
          </Button>
        )}
        {d.status === 'linked' && (
          <Button size="sm" variant="outline" disabled={pausing} onClick={() => run(setPaused({ id: d.id, paused: true }).unwrap(), 'Number paused')}>
            <CirclePause /> Pause
          </Button>
        )}
        {d.status === 'paused' && (
          <Button size="sm" variant="outline" disabled={pausing} onClick={() => run(setPaused({ id: d.id, paused: false }).unwrap(), 'Number resumed')}>
            <CirclePlay /> Resume
          </Button>
        )}
        {(d.status === 'pending' || d.status === 'logged_out' || (usable && !d.connected)) && (
          <Button size="sm" variant="outline" onClick={() => onRelink(d)}>
            <Link2 /> Link again
          </Button>
        )}
        <Button size="sm" variant="ghost" className="text-destructive" onClick={() => setConfirm(true)}>
          <Unlink /> Unlink
        </Button>
      </div>
      <ConfirmDialog
        open={confirm}
        onOpenChange={setConfirm}
        title={`Unlink “${d.label}”?`}
        description="This logs the app out of your WhatsApp (it disappears from Linked devices on your phone). Queued messages from this number will fail."
        confirmLabel="Unlink"
        destructive
        busy={unlinking}
        onConfirm={() => {
          void run(unlink(d.id).unwrap(), 'Number unlinked')
          setConfirm(false)
        }}
      />
    </li>
  )
}

export function WhatsAppCard() {
  // Poll so "connecting…" turns into "connected" without a reload.
  const { data, isLoading, error } = useListDevicesQuery(undefined, { pollingInterval: 10_000 })
  const [linkOpen, setLinkOpen] = useState(false)
  const [relink, setRelink] = useState<WhatsAppDevice | null>(null)
  const devices = data?.items ?? []

  return (
    <Card>
      <CardHeader>
        <div className="flex items-center justify-between gap-2">
          <div className="flex items-center gap-2">
            <Smartphone className="h-5 w-5 text-gold-700" />
            <CardTitle>Your WhatsApp numbers</CardTitle>
          </div>
          {data?.enabled && (
            <Button
              size="sm"
              onClick={() => {
                setRelink(null)
                setLinkOpen(true)
              }}
            >
              <Plus /> Link a number
            </Button>
          )}
        </div>
        <CardDescription>Invites go out from your own number. Link it once by scanning a QR code; it stays linked after restarts.</CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        {data && <KillSwitch paused={data.sending_paused} />}
        {isLoading ? (
          <p className="text-sm text-muted-foreground">Loading…</p>
        ) : error ? (
          <ErrorNote error={error} padded={false} />
        ) : !data?.enabled ? (
          <p className="rounded-md border border-gold/50 bg-ivory-200/50 p-3 text-sm">
            Automatic sending is off on this server (<code>WHATSAPP_MODE=link</code>). You can still use <strong>Open in WhatsApp</strong> for each guest.
          </p>
        ) : devices.length === 0 ? (
          <p className="text-sm text-muted-foreground">No number linked yet. Link one to send invites automatically.</p>
        ) : (
          <ul className="divide-y divide-gold/30">
            {devices.map((d) => (
              <DeviceRow
                key={d.id}
                d={d}
                onRelink={(dev) => {
                  setRelink(dev)
                  setLinkOpen(true)
                }}
              />
            ))}
          </ul>
        )}
      </CardContent>
      <LinkDeviceDialog open={linkOpen} onOpenChange={setLinkOpen} relink={relink} />
    </Card>
  )
}

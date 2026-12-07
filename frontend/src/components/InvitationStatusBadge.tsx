import type { InvitationStatus } from '@/api/types'
import { Badge, type BadgeProps } from '@/components/ui/badge'

const VARIANT: Record<InvitationStatus, BadgeProps['variant']> = {
  draft: 'muted',
  queued: 'marigold',
  sent: 'gold',
  delivered: 'leaf',
  read: 'leaf',
  failed: 'outline',
  skipped: 'muted',
}

export function InvitationStatusBadge({ status }: { status: InvitationStatus }) {
  return (
    <Badge variant={VARIANT[status]} className={status === 'failed' ? 'border-destructive/50 text-destructive' : 'capitalize'}>
      {status === 'failed' ? 'Failed' : status}
    </Badge>
  )
}

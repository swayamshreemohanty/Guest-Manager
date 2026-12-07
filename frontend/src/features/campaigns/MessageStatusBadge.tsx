import type { MessageStatus } from '@/api/types'
import { Badge, type BadgeProps } from '@/components/ui/badge'

const VARIANT: Record<MessageStatus, BadgeProps['variant']> = {
  queued: 'marigold',
  sent: 'gold',
  delivered: 'leaf',
  read: 'leaf',
  failed: 'outline',
  cancelled: 'muted',
}

export function MessageStatusBadge({ status }: { status: MessageStatus }) {
  return (
    <Badge variant={VARIANT[status]} className={status === 'failed' ? 'border-destructive/50 text-destructive' : 'capitalize'}>
      {status === 'read' ? 'Read ✓✓' : status}
    </Badge>
  )
}

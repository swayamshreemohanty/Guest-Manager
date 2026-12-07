import * as React from 'react'
import { cva, type VariantProps } from 'class-variance-authority'
import { cn } from '@/lib/utils'

export const badgeVariants = cva(
  'inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-semibold transition-colors',
  {
    variants: {
      variant: {
        default: 'border-transparent bg-maroon text-ivory',
        gold: 'border-transparent bg-gold-100 text-gold-700',
        marigold: 'border-transparent bg-marigold-100 text-marigold-700',
        leaf: 'border-transparent bg-leaf-100 text-leaf-700',
        muted: 'border-transparent bg-muted text-muted-foreground',
        outline: 'border-gold/60 text-maroon',
      },
    },
    defaultVariants: { variant: 'default' },
  },
)

export interface BadgeProps extends React.HTMLAttributes<HTMLSpanElement>, VariantProps<typeof badgeVariants> {}

export function Badge({ className, variant, ...props }: BadgeProps) {
  return <span className={cn(badgeVariants({ variant }), className)} {...props} />
}

import { COMMON_REGIONS, OTHER_REGIONS, flagEmoji, regionName } from '@/lib/regions'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { cn } from '@/lib/utils'

/** Country picker for parsing local phone numbers: common countries first, then the rest by name. */
export function RegionSelect({
  value,
  onValueChange,
  id,
  className,
  placeholder = 'Country',
  compact = false,
  disabled,
  'aria-label': ariaLabel,
}: {
  value: string | undefined
  onValueChange: (value: string) => void
  id?: string
  className?: string
  placeholder?: string
  /** Show only flag + code in the trigger (for table cells). */
  compact?: boolean
  disabled?: boolean
  'aria-label'?: string
}) {
  return (
    <Select value={value ?? ''} onValueChange={onValueChange} disabled={disabled}>
      <SelectTrigger id={id} className={cn(compact && 'h-8 w-24 px-2 text-xs', className)} aria-label={ariaLabel}>
        {compact && value ? (
          <span>
            {flagEmoji(value)} {value}
          </span>
        ) : (
          <SelectValue placeholder={placeholder} />
        )}
      </SelectTrigger>
      <SelectContent className="max-h-72 overflow-y-auto">
        {COMMON_REGIONS.map((code) => (
          <SelectItem key={code} value={code}>
            {flagEmoji(code)} {regionName(code)} ({code})
          </SelectItem>
        ))}
        <div className="-mx-1 my-1 h-px bg-gold/40" role="separator" />
        {OTHER_REGIONS.map((code) => (
          <SelectItem key={code} value={code}>
            {flagEmoji(code)} {regionName(code)} ({code})
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  )
}

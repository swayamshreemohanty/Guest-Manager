import { useListEventsQuery } from '@/api/events'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'

/** Labelled dropdown of all events. */
export function EventSelect({ value, onChange, className = 'w-72' }: { value: string; onChange: (id: string) => void; className?: string }) {
  const { data: events = [] } = useListEventsQuery()
  return (
    <div className="space-y-1">
      <Label>Event</Label>
      <Select value={value} onValueChange={onChange}>
        <SelectTrigger className={className} aria-label="Event">
          <SelectValue placeholder="Choose an event" />
        </SelectTrigger>
        <SelectContent>
          {events.map((e) => (
            <SelectItem key={e.id} value={e.id}>
              {e.name}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </div>
  )
}

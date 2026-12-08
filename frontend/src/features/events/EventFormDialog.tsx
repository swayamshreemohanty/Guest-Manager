import { Controller, useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { useCreateEventMutation, useUpdateEventMutation } from '@/api/events'
import type { GuestEvent } from '@/api/types'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { TIMEZONES } from '@/lib/datetime'
import { useAppDispatch } from '@/store'
import { pushToast, errorToast } from '@/store/uiSlice'
import { EVENT_TYPES, eventSchema, toEventInput, toFormValues, type EventFormValues } from './eventForm'

function FieldError({ message }: { message?: string }) {
  return message ? <p className="text-xs text-destructive">{message}</p> : null
}

const textareaClass =
  'flex min-h-[80px] w-full rounded-md border border-input bg-white/80 px-3 py-2 text-sm placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-1'

/**
 * Create (no `event`) or edit an event. Admin only — the page hides the trigger for users.
 * Mount it only while open so the form starts from the event's current values.
 */
export function EventFormDialog({ event, open, onOpenChange }: { event?: GuestEvent; open: boolean; onOpenChange: (open: boolean) => void }) {
  const dispatch = useAppDispatch()
  const [createEvent, { isLoading: creating }] = useCreateEventMutation()
  const [updateEvent, { isLoading: updating }] = useUpdateEventMutation()
  const busy = creating || updating
  const {
    register,
    control,
    handleSubmit,
    formState: { errors },
  } = useForm<EventFormValues>({ resolver: zodResolver(eventSchema), defaultValues: toFormValues(event) })

  const onSubmit = handleSubmit(async (values) => {
    try {
      const body = toEventInput(values)
      if (event) await updateEvent({ id: event.id, ...body }).unwrap()
      else await createEvent(body).unwrap()
      dispatch(pushToast({ title: event ? 'Event updated' : 'Event created', description: values.name, variant: 'success' }))
      onOpenChange(false)
    } catch (e) {
      dispatch(errorToast('Could not save event', e))
    }
  })

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[92dvh] max-w-2xl overflow-y-auto">
        <DialogHeader>
          <DialogTitle>{event ? `Edit ${event.name}` : 'New event'}</DialogTitle>
          <DialogDescription>Times are entered in the event's own time zone and shown to guests in it.</DialogDescription>
        </DialogHeader>
        <form onSubmit={onSubmit} className="space-y-4" noValidate>
          <div className="grid gap-4 sm:grid-cols-[1fr_12rem]">
            <div className="space-y-2">
              <Label htmlFor="ev-name">Name</Label>
              <Input id="ev-name" placeholder="Annual meetup" {...register('name')} />
              <FieldError message={errors.name?.message} />
            </div>
            <div className="space-y-2">
              <Label htmlFor="ev-type">Type</Label>
              <Controller
                control={control}
                name="type"
                render={({ field }) => (
                  <Select value={field.value} onValueChange={field.onChange}>
                    <SelectTrigger id="ev-type" className="capitalize">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {EVENT_TYPES.map((t) => (
                        <SelectItem key={t} value={t} className="capitalize">
                          {t}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                )}
              />
            </div>
          </div>
          <div className="grid gap-4 sm:grid-cols-3">
            <div className="space-y-2">
              <Label htmlFor="ev-start">Starts</Label>
              <Input id="ev-start" type="datetime-local" {...register('starts_local')} />
              <FieldError message={errors.starts_local?.message} />
            </div>
            <div className="space-y-2">
              <Label htmlFor="ev-end">Ends</Label>
              <Input id="ev-end" type="datetime-local" {...register('ends_local')} />
              <FieldError message={errors.ends_local?.message} />
            </div>
            <div className="space-y-2">
              <Label htmlFor="ev-tz">Time zone</Label>
              <Controller
                control={control}
                name="timezone"
                render={({ field }) => (
                  <Select value={field.value} onValueChange={field.onChange}>
                    <SelectTrigger id="ev-tz">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {(TIMEZONES.includes(field.value) ? TIMEZONES : [field.value, ...TIMEZONES]).map((tz) => (
                        <SelectItem key={tz} value={tz}>
                          {tz.replace('_', ' ')}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                )}
              />
            </div>
          </div>
          <div className="grid gap-4 sm:grid-cols-2">
            <div className="space-y-2">
              <Label htmlFor="ev-venue">Venue name</Label>
              <Input id="ev-venue" placeholder="Grand Hall" {...register('venue_name')} />
            </div>
            <div className="space-y-2">
              <Label htmlFor="ev-dress">Dress code</Label>
              <Input id="ev-dress" placeholder="Traditional" {...register('dress_code')} />
            </div>
          </div>
          <div className="space-y-2">
            <Label htmlFor="ev-address">Address</Label>
            <Input id="ev-address" placeholder="12 Main Street, City" {...register('venue_address')} />
          </div>
          <div className="space-y-2">
            <Label htmlFor="ev-map">Map link</Label>
            <Input id="ev-map" type="url" placeholder="https://maps.app.goo.gl/…" {...register('map_url')} />
            <FieldError message={errors.map_url?.message} />
          </div>
          <div className="space-y-2">
            <Label htmlFor="ev-desc">Description</Label>
            <textarea id="ev-desc" rows={3} className={textareaClass} {...register('description')} />
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              Cancel
            </Button>
            <Button type="submit" disabled={busy}>
              {busy ? 'Saving…' : event ? 'Save changes' : 'Create event'}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}

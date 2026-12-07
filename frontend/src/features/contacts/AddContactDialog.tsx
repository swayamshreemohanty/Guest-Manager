import { useState } from 'react'
import { Controller, useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { UserPlus } from 'lucide-react'
import { useCreateContactMutation } from '@/api/contacts'
import { errorMessage } from '@/api/errors'
import { useGetSettingsQuery } from '@/api/settings'
import { RegionSelect } from '@/components/RegionSelect'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { useAppDispatch } from '@/store'
import { pushToast } from '@/store/uiSlice'

const schema = z.object({
  full_name: z.string().trim().min(1, 'Name is required'),
  phone: z
    .string()
    .trim()
    .min(5, 'Enter a phone number')
    .regex(/^[+\d][\d\s().-]*$/, 'Digits, spaces and an optional leading +'),
  region: z.string().optional(),
  email: z.union([z.literal(''), z.string().trim().email('Enter a valid email')]),
  default_display_name: z.string().trim(),
})
type FormValues = z.infer<typeof schema>

function FieldError({ message }: { message?: string }) {
  return message ? <p className="text-xs text-destructive">{message}</p> : null
}

export function AddContactDialog() {
  const dispatch = useAppDispatch()
  const [open, setOpen] = useState(false)
  const { data: settings } = useGetSettingsQuery()
  const [create, { isLoading }] = useCreateContactMutation()
  const {
    register,
    handleSubmit,
    control,
    reset,
    formState: { errors },
  } = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: { full_name: '', phone: '', region: undefined, email: '', default_display_name: '' },
  })

  const onSubmit = handleSubmit(async (v) => {
    try {
      await create({
        full_name: v.full_name,
        phone: v.phone,
        region: v.region || settings?.default_region || undefined,
        email: v.email || undefined,
        default_display_name: v.default_display_name || undefined,
      }).unwrap()
      dispatch(pushToast({ title: 'Contact added', description: v.full_name, variant: 'success' }))
      reset()
      setOpen(false)
    } catch (e) {
      const conflict = typeof e === 'object' && e !== null && 'status' in e && (e as { status: unknown }).status === 409
      dispatch(
        pushToast({
          title: conflict ? 'Already in your contacts' : 'Could not add contact',
          description: conflict ? 'A contact with this phone number already exists.' : errorMessage(e),
          variant: 'error',
        }),
      )
    }
  })

  return (
    <Dialog
      open={open}
      onOpenChange={(o) => {
        setOpen(o)
        if (!o) reset()
      }}
    >
      <DialogTrigger asChild>
        <Button>
          <UserPlus /> Add contact
        </Button>
      </DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Add a contact</DialogTitle>
          <DialogDescription>Numbers without a country code use the country you pick here.</DialogDescription>
        </DialogHeader>
        <form onSubmit={onSubmit} className="space-y-4" noValidate>
          <div className="space-y-2">
            <Label htmlFor="c-name">Full name</Label>
            <Input id="c-name" {...register('full_name')} />
            <FieldError message={errors.full_name?.message} />
          </div>
          <div className="grid gap-4 sm:grid-cols-[1fr_12rem]">
            <div className="space-y-2">
              <Label htmlFor="c-phone">Phone</Label>
              <Input id="c-phone" type="tel" inputMode="tel" placeholder="98765 43210" {...register('phone')} />
              <FieldError message={errors.phone?.message} />
            </div>
            <div className="space-y-2">
              <Label htmlFor="c-region">Country</Label>
              <Controller
                control={control}
                name="region"
                render={({ field }) => (
                  <RegionSelect id="c-region" value={field.value ?? settings?.default_region} onValueChange={field.onChange} />
                )}
              />
            </div>
          </div>
          <div className="space-y-2">
            <Label htmlFor="c-email">Email (optional)</Label>
            <Input id="c-email" type="email" {...register('email')} />
            <FieldError message={errors.email?.message} />
          </div>
          <div className="space-y-2">
            <Label htmlFor="c-display">Display name in invites (optional)</Label>
            <Input id="c-display" placeholder='e.g. "Mausi", "Sahil Bhai"' {...register('default_display_name')} />
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => setOpen(false)}>
              Cancel
            </Button>
            <Button type="submit" disabled={isLoading}>
              {isLoading ? 'Adding…' : 'Add contact'}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}

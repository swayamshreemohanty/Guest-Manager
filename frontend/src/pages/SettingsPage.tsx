import { useEffect } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { Lock } from 'lucide-react'
import { useChangePasswordMutation } from '@/api/auth'
import { useGetSettingsQuery, useUpdateSettingsMutation } from '@/api/settings'
import { WhatsAppCard } from '@/features/whatsapp/WhatsAppCard'
import { ErrorNote } from '@/components/StateNote'
import { PageHeader } from '@/components/PageHeader'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { useAppDispatch, useAppSelector } from '@/store'
import { pushToast, errorToast } from '@/store/uiSlice'

const hhmm = z.string().regex(/^([01]\d|2[0-3]):[0-5]\d$/, 'Use HH:MM (24-hour)')

const settingsSchema = z.object({
  default_region: z
    .string()
    .trim()
    .length(2, 'Two-letter ISO country code, e.g. IN')
    .transform((v) => v.toUpperCase()),
  timezone: z.string().trim().min(1, 'Timezone is required'),
  send_rate_per_hour: z
    .number({ invalid_type_error: 'Enter a number' })
    .int('Whole numbers only')
    .min(1, 'At least 1')
    .max(150, 'At most 150 per hour (WhatsApp safety limit)'),
  quiet_hours_start: hhmm,
  quiet_hours_end: hhmm,
})
type SettingsForm = z.input<typeof settingsSchema>

const passwordSchema = z
  .object({
    current_password: z.string().min(1, 'Enter your current password'),
    new_password: z.string().min(8, 'At least 8 characters'),
    confirm_password: z.string(),
  })
  .refine((v) => v.new_password === v.confirm_password, { path: ['confirm_password'], message: 'Passwords do not match' })
type PasswordForm = z.infer<typeof passwordSchema>

function FieldError({ message }: { message?: string }) {
  return message ? <p className="text-xs text-destructive">{message}</p> : null
}

function AppSettingsCard() {
  const dispatch = useAppDispatch()
  const isAdmin = useAppSelector((s) => s.auth.user?.role === 'admin')
  const { data, isLoading, error } = useGetSettingsQuery()
  const [update, { isLoading: saving }] = useUpdateSettingsMutation()
  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, isDirty },
  } = useForm<SettingsForm>({ resolver: zodResolver(settingsSchema) })

  useEffect(() => {
    if (data) reset(data)
  }, [data, reset])

  const onSubmit = handleSubmit(async (values) => {
    try {
      const parsed = settingsSchema.parse(values)
      await update(parsed).unwrap()
      dispatch(pushToast({ title: 'Settings saved', variant: 'success' }))
    } catch (e) {
      dispatch(errorToast('Could not save settings', e))
    }
  })

  return (
    <Card>
      <CardHeader>
        <div className="flex items-center justify-between gap-2">
          <CardTitle>App settings</CardTitle>
          {!isAdmin && <Badge variant="muted">Read only</Badge>}
        </div>
        <CardDescription>
          Default country for local numbers, timezone, send rate and quiet hours. {isAdmin ? '' : 'Only an admin can change these.'}
        </CardDescription>
      </CardHeader>
      <CardContent>
        {isLoading ? (
          <p className="text-sm text-muted-foreground">Loading…</p>
        ) : error ? (
          <ErrorNote error={error} padded={false} />
        ) : (
          <form onSubmit={onSubmit} className="space-y-4" noValidate>
            <fieldset disabled={!isAdmin || saving} className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-2">
                <Label htmlFor="default_region">Default country (ISO)</Label>
                <Input id="default_region" maxLength={2} className="uppercase" {...register('default_region')} />
                <FieldError message={errors.default_region?.message} />
              </div>
              <div className="space-y-2">
                <Label htmlFor="timezone">Timezone</Label>
                <Input id="timezone" placeholder="Asia/Kolkata" {...register('timezone')} />
                <FieldError message={errors.timezone?.message} />
              </div>
              <div className="space-y-2">
                <Label htmlFor="send_rate_per_hour">Send rate (per hour, per number)</Label>
                <Input id="send_rate_per_hour" type="number" min={1} max={150} {...register('send_rate_per_hour', { valueAsNumber: true })} />
                <FieldError message={errors.send_rate_per_hour?.message} />
              </div>
              <div className="grid grid-cols-2 gap-3">
                <div className="space-y-2">
                  <Label htmlFor="quiet_hours_start">Quiet from</Label>
                  <Input id="quiet_hours_start" type="time" {...register('quiet_hours_start')} />
                  <FieldError message={errors.quiet_hours_start?.message} />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="quiet_hours_end">Quiet until</Label>
                  <Input id="quiet_hours_end" type="time" {...register('quiet_hours_end')} />
                  <FieldError message={errors.quiet_hours_end?.message} />
                </div>
              </div>
            </fieldset>
            {isAdmin && (
              <div className="flex justify-end gap-2">
                <Button type="button" variant="outline" disabled={!isDirty || saving} onClick={() => data && reset(data)}>
                  Reset
                </Button>
                <Button type="submit" disabled={!isDirty || saving}>
                  {saving ? 'Saving…' : 'Save settings'}
                </Button>
              </div>
            )}
          </form>
        )}
      </CardContent>
    </Card>
  )
}

function ChangePasswordCard() {
  const dispatch = useAppDispatch()
  const [changePassword, { isLoading }] = useChangePasswordMutation()
  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<PasswordForm>({
    resolver: zodResolver(passwordSchema),
    defaultValues: { current_password: '', new_password: '', confirm_password: '' },
  })

  const onSubmit = handleSubmit(async ({ current_password, new_password }) => {
    try {
      await changePassword({ current_password, new_password }).unwrap()
      reset()
      dispatch(pushToast({ title: 'Password changed', variant: 'success' }))
    } catch (e) {
      dispatch(errorToast('Could not change password', e))
    }
  })

  return (
    <Card id="password">
      <CardHeader>
        <div className="flex items-center gap-2">
          <Lock className="h-5 w-5 text-gold-700" />
          <CardTitle>Change password</CardTitle>
        </div>
        <CardDescription>You can only change your own password.</CardDescription>
      </CardHeader>
      <CardContent>
        <form onSubmit={onSubmit} className="space-y-4" noValidate>
          <div className="space-y-2">
            <Label htmlFor="current_password">Current password</Label>
            <Input id="current_password" type="password" autoComplete="current-password" {...register('current_password')} />
            <FieldError message={errors.current_password?.message} />
          </div>
          <div className="grid gap-4 sm:grid-cols-2">
            <div className="space-y-2">
              <Label htmlFor="new_password">New password</Label>
              <Input id="new_password" type="password" autoComplete="new-password" {...register('new_password')} />
              <FieldError message={errors.new_password?.message} />
            </div>
            <div className="space-y-2">
              <Label htmlFor="confirm_password">Confirm new password</Label>
              <Input id="confirm_password" type="password" autoComplete="new-password" {...register('confirm_password')} />
              <FieldError message={errors.confirm_password?.message} />
            </div>
          </div>
          <div className="flex justify-end">
            <Button type="submit" disabled={isLoading}>
              {isLoading ? 'Updating…' : 'Update password'}
            </Button>
          </div>
        </form>
      </CardContent>
    </Card>
  )
}

export default function SettingsPage() {
  return (
    <>
      <PageHeader title="Settings" description="App-wide preferences, your WhatsApp numbers and your password." />
      <div className="grid gap-6 xl:grid-cols-2">
        <div className="space-y-6">
          <AppSettingsCard />
          <ChangePasswordCard />
        </div>
        <WhatsAppCard />
      </div>
    </>
  )
}

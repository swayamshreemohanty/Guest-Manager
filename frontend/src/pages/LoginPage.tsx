import { BRAND_TITLE } from '@/app/brand'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { motion, useReducedMotion } from 'framer-motion'
import { Navigate, useLocation, useNavigate } from 'react-router-dom'
import { authApi, useLoginMutation } from '@/api/auth'
import { errorMessage } from '@/api/errors'
import { DiyaFlicker } from '@/animations/DiyaFlicker'
import { MandalaWatermark } from '@/components/MandalaWatermark'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { useAppDispatch, useAppSelector } from '@/store'
import { setUser } from '@/store/authSlice'

const schema = z.object({
  email: z.string().min(1, 'Email is required').email('Enter a valid email'),
  password: z.string().min(1, 'Password is required'),
})
type FormValues = z.infer<typeof schema>

export default function LoginPage() {
  const dispatch = useAppDispatch()
  const navigate = useNavigate()
  const location = useLocation()
  const reduce = useReducedMotion()
  const status = useAppSelector((s) => s.auth.status)
  const [login, { isLoading, error }] = useLoginMutation()
  const from = (location.state as { from?: string } | null)?.from ?? '/'

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<FormValues>({ resolver: zodResolver(schema), defaultValues: { email: '', password: '' } })

  if (status === 'authenticated') return <Navigate to={from} replace />

  const onSubmit = async (values: FormValues) => {
    try {
      const { user } = await login(values).unwrap()
      dispatch(setUser(user))
      dispatch(authApi.util.upsertQueryData('me', undefined, user))
      navigate(from === '/login' ? '/' : from, { replace: true })
    } catch {
      // error is rendered from mutation state
    }
  }

  return (
    <div className="relative flex min-h-[100dvh] items-center justify-center overflow-hidden bg-ivory px-4">
      <MandalaWatermark className="absolute -left-40 -top-40 h-[520px] w-[520px] opacity-[0.08]" />
      <MandalaWatermark className="absolute -bottom-48 -right-48 h-[600px] w-[600px] opacity-[0.08]" />
      <motion.div
        className="relative w-full max-w-md"
        initial={reduce ? false : { opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5, ease: 'easeOut' }}
      >
        <Card className="border-gold/60 bg-ivory-50/95 backdrop-blur">
          <div className="h-1.5 rounded-t-lg bg-gradient-to-r from-maroon via-gold to-maroon" />
          <CardContent className="p-8">
            <div className="flex flex-col items-center text-center">
              <DiyaFlicker className="h-20 w-20" />
              <h1 className="mt-2 font-script text-5xl leading-tight text-maroon">{BRAND_TITLE}</h1>
              <p className="mt-2 text-xs uppercase tracking-[0.3em] text-gold-700">Sign in</p>
            </div>
            <div className="gold-hairline my-6" />
            <form className="space-y-4" onSubmit={handleSubmit(onSubmit)} noValidate>
              <div className="space-y-2">
                <Label htmlFor="email">Email</Label>
                <Input id="email" type="email" autoComplete="username" {...register('email')} aria-invalid={!!errors.email} />
                {errors.email && <p className="text-xs text-destructive">{errors.email.message}</p>}
              </div>
              <div className="space-y-2">
                <Label htmlFor="password">Password</Label>
                <Input
                  id="password"
                  type="password"
                  autoComplete="current-password"
                  {...register('password')}
                  aria-invalid={!!errors.password}
                />
                {errors.password && <p className="text-xs text-destructive">{errors.password.message}</p>}
              </div>
              {error && (
                <p role="alert" className="rounded-md border border-destructive/30 bg-destructive/5 px-3 py-2 text-sm text-destructive">
                  {errorMessage(error, 'Sign-in failed.')}
                </p>
              )}
              <Button type="submit" className="w-full" size="lg" disabled={isLoading}>
                {isLoading ? 'Signing in…' : 'Sign in'}
              </Button>
            </form>
          </CardContent>
        </Card>
      </motion.div>
    </div>
  )
}

import { useEffect, type ReactNode } from 'react'
import { Navigate, useLocation } from 'react-router-dom'
import { useMeQuery } from '@/api/auth'
import { errorMessage } from '@/api/errors'
import { useAppDispatch, useAppSelector } from '@/store'
import { setUser } from '@/store/authSlice'
import { Button } from '@/components/ui/button'
import { DiyaFlicker } from '@/animations/DiyaFlicker'

function Splash({ children }: { children?: ReactNode }) {
  return (
    <div className="flex min-h-[100dvh] flex-col items-center justify-center gap-4 bg-ivory">
      <DiyaFlicker />
      {children ?? <p className="text-sm text-muted-foreground">Lighting the lamps…</p>}
    </div>
  )
}

/** Calls /me on load; a 401 sends the user to /login. */
export function RequireAuth({ children }: { children: ReactNode }) {
  const dispatch = useAppDispatch()
  const location = useLocation()
  const status = useAppSelector((s) => s.auth.status)
  const { data, error, isLoading, refetch } = useMeQuery()

  useEffect(() => {
    if (data) dispatch(setUser(data))
  }, [data, dispatch])

  const is401 = !!error && 'status' in error && error.status === 401
  if (status === 'anonymous' || is401) {
    return <Navigate to="/login" replace state={{ from: location.pathname }} />
  }
  if (isLoading || (!data && !error)) return <Splash />
  if (error) {
    return (
      <Splash>
        <p className="text-sm text-maroon">{errorMessage(error)}</p>
        <Button variant="outline" onClick={() => refetch()}>
          Try again
        </Button>
      </Splash>
    )
  }
  return <>{children}</>
}

export function RequireAdmin({ children }: { children: ReactNode }) {
  // On a fresh load /me has resolved but the effect that copies it into the
  // auth slice has not run yet; fall back to the query result so a reload of
  // an admin page does not bounce to the dashboard.
  const { data: me } = useMeQuery()
  const role = useAppSelector((s) => s.auth.user?.role) ?? me?.role
  if (role !== 'admin') return <Navigate to="/" replace />
  return <>{children}</>
}

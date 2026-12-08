import { AnimatePresence } from 'framer-motion'
import { LogOut, Menu, KeyRound } from 'lucide-react'
import { NavLink, useLocation, useNavigate, useOutlet } from 'react-router-dom'
import { MoreHorizontal } from 'lucide-react'
import { NAV_ITEMS, BOTTOM_NAV_PATHS } from '@/app/nav'
import { BRAND_TITLE } from '@/app/brand'
import { useListEventsQuery } from '@/api/events'
import { formatEventDate } from '@/lib/datetime'
import { useLogoutMutation } from '@/api/auth'
import { baseApi } from '@/api/baseApi'
import { PageTransition } from '@/animations/PageTransition'
import { MandalaWatermark } from '@/components/MandalaWatermark'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { useAppDispatch, useAppSelector } from '@/store'
import { clearUser } from '@/store/authSlice'
import { setSidebarOpen } from '@/store/uiSlice'
import { cn } from '@/lib/utils'

function Sidebar() {
  const role = useAppSelector((s) => s.auth.user?.role)
  const open = useAppSelector((s) => s.ui.sidebarOpen)
  const dispatch = useAppDispatch()
  const { data: events = [] } = useListEventsQuery()
  const nextEvent = events.find((e) => new Date(e.ends_at).getTime() >= Date.now()) ?? events[events.length - 1]
  const items = NAV_ITEMS.filter((i) => !i.adminOnly || role === 'admin')

  return (
    <>
      {open && (
        <div className="fixed inset-0 z-30 bg-maroon-900/30 lg:hidden" onClick={() => dispatch(setSidebarOpen(false))} aria-hidden="true" />
      )}
      <aside
        className={cn(
          'fixed inset-y-0 left-0 z-40 flex w-64 flex-col bg-maroon text-ivory transition-transform lg:static lg:translate-x-0',
          open ? 'translate-x-0' : '-translate-x-full',
        )}
      >
        <div className="px-6 pb-4 pt-6">
          <p className="font-script text-3xl leading-tight text-gold-300">{BRAND_TITLE}</p>
          <p className="mt-2 text-xs uppercase tracking-[0.25em] text-ivory/70">Guest Manager</p>
        </div>
        <div className="mx-6 h-px bg-gradient-to-r from-transparent via-gold/70 to-transparent" />
        <nav className="flex-1 space-y-1 px-3 py-4" aria-label="Main">
          {items.map(({ to, label, icon: Icon }) => (
            <NavLink
              key={to}
              to={to}
              end={to === '/'}
              onClick={() => dispatch(setSidebarOpen(false))}
              className={({ isActive }) =>
                cn(
                  'flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium transition-colors',
                  isActive ? 'bg-ivory/10 text-gold-300 ring-1 ring-gold/40' : 'text-ivory/85 hover:bg-ivory/5 hover:text-ivory',
                )
              }
            >
              <Icon className="h-4 w-4" />
              {label}
            </NavLink>
          ))}
        </nav>
        <div className="mx-6 h-px bg-gradient-to-r from-transparent via-gold/50 to-transparent" />
        <p className="px-6 py-4 text-xs text-ivory/60">{nextEvent ? `${nextEvent.name} · ${formatEventDate(nextEvent.starts_at, nextEvent.timezone)}` : BRAND_TITLE}</p>
      </aside>
    </>
  )
}

function UserMenu() {
  const user = useAppSelector((s) => s.auth.user)
  const dispatch = useAppDispatch()
  const navigate = useNavigate()
  const [logout, { isLoading }] = useLogoutMutation()

  const onLogout = async () => {
    try {
      await logout().unwrap()
    } catch {
      // Even if the server call fails, drop local state.
    }
    dispatch(clearUser())
    dispatch(baseApi.util.resetApiState())
    navigate('/login', { replace: true })
  }

  const initials = (user?.name ?? '?')
    .split(' ')
    .map((p) => p[0])
    .slice(0, 2)
    .join('')
    .toUpperCase()

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <button className="flex items-center gap-3 rounded-full py-1 pl-1 pr-3 hover:bg-gold-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-ring">
          <span className="flex h-9 w-9 items-center justify-center rounded-full bg-maroon font-semibold text-gold-300 ring-2 ring-gold/50">
            {initials}
          </span>
          <span className="hidden text-left sm:block">
            <span className="block text-sm font-medium text-maroon-900">{user?.name}</span>
            <span className="block text-xs capitalize text-muted-foreground">{user?.role}</span>
          </span>
        </button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end">
        <DropdownMenuLabel>
          <p className="font-medium text-maroon-900">{user?.name}</p>
          <p className="text-xs text-muted-foreground">{user?.email}</p>
          <Badge variant={user?.role === 'admin' ? 'default' : 'gold'} className="mt-1 capitalize">
            {user?.role}
          </Badge>
        </DropdownMenuLabel>
        <DropdownMenuSeparator />
        <DropdownMenuItem onSelect={() => navigate('/settings#password')}>
          <KeyRound /> Change password
        </DropdownMenuItem>
        <DropdownMenuItem onSelect={onLogout} disabled={isLoading}>
          <LogOut /> Sign out
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

/** Phone-only tab bar for the main sections; "More" opens the full menu drawer. */
function BottomNav() {
  const dispatch = useAppDispatch()
  const items = NAV_ITEMS.filter((i) => BOTTOM_NAV_PATHS.includes(i.to))
  return (
    <nav
      aria-label="Quick navigation"
      className="fixed inset-x-0 bottom-0 z-30 flex border-t border-gold/50 bg-ivory-50/95 pb-[env(safe-area-inset-bottom)] backdrop-blur lg:hidden"
    >
      {items.map(({ to, label, icon: Icon }) => (
        <NavLink
          key={to}
          to={to}
          end={to === '/'}
          className={({ isActive }) =>
            cn('flex min-h-[56px] flex-1 flex-col items-center justify-center gap-0.5 text-[11px] font-medium', isActive ? 'text-maroon' : 'text-muted-foreground')
          }
        >
          <Icon className="h-5 w-5" />
          {label}
        </NavLink>
      ))}
      <button
        type="button"
        onClick={() => dispatch(setSidebarOpen(true))}
        className="flex min-h-[56px] flex-1 flex-col items-center justify-center gap-0.5 text-[11px] font-medium text-muted-foreground"
      >
        <MoreHorizontal className="h-5 w-5" />
        More
      </button>
    </nav>
  )
}

export function AppShell() {
  const location = useLocation()
  const outlet = useOutlet()
  const dispatch = useAppDispatch()

  return (
    <div className="flex min-h-[100dvh] bg-ivory">
      <Sidebar />
      <div className="relative flex min-w-0 flex-1 flex-col">
        <MandalaWatermark className="pointer-events-none fixed -bottom-40 -right-40 h-[560px] w-[560px] opacity-[0.06]" />
        <header className="sticky top-0 z-20 flex h-16 items-center justify-between bg-ivory/90 px-4 backdrop-blur sm:px-8">
          <div className="flex items-center gap-2">
            <Button variant="ghost" size="icon" className="lg:hidden" onClick={() => dispatch(setSidebarOpen(true))} aria-label="Open menu">
              <Menu />
            </Button>
            <span className="font-display text-lg text-maroon">Guest Manager</span>
          </div>
          <UserMenu />
          <div className="gold-hairline absolute inset-x-0 bottom-0" />
        </header>
        <main className="relative flex-1 px-4 py-6 pb-[calc(5.5rem+env(safe-area-inset-bottom))] sm:px-8 sm:py-8 lg:pb-8">
          <AnimatePresence mode="wait" initial={false}>
            <PageTransition key={location.pathname}>{outlet}</PageTransition>
          </AnimatePresence>
        </main>
      </div>
      <BottomNav />
    </div>
  )
}

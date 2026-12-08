import { Activity, Phone, CalendarClock, CalendarHeart, Contact, LayoutDashboard, MessageSquareText, Settings, Users, type LucideIcon } from 'lucide-react'

export interface NavItem {
  to: string
  label: string
  icon: LucideIcon
  adminOnly?: boolean
}

/** Sections pinned to the phone bottom bar (the rest live under "More"). */
export const BOTTOM_NAV_PATHS = ['/', '/contacts', '/calls', '/activity']

export const NAV_ITEMS: NavItem[] = [
  { to: '/', label: 'Dashboard', icon: LayoutDashboard },
  { to: '/contacts', label: 'Contacts', icon: Contact },
  { to: '/calls', label: 'Calls', icon: Phone },
  { to: '/events', label: 'Events', icon: CalendarHeart },
  { to: '/templates', label: 'Templates', icon: MessageSquareText },
  { to: '/schedule', label: 'Schedule', icon: CalendarClock },
  { to: '/activity', label: 'Activity', icon: Activity },
  { to: '/settings', label: 'Settings', icon: Settings },
  { to: '/users', label: 'Users', icon: Users, adminOnly: true },
]

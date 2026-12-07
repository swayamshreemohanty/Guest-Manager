import { Activity, CalendarClock, CalendarHeart, Contact, LayoutDashboard, MessageSquareText, Settings, Users, type LucideIcon } from 'lucide-react'

export interface NavItem {
  to: string
  label: string
  icon: LucideIcon
  adminOnly?: boolean
}

export const NAV_ITEMS: NavItem[] = [
  { to: '/', label: 'Dashboard', icon: LayoutDashboard },
  { to: '/contacts', label: 'Contacts', icon: Contact },
  { to: '/events', label: 'Events', icon: CalendarHeart },
  { to: '/templates', label: 'Templates', icon: MessageSquareText },
  { to: '/schedule', label: 'Schedule', icon: CalendarClock },
  { to: '/activity', label: 'Activity', icon: Activity },
  { to: '/settings', label: 'Settings', icon: Settings },
  { to: '/users', label: 'Users', icon: Users, adminOnly: true },
]

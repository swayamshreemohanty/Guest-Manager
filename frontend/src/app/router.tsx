import { createBrowserRouter, type RouteObject } from 'react-router-dom'
import { BASE_PATH } from '@/app/basePath'
import { AppShell } from '@/components/layout/AppShell'
import { RequireAdmin, RequireAuth } from '@/components/layout/RequireAuth'
import DashboardPage from '@/pages/DashboardPage'
import LoginPage from '@/pages/LoginPage'
import NotFoundPage from '@/pages/NotFoundPage'
import SettingsPage from '@/pages/SettingsPage'
import UsersPage from '@/pages/UsersPage'
import ContactsPage from '@/features/contacts/ContactsPage'
import EventsPage from '@/features/events/EventsPage'
import GuestListPage from '@/features/guests/GuestListPage'
import SchedulePage from '@/features/campaigns/SchedulePage'
import TemplatesPage from '@/features/templates/TemplatesPage'
import ActivityPage from '@/features/campaigns/ActivityPage'
import CallsPage from '@/features/calls/CallsPage'

export const routes: RouteObject[] = [
  { path: '/login', element: <LoginPage /> },
  {
    path: '/',
    element: (
      <RequireAuth>
        <AppShell />
      </RequireAuth>
    ),
    children: [
      { index: true, element: <DashboardPage /> },
      { path: 'contacts', element: <ContactsPage /> },
      { path: 'events', element: <EventsPage /> },
      { path: 'events/:id/guests', element: <GuestListPage /> },
      { path: 'templates', element: <TemplatesPage /> },
      { path: 'schedule', element: <SchedulePage /> },
      { path: 'activity', element: <ActivityPage /> },
      { path: 'calls', element: <CallsPage /> },
      { path: 'settings', element: <SettingsPage /> },
      {
        path: 'users',
        element: (
          <RequireAdmin>
            <UsersPage />
          </RequireAdmin>
        ),
      },
      { path: '*', element: <NotFoundPage /> },
    ],
  },
]

export const createAppRouter = () =>
  createBrowserRouter(routes, {
    basename: BASE_PATH || '/',
    future: {
      v7_relativeSplatPath: true,
      v7_fetcherPersist: true,
      v7_normalizeFormMethod: true,
      v7_partialHydration: true,
      v7_skipActionErrorRevalidation: true,
    },
  })

import { render, screen } from '@testing-library/react'
import { Provider } from 'react-redux'
import { createMemoryRouter, RouterProvider } from 'react-router-dom'
import ContactsPage from '@/features/contacts/ContactsPage'
import EventsPage from '@/features/events/EventsPage'
import GuestListPage from '@/features/guests/GuestListPage'
import { makeStore } from '@/store'

const EVENT = {
  id: 'ev1',
  slug: 'annual-meetup',
  name: 'Annual Meetup',
  type: 'other',
  starts_at: '2026-03-14T04:30:00Z',
  ends_at: '2026-03-14T07:30:00Z',
  timezone: 'Asia/Kolkata',
  venue_name: 'Grand Hall',
  venue_address: 'City',
  map_url: '',
  dress_code: '',
  description: '',
  my_guest_count: 2,
}

const CONTACT = {
  id: 'c1',
  full_name: 'Rina Das',
  phone_e164: '+919800000000',
  phone_region: 'IN',
  international: '+91 98000 00000',
  email: null,
  default_display_name: null,
  source: 'vcf',
  notes: null,
  tags: [],
  created_at: '2026-12-01T00:00:00Z',
  invitation: null,
  also_invited_by: [],
}

function respond(url: string) {
  const path = new URL(url, 'http://localhost').pathname.replace('/api/v1', '')
  if (path === '/events') return { items: [EVENT] }
  if (path === '/events/ev1') return EVENT
  if (path === '/contacts') return { items: [CONTACT], total: 1 }
  if (path === '/tags') return { items: [] }
  if (path === '/settings') return { default_region: 'IN', timezone: 'Asia/Kolkata', send_rate_per_hour: 100, quiet_hours_start: '21:30', quiet_hours_end: '08:00' }
  return {}
}

/** Minimal Request: jsdom's AbortSignal is rejected by Node's undici Request, which fetchBaseQuery constructs. */
class FakeRequest {
  url: string
  method: string
  headers: Headers
  constructor(url: string, init?: RequestInit) {
    this.url = String(url)
    this.method = init?.method ?? 'GET'
    this.headers = new Headers(init?.headers)
  }
  clone() {
    return this
  }
}

beforeEach(() => {
  vi.stubGlobal('Request', FakeRequest)
  vi.stubGlobal(
    'fetch',
    vi.fn(async (input: RequestInfo | URL) => {
      const url = typeof input === 'string' ? input : input instanceof URL ? input.href : input.url
      return new Response(JSON.stringify(respond(url)), { status: 200, headers: { 'Content-Type': 'application/json' } })
    }),
  )
})
afterEach(() => vi.unstubAllGlobals())

function renderAt(path: string, routePath: string, element: JSX.Element) {
  const store = makeStore({ auth: { user: { id: 'u1', name: 'Swayam', email: 'a@b.c', role: 'admin' }, status: 'authenticated' } })
  const router = createMemoryRouter([{ path: routePath, element }], { initialEntries: [path] })
  return render(
    <Provider store={store}>
      <RouterProvider router={router} future={{ v7_startTransition: true }} />
    </Provider>,
  )
}

describe('day-2 pages render', () => {
  it('contacts page shows header actions and the count', async () => {
    renderAt('/contacts', '/contacts', <ContactsPage />)
    expect(screen.getByRole('button', { name: /import contacts/i })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /add contact/i })).toBeInTheDocument()
    expect(await screen.findByText(/1 contacts/)).toBeInTheDocument()
  })

  it('events page shows the event card with IST time', async () => {
    renderAt('/events', '/events', <EventsPage />)
    expect(await screen.findByText('Annual Meetup')).toBeInTheDocument()
    expect(screen.getByText(/14 March 2026/)).toBeInTheDocument()
    expect(screen.getByText(/10:00/)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /guest list/i })).toHaveAttribute('href', '/events/ev1/guests')
  })

  it('guest list page loads the event and footer', async () => {
    renderAt('/events/ev1/guests', '/events/:id/guests', <GuestListPage />)
    expect(await screen.findByText('Annual Meetup · guest list')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /save guest list/i })).toBeDisabled()
    expect(await screen.findByText('1 shown')).toBeInTheDocument()
  })
})

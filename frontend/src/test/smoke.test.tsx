import { render, screen } from '@testing-library/react'
import { Provider } from 'react-redux'
import { MemoryRouter } from 'react-router-dom'
import LoginPage from '@/pages/LoginPage'
import { makeStore } from '@/store'
import { clearSelection, selectContacts, toggleContact } from '@/store/selectionSlice'

describe('smoke', () => {
  it('renders the login card with the brand title', () => {
    render(
      <Provider store={makeStore()}>
        <MemoryRouter initialEntries={['/login']} future={{ v7_startTransition: true, v7_relativeSplatPath: true }}>
          <LoginPage />
        </MemoryRouter>
      </Provider>,
    )
    expect(screen.getByRole('heading', { name: /Guest Manager/ })).toBeInTheDocument()
    expect(screen.getByLabelText('Email')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /sign in/i })).toBeInTheDocument()
  })

  it('treats the selection slice as a set', () => {
    const store = makeStore()
    store.dispatch(selectContacts(['a', 'b', 'a']))
    store.dispatch(toggleContact('b'))
    store.dispatch(toggleContact('c'))
    expect(store.getState().selection.contactIds).toEqual(['a', 'c'])
    store.dispatch(clearSelection())
    expect(store.getState().selection.contactIds).toEqual([])
  })
})

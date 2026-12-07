import { useMemo } from 'react'
import { Provider } from 'react-redux'
import { RouterProvider } from 'react-router-dom'
import { store } from '@/store'
import { Toaster } from '@/components/Toaster'
import { createAppRouter } from './router'

export default function App() {
  const router = useMemo(() => createAppRouter(), [])
  return (
    <Provider store={store}>
      <RouterProvider router={router} future={{ v7_startTransition: true }} />
      <Toaster />
    </Provider>
  )
}

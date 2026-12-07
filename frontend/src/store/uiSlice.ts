import { createSlice, nanoid, type PayloadAction } from '@reduxjs/toolkit'

import { errorMessage } from '@/api/errors'

export type ToastVariant = 'default' | 'success' | 'error'

export interface Toast {
  id: string
  title: string
  description?: string
  variant: ToastVariant
}

export interface UiState {
  toasts: Toast[]
  /** Name of the currently open global dialog, if any. */
  openDialog: string | null
  sidebarOpen: boolean
}

const initialState: UiState = { toasts: [], openDialog: null, sidebarOpen: false }

const uiSlice = createSlice({
  name: 'ui',
  initialState,
  reducers: {
    pushToast: {
      reducer(state, action: PayloadAction<Toast>) {
        state.toasts.push(action.payload)
      },
      prepare(toast: Omit<Toast, 'id' | 'variant'> & { variant?: ToastVariant }) {
        return { payload: { id: nanoid(), variant: 'default' as ToastVariant, ...toast } }
      },
    },
    dismissToast(state, action: PayloadAction<string>) {
      state.toasts = state.toasts.filter((t) => t.id !== action.payload)
    },
    openDialog(state, action: PayloadAction<string>) {
      state.openDialog = action.payload
    },
    closeDialog(state) {
      state.openDialog = null
    },
    setSidebarOpen(state, action: PayloadAction<boolean>) {
      state.sidebarOpen = action.payload
    },
  },
})

export const { pushToast, dismissToast, openDialog, closeDialog, setSidebarOpen } = uiSlice.actions

/** Error toast action for a failed request: `dispatch(errorToast('Could not save', e))`. */
export const errorToast = (title: string, error: unknown) => pushToast({ title, description: errorMessage(error), variant: 'error' })

export default uiSlice.reducer

import { createSlice, type PayloadAction } from '@reduxjs/toolkit'
import type { User } from '@/api/types'

export type AuthStatus = 'unknown' | 'authenticated' | 'anonymous'

export interface AuthState {
  user: User | null
  status: AuthStatus
}

const initialState: AuthState = { user: null, status: 'unknown' }

const authSlice = createSlice({
  name: 'auth',
  initialState,
  reducers: {
    setUser(state, action: PayloadAction<User>) {
      state.user = action.payload
      state.status = 'authenticated'
    },
    clearUser(state) {
      state.user = null
      state.status = 'anonymous'
    },
  },
})

export const { setUser, clearUser } = authSlice.actions
export default authSlice.reducer

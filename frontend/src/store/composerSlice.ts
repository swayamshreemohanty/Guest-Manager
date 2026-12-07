import { createSlice, type PayloadAction } from '@reduxjs/toolkit'

export type TemplateKind = 'invite' | 'reminder'

export interface ComposerState {
  eventId: string | null
  kind: TemplateKind
  body: string
  dirty: boolean
}

const initialState: ComposerState = { eventId: null, kind: 'invite', body: '', dirty: false }

const composerSlice = createSlice({
  name: 'composer',
  initialState,
  reducers: {
    loadDraft(state, action: PayloadAction<{ eventId: string; kind: TemplateKind; body: string }>) {
      state.eventId = action.payload.eventId
      state.kind = action.payload.kind
      state.body = action.payload.body
      state.dirty = false
    },
    setBody(state, action: PayloadAction<string>) {
      state.body = action.payload
      state.dirty = true
    },
    insertPlaceholder(state, action: PayloadAction<string>) {
      state.body = `${state.body}{{${action.payload}}}`
      state.dirty = true
    },
    resetDraft() {
      return initialState
    },
  },
})

export const { loadDraft, setBody, insertPlaceholder, resetDraft } = composerSlice.actions
export default composerSlice.reducer

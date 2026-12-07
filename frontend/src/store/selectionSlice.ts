import { createSlice, type PayloadAction } from '@reduxjs/toolkit'

/** Selected contact IDs across pages. Stored as an array (Sets are not serialisable) but treated as a set. */
export interface SelectionState {
  contactIds: string[]
}

const initialState: SelectionState = { contactIds: [] }

const selectionSlice = createSlice({
  name: 'selection',
  initialState,
  reducers: {
    toggleContact(state, action: PayloadAction<string>) {
      const idx = state.contactIds.indexOf(action.payload)
      if (idx >= 0) state.contactIds.splice(idx, 1)
      else state.contactIds.push(action.payload)
    },
    selectContacts(state, action: PayloadAction<string[]>) {
      const set = new Set(state.contactIds)
      action.payload.forEach((id) => set.add(id))
      state.contactIds = Array.from(set)
    },
    deselectContacts(state, action: PayloadAction<string[]>) {
      const remove = new Set(action.payload)
      state.contactIds = state.contactIds.filter((id) => !remove.has(id))
    },
    clearSelection(state) {
      state.contactIds = []
    },
  },
})

export const { toggleContact, selectContacts, deselectContacts, clearSelection } = selectionSlice.actions
export default selectionSlice.reducer

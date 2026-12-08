import { baseApi } from './baseApi'
import type { CallGuest, CallLog, CallOutcome, ListResponse } from './types'

export const callsApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    /** Invited guests of an event with how often they were phoned. */
    listCallGuests: build.query<CallGuest[], string>({
      query: (eventId) => `/events/${eventId}/calls`,
      transformResponse: (res: ListResponse<CallGuest>) => res.items ?? [],
      providesTags: (_r, _e, eventId) => [{ type: 'Calls', id: eventId }],
    }),
    listGuestCalls: build.query<CallLog[], string>({
      query: (invitationId) => `/invitations/${invitationId}/calls`,
      transformResponse: (res: ListResponse<CallLog>) => res.items ?? [],
      providesTags: (_r, _e, id) => [{ type: 'Calls', id }],
    }),
    logCall: build.mutation<CallLog, { invitation_id: string; outcome?: CallOutcome; note?: string }>({
      query: ({ invitation_id, ...body }) => ({ url: `/invitations/${invitation_id}/calls`, method: 'POST', body }),
      invalidatesTags: (_r, _e, arg) => [{ type: 'Calls', id: arg.invitation_id }, 'Calls'],
    }),
    undoCall: build.mutation<void, string>({
      query: (id) => ({ url: `/calls/${id}`, method: 'DELETE' }),
      invalidatesTags: ['Calls'],
    }),
  }),
})

export const { useListCallGuestsQuery, useListGuestCallsQuery, useLogCallMutation, useUndoCallMutation } = callsApi

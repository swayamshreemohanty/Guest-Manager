import { baseApi } from './baseApi'
import type { Invitation, ListResponse, SaveGuestsRequest, SaveGuestsResponse, UpdateInvitationRequest } from './types'

export const invitationsApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    listInvitations: build.query<Invitation[], string>({
      query: (eventId) => `/events/${eventId}/invitations`,
      transformResponse: (res: ListResponse<Invitation>) => res.items ?? [],
      providesTags: (_r, _e, eventId) => [{ type: 'Invitations', id: eventId }],
    }),
    /** Upserts the ticked guests (and their display names) and removes unticked draft invitations. */
    saveGuests: build.mutation<SaveGuestsResponse, SaveGuestsRequest>({
      query: ({ event_id, ...body }) => ({ url: `/events/${event_id}/guests`, method: 'PUT', body }),
      // Display names are also saved as each contact's default, and my_guest_count changes.
      invalidatesTags: (_r, _e, arg) => [
        { type: 'Invitations', id: arg.event_id },
        { type: 'Contacts', id: 'LIST' },
        { type: 'Events', id: arg.event_id },
        { type: 'Events', id: 'LIST' },
      ],
    }),
    updateInvitation: build.mutation<Invitation, UpdateInvitationRequest>({
      query: ({ id, display_name, rsvp, party_size }) => ({
        url: `/invitations/${id}`,
        method: 'PATCH',
        body: { display_name, rsvp, party_size },
      }),
      invalidatesTags: (_r, _e, arg) => [{ type: 'Invitations', id: arg.event_id }, { type: 'Contacts', id: 'LIST' }],
    }),
    deleteInvitation: build.mutation<void, { id: string; event_id: string }>({
      query: ({ id }) => ({ url: `/invitations/${id}`, method: 'DELETE' }),
      invalidatesTags: (_r, _e, arg) => [
        { type: 'Invitations', id: arg.event_id },
        { type: 'Contacts', id: 'LIST' },
        { type: 'Events', id: arg.event_id },
        { type: 'Events', id: 'LIST' },
      ],
    }),
  }),
})

export const { useListInvitationsQuery, useSaveGuestsMutation, useUpdateInvitationMutation, useDeleteInvitationMutation } = invitationsApi

import { baseApi } from './baseApi'
import type { EventInput, GuestEvent, ListResponse } from './types'

export const eventsApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    listEvents: build.query<GuestEvent[], void>({
      query: () => '/events',
      transformResponse: (res: ListResponse<GuestEvent>) => res.items ?? [],
      providesTags: (result) =>
        result
          ? [...result.map((e) => ({ type: 'Events' as const, id: e.id })), { type: 'Events' as const, id: 'LIST' }]
          : [{ type: 'Events' as const, id: 'LIST' }],
    }),
    getEvent: build.query<GuestEvent, string>({
      query: (id) => `/events/${id}`,
      providesTags: (_r, _e, id) => [{ type: 'Events', id }],
    }),
    createEvent: build.mutation<GuestEvent, EventInput>({
      query: (body) => ({ url: '/events', method: 'POST', body }),
      invalidatesTags: [{ type: 'Events', id: 'LIST' }],
    }),
    updateEvent: build.mutation<GuestEvent, Partial<EventInput> & { id: string }>({
      query: ({ id, ...body }) => ({ url: `/events/${id}`, method: 'PATCH', body }),
      invalidatesTags: (_r, _e, arg) => [{ type: 'Events', id: arg.id }, { type: 'Events', id: 'LIST' }],
    }),
  }),
})

export const { useListEventsQuery, useGetEventQuery, useCreateEventMutation, useUpdateEventMutation } = eventsApi

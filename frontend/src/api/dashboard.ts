import { baseApi } from './baseApi'
import type { EventStats, ListResponse } from './types'

export const dashboardApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    getDashboardStats: build.query<EventStats[], { scope: 'mine' | 'all' }>({
      query: ({ scope }) => ({ url: '/dashboard/stats', params: { scope } }),
      transformResponse: (res: ListResponse<EventStats>) => res.items ?? [],
      providesTags: [{ type: 'Messages', id: 'LIST' }, { type: 'Campaigns', id: 'LIST' }, { type: 'Events', id: 'LIST' }],
    }),
  }),
})

export const { useGetDashboardStatsQuery } = dashboardApi

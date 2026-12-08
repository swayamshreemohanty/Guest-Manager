import { createApi, fetchBaseQuery } from '@reduxjs/toolkit/query/react'
import type { BaseQueryFn, FetchArgs, FetchBaseQueryError } from '@reduxjs/toolkit/query'
import { withBase } from '@/app/basePath'
import { clearUser } from '@/store/authSlice'

const rawBaseQuery = fetchBaseQuery({
  baseUrl: withBase('/api/v1'),
  credentials: 'include',
})

/** Clears the signed-in user on any 401 so the route guard sends the user to /login. */
const baseQueryWithAuth: BaseQueryFn<string | FetchArgs, unknown, FetchBaseQueryError> = async (args, api, extra) => {
  const result = await rawBaseQuery(args, api, extra)
  if (result.error?.status === 401) {
    const url = typeof args === 'string' ? args : args.url
    if (!url.startsWith('/auth/login')) {
      api.dispatch(clearUser())
      // Drop cached data from the expired session (but never for /me itself, which would refetch in a loop).
      if (!url.startsWith('/me')) api.dispatch(baseApi.util.resetApiState())
    }
  }
  return result
}

export const baseApi = createApi({
  reducerPath: 'api',
  baseQuery: baseQueryWithAuth,
  tagTypes: ['Me', 'Users', 'Settings', 'Contacts', 'Tags', 'Events', 'Invitations', 'Templates', 'Campaigns', 'Messages', 'Devices', 'Media', 'Calls'],
  endpoints: () => ({}),
})

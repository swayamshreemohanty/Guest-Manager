import { baseApi } from './baseApi'
import type { ChangePasswordRequest, LoginRequest, LoginResponse, User } from './types'

export const authApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    me: build.query<User, void>({
      query: () => '/me',
      providesTags: ['Me'],
    }),
    login: build.mutation<LoginResponse, LoginRequest>({
      query: (body) => ({ url: '/auth/login', method: 'POST', body }),
    }),
    logout: build.mutation<void, void>({
      query: () => ({ url: '/auth/logout', method: 'POST' }),
    }),
    changePassword: build.mutation<void, ChangePasswordRequest>({
      query: (body) => ({ url: '/me/password', method: 'PUT', body }),
    }),
  }),
})

export const { useMeQuery, useLoginMutation, useLogoutMutation, useChangePasswordMutation } = authApi

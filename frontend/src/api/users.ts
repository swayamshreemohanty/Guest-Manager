import { baseApi } from './baseApi'
import type { CreateUserRequest, ListResponse, ResetPasswordResponse, UpdateUserRequest, User } from './types'

export const usersApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    listUsers: build.query<User[], void>({
      query: () => '/users',
      transformResponse: (res: ListResponse<User>) => res.items ?? [],
      providesTags: (result) =>
        result
          ? [...result.map((u) => ({ type: 'Users' as const, id: u.id })), { type: 'Users' as const, id: 'LIST' }]
          : [{ type: 'Users' as const, id: 'LIST' }],
    }),
    createUser: build.mutation<User, CreateUserRequest>({
      query: (body) => ({ url: '/users', method: 'POST', body }),
      invalidatesTags: [{ type: 'Users', id: 'LIST' }],
    }),
    updateUser: build.mutation<User, UpdateUserRequest>({
      query: ({ id, ...body }) => ({ url: `/users/${id}`, method: 'PATCH', body }),
      invalidatesTags: (_r, _e, arg) => [{ type: 'Users', id: arg.id }, { type: 'Users', id: 'LIST' }],
    }),
    resetUserPassword: build.mutation<ResetPasswordResponse, string>({
      query: (id) => ({ url: `/users/${id}/reset-password`, method: 'POST' }),
    }),
  }),
})

export const { useListUsersQuery, useCreateUserMutation, useUpdateUserMutation, useResetUserPasswordMutation } =
  usersApi

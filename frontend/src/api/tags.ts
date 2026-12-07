import { baseApi } from './baseApi'
import type { ListResponse, Tag } from './types'

export const tagsApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    listTags: build.query<Tag[], void>({
      query: () => '/tags',
      transformResponse: (res: ListResponse<Tag>) => res.items ?? [],
      providesTags: [{ type: 'Tags', id: 'LIST' }],
    }),
    createTag: build.mutation<Tag, { name: string; colour?: string }>({
      query: (body) => ({ url: '/tags', method: 'POST', body }),
      invalidatesTags: [{ type: 'Tags', id: 'LIST' }],
    }),
    deleteTag: build.mutation<void, string>({
      query: (id) => ({ url: `/tags/${id}`, method: 'DELETE' }),
      // Contacts embed their tags, so refresh them too.
      invalidatesTags: [{ type: 'Tags', id: 'LIST' }, { type: 'Contacts', id: 'LIST' }],
    }),
  }),
})

export const { useListTagsQuery, useCreateTagMutation, useDeleteTagMutation } = tagsApi

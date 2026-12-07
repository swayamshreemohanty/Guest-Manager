import type { FetchBaseQueryError } from '@reduxjs/toolkit/query'
import { baseApi } from './baseApi'
import type {
  BulkTagRequest,
  CommitImportRequest,
  CommitImportResponse,
  Contact,
  ContactListParams,
  ContactListResponse,
  CreateContactRequest,
  ImportPreview,
  UpdateContactRequest,
} from './types'

/** Drops empty values so the query string only carries filters that are set. */
function cleanParams(params: ContactListParams): Record<string, string | number> {
  const out: Record<string, string | number> = {}
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== null && v !== '') out[k] = v
  }
  return out
}

export const contactsApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    listContacts: build.query<ContactListResponse, ContactListParams>({
      query: (params) => ({ url: '/contacts', params: cleanParams(params) }),
      transformResponse: (res: ContactListResponse) => ({ items: res.items ?? [], total: res.total ?? 0 }),
      providesTags: (result) =>
        result
          ? [...result.items.map((c) => ({ type: 'Contacts' as const, id: c.id })), { type: 'Contacts' as const, id: 'LIST' }]
          : [{ type: 'Contacts' as const, id: 'LIST' }],
    }),
    createContact: build.mutation<Contact, CreateContactRequest>({
      query: (body) => ({ url: '/contacts', method: 'POST', body }),
      invalidatesTags: [{ type: 'Contacts', id: 'LIST' }],
    }),
    updateContact: build.mutation<Contact, UpdateContactRequest>({
      query: ({ id, ...body }) => ({ url: `/contacts/${id}`, method: 'PATCH', body }),
      invalidatesTags: (_r, _e, arg) => [{ type: 'Contacts', id: arg.id }],
    }),
    deleteContact: build.mutation<void, string>({
      query: (id) => ({ url: `/contacts/${id}`, method: 'DELETE' }),
      invalidatesTags: [{ type: 'Contacts', id: 'LIST' }, 'Invitations', 'Events'],
    }),
    /** Deletes several contacts one request at a time; invalidates the lists once at the end. */
    deleteContacts: build.mutation<{ deleted: number; failed: number }, string[]>({
      async queryFn(ids, _api, _extra, baseQuery) {
        let deleted = 0
        let failed = 0
        let lastError: FetchBaseQueryError | undefined
        for (const id of ids) {
          const res = await baseQuery({ url: `/contacts/${id}`, method: 'DELETE' })
          if (res.error) {
            failed++
            lastError = res.error
          } else deleted++
        }
        if (deleted === 0 && lastError) return { error: lastError }
        return { data: { deleted, failed } }
      },
      invalidatesTags: [{ type: 'Contacts', id: 'LIST' }, 'Invitations', 'Events'],
    }),
    importContacts: build.mutation<ImportPreview, { file: File; region?: string }>({
      query: ({ file, region }) => {
        const body = new FormData()
        body.append('file', file)
        if (region) body.append('region', region)
        // No Content-Type header: the browser sets the multipart boundary.
        return { url: '/contacts/import', method: 'POST', body }
      },
    }),
    commitImport: build.mutation<CommitImportResponse, CommitImportRequest>({
      query: ({ import_id, ...body }) => ({ url: `/contacts/import/${import_id}/commit`, method: 'POST', body }),
      invalidatesTags: [{ type: 'Contacts', id: 'LIST' }, { type: 'Tags', id: 'LIST' }],
    }),
    bulkTagContacts: build.mutation<{ affected: number }, BulkTagRequest>({
      query: (body) => ({ url: '/contacts/tags', method: 'POST', body }),
      invalidatesTags: [{ type: 'Contacts', id: 'LIST' }],
    }),
  }),
})

export const {
  useListContactsQuery,
  useCreateContactMutation,
  useUpdateContactMutation,
  useDeleteContactMutation,
  useDeleteContactsMutation,
  useImportContactsMutation,
  useCommitImportMutation,
  useBulkTagContactsMutation,
} = contactsApi

import { baseApi } from './baseApi'
import type { MessageTemplate, PreviewRequest, PreviewResult, SaveTemplateRequest, TemplateKind } from './types'

export const templatesApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    getTemplate: build.query<MessageTemplate, { event_id: string; kind: TemplateKind }>({
      query: ({ event_id, kind }) => `/events/${event_id}/templates/${kind}`,
      providesTags: (_r, _e, a) => [{ type: 'Templates', id: `${a.event_id}:${a.kind}` }],
    }),
    saveTemplate: build.mutation<MessageTemplate, SaveTemplateRequest>({
      query: ({ event_id, kind, ...body }) => ({ url: `/events/${event_id}/templates/${kind}`, method: 'PUT', body }),
      invalidatesTags: (_r, _e, a) => [{ type: 'Templates', id: `${a.event_id}:${a.kind}` }],
    }),
    /** Renders a (possibly unsaved) template for one guest. A mutation so each keystroke does not pollute the cache. */
    previewTemplate: build.mutation<PreviewResult, PreviewRequest>({
      query: ({ event_id, ...body }) => ({ url: `/events/${event_id}/preview`, method: 'POST', body }),
    }),
  }),
})

export const { useGetTemplateQuery, useSaveTemplateMutation, usePreviewTemplateMutation } = templatesApi

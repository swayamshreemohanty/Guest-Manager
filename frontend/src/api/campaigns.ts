import { baseApi } from './baseApi'
import type { Campaign, CreateCampaignRequest, CreateCampaignResult, ListResponse, MessageLog, RescheduleCampaignRequest, TemplateKind } from './types'

export const campaignsApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    listCampaigns: build.query<Campaign[], { event_id?: string } | void>({
      query: (a) => ({ url: '/campaigns', params: a && a.event_id ? { event_id: a.event_id } : undefined }),
      transformResponse: (res: ListResponse<Campaign>) => res.items ?? [],
      providesTags: [{ type: 'Campaigns', id: 'LIST' }],
    }),
    createCampaign: build.mutation<CreateCampaignResult, CreateCampaignRequest>({
      query: (body) => ({ url: '/campaigns', method: 'POST', body }),
      invalidatesTags: (_r, _e, a) => [
        { type: 'Campaigns', id: 'LIST' },
        { type: 'Messages', id: 'LIST' },
        { type: 'Invitations', id: a.event_id },
        { type: 'Contacts', id: 'LIST' },
      ],
    }),
    cancelCampaign: build.mutation<void, string>({
      query: (id) => ({ url: `/campaigns/${id}`, method: 'DELETE' }),
      invalidatesTags: [{ type: 'Campaigns', id: 'LIST' }, { type: 'Messages', id: 'LIST' }, 'Invitations', { type: 'Contacts', id: 'LIST' }],
    }),
    /** Move a campaign that has not started, or run it now (`run_now`). */
    rescheduleCampaign: build.mutation<Campaign, { id: string } & RescheduleCampaignRequest>({
      query: ({ id, ...body }) => ({ url: `/campaigns/${id}`, method: 'PATCH', body }),
      invalidatesTags: [{ type: 'Campaigns', id: 'LIST' }, { type: 'Messages', id: 'LIST' }],
    }),
    listMessages: build.query<MessageLog[], { event_id?: string; campaign_id?: string; invitation_id?: string }>({
      query: (params) => ({ url: '/messages', params }),
      transformResponse: (res: ListResponse<MessageLog>) => res.items ?? [],
      providesTags: [{ type: 'Messages', id: 'LIST' }],
    }),
    retryMessage: build.mutation<void, string>({
      query: (id) => ({ url: `/messages/${id}/retry`, method: 'POST' }),
      invalidatesTags: [{ type: 'Messages', id: 'LIST' }, { type: 'Campaigns', id: 'LIST' }],
    }),
    /** wa.me link with the personalised text (manual fallback). */
    getWhatsAppLink: build.mutation<{ url: string }, { invitation_id: string; kind?: TemplateKind }>({
      query: ({ invitation_id, kind }) => ({ url: `/invitations/${invitation_id}/whatsapp-link`, params: kind ? { kind } : undefined }),
    }),
  }),
})

export const {
  useListCampaignsQuery,
  useCreateCampaignMutation,
  useCancelCampaignMutation,
  useRescheduleCampaignMutation,
  useListMessagesQuery,
  useRetryMessageMutation,
  useGetWhatsAppLinkMutation,
} = campaignsApi

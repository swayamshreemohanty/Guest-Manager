import { withBase } from '@/app/basePath'
import { baseApi } from './baseApi'
import type { ListResponse, MediaAsset } from './types'

export const mediaApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    listMedia: build.query<MediaAsset[], void>({
      query: () => '/media',
      transformResponse: (res: ListResponse<MediaAsset>) => res.items ?? [],
      providesTags: [{ type: 'Media', id: 'LIST' }],
    }),
    uploadMedia: build.mutation<MediaAsset, File>({
      query: (file) => {
        const body = new FormData()
        body.append('file', file)
        return { url: '/media', method: 'POST', body }
      },
      invalidatesTags: [{ type: 'Media', id: 'LIST' }],
    }),
  }),
})

export const { useListMediaQuery, useUploadMediaMutation } = mediaApi

export const mediaFileUrl = (id: string) => withBase(`/api/v1/media/${id}/file`)

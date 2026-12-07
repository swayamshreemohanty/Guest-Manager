import { withBase } from '@/app/basePath'
import { baseApi } from './baseApi'
import type { AppSettings, DeviceList, WhatsAppDevice } from './types'

export const whatsappApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    listDevices: build.query<DeviceList, void>({
      query: () => '/channels/whatsapp/devices',
      providesTags: [{ type: 'Devices', id: 'LIST' }],
    }),
    createDevice: build.mutation<WhatsAppDevice, { label?: string }>({
      query: (body) => ({ url: '/channels/whatsapp/devices', method: 'POST', body }),
      invalidatesTags: [{ type: 'Devices', id: 'LIST' }],
    }),
    updateDevice: build.mutation<WhatsAppDevice, { id: string; label?: string; is_default?: boolean }>({
      query: ({ id, ...body }) => ({ url: `/channels/whatsapp/devices/${id}`, method: 'PATCH', body }),
      invalidatesTags: [{ type: 'Devices', id: 'LIST' }],
    }),
    setDevicePaused: build.mutation<WhatsAppDevice, { id: string; paused: boolean }>({
      query: ({ id, paused }) => ({ url: `/channels/whatsapp/devices/${id}/${paused ? 'pause' : 'resume'}`, method: 'POST' }),
      invalidatesTags: [{ type: 'Devices', id: 'LIST' }],
    }),
    unlinkDevice: build.mutation<void, string>({
      query: (id) => ({ url: `/channels/whatsapp/devices/${id}`, method: 'DELETE' }),
      invalidatesTags: [{ type: 'Devices', id: 'LIST' }],
    }),
    /** Admin kill switch: pauses every queued send immediately. */
    setKillSwitch: build.mutation<AppSettings, boolean>({
      query: (paused) => ({ url: '/channels/whatsapp/kill-switch', method: 'PUT', body: { paused } }),
      invalidatesTags: ['Settings', { type: 'Devices', id: 'LIST' }],
    }),
  }),
})

export const {
  useListDevicesQuery,
  useCreateDeviceMutation,
  useUpdateDeviceMutation,
  useSetDevicePausedMutation,
  useUnlinkDeviceMutation,
  useSetKillSwitchMutation,
} = whatsappApi

/** Server-Sent Events URL for the QR pairing stream. */
export const pairStreamUrl = (deviceId: string) => withBase(`/api/v1/channels/whatsapp/devices/${deviceId}/qr`)

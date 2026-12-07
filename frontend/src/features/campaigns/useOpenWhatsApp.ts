import { useGetWhatsAppLinkMutation } from '@/api/campaigns'
import type { TemplateKind } from '@/api/types'
import { useAppDispatch } from '@/store'
import { errorToast } from '@/store/uiSlice'

/** Opens the personalised wa.me link for an invitation in a new tab (manual-send fallback). */
export function useOpenWhatsApp() {
  const dispatch = useAppDispatch()
  const [getLink] = useGetWhatsAppLinkMutation()
  return async (invitationId: string, kind: TemplateKind) => {
    // Open the tab synchronously so the browser does not treat it as a blocked popup.
    const w = window.open('', '_blank')
    try {
      const { url } = await getLink({ invitation_id: invitationId, kind }).unwrap()
      if (w) w.location.href = url
      else window.location.href = url
    } catch (e) {
      w?.close()
      dispatch(errorToast('Could not build the WhatsApp link', e))
    }
  }
}

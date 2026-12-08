import { useEffect } from 'react'
import { AnimatePresence, motion, useReducedMotion } from 'framer-motion'
import { CheckCircle2, AlertCircle, Info, X } from 'lucide-react'
import { useAppDispatch, useAppSelector } from '@/store'
import { dismissToast, type Toast } from '@/store/uiSlice'
import { cn } from '@/lib/utils'

function ToastItem({ toast }: { toast: Toast }) {
  const dispatch = useAppDispatch()
  const reduce = useReducedMotion()
  useEffect(() => {
    const t = setTimeout(() => dispatch(dismissToast(toast.id)), 4500)
    return () => clearTimeout(t)
  }, [dispatch, toast.id])

  const Icon = toast.variant === 'success' ? CheckCircle2 : toast.variant === 'error' ? AlertCircle : Info
  return (
    <motion.div
      layout={!reduce}
      initial={reduce ? false : { opacity: 0, y: 16, scale: 0.98 }}
      animate={{ opacity: 1, y: 0, scale: 1 }}
      exit={reduce ? { opacity: 0 } : { opacity: 0, x: 40 }}
      role="status"
      className={cn(
        'pointer-events-auto flex w-80 items-start gap-3 rounded-lg border bg-ivory-50 p-4 shadow-card',
        toast.variant === 'success' && 'border-leaf/40',
        toast.variant === 'error' && 'border-destructive/40',
        toast.variant === 'default' && 'border-gold/50',
      )}
    >
      <Icon
        className={cn(
          'mt-0.5 h-5 w-5 shrink-0',
          toast.variant === 'success' ? 'text-leaf' : toast.variant === 'error' ? 'text-destructive' : 'text-gold-700',
        )}
      />
      <div className="flex-1">
        <p className="text-sm font-semibold text-maroon-900">{toast.title}</p>
        {toast.description && <p className="mt-0.5 text-sm text-muted-foreground">{toast.description}</p>}
      </div>
      <button className="text-maroon/60 hover:text-maroon" onClick={() => dispatch(dismissToast(toast.id))} aria-label="Dismiss">
        <X className="h-4 w-4" />
      </button>
    </motion.div>
  )
}

export function Toaster() {
  const toasts = useAppSelector((s) => s.ui.toasts)
  return (
    <div className="pointer-events-none fixed bottom-[calc(4.5rem+env(safe-area-inset-bottom))] left-4 right-4 z-[100] lg:bottom-4 lg:left-auto flex flex-col gap-2">
      <AnimatePresence initial={false}>
        {toasts.map((t) => (
          <ToastItem key={t.id} toast={t} />
        ))}
      </AnimatePresence>
    </div>
  )
}

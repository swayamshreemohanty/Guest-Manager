import type { ReactNode } from 'react'
import { motion, useReducedMotion } from 'framer-motion'

export function PageTransition({ children }: { children: ReactNode }) {
  const reduce = useReducedMotion()
  return (
    <motion.div
      initial={reduce ? false : { opacity: 0, y: 12 }}
      animate={{ opacity: 1, y: 0 }}
      exit={reduce ? { opacity: 1 } : { opacity: 0, y: -8 }}
      transition={{ duration: reduce ? 0 : 0.28, ease: 'easeOut' }}
    >
      {children}
    </motion.div>
  )
}

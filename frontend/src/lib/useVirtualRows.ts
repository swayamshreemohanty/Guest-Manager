import { useRef } from 'react'
import { useVirtualizer } from '@tanstack/react-virtual'

/**
 * Row virtualisation for a <table> inside a scroll container: render only `items`
 * between a top and bottom spacer row of `paddingTop` / `paddingBottom` px.
 */
export function useVirtualRows<T extends HTMLElement = HTMLDivElement>(count: number, estimateSize = 52, overscan = 12) {
  const parentRef = useRef<T>(null)
  const virtualizer = useVirtualizer({
    count,
    getScrollElement: () => parentRef.current,
    estimateSize: () => estimateSize,
    overscan,
  })
  const items = virtualizer.getVirtualItems()
  const paddingTop = items.length ? items[0].start : 0
  const paddingBottom = items.length ? virtualizer.getTotalSize() - items[items.length - 1].end : 0
  return { parentRef, virtualizer, items, paddingTop, paddingBottom }
}

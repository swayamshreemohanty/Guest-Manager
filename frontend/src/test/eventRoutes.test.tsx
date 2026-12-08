import { describe, expect, it } from 'vitest'
import type { RouteObject } from 'react-router-dom'
import { routes } from '@/app/router'

const paths = (rs: RouteObject[] | undefined, prefix = ''): string[] =>
  (rs ?? []).flatMap((r) => {
    const p = r.path ? `${prefix}/${r.path}`.replace(/\/+/g, '/') : prefix
    return [...(r.path ? [p] : []), ...paths(r.children, p)]
  })

describe('event routes', () => {
  it('has Guests and Calls tabs under an event', () => {
    const all = paths(routes)
    expect(all).toContain('/events/:id/guests')
    expect(all).toContain('/events/:id/calls')
  })
})

import type { ImportOverride, PreviewRow } from '@/api/types'

/** Local edits to one preview row before committing. */
export interface RowEdit {
  full_name?: string
  region?: string
  skip?: boolean
}

export type RowEdits = Record<number, RowEdit>

export type RowStatus = 'valid' | 'invalid' | 'duplicate' | 'existing'

export function rowStatus(row: PreviewRow): RowStatus {
  if (!row.valid) return 'invalid'
  if (row.duplicate) return 'duplicate'
  if (row.existing) return 'existing'
  return 'valid'
}

/** Builds commit overrides containing only what actually differs from the preview. */
export function buildOverrides(rows: PreviewRow[], edits: RowEdits): ImportOverride[] {
  const out: ImportOverride[] = []
  for (const row of rows) {
    const edit = edits[row.index]
    if (!edit) continue
    const o: ImportOverride = { index: row.index }
    const name = edit.full_name?.trim()
    if (name && name !== row.full_name) o.full_name = name
    if (edit.region && !row.valid) o.region = edit.region
    if (edit.skip) o.skip = true
    if (Object.keys(o).length > 1) out.push(o)
  }
  return out
}

/** Rows that will become (or update) a contact: not skipped, not a merged duplicate, and valid or re-parsed with a new region. */
export function countToSave(rows: PreviewRow[], edits: RowEdits): number {
  return rows.filter((r) => {
    const e = edits[r.index]
    if (e?.skip || r.duplicate) return false
    return r.valid || !!e?.region
  }).length
}

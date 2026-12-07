import type { PreviewRow } from '@/api/types'
import { RegionSelect } from '@/components/RegionSelect'
import { Badge } from '@/components/ui/badge'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { flagEmoji } from '@/lib/regions'
import { useVirtualRows } from '@/lib/useVirtualRows'
import { cn } from '@/lib/utils'
import { rowStatus, type RowEdit, type RowEdits } from './importOverrides'

function StatusBadge({ row, edit }: { row: PreviewRow; edit?: RowEdit }) {
  switch (rowStatus(row)) {
    case 'invalid':
      return (
        <span className="flex flex-col gap-0.5">
          <Badge variant="outline" className="w-fit border-destructive/50 text-destructive">
            Invalid
          </Badge>
          <span className="text-xs text-destructive/80">{edit?.region ? `Will retry as ${edit.region}` : row.error}</span>
        </span>
      )
    case 'duplicate':
      return <Badge variant="marigold">Duplicate in file</Badge>
    case 'existing':
      return <Badge variant="gold">Already saved</Badge>
    default:
      return <Badge variant="leaf">Valid</Badge>
  }
}

/** Virtualised preview of an uploaded file with inline name edit, skip and per-row region override. */
export function ImportPreviewTable({
  rows,
  edits,
  onEdit,
}: {
  rows: PreviewRow[]
  edits: RowEdits
  onEdit: (index: number, patch: RowEdit) => void
}) {
  const { parentRef, items, paddingTop, paddingBottom, virtualizer } = useVirtualRows(rows.length, 56)

  return (
    <div ref={parentRef} className="max-h-[45vh] overflow-auto rounded-md border border-gold/40">
      <table className="w-full min-w-[720px] caption-bottom text-sm">
        <TableHeader className="sticky top-0 z-10 bg-ivory-50">
          <TableRow className="hover:bg-transparent">
            <TableHead className="w-14">Skip</TableHead>
            <TableHead className="w-14">Row</TableHead>
            <TableHead>Name</TableHead>
            <TableHead>Phone</TableHead>
            <TableHead>Status</TableHead>
            <TableHead className="w-28">Country</TableHead>
          </TableRow>
        </TableHeader>
        <tbody>
          {paddingTop > 0 && (
            <tr>
              <td style={{ height: paddingTop }} colSpan={6} />
            </tr>
          )}
          {items.map((vi) => {
            const row = rows[vi.index]
            const edit = edits[row.index]
            const skipped = !!edit?.skip
            return (
              <TableRow key={row.index} data-index={vi.index} ref={virtualizer.measureElement} className={cn(skipped && 'opacity-50')}>
                <TableCell className="py-2">
                  <Checkbox
                    checked={skipped}
                    onCheckedChange={(v) => onEdit(row.index, { skip: v === true })}
                    aria-label={`Skip row ${row.row}`}
                  />
                </TableCell>
                <TableCell className="py-2 text-xs text-muted-foreground">{row.row}</TableCell>
                <TableCell className="py-2">
                  <Input
                    className="h-8 min-w-[10rem]"
                    value={edit?.full_name ?? row.full_name}
                    onChange={(e) => onEdit(row.index, { full_name: e.target.value })}
                    aria-label={`Name in row ${row.row}`}
                  />
                </TableCell>
                <TableCell className="whitespace-nowrap py-2">
                  {row.valid ? (
                    <span>
                      <span aria-hidden="true">{flagEmoji(row.phone_region)}</span> {row.international}
                    </span>
                  ) : (
                    <span className="text-muted-foreground">{row.raw_phone || '—'}</span>
                  )}
                </TableCell>
                <TableCell className="py-2">
                  <StatusBadge row={row} edit={edit} />
                </TableCell>
                <TableCell className="py-2">
                  {!row.valid && (
                    <RegionSelect
                      compact
                      value={edit?.region}
                      placeholder="Retry as…"
                      onValueChange={(region) => onEdit(row.index, { region })}
                      aria-label={`Country for row ${row.row}`}
                    />
                  )}
                </TableCell>
              </TableRow>
            )
          })}
          {paddingBottom > 0 && (
            <tr>
              <td style={{ height: paddingBottom }} colSpan={6} />
            </tr>
          )}
        </tbody>
      </table>
    </div>
  )
}

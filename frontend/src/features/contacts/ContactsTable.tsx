import { useMemo } from 'react'
import { flexRender, getCoreRowModel, useReactTable, type ColumnDef, type RowSelectionState, type Updater } from '@tanstack/react-table'
import type { Contact } from '@/api/types'
import { TagChip } from '@/components/TagChip'
import { Badge } from '@/components/ui/badge'
import { Checkbox } from '@/components/ui/checkbox'
import { TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { flagEmoji } from '@/lib/regions'
import { useVirtualRows } from '@/lib/useVirtualRows'
import { useAppDispatch, useAppSelector } from '@/store'
import { deselectContacts, selectContacts } from '@/store/selectionSlice'
import { DisplayNameCell } from './DisplayNameCell'

const SOURCE_LABEL: Record<Contact['source'], string> = { vcf: 'vCard', csv: 'CSV', xlsx: 'Excel', google: 'Google', manual: 'Manual' }

const columns: ColumnDef<Contact>[] = [
  {
    id: 'select',
    header: ({ table }) => (
      <Checkbox
        checked={table.getIsAllRowsSelected() ? true : table.getIsSomeRowsSelected() ? 'indeterminate' : false}
        onCheckedChange={(v) => table.toggleAllRowsSelected(v === true)}
        aria-label="Select all shown contacts"
      />
    ),
    cell: ({ row }) => (
      <Checkbox checked={row.getIsSelected()} onCheckedChange={(v) => row.toggleSelected(v === true)} aria-label={`Select ${row.original.full_name}`} />
    ),
    size: 44,
  },
  { accessorKey: 'full_name', header: 'Name', cell: ({ getValue }) => <span className="font-medium text-maroon-900">{getValue<string>()}</span> },
  {
    accessorKey: 'international',
    header: 'Phone',
    cell: ({ row }) => (
      <span className="whitespace-nowrap">
        <span aria-hidden="true">{flagEmoji(row.original.phone_region)}</span> {row.original.international}
      </span>
    ),
  },
  { id: 'display', header: 'Display name', cell: ({ row }) => <DisplayNameCell contact={row.original} /> },
  {
    id: 'tags',
    header: 'Tags',
    cell: ({ row }) => (
      <div className="flex flex-wrap gap-1">
        {row.original.tags.map((t) => (
          <TagChip key={t.id} tag={t} />
        ))}
      </div>
    ),
  },
  { accessorKey: 'source', header: 'Source', cell: ({ row }) => <Badge variant="muted">{SOURCE_LABEL[row.original.source] ?? row.original.source}</Badge> },
]

/** Virtualised contacts table; selection lives in the global `selection` slice so it survives filtering. */
export function ContactsTable({ contacts }: { contacts: Contact[] }) {
  const dispatch = useAppDispatch()
  const selectedIds = useAppSelector((s) => s.selection.contactIds)

  const rowSelection = useMemo<RowSelectionState>(() => Object.fromEntries(selectedIds.map((id) => [id, true])), [selectedIds])

  const onRowSelectionChange = (updater: Updater<RowSelectionState>) => {
    const next = typeof updater === 'function' ? updater(rowSelection) : updater
    const visible = contacts.map((c) => c.id)
    dispatch(selectContacts(visible.filter((id) => next[id])))
    dispatch(deselectContacts(visible.filter((id) => !next[id])))
  }

  const table = useReactTable({
    data: contacts,
    columns,
    getRowId: (c) => c.id,
    getCoreRowModel: getCoreRowModel(),
    state: { rowSelection },
    enableRowSelection: true,
    onRowSelectionChange,
  })

  const rows = table.getRowModel().rows
  const { parentRef, items, paddingTop, paddingBottom, virtualizer } = useVirtualRows(rows.length, 53)
  const colCount = columns.length

  return (
    <div ref={parentRef} className="max-h-[calc(100dvh-20rem)] min-h-[16rem] overflow-auto">
      <table className="rtable w-full caption-bottom text-sm md:min-w-[760px]">
        <TableHeader className="sticky top-0 z-10 bg-ivory-50 shadow-[0_1px_0_rgba(201,162,39,0.4)]">
          {table.getHeaderGroups().map((hg) => (
            <TableRow key={hg.id} className="hover:bg-transparent">
              {hg.headers.map((h) => (
                <TableHead key={h.id} style={h.column.id === 'select' ? { width: 44 } : undefined}>
                  {flexRender(h.column.columnDef.header, h.getContext())}
                </TableHead>
              ))}
            </TableRow>
          ))}
        </TableHeader>
        <tbody>
          {paddingTop > 0 && (
            <tr className="rtable-spacer">
              <td style={{ height: paddingTop }} colSpan={colCount} />
            </tr>
          )}
          {items.map((vi) => {
            const row = rows[vi.index]
            return (
              <TableRow key={row.id} data-index={vi.index} ref={virtualizer.measureElement} data-state={row.getIsSelected() ? 'selected' : undefined}>
                {row.getVisibleCells().map((cell) => (
                  <TableCell key={cell.id} className="py-2.5" data-label={typeof cell.column.columnDef.header === 'string' ? cell.column.columnDef.header : undefined}>
                    {flexRender(cell.column.columnDef.cell, cell.getContext())}
                  </TableCell>
                ))}
              </TableRow>
            )
          })}
          {paddingBottom > 0 && (
            <tr className="rtable-spacer">
              <td style={{ height: paddingBottom }} colSpan={colCount} />
            </tr>
          )}
        </tbody>
      </table>
    </div>
  )
}

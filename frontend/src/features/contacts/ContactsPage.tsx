import { useState } from 'react'
import { Contact as ContactIcon, HelpCircle, Search } from 'lucide-react'
import { useListContactsQuery } from '@/api/contacts'
import { useListTagsQuery } from '@/api/tags'
import { EmptyState, ErrorNote, LoadingNote } from '@/components/StateNote'
import { PageHeader } from '@/components/PageHeader'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { useDebouncedValue } from '@/lib/useDebouncedValue'
import { useAppSelector } from '@/store'
import { AddContactDialog } from './AddContactDialog'
import { BulkActionBar } from './BulkActionBar'
import { ContactsTable } from './ContactsTable'
import { DisplayNameTutorial, hasSeenDisplayNameTutorial } from './DisplayNameTutorial'
import { ImportDialog } from './ImportDialog'

const ALL = 'all'

export default function ContactsPage() {
  const [search, setSearch] = useState('')
  const [tagId, setTagId] = useState(ALL)
  const [tutorialOpen, setTutorialOpen] = useState(false)
  const q = useDebouncedValue(search.trim(), 300)
  const selectedIds = useAppSelector((s) => s.selection.contactIds)
  const { data: tags = [] } = useListTagsQuery()
  const { data, isLoading, isFetching, error } = useListContactsQuery({ q, tag_id: tagId === ALL ? undefined : tagId, page_size: 1000 })
  const contacts = data?.items ?? []
  const filtered = !!q || tagId !== ALL

  return (
    <>
      <PageHeader
        title="Contacts"
        description="Everyone you might invite, imported from your phone or a spreadsheet."
        actions={
          <>
            <Button variant="ghost" onClick={() => setTutorialOpen(true)}>
              <HelpCircle /> Display names
            </Button>
            <ImportDialog onImported={() => !hasSeenDisplayNameTutorial() && setTutorialOpen(true)} />
            <AddContactDialog />
          </>
        }
      />

      <div className="mb-4 flex flex-col gap-3 sm:flex-row sm:items-center">
        <div className="relative flex-1">
          <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
          <Input className="pl-9" placeholder="Search name or phone" value={search} onChange={(e) => setSearch(e.target.value)} aria-label="Search contacts" />
        </div>
        <Select value={tagId} onValueChange={setTagId}>
          <SelectTrigger className="sm:w-56" aria-label="Filter by tag">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value={ALL}>All tags</SelectItem>
            {tags.map((t) => (
              <SelectItem key={t.id} value={t.id}>
                {t.name}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <p className="text-sm text-muted-foreground sm:w-40 sm:text-right" aria-live="polite">
          {isFetching && !isLoading ? 'Searching…' : `${contacts.length}${data && data.total > contacts.length ? ` of ${data.total}` : ''} contacts`}
        </p>
      </div>

      <DisplayNameTutorial open={tutorialOpen} onOpenChange={setTutorialOpen} />

      <BulkActionBar selectedIds={selectedIds} />

      <Card>
        <CardContent className="p-0">
          {isLoading ? (
            <LoadingNote>Loading contacts…</LoadingNote>
          ) : error ? (
            <ErrorNote error={error} />
          ) : contacts.length === 0 ? (
            <EmptyState
              icon={ContactIcon}
              title={filtered ? 'No contacts match.' : 'No contacts yet.'}
              description={filtered ? 'Try another search or tag.' : 'Import a .vcf, .csv or .xlsx file, or add someone by hand.'}
            />
          ) : (
            <ContactsTable contacts={contacts} />
          )}
        </CardContent>
      </Card>
    </>
  )
}

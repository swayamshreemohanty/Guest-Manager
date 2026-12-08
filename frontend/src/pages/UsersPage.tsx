import { useState } from 'react'
import { Controller, useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { motion, useReducedMotion } from 'framer-motion'
import { Check, Copy, KeyRound, UserPlus } from 'lucide-react'
import type { User } from '@/api/types'
import {
  useCreateUserMutation,
  useListUsersQuery,
  useResetUserPasswordMutation,
  useUpdateUserMutation,
} from '@/api/users'
import { ErrorNote, LoadingNote } from '@/components/StateNote'
import { PageHeader } from '@/components/PageHeader'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { useAppDispatch, useAppSelector } from '@/store'
import { pushToast, errorToast } from '@/store/uiSlice'

const createSchema = z.object({
  name: z.string().trim().min(1, 'Name is required'),
  email: z.string().trim().email('Enter a valid email'),
  password: z.string().min(8, 'At least 8 characters'),
  role: z.enum(['admin', 'user']),
})
type CreateForm = z.infer<typeof createSchema>

function AddUserDialog() {
  const dispatch = useAppDispatch()
  const [open, setOpen] = useState(false)
  const [createUser, { isLoading }] = useCreateUserMutation()
  const {
    register,
    handleSubmit,
    control,
    reset,
    formState: { errors },
  } = useForm<CreateForm>({
    resolver: zodResolver(createSchema),
    defaultValues: { name: '', email: '', password: '', role: 'user' },
  })

  const onSubmit = handleSubmit(async (values) => {
    try {
      await createUser(values).unwrap()
      dispatch(pushToast({ title: 'User added', description: `${values.name} can now sign in.`, variant: 'success' }))
      reset()
      setOpen(false)
    } catch (e) {
      dispatch(errorToast('Could not add user', e))
    }
  })

  return (
    <Dialog
      open={open}
      onOpenChange={(o) => {
        setOpen(o)
        if (!o) reset()
      }}
    >
      <DialogTrigger asChild>
        <Button>
          <UserPlus /> Add user
        </Button>
      </DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Add a user</DialogTitle>
          <DialogDescription>Family members get the User role; Admins can manage users, events and settings.</DialogDescription>
        </DialogHeader>
        <form onSubmit={onSubmit} className="space-y-4" noValidate>
          <div className="space-y-2">
            <Label htmlFor="new-name">Name</Label>
            <Input id="new-name" {...register('name')} />
            {errors.name && <p className="text-xs text-destructive">{errors.name.message}</p>}
          </div>
          <div className="space-y-2">
            <Label htmlFor="new-email">Email</Label>
            <Input id="new-email" type="email" autoComplete="off" {...register('email')} />
            {errors.email && <p className="text-xs text-destructive">{errors.email.message}</p>}
          </div>
          <div className="space-y-2">
            <Label htmlFor="new-password">Temporary password</Label>
            <Input id="new-password" type="password" autoComplete="new-password" {...register('password')} />
            {errors.password && <p className="text-xs text-destructive">{errors.password.message}</p>}
          </div>
          <div className="space-y-2">
            <Label htmlFor="new-role">Role</Label>
            <Controller
              control={control}
              name="role"
              render={({ field }) => (
                <Select value={field.value} onValueChange={field.onChange}>
                  <SelectTrigger id="new-role">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="user">User</SelectItem>
                    <SelectItem value="admin">Admin</SelectItem>
                  </SelectContent>
                </Select>
              )}
            />
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => setOpen(false)}>
              Cancel
            </Button>
            <Button type="submit" disabled={isLoading}>
              {isLoading ? 'Adding…' : 'Add user'}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}

function ResetPasswordDialog({ user }: { user: User }) {
  const dispatch = useAppDispatch()
  const [open, setOpen] = useState(false)
  const [temporary, setTemporary] = useState<string | null>(null)
  const [copied, setCopied] = useState(false)
  const [resetPassword, { isLoading }] = useResetUserPasswordMutation()

  const onReset = async () => {
    try {
      const res = await resetPassword(user.id).unwrap()
      setTemporary(res.temporary_password)
    } catch (e) {
      dispatch(errorToast('Could not reset password', e))
    }
  }

  const onCopy = async () => {
    if (!temporary) return
    try {
      await navigator.clipboard.writeText(temporary)
      setCopied(true)
      setTimeout(() => setCopied(false), 2000)
    } catch {
      dispatch(pushToast({ title: 'Copy failed', description: 'Select the password and copy it by hand.', variant: 'error' }))
    }
  }

  return (
    <Dialog
      open={open}
      onOpenChange={(o) => {
        setOpen(o)
        if (!o) {
          setTemporary(null)
          setCopied(false)
        }
      }}
    >
      <DialogTrigger asChild>
        <Button size="sm" variant="outline" aria-label={`Reset password for ${user.name}`}>
          <KeyRound /> Reset password
        </Button>
      </DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Reset password for {user.name}</DialogTitle>
          <DialogDescription>
            {temporary
              ? 'Give this temporary password to them privately. It is shown only once; they should change it in Settings after signing in.'
              : `This replaces ${user.email}'s current password with a new temporary one. Their old password stops working at once.`}
          </DialogDescription>
        </DialogHeader>
        {temporary && (
          <div className="flex items-center gap-2">
            <Input
              readOnly
              value={temporary}
              aria-label="Temporary password"
              className="font-mono"
              onFocus={(e) => e.currentTarget.select()}
            />
            <Button type="button" variant="outline" onClick={onCopy} aria-label="Copy temporary password">
              {copied ? <Check /> : <Copy />} {copied ? 'Copied' : 'Copy'}
            </Button>
          </div>
        )}
        <DialogFooter>
          {temporary ? (
            <Button type="button" onClick={() => setOpen(false)}>
              Done
            </Button>
          ) : (
            <>
              <Button type="button" variant="outline" onClick={() => setOpen(false)}>
                Cancel
              </Button>
              <Button type="button" onClick={onReset} disabled={isLoading}>
                {isLoading ? 'Resetting…' : 'Reset password'}
              </Button>
            </>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

function UserRow({ user, index, isSelf }: { user: User; index: number; isSelf: boolean }) {
  const dispatch = useAppDispatch()
  const reduce = useReducedMotion()
  const [updateUser, { isLoading }] = useUpdateUserMutation()
  const active = user.is_active !== false

  const patch = async (body: Partial<Pick<User, 'role' | 'is_active'>>, success: string) => {
    try {
      await updateUser({ id: user.id, ...body }).unwrap()
      dispatch(pushToast({ title: success, variant: 'success' }))
    } catch (e) {
      dispatch(errorToast('Update failed', e))
    }
  }

  return (
    <motion.tr
      initial={reduce ? false : { opacity: 0, y: 6 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ delay: reduce ? 0 : index * 0.03 }}
      className="border-b border-gold/20 transition-colors hover:bg-gold-50/60"
    >
      <TableCell className="font-medium text-maroon-900">
        {user.name} {isSelf && <span className="text-xs text-muted-foreground">(you)</span>}
      </TableCell>
      <TableCell data-label="Email" className="text-muted-foreground">{user.email}</TableCell>
      <TableCell data-label="Role">
        <Select
          value={user.role}
          disabled={isSelf || isLoading}
          onValueChange={(role) => patch({ role: role as User['role'] }, `${user.name} is now ${role === 'admin' ? 'an Admin' : 'a User'}`)}
        >
          <SelectTrigger className="h-8 w-28" aria-label={`Role for ${user.name}`}>
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="user">User</SelectItem>
            <SelectItem value="admin">Admin</SelectItem>
          </SelectContent>
        </Select>
      </TableCell>
      <TableCell data-label="Status">{active ? <Badge variant="leaf">Active</Badge> : <Badge variant="muted">Deactivated</Badge>}</TableCell>
      <TableCell className="flex-wrap justify-end gap-2 text-right md:whitespace-nowrap">
        {!isSelf && <ResetPasswordDialog user={user} />}
        <Button
          size="sm"
          variant="outline"
          disabled={isSelf || isLoading}
          onClick={() => patch({ is_active: !active }, active ? `${user.name} deactivated` : `${user.name} reactivated`)}
        >
          {active ? 'Deactivate' : 'Reactivate'}
        </Button>
      </TableCell>
    </motion.tr>
  )
}

export default function UsersPage() {
  const me = useAppSelector((s) => s.auth.user)
  const { data: users, isLoading, error } = useListUsersQuery()

  return (
    <>
      <PageHeader title="Users" description="Who can sign in, and with which role." actions={<AddUserDialog />} />
      <Card>
        <CardContent className="p-0">
          {isLoading ? (
            <LoadingNote>Loading users…</LoadingNote>
          ) : error ? (
            <ErrorNote error={error} />
          ) : !users?.length ? (
            <p className="p-6 text-sm text-muted-foreground">No users yet.</p>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Name</TableHead>
                  <TableHead>Email</TableHead>
                  <TableHead>Role</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead className="text-right">Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {users.map((u, i) => (
                  <UserRow key={u.id} user={u} index={i} isSelf={u.id === me?.id} />
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>
    </>
  )
}

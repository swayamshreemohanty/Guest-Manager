// Request/response types — keep in step with the Go DTOs (snake_case JSON).

export type Role = 'admin' | 'user'

export interface User {
  id: string
  name: string
  email: string
  role: Role
  is_active?: boolean
  created_at?: string
  updated_at?: string
}

export interface ApiErrorBody {
  error: { code: string; message: string }
}

export type CallOutcome = 'reached' | 'in_person' | 'no_answer' | 'busy' | 'wrong_number' | 'call_back_later'

/** An invited guest with a summary of the calls made to them. */
export interface CallGuest {
  invitation_id: string
  full_name: string
  display_name: string
  phone_e164: string
  international: string
  status: string
  rsvp: string
  call_count: number
  last_called_at: string | null
  last_outcome: CallOutcome | ''
  needs_call: boolean
}

export interface CallLog {
  id: string
  invitation_id: string
  outcome: CallOutcome
  note: string
  called_at: string
}

export interface ListResponse<T> {
  items: T[]
}

export interface LoginRequest {
  email: string
  password: string
}

export interface LoginResponse {
  user: User
}

export interface ChangePasswordRequest {
  current_password: string
  new_password: string
}

export interface CreateUserRequest {
  name: string
  email: string
  password: string
  role: Role
}

export interface UpdateUserRequest {
  id: string
  name?: string
  role?: Role
  is_active?: boolean
}

export interface ResetPasswordResponse {
  temporary_password: string
}

export interface AppSettings {
  default_region: string
  timezone: string
  send_rate_per_hour: number
  quiet_hours_start: string
  quiet_hours_end: string
  /** Admin kill switch; changed only through /channels/whatsapp/kill-switch. */
  sending_paused?: boolean
}

// ---- Day 2: contacts, tags, events, invitations ----

export interface Tag {
  id: string
  name: string
  colour: string
}

export type ContactSource = 'vcf' | 'csv' | 'xlsx' | 'google' | 'manual'

export type InvitationStatus = 'draft' | 'queued' | 'sent' | 'delivered' | 'read' | 'failed' | 'skipped'

export type Rsvp = 'pending' | 'attending' | 'declined'

export interface ContactInvitation {
  id: string
  display_name: string
  status: InvitationStatus
  /** When the guest was added to the event (RFC3339). */
  created_at: string
}

export interface Contact {
  id: string
  full_name: string
  phone_e164: string
  phone_region: string
  /** Formatted for display, e.g. "+91 98765 43210". */
  international: string
  email: string | null
  default_display_name: string | null
  source: ContactSource
  notes: string | null
  tags: Tag[]
  created_at: string
  /** Only present when the list was requested with event_id. */
  invitation?: ContactInvitation | null
  /** Names of OTHER users who invited the same phone to this event (event_id lists only). */
  also_invited_by?: string[]
}

export interface ContactListParams {
  q?: string
  tag_id?: string
  event_id?: string
  invited?: 'yes' | 'no'
  page?: number
  page_size?: number
}

export interface ContactListResponse {
  items: Contact[]
  total: number
}

export interface CreateContactRequest {
  full_name: string
  phone: string
  region?: string
  email?: string
  default_display_name?: string
}

export interface UpdateContactRequest {
  id: string
  full_name?: string
  default_display_name?: string
  email?: string
  notes?: string
  phone?: string
  region?: string
}

export interface PreviewRow {
  /** Position in rows[]; used in commit overrides. */
  index: number
  /** Line / card number in the source file. */
  row: number
  full_name: string
  email?: string
  raw_phone: string
  phone_e164: string
  phone_region: string
  international: string
  valid: boolean
  error?: string
  /** Same number earlier in this file (will be merged). */
  duplicate: boolean
  /** Already in my contacts (will be updated, not duplicated). */
  existing: boolean
}

export interface ImportSummary {
  total: number
  valid: number
  invalid: number
  duplicates: number
  existing: number
}

export interface ImportPreview {
  import_id: string
  filename: string
  source: ContactSource
  region: string
  rows: PreviewRow[]
  summary: ImportSummary
}

export interface ImportOverride {
  index: number
  full_name?: string
  region?: string
  skip?: boolean
}

export interface CommitImportRequest {
  import_id: string
  overrides?: ImportOverride[]
  tag_names?: string[]
}

export interface CommitImportResponse {
  created: number
  updated: number
  skipped: number
  invalid: number
}

export interface BulkTagRequest {
  contact_ids: string[]
  tag_id: string
  action: 'add' | 'remove'
}

export type EventType = 'engagement' | 'marriage' | 'reception' | 'other'

export interface GuestEvent {
  id: string
  slug: string
  name: string
  type: EventType
  /** RFC3339 UTC. */
  starts_at: string
  /** RFC3339 UTC. */
  ends_at: string
  timezone: string
  venue_name: string
  venue_address: string
  map_url: string
  dress_code: string
  description: string
  my_guest_count: number
}

export interface EventInput {
  name: string
  type: EventType
  starts_at: string
  ends_at: string
  timezone?: string
  venue_name?: string
  venue_address?: string
  map_url?: string
  dress_code?: string
  description?: string
  slug?: string
}

export interface Invitation {
  id: string
  event_id: string
  contact_id: string
  full_name: string
  phone_e164: string
  international: string
  display_name: string
  status: InvitationStatus
  rsvp: Rsvp
  party_size: number
  also_invited_by: string[]
  /** When the guest was added to the event (RFC3339). */
  created_at: string
}

export interface GuestEntry {
  contact_id: string
  display_name: string
}

export interface SaveGuestsRequest {
  event_id: string
  guests: GuestEntry[]
  remove_contact_ids?: string[]
}

export interface SaveGuestsResponse {
  added: number
  updated: number
  removed: number
  kept_not_draft: number
}

export interface UpdateInvitationRequest {
  id: string
  event_id: string
  display_name?: string
  rsvp?: Rsvp
  party_size?: number
}

// --- Templates, media, WhatsApp, campaigns ---

export type TemplateKind = 'invite' | 'reminder'

export interface MessageTemplate {
  id: string
  event_id: string
  kind: TemplateKind
  channel: string
  body: string
  include_image: boolean
  include_calendar: boolean
  /** True when nothing is saved yet and this is the built-in default. */
  is_default: boolean
  updated_at: string | null
}

export interface SaveTemplateRequest {
  event_id: string
  kind: TemplateKind
  body: string
  include_image: boolean
  include_calendar: boolean
}

export interface PreviewRequest {
  event_id: string
  kind: TemplateKind
  body?: string
  invitation_id?: string
  display_name?: string
}

export interface PreviewResult {
  text: string
  length: number
  too_long: boolean
  recipient?: string
}

export interface MediaAsset {
  id: string
  name: string
  kind: 'image' | 'video'
  mime_type: string
  size_bytes: number
  sha256: string
  modified_at: string
}

export type DeviceStatus = 'pending' | 'linked' | 'paused' | 'logged_out'

export interface WhatsAppDevice {
  id: string
  user_id: string
  jid?: string
  phone?: string
  label: string
  is_default: boolean
  status: DeviceStatus
  connected: boolean
  linked_at: string | null
  created_at: string
}

export interface DeviceList {
  items: WhatsAppDevice[]
  /** False when the server runs with WHATSAPP_MODE=link (no automatic sending). */
  enabled: boolean
  sending_paused: boolean
}

export interface PairEvent {
  type: 'code' | 'success' | 'timeout' | 'error'
  code?: string
  timeout_seconds?: number
  jid?: string
  error?: string
}

export type CampaignState = 'scheduled' | 'running' | 'done' | 'cancelled' | 'failed'

export interface CampaignCounts {
  recipients: number
  queued: number
  sent: number
  delivered: number
  read: number
  failed: number
  cancelled: number
}

export interface Campaign {
  id: string
  event_id: string
  template_id: string
  owner_user_id: string
  sender_device_id: string | null
  media_ids: string[]
  kind: TemplateKind
  scheduled_at: string
  state: CampaignState
  ignore_quiet_hours: boolean
  created_at: string
  counts: CampaignCounts
}

export interface CreateCampaignRequest {
  event_id: string
  kind: TemplateKind
  invitation_ids: string[]
  media_ids?: string[]
  sender_device_id?: string
  /** Omit to send now. */
  scheduled_at?: string
  ignore_quiet_hours?: boolean
  /** Explicitly message guests who already received this invite. */
  allow_resend?: boolean
}

/** PATCH /campaigns/{id}: new time, or run_now to start at once. */
export interface RescheduleCampaignRequest {
  scheduled_at?: string
  run_now?: boolean
  ignore_quiet_hours?: boolean
}

export interface CreateCampaignResult {
  campaign: Campaign
  skipped: number
}

export type MessageStatus = 'queued' | 'sent' | 'delivered' | 'read' | 'failed' | 'cancelled'

export interface MessageLog {
  id: string
  invitation_id: string
  campaign_id: string
  event_id: string
  kind: TemplateKind
  channel: string
  display_name: string
  full_name: string
  phone_e164: string
  international: string
  status: MessageStatus
  error?: string
  attempt: number
  sent_at: string | null
  delivered_at: string | null
  read_at: string | null
  created_at: string
  updated_at: string
}

/** Delivery funnel for one event; sent/delivered/read are cumulative. */
export interface EventStats {
  event_id: string
  guests: number
  queued: number
  sent: number
  delivered: number
  read: number
  failed: number
}

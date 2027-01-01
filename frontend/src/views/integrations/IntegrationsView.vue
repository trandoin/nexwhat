<script setup lang="ts">
import { ref, computed, onMounted, onActivated } from 'vue'
import {
  integrationsService,
  teamsService,
  usersService,
  type OrgIntegrationItem,
  type MeetingAutomationSettings,
  type ScheduledMeetingItem
} from '@/services/api'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { toast } from 'vue-sonner'
import {
  Plug,
  Calendar,
  Database,
  ShoppingBag,
  CreditCard,
  Bell,
  CheckCircle2,
  XCircle,
  Search,
  Settings2,
  Users,
  Mail,
  ExternalLink,
  RefreshCw,
  X,
  Zap,
  MessageSquare,
  Clock,
  ShieldCheck
} from 'lucide-vue-next'

const loading = ref(true)
const saving = ref(false)
const testing = ref(false)
const savingMeeting = ref(false)

const activeTopTab = ref<'catalog' | 'meeting_rules' | 'meetings'>('catalog')
const activeCategory = ref<string>('all')
const searchQuery = ref('')

const integrations = ref<OrgIntegrationItem[]>([])
const meetings = ref<ScheduledMeetingItem[]>([])
const teams = ref<Array<{ id: string; name: string; members?: any[] }>>([])
const users = ref<Array<{ id: string; name: string; email: string }>>([])

const meetingSettings = ref<MeetingAutomationSettings>({
  auto_schedule: true,
  default_duration_mins: 30,
  timezone: 'Asia/Kolkata',
  cc_team_ids: [],
  cc_user_ids: [],
  cc_emails: [],
  send_whatsapp_confirm: true,
  send_email_invite: true,
  confirmation_template:
    '✅ *Meeting Confirmed!*\n\nHi {{name}}, your meeting has been scheduled.\n\n📅 *Date & Time:* {{date_time}}\n🔗 *Meeting Link:* {{meeting_link}}\n📧 *Calendar Invite Sent To:* {{email}}\n\nWe look forward to speaking with you!'
})
const extraCCEmailsText = ref('')

// Right-side Config Drawer state
const activeProvider = ref<OrgIntegrationItem | null>(null)
const formEnabled = ref(true)
const formAccountEmail = ref('')
const formConfig = ref<Record<string, string>>({})

interface FieldDef {
  key: string
  label: string
  placeholder: string
  secret?: boolean
  hint?: string
}

const providerFieldDefs: Record<string, { fields: FieldDef[]; guide: string }> = {
  google_calendar: {
    guide: 'Connect your organization Google Calendar to auto-create events with Google Meet links & email invites when WhatsApp leads request a callback or demo.',
    fields: [
      { key: 'client_id', label: 'Google OAuth Client ID', placeholder: 'xxxx.apps.googleusercontent.com' },
      { key: 'client_secret', label: 'Google OAuth Client Secret', placeholder: 'GOCSPX-...', secret: true },
      { key: 'refresh_token', label: 'OAuth Refresh Token', placeholder: '1//0g...', secret: true },
      { key: 'calendar_id', label: 'Calendar ID', placeholder: 'primary' },
      { key: 'fallback_meeting_link', label: 'Fallback Meet Link (optional)', placeholder: 'https://meet.google.com/xxx-xxxx-xxx' }
    ]
  },
  outlook_calendar: {
    guide: 'Connect Microsoft 365 / Outlook Calendar via Microsoft Graph to auto-book Teams meetings and invite clients + CC teams.',
    fields: [
      { key: 'tenant_id', label: 'Microsoft Tenant ID', placeholder: 'common or your-tenant-id' },
      { key: 'client_id', label: 'Application (Client) ID', placeholder: 'xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx' },
      { key: 'client_secret', label: 'Client Secret', placeholder: 'Secret value', secret: true },
      { key: 'refresh_token', label: 'OAuth Refresh Token', placeholder: '0.AXoA...', secret: true },
      { key: 'fallback_meeting_link', label: 'Fallback Teams Link (optional)', placeholder: 'https://teams.microsoft.com/l/meetup-join/...' }
    ]
  },
  calcom: {
    guide: 'Share your Cal.com or Calendly scheduling link automatically in WhatsApp confirmations alongside .ics calendar invites.',
    fields: [
      { key: 'booking_url', label: 'Booking Link URL', placeholder: 'https://cal.com/your-team/30min' },
      { key: 'api_key', label: 'API Key (optional)', placeholder: 'cal_live_...', secret: true }
    ]
  },
  zoom: {
    guide: 'Create unique Zoom meeting links automatically via Zoom Server-to-Server OAuth for every booked WhatsApp callback.',
    fields: [
      { key: 'account_id', label: 'Zoom Account ID', placeholder: 'Account ID' },
      { key: 'client_id', label: 'Client ID', placeholder: 'Client ID' },
      { key: 'client_secret', label: 'Client Secret', placeholder: 'Client Secret', secret: true },
      { key: 'booking_url', label: 'Fallback Personal Room URL (optional)', placeholder: 'https://zoom.us/j/...' }
    ]
  },
  google_sheets: {
    guide: 'Paste a Google Apps Script Web App URL (or Make/Zapier Google Sheets webhook) to append every captured WhatsApp lead and meeting automatically.',
    fields: [
      { key: 'webhook_url', label: 'Apps Script / Webhook URL', placeholder: 'https://script.google.com/macros/s/.../exec' },
      { key: 'sheet_name', label: 'Sheet Tab Name (optional)', placeholder: 'WhatsApp Leads' },
      { key: 'webhook_secret', label: 'Shared Secret Header (optional)', placeholder: 'Optional secret', secret: true }
    ]
  },
  hubspot: {
    guide: 'Create a HubSpot Private App with crm.objects.contacts.write scope to auto-sync WhatsApp leads into HubSpot.',
    fields: [
      { key: 'access_token', label: 'Private App Access Token', placeholder: 'pat-na1-...', secret: true }
    ]
  },
  zoho_crm: {
    guide: 'Forward qualified WhatsApp leads and meeting bookings directly into Zoho CRM via Zoho Flow or Webhook URL.',
    fields: [
      { key: 'webhook_url', label: 'Zoho Flow / Webhook URL', placeholder: 'https://flow.zoho.in/...' },
      { key: 'webhook_secret', label: 'Secret Header (optional)', placeholder: 'Optional secret', secret: true }
    ]
  },
  salesforce: {
    guide: 'Send real-time WhatsApp lead payloads into Salesforce via Platform Event / Flow Webhook.',
    fields: [
      { key: 'webhook_url', label: 'Salesforce Webhook URL', placeholder: 'https://your-instance.salesforce.com/...' },
      { key: 'webhook_secret', label: 'Secret Header (optional)', placeholder: 'Optional secret', secret: true }
    ]
  },
  shopify: {
    guide: 'Connect your Shopify store for automated WhatsApp order confirmations, tracking replies, and cart recovery.',
    fields: [
      { key: 'store_domain', label: 'Shopify Store Domain', placeholder: 'your-store.myshopify.com' },
      { key: 'access_token', label: 'Admin API Access Token', placeholder: 'shpat_...', secret: true }
    ]
  },
  woocommerce: {
    guide: 'Connect your WooCommerce store to send order updates and answer customer order queries over WhatsApp.',
    fields: [
      { key: 'store_url', label: 'Store URL', placeholder: 'https://yourstore.com' },
      { key: 'consumer_key', label: 'Consumer Key', placeholder: 'ck_...' },
      { key: 'consumer_secret', label: 'Consumer Secret', placeholder: 'cs_...', secret: true }
    ]
  },
  razorpay: {
    guide: 'Enable Razorpay credentials for generating WhatsApp payment links and receiving payment confirmations.',
    fields: [
      { key: 'key_id', label: 'Razorpay Key ID', placeholder: 'rzp_live_...' },
      { key: 'key_secret', label: 'Razorpay Key Secret', placeholder: 'Key Secret', secret: true }
    ]
  },
  stripe: {
    guide: 'Connect Stripe to create checkout payment links for international customers on WhatsApp.',
    fields: [
      { key: 'secret_key', label: 'Stripe Secret Key', placeholder: 'sk_live_...', secret: true }
    ]
  },
  slack: {
    guide: 'Paste a Slack or Microsoft Teams Incoming Webhook URL to receive instant Hot Lead and Meeting Booked alerts in your team channel.',
    fields: [
      { key: 'webhook_url', label: 'Incoming Webhook URL', placeholder: 'https://hooks.slack.com/services/...' }
    ]
  },
  zapier_webhook: {
    guide: 'Connect Zapier, Make.com, Pabbly, or n8n to trigger custom automations whenever a WhatsApp lead or meeting event occurs.',
    fields: [
      { key: 'webhook_url', label: 'Webhook URL', placeholder: 'https://hooks.zapier.com/hooks/catch/...' },
      { key: 'webhook_secret', label: 'Signing Secret (optional)', placeholder: 'Optional secret', secret: true }
    ]
  }
}

async function loadAll(silent = false) {
  if (!silent && integrations.value.length === 0) loading.value = true
  try {
    const [intRes, teamsRes, usersRes] = await Promise.all([
      integrationsService.list(),
      teamsService.list().catch(() => ({ data: [] })),
      usersService.list().catch(() => ({ data: [] }))
    ])

    const payload = (intRes.data as any)?.data || intRes.data
    integrations.value = payload?.integrations || []
    meetings.value = payload?.meetings || []
    if (payload?.meeting_settings) {
      meetingSettings.value = {
        ...meetingSettings.value,
        ...payload.meeting_settings,
        cc_team_ids: Array.isArray(payload.meeting_settings.cc_team_ids) ? payload.meeting_settings.cc_team_ids : [],
        cc_user_ids: Array.isArray(payload.meeting_settings.cc_user_ids) ? payload.meeting_settings.cc_user_ids : [],
        cc_emails: Array.isArray(payload.meeting_settings.cc_emails) ? payload.meeting_settings.cc_emails : []
      }
      extraCCEmailsText.value = (meetingSettings.value.cc_emails || []).join(', ')
    }

    const tPayload = (teamsRes.data as any)?.data || teamsRes.data
    teams.value = Array.isArray(tPayload) ? tPayload : tPayload?.teams || []

    const uPayload = (usersRes.data as any)?.data || usersRes.data
    users.value = Array.isArray(uPayload) ? uPayload : uPayload?.users || []
  } catch (err: any) {
    if (!silent) toast.error(err?.response?.data?.message || 'Failed to load integrations')
  } finally {
    loading.value = false
  }
}

const connectedCount = computed(() => integrations.value.filter(i => i.is_enabled).length)

const filteredIntegrations = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  return integrations.value.filter(item => {
    if (activeCategory.value !== 'all' && item.category !== activeCategory.value) return false
    if (q) {
      const hay = `${item.display_name} ${item.description} ${item.provider} ${item.category}`.toLowerCase()
      if (!hay.includes(q)) return false
    }
    return true
  })
})

function openConfigDrawer(item: OrgIntegrationItem) {
  activeProvider.value = item
  formEnabled.value = item.is_enabled || true
  formAccountEmail.value = item.account_email || ''
  const cfg: Record<string, string> = {}
  const defs = providerFieldDefs[item.provider]?.fields || []
  for (const f of defs) {
    cfg[f.key] = String(item.config?.[f.key] ?? '')
  }
  formConfig.value = cfg
}

async function saveProviderConfig() {
  if (!activeProvider.value) return
  saving.value = true
  try {
    await integrationsService.upsert(activeProvider.value.provider, {
      is_enabled: formEnabled.value,
      account_email: formAccountEmail.value,
      config: { ...formConfig.value }
    })
    toast.success(`${activeProvider.value.display_name} saved!`)
    await loadAll(true)
    activeProvider.value = null
  } catch (err: any) {
    toast.error(err?.response?.data?.message || 'Failed to save integration')
  } finally {
    saving.value = false
  }
}

async function testProviderConnection() {
  if (!activeProvider.value) return
  testing.value = true
  try {
    await integrationsService.upsert(activeProvider.value.provider, {
      is_enabled: formEnabled.value,
      account_email: formAccountEmail.value,
      config: { ...formConfig.value }
    })
    const res = await integrationsService.test(activeProvider.value.provider)
    const msg = (res.data as any)?.data?.message || 'Connection verified!'
    toast.success(msg)
    await loadAll(true)
  } catch (err: any) {
    toast.error(err?.response?.data?.message || 'Connection test failed')
  } finally {
    testing.value = false
  }
}

async function disconnectProvider() {
  if (!activeProvider.value) return
  if (!confirm(`Disconnect ${activeProvider.value.display_name} for this organization?`)) return
  try {
    await integrationsService.disconnect(activeProvider.value.provider)
    toast.success(`${activeProvider.value.display_name} disconnected`)
    activeProvider.value = null
    await loadAll(true)
  } catch {
    toast.error('Failed to disconnect integration')
  }
}

function toggleTeam(teamId: string) {
  const arr = meetingSettings.value.cc_team_ids
  const idx = arr.indexOf(teamId)
  if (idx >= 0) arr.splice(idx, 1)
  else arr.push(teamId)
}

function toggleUser(userId: string) {
  const arr = meetingSettings.value.cc_user_ids
  const idx = arr.indexOf(userId)
  if (idx >= 0) arr.splice(idx, 1)
  else arr.push(userId)
}

async function saveMeetingSettings() {
  savingMeeting.value = true
  try {
    const emails = extraCCEmailsText.value
      .split(',')
      .map(s => s.trim())
      .filter(Boolean)
    meetingSettings.value.cc_emails = emails

    await integrationsService.upsert('meeting_automation', {
      is_enabled: meetingSettings.value.auto_schedule,
      config: { ...meetingSettings.value }
    })
    toast.success('Meeting automation & CC team rules saved!')
  } catch (err: any) {
    toast.error(err?.response?.data?.message || 'Failed to save meeting settings')
  } finally {
    savingMeeting.value = false
  }
}

function categoryIcon(cat: string) {
  switch (cat) {
    case 'calendar':
      return Calendar
    case 'crm':
      return Database
    case 'ecommerce':
      return ShoppingBag
    case 'payments':
      return CreditCard
    default:
      return Bell
  }
}

const providerBrandMeta: Record<string, { logo: string; bg: string }> = {
  google_calendar: { logo: 'https://api.iconify.design/logos/google-calendar.svg', bg: 'bg-white light:bg-slate-50' },
  outlook_calendar: { logo: 'https://api.iconify.design/vscode-icons/file-type-outlook.svg', bg: 'bg-white light:bg-slate-50' },
  calcom: { logo: 'https://api.iconify.design/simple-icons/caldotcom.svg?color=%23111827', bg: 'bg-white light:bg-slate-50' },
  zoom: { logo: 'https://api.iconify.design/logos/zoom-icon.svg', bg: 'bg-white light:bg-slate-50' },
  google_sheets: { logo: 'https://api.iconify.design/simple-icons/googlesheets.svg?color=%230F9D58', bg: 'bg-white light:bg-slate-50' },
  hubspot: { logo: 'https://api.iconify.design/logos/hubspot.svg', bg: 'bg-white light:bg-slate-50' },
  zoho_crm: { logo: 'https://api.iconify.design/logos/zoho.svg', bg: 'bg-white light:bg-slate-50' },
  salesforce: { logo: 'https://api.iconify.design/logos/salesforce.svg', bg: 'bg-white light:bg-slate-50' },
  shopify: { logo: 'https://api.iconify.design/logos/shopify.svg', bg: 'bg-white light:bg-slate-50' },
  woocommerce: { logo: 'https://api.iconify.design/logos/woocommerce-icon.svg', bg: 'bg-white light:bg-slate-50' },
  razorpay: { logo: 'https://api.iconify.design/simple-icons/razorpay.svg?color=%233395FF', bg: 'bg-white light:bg-slate-50' },
  stripe: { logo: 'https://api.iconify.design/logos/stripe.svg', bg: 'bg-white light:bg-slate-50' },
  slack: { logo: 'https://api.iconify.design/logos/slack-icon.svg', bg: 'bg-white light:bg-slate-50' },
  zapier_webhook: { logo: 'https://api.iconify.design/logos/zapier-icon.svg', bg: 'bg-white light:bg-slate-50' }
}

const brokenLogos = ref<Record<string, boolean>>({})

function formatTime(ts?: string) {
  if (!ts) return '—'
  const d = new Date(ts)
  if (isNaN(d.getTime())) return ts
  return d.toLocaleString([], { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' })
}

onMounted(() => loadAll(false))
onActivated(() => loadAll(true))
</script>

<template>
  <div class="p-6 max-w-[1440px] mx-auto space-y-6">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold text-white light:text-slate-900 tracking-tight flex items-center gap-2.5">
          <span class="h-9 w-9 rounded-xl bg-[#0A4740] text-emerald-300 flex items-center justify-center">
            <Plug class="h-5 w-5" />
          </span>
          Integrations &amp; Auto-Meeting Hub
        </h1>
        <p class="text-sm text-slate-400 light:text-slate-500 mt-1">
          Organization-specific integrations for WhatsApp — auto-schedule Google Meet / Outlook Teams meetings, CC your Teams, and sync Leads to CRM &amp; Sheets.
        </p>
      </div>

      <div class="flex items-center gap-2.5 shrink-0">
        <div class="px-3.5 py-2 rounded-xl bg-white/[0.03] border border-white/[0.08] light:bg-white light:border-slate-200 text-xs flex items-center gap-3">
          <span><strong class="text-emerald-600">{{ connectedCount }}</strong> Active</span>
          <span class="text-slate-300">|</span>
          <span><strong class="text-teal-600">{{ meetings.length }}</strong> Meetings</span>
        </div>
        <Button variant="outline" size="sm" class="h-10 gap-1.5" @click="loadAll(false)">
          <RefreshCw class="h-3.5 w-3.5" />
          Refresh
        </Button>
      </div>
    </div>

    <!-- Top Horizontal Navigation Tabs -->
    <div class="flex items-center gap-2 border-b border-white/[0.08] light:border-slate-200 pb-3 flex-wrap">
      <button
        type="button"
        @click="activeTopTab = 'catalog'"
        :class="[
          'px-4 h-10 rounded-xl text-xs font-semibold inline-flex items-center gap-2 transition',
          activeTopTab === 'catalog'
            ? 'bg-[#0A4740] text-white'
            : 'bg-white/[0.03] light:bg-white border border-white/10 light:border-slate-200 text-slate-400 light:text-slate-600 hover:border-emerald-400'
        ]"
      >
        <Plug class="h-3.5 w-3.5" />
        All Integrations ({{ integrations.length }})
      </button>
      <button
        type="button"
        @click="activeTopTab = 'meeting_rules'"
        :class="[
          'px-4 h-10 rounded-xl text-xs font-semibold inline-flex items-center gap-2 transition',
          activeTopTab === 'meeting_rules'
            ? 'bg-[#0A4740] text-white'
            : 'bg-white/[0.03] light:bg-white border border-white/10 light:border-slate-200 text-slate-400 light:text-slate-600 hover:border-emerald-400'
        ]"
      >
        <Settings2 class="h-3.5 w-3.5" />
        Auto-Meeting &amp; CC Team Rules
      </button>
      <button
        type="button"
        @click="activeTopTab = 'meetings'"
        :class="[
          'px-4 h-10 rounded-xl text-xs font-semibold inline-flex items-center gap-2 transition',
          activeTopTab === 'meetings'
            ? 'bg-[#0A4740] text-white'
            : 'bg-white/[0.03] light:bg-white border border-white/10 light:border-slate-200 text-slate-400 light:text-slate-600 hover:border-emerald-400'
        ]"
      >
        <Calendar class="h-3.5 w-3.5" />
        Scheduled Meetings ({{ meetings.length }})
      </button>
    </div>

    <!-- TAB 1: INTEGRATIONS CATALOG -->
    <div v-if="activeTopTab === 'catalog'" class="space-y-5">
      <div class="flex flex-col md:flex-row md:items-center justify-between gap-3">
        <div class="flex items-center gap-1.5 flex-wrap">
          <button
            v-for="cat in [
              { id: 'all', label: 'All Apps' },
              { id: 'calendar', label: 'Calendar & Meetings' },
              { id: 'crm', label: 'CRM & Sheets' },
              { id: 'ecommerce', label: 'E-Commerce' },
              { id: 'payments', label: 'Payments' },
              { id: 'notifications', label: 'Alerts & Webhooks' }
            ]"
            :key="cat.id"
            type="button"
            @click="activeCategory = cat.id"
            :class="[
              'px-3.5 h-9 rounded-xl text-xs font-semibold border transition',
              activeCategory === cat.id
                ? 'bg-[#0A4740] text-white border-[#0A4740]'
                : 'bg-white/[0.03] light:bg-white border-white/10 light:border-slate-200 text-slate-400 light:text-slate-600 hover:border-emerald-400'
            ]"
          >
            {{ cat.label }}
          </button>
        </div>

        <div class="relative w-full md:w-72">
          <Search class="h-4 w-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
          <Input v-model="searchQuery" placeholder="Search integrations..." class="pl-9 h-10 text-xs" />
        </div>
      </div>

      <div v-if="loading" class="py-16 text-center text-sm text-slate-400">Loading integrations...</div>

      <div v-else class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-3.5">
        <div
          v-for="item in filteredIntegrations"
          :key="item.provider"
          @click="openConfigDrawer(item)"
          class="cursor-pointer rounded-2xl border border-white/[0.08] light:border-slate-200 bg-[#0d121d] light:bg-white p-4 flex flex-col justify-between gap-3.5 hover:border-emerald-500/60 hover:shadow-sm transition"
        >
          <div class="flex items-center gap-3 min-w-0">
            <div
              :class="[
                'h-11 w-11 rounded-xl flex items-center justify-center shrink-0 border border-slate-200/80 shadow-2xs p-2',
                providerBrandMeta[item.provider]?.bg || 'bg-white'
              ]"
            >
              <img
                v-if="providerBrandMeta[item.provider]?.logo && !brokenLogos[item.provider]"
                :src="providerBrandMeta[item.provider].logo"
                :alt="item.display_name"
                class="h-7 w-7 object-contain"
                loading="lazy"
                @error="brokenLogos[item.provider] = true"
              />
              <component v-else :is="categoryIcon(item.category)" class="h-5 w-5 text-emerald-600" />
            </div>

            <div class="min-w-0 flex-1">
              <h3 class="text-[13.5px] font-bold text-white light:text-slate-900 truncate leading-snug">
                {{ item.display_name }}
              </h3>
              <span class="text-[10px] uppercase tracking-wider font-semibold text-slate-400 light:text-slate-500">
                {{ item.category }}
              </span>
            </div>
          </div>

          <div class="flex items-center justify-between gap-2 pt-2.5 border-t border-white/[0.06] light:border-slate-100">
            <span
              :class="[
                'inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10.5px] font-semibold',
                item.is_enabled && item.status === 'connected'
                  ? 'bg-emerald-500/15 text-emerald-600 light:bg-emerald-50 light:text-emerald-700'
                  : item.status === 'error'
                    ? 'bg-rose-500/15 text-rose-600 light:bg-rose-50 light:text-rose-700'
                    : 'bg-slate-500/10 text-slate-400 light:bg-slate-100 light:text-slate-500'
              ]"
            >
              <CheckCircle2 v-if="item.is_enabled && item.status === 'connected'" class="h-3 w-3" />
              <XCircle v-else class="h-3 w-3" />
              {{ item.is_enabled && item.status === 'connected' ? 'Connected' : item.status === 'error' ? 'Error' : 'Off' }}
            </span>

            <Button
              size="sm"
              :variant="item.is_enabled ? 'outline' : 'default'"
              :class="[
                'h-8 px-3 text-xs font-semibold',
                !item.is_enabled ? 'bg-[#0A4740] hover:bg-[#083832] text-white' : ''
              ]"
              @click.stop="openConfigDrawer(item)"
            >
              {{ item.is_enabled ? 'Configure' : 'Connect' }}
            </Button>
          </div>
        </div>
      </div>
    </div>

    <!-- TAB 2: AUTO-MEETING & CC TEAM RULES -->
    <div v-else-if="activeTopTab === 'meeting_rules'" class="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <div class="lg:col-span-2 rounded-2xl border border-white/[0.08] light:border-slate-200 bg-[#0d121d] light:bg-white p-6 space-y-6">
        <div class="flex items-start justify-between gap-4 border-b border-white/[0.08] light:border-slate-100 pb-4">
          <div>
            <h2 class="text-base font-bold text-white light:text-slate-900 flex items-center gap-2">
              <Zap class="h-4 w-4 text-emerald-600" />
              Automatic Meeting Scheduling Workflow
            </h2>
            <p class="text-xs text-slate-400 light:text-slate-500 mt-1">
              When a customer gives a callback/meeting slot on WhatsApp (e.g. "Tomorrow 11 AM") and a Calendar integration is enabled, NexWhat books the meeting, CC's your selected Team &amp; people, and replies immediately on WhatsApp with the join link.
            </p>
          </div>
          <label class="inline-flex items-center gap-2 text-xs font-semibold text-white light:text-slate-800 shrink-0 cursor-pointer">
            <input type="checkbox" v-model="meetingSettings.auto_schedule" class="h-4 w-4 accent-emerald-600 rounded" />
            Auto-Schedule ON
          </label>
        </div>

        <!-- Duration & Timezone -->
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div class="space-y-1.5">
            <label class="text-xs font-semibold text-slate-300 light:text-slate-700">Default Meeting Duration</label>
            <select
              v-model="meetingSettings.default_duration_mins"
              class="w-full h-10 rounded-xl border border-white/10 light:border-slate-200 bg-black/30 light:bg-white px-3 text-xs text-white light:text-slate-800"
            >
              <option :value="15">15 minutes</option>
              <option :value="30">30 minutes (Recommended)</option>
              <option :value="45">45 minutes</option>
              <option :value="60">60 minutes</option>
            </select>
          </div>
          <div class="space-y-1.5">
            <label class="text-xs font-semibold text-slate-300 light:text-slate-700">Organization Timezone</label>
            <select
              v-model="meetingSettings.timezone"
              class="w-full h-10 rounded-xl border border-white/10 light:border-slate-200 bg-black/30 light:bg-white px-3 text-xs text-white light:text-slate-800"
            >
              <option value="Asia/Kolkata">Asia/Kolkata (IST)</option>
              <option value="Asia/Dubai">Asia/Dubai (GST)</option>
              <option value="Asia/Singapore">Asia/Singapore (SGT)</option>
              <option value="Europe/London">Europe/London (GMT/BST)</option>
              <option value="America/New_York">America/New_York (EST/EDT)</option>
              <option value="UTC">UTC</option>
            </select>
          </div>
        </div>

        <!-- CC Teams from Team Feature -->
        <div class="space-y-2">
          <label class="text-xs font-semibold text-slate-300 light:text-slate-700 flex items-center gap-1.5">
            <Users class="h-3.5 w-3.5 text-emerald-600" />
            CC Organization Teams (auto-invites every active member of selected teams)
          </label>
          <div v-if="teams.length === 0" class="text-xs text-slate-400 light:text-slate-500 p-3 rounded-xl border border-dashed border-slate-300">
            No teams created yet. Create teams in <strong>Settings → Team &amp; Access</strong> to CC an entire team automatically.
          </div>
          <div v-else class="flex flex-wrap gap-2">
            <button
              v-for="team in teams"
              :key="team.id"
              type="button"
              @click="toggleTeam(team.id)"
              :class="[
                'px-3.5 py-2 rounded-xl text-xs font-semibold border transition inline-flex items-center gap-1.5',
                meetingSettings.cc_team_ids.includes(team.id)
                  ? 'bg-[#0A4740] text-white border-[#0A4740]'
                  : 'bg-white/[0.03] light:bg-white border-white/10 light:border-slate-200 text-slate-300 light:text-slate-700 hover:border-emerald-400'
              ]"
            >
              <Users class="h-3.5 w-3.5" />
              {{ team.name }}
            </button>
          </div>
        </div>

        <!-- CC Workspace Users -->
        <div v-if="users.length > 0" class="space-y-2">
          <label class="text-xs font-semibold text-slate-300 light:text-slate-700 flex items-center gap-1.5">
            <Mail class="h-3.5 w-3.5 text-emerald-600" />
            CC Individual Team Members
          </label>
          <div class="flex flex-wrap gap-2">
            <button
              v-for="u in users"
              :key="u.id"
              type="button"
              @click="toggleUser(u.id)"
              :class="[
                'px-3 py-1.5 rounded-xl text-xs font-medium border transition',
                meetingSettings.cc_user_ids.includes(u.id)
                  ? 'bg-emerald-600 text-white border-emerald-600'
                  : 'bg-white/[0.03] light:bg-white border-white/10 light:border-slate-200 text-slate-300 light:text-slate-700 hover:border-emerald-400'
              ]"
            >
              {{ u.name || u.email }} <span class="opacity-75 text-[10.5px]">({{ u.email }})</span>
            </button>
          </div>
        </div>

        <!-- Extra External CC Emails -->
        <div class="space-y-1.5">
          <label class="text-xs font-semibold text-slate-300 light:text-slate-700">Additional CC Emails (comma separated)</label>
          <Input
            v-model="extraCCEmailsText"
            placeholder="founder@company.com, sales@company.com"
            class="h-10 text-xs"
          />
        </div>

        <!-- Instant Confirmation Toggles & Template -->
        <div class="space-y-3 pt-2 border-t border-white/[0.08] light:border-slate-100">
          <div class="flex items-center gap-6 flex-wrap text-xs font-semibold text-white light:text-slate-800">
            <label class="inline-flex items-center gap-2 cursor-pointer">
              <input type="checkbox" v-model="meetingSettings.send_whatsapp_confirm" class="h-4 w-4 accent-emerald-600 rounded" />
              Send Instant WhatsApp Confirmation Message
            </label>
            <label class="inline-flex items-center gap-2 cursor-pointer">
              <input type="checkbox" v-model="meetingSettings.send_email_invite" class="h-4 w-4 accent-emerald-600 rounded" />
              Send Calendar Invite Email (.ics) to Client &amp; CC
            </label>
          </div>

          <div class="space-y-1.5">
            <label class="text-xs font-semibold text-slate-300 light:text-slate-700">
              WhatsApp Confirmation Template
              <span class="font-normal text-slate-400 ml-1">Variables: &#123;&#123;name&#125;&#125;, &#123;&#123;date_time&#125;&#125;, &#123;&#123;meeting_link&#125;&#125;, &#123;&#123;email&#125;&#125;</span>
            </label>
            <textarea
              v-model="meetingSettings.confirmation_template"
              rows="5"
              class="w-full rounded-xl border border-white/10 light:border-slate-200 bg-black/30 light:bg-white p-3 text-xs text-white light:text-slate-800 focus:outline-none focus:ring-2 focus:ring-emerald-500/30"
            />
          </div>
        </div>

        <div class="flex justify-end">
          <Button
            class="h-10 px-6 bg-[#0A4740] hover:bg-[#083832] text-white font-semibold text-xs"
            :disabled="savingMeeting"
            @click="saveMeetingSettings"
          >
            {{ savingMeeting ? 'Saving...' : 'Save Meeting Workflow Rules' }}
          </Button>
        </div>
      </div>

      <!-- How It Works Side Card -->
      <div class="rounded-2xl border border-emerald-500/25 light:border-emerald-200 bg-emerald-500/[0.06] light:bg-emerald-50/60 p-6 space-y-4 h-fit">
        <div class="flex items-center gap-2 text-sm font-bold text-emerald-700">
          <ShieldCheck class="h-5 w-5" />
          How Auto-Scheduling Works
        </div>
        <ol class="space-y-3 text-xs text-slate-300 light:text-slate-700 list-decimal list-inside leading-relaxed">
          <li>Connect <strong>Google Calendar</strong>, <strong>Outlook</strong>, <strong>Zoom</strong>, or <strong>Cal.com</strong> in the <em>All Integrations</em> tab for this organization.</li>
          <li>When a customer chats on WhatsApp and shares a preferred slot (e.g. <em>"Tomorrow 11 AM"</em>) and email, your AI Agent extracts it automatically.</li>
          <li>NexWhat creates the calendar event, generates the <strong>Google Meet / Teams / Zoom link</strong>, and adds the client + your <strong>CC Teams &amp; people</strong>.</li>
          <li>The customer immediately receives a <strong>WhatsApp confirmation</strong> with the meeting link and email invite confirmation!</li>
          <li>You can also book manually anytime with 1 click from the <strong>Leads</strong> DataTable drawer.</li>
        </ol>
      </div>
    </div>

    <!-- TAB 3: SCHEDULED MEETINGS DATATABLE -->
    <div v-else class="rounded-2xl border border-white/[0.08] light:border-slate-200 bg-[#0d121d] light:bg-white overflow-hidden">
      <div v-if="meetings.length === 0" class="p-14 text-center space-y-2">
        <Calendar class="h-10 w-10 text-emerald-500/60 mx-auto" />
        <div class="text-sm font-semibold text-white light:text-slate-900">No meetings scheduled yet</div>
        <p class="text-xs text-slate-400 light:text-slate-500 max-w-md mx-auto">
          Auto-scheduled meetings from WhatsApp conversations and 1-click bookings from your Leads table will appear here.
        </p>
      </div>

      <div v-else class="overflow-x-auto">
        <table class="w-full text-left border-collapse text-xs">
          <thead>
            <tr class="border-b border-white/[0.08] light:border-slate-200 bg-white/[0.02] light:bg-slate-50 text-[11px] font-semibold uppercase tracking-wider text-slate-400 light:text-slate-500">
              <th class="py-3.5 px-4">Meeting Title</th>
              <th class="py-3.5 px-3">Date &amp; Time</th>
              <th class="py-3.5 px-3">Provider</th>
              <th class="py-3.5 px-3">Client &amp; CC</th>
              <th class="py-3.5 px-3">Confirmations</th>
              <th class="py-3.5 px-4 text-right">Join Link</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-white/[0.06] light:divide-slate-100">
            <tr v-for="m in meetings" :key="m.id" class="hover:bg-emerald-500/[0.04] light:hover:bg-emerald-50/50">
              <td class="py-3.5 px-4 font-semibold text-white light:text-slate-900">
                {{ m.title }}
              </td>
              <td class="py-3.5 px-3 whitespace-nowrap text-slate-300 light:text-slate-700">
                <span class="inline-flex items-center gap-1.5">
                  <Clock class="h-3.5 w-3.5 text-emerald-600" />
                  {{ formatTime(m.start_time) }}
                </span>
              </td>
              <td class="py-3.5 px-3 whitespace-nowrap">
                <span class="px-2 py-0.5 rounded-md bg-emerald-500/10 text-emerald-600 font-semibold uppercase text-[10.5px]">
                  {{ m.provider.replace(/_/g, ' ') }}
                </span>
              </td>
              <td class="py-3.5 px-3">
                <div class="text-slate-200 light:text-slate-800 font-medium">{{ m.client_email || 'WhatsApp Only' }}</div>
                <div v-if="m.cc_emails?.emails?.length" class="text-[11px] text-slate-400 light:text-slate-500">
                  CC: {{ m.cc_emails.emails.join(', ') }}
                </div>
              </td>
              <td class="py-3.5 px-3 whitespace-nowrap">
                <div class="flex items-center gap-1.5">
                  <span
                    :class="[
                      'inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10.5px] font-semibold',
                      m.whatsapp_sent ? 'bg-emerald-500/15 text-emerald-600' : 'bg-slate-500/10 text-slate-400'
                    ]"
                  >
                    <MessageSquare class="h-2.5 w-2.5" />
                    WA {{ m.whatsapp_sent ? 'Sent' : 'No' }}
                  </span>
                  <span
                    :class="[
                      'inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10.5px] font-semibold',
                      m.email_invite_sent ? 'bg-teal-500/15 text-teal-600' : 'bg-slate-500/10 text-slate-400'
                    ]"
                  >
                    <Mail class="h-2.5 w-2.5" />
                    Email {{ m.email_invite_sent ? 'Sent' : 'No' }}
                  </span>
                </div>
              </td>
              <td class="py-3.5 px-4 text-right whitespace-nowrap">
                <a
                  v-if="m.meeting_link"
                  :href="m.meeting_link"
                  target="_blank"
                  rel="noopener"
                  class="inline-flex items-center gap-1 px-3 py-1.5 rounded-lg bg-[#0A4740] text-white text-xs font-semibold hover:bg-[#083832]"
                >
                  Open Link <ExternalLink class="h-3 w-3" />
                </a>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Right-Side Slide-Over Integration Configuration Drawer -->
    <Teleport to="body">
      <div
        v-if="activeProvider"
        class="fixed inset-0 z-50 flex justify-end bg-black/45 backdrop-blur-[2px]"
        @click.self="activeProvider = null"
      >
        <aside class="w-full max-w-md h-full bg-[#0d121d] light:bg-white border-l border-white/10 light:border-slate-200 shadow-2xl flex flex-col overflow-hidden">
          <div class="px-6 py-4 bg-[#0A4740] text-white flex items-center justify-between gap-3 shrink-0">
            <div>
              <h2 class="text-base font-bold text-white">{{ activeProvider.display_name }}</h2>
              <p class="text-[11px] text-emerald-200 capitalize">{{ activeProvider.category }} integration (Organization-scoped)</p>
            </div>
            <button
              type="button"
              @click="activeProvider = null"
              class="h-8 w-8 rounded-lg bg-white/10 hover:bg-white/20 text-white flex items-center justify-center"
            >
              <X class="h-4 w-4" />
            </button>
          </div>

          <div class="flex-1 overflow-y-auto p-6 space-y-4">
            <div class="rounded-xl bg-emerald-500/10 light:bg-emerald-50 border border-emerald-500/20 light:border-emerald-200 p-3.5 text-xs text-emerald-800 light:text-emerald-900 leading-relaxed">
              {{ providerFieldDefs[activeProvider.provider]?.guide || activeProvider.description }}
            </div>

            <label class="flex items-center justify-between p-3 rounded-xl border border-white/10 light:border-slate-200 cursor-pointer">
              <span class="text-xs font-semibold text-white light:text-slate-800">Enable this integration</span>
              <input type="checkbox" v-model="formEnabled" class="h-4 w-4 accent-emerald-600 rounded" />
            </label>

            <div class="space-y-1">
              <label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Connected Account Email / Label (optional)</label>
              <Input v-model="formAccountEmail" placeholder="team@yourcompany.com" class="h-10 text-xs" />
            </div>

            <div
              v-for="field in (providerFieldDefs[activeProvider.provider]?.fields || [])"
              :key="field.key"
              class="space-y-1"
            >
              <label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">{{ field.label }}</label>
              <Input
                v-model="formConfig[field.key]"
                :type="field.secret ? 'password' : 'text'"
                :placeholder="field.placeholder"
                class="h-10 text-xs font-mono"
              />
            </div>
          </div>

          <div class="px-6 py-4 border-t border-white/[0.08] light:border-slate-200 bg-white/[0.02] light:bg-slate-50 flex items-center justify-between gap-2 shrink-0">
            <Button
              v-if="activeProvider.is_enabled"
              variant="ghost"
              size="sm"
              class="h-10 text-rose-500 hover:bg-rose-500/10 text-xs"
              @click="disconnectProvider"
            >
              Disconnect
            </Button>
            <div class="flex items-center gap-2 ml-auto">
              <Button variant="outline" size="sm" class="h-10 text-xs" :disabled="testing" @click="testProviderConnection">
                {{ testing ? 'Testing...' : 'Test' }}
              </Button>
              <Button
                size="sm"
                class="h-10 px-5 bg-[#0A4740] hover:bg-[#083832] text-white text-xs font-semibold"
                :disabled="saving"
                @click="saveProviderConfig"
              >
                {{ saving ? 'Saving...' : 'Save & Connect' }}
              </Button>
            </div>
          </div>
        </aside>
      </div>
    </Teleport>
  </div>
</template>

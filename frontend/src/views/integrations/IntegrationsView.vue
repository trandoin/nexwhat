<script setup lang="ts">
import { ref, computed, onMounted, onActivated, onDeactivated } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import {
  integrationsService,
  teamsService,
  usersService,
  type OrgIntegrationItem,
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
  Users,
  Mail,
  ExternalLink,
  RefreshCw,
  X,
  Zap,
  MessageSquare,
  Clock,
  Lock
} from 'lucide-vue-next'

const router = useRouter()
const route = useRoute()

const loading = ref(true)
const saving = ref(false)
const testing = ref(false)
const connectingOAuth = ref(false)
const showManualCreds = ref(false)
const oauthStoreURL = ref('')

const oauthProviders: Record<string, { buttonLabel: string; needsStoreURL?: boolean; storePlaceholder?: string }> = {
  google_calendar: { buttonLabel: 'Connect with Google' },
  google_sheets: { buttonLabel: 'Connect with Google' },
  outlook_calendar: { buttonLabel: 'Connect with Microsoft' },
  woocommerce: { buttonLabel: 'Approve in WooCommerce', needsStoreURL: true, storePlaceholder: 'https://yourstore.com' },
  shopify: { buttonLabel: 'Approve in Shopify', needsStoreURL: true, storePlaceholder: 'your-store.myshopify.com' },
  hubspot: { buttonLabel: 'Connect with HubSpot' },
  slack: { buttonLabel: 'Add to Slack' },
  zoom: { buttonLabel: 'Connect with Zoom' }
}

const activeTopTab = ref<'catalog' | 'meetings'>('catalog')
const activeCategory = ref<string>('all')
const searchQuery = ref('')

const integrations = ref<OrgIntegrationItem[]>([])
const meetings = ref<ScheduledMeetingItem[]>([])
const teams = ref<Array<{ id: string; name: string }>>([])
const users = ref<Array<{ id: string; name: string; email: string }>>([])

// Right-side Connector Drawer state
const activeProvider = ref<OrgIntegrationItem | null>(null)
const formEnabled = ref(true)
const formAccountEmail = ref('')
const formConfig = ref<Record<string, any>>({})
const formExtraCCEmails = ref('')

interface FieldDef {
  key: string
  label: string
  placeholder: string
  secret?: boolean
}

const providerFieldDefs: Record<string, { fields: FieldDef[]; guide: string }> = {
  google_calendar: {
    guide: 'Connect Google Calendar & Meet to auto-book meetings, generate Google Meet links, CC your Teams, and send instant WhatsApp confirmations.',
    fields: [
      { key: 'client_id', label: 'Google OAuth Client ID', placeholder: 'xxxx.apps.googleusercontent.com' },
      { key: 'client_secret', label: 'Google OAuth Client Secret', placeholder: 'GOCSPX-...', secret: true },
      { key: 'refresh_token', label: 'OAuth Refresh Token', placeholder: '1//0g...', secret: true },
      { key: 'calendar_id', label: 'Calendar ID', placeholder: 'primary' },
      { key: 'fallback_meeting_link', label: 'Fallback Meet Link (optional)', placeholder: 'https://meet.google.com/xxx-xxxx-xxx' }
    ]
  },
  outlook_calendar: {
    guide: 'Connect Microsoft Outlook & Teams via Microsoft Graph to auto-schedule Teams meetings and invite clients + CC teams.',
    fields: [
      { key: 'tenant_id', label: 'Microsoft Tenant ID', placeholder: 'common or your-tenant-id' },
      { key: 'client_id', label: 'Application (Client) ID', placeholder: 'xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx' },
      { key: 'client_secret', label: 'Client Secret', placeholder: 'Secret value', secret: true },
      { key: 'refresh_token', label: 'OAuth Refresh Token', placeholder: '0.AXoA...', secret: true },
      { key: 'fallback_meeting_link', label: 'Fallback Teams Link (optional)', placeholder: 'https://teams.microsoft.com/l/meetup-join/...' }
    ]
  },
  calcom: {
    guide: 'Connect Cal.com / Calendly to share instant booking links and send calendar invites over WhatsApp & email.',
    fields: [
      { key: 'booking_url', label: 'Booking Link URL', placeholder: 'https://cal.com/your-team/30min' },
      { key: 'api_key', label: 'API Key (optional)', placeholder: 'cal_live_...', secret: true }
    ]
  },
  zoom: {
    guide: 'Connect Zoom Server-to-Server OAuth to generate unique Zoom meeting links automatically for WhatsApp leads.',
    fields: [
      { key: 'account_id', label: 'Zoom Account ID', placeholder: 'Account ID' },
      { key: 'client_id', label: 'Client ID', placeholder: 'Client ID' },
      { key: 'client_secret', label: 'Client Secret', placeholder: 'Client Secret', secret: true },
      { key: 'booking_url', label: 'Fallback Personal Room URL (optional)', placeholder: 'https://zoom.us/j/...' }
    ]
  },
  google_sheets: {
    guide: 'Connect Google Sheets via Apps Script Web App URL or Webhook to append captured leads & orders automatically.',
    fields: [
      { key: 'webhook_url', label: 'Apps Script / Webhook URL', placeholder: 'https://script.google.com/macros/s/.../exec' },
      { key: 'sheet_name', label: 'Sheet Tab Name (optional)', placeholder: 'WhatsApp Leads' },
      { key: 'webhook_secret', label: 'Shared Secret Header (optional)', placeholder: 'Optional secret', secret: true }
    ]
  },
  hubspot: {
    guide: 'Connect HubSpot Private App to automatically sync WhatsApp leads and customer details into HubSpot Contacts.',
    fields: [
      { key: 'access_token', label: 'Private App Access Token', placeholder: 'pat-na1-...', secret: true }
    ]
  },
  zoho_crm: {
    guide: 'Connect Zoho CRM via Zoho Flow / Webhook URL to push qualified leads and orders automatically.',
    fields: [
      { key: 'webhook_url', label: 'Zoho Flow / Webhook URL', placeholder: 'https://flow.zoho.in/...' },
      { key: 'webhook_secret', label: 'Secret Header (optional)', placeholder: 'Optional secret', secret: true }
    ]
  },
  salesforce: {
    guide: 'Connect Salesforce Flow / Webhook URL to sync WhatsApp leads and intent summaries automatically.',
    fields: [
      { key: 'webhook_url', label: 'Salesforce Webhook URL', placeholder: 'https://your-instance.salesforce.com/...' },
      { key: 'webhook_secret', label: 'Secret Header (optional)', placeholder: 'Optional secret', secret: true }
    ]
  },
  shopify: {
    guide: 'Connect your Shopify store to sync products into E-Commerce Hub, send product cards in WhatsApp, and automate order alerts.',
    fields: [
      { key: 'store_domain', label: 'Shopify Store Domain', placeholder: 'your-store.myshopify.com' },
      { key: 'access_token', label: 'Admin API Access Token', placeholder: 'shpat_...', secret: true }
    ]
  },
  woocommerce: {
    guide: 'Connect WooCommerce to sync store products into E-Commerce Hub and automate WhatsApp order notifications.',
    fields: [
      { key: 'store_url', label: 'Store URL', placeholder: 'https://yourstore.com' },
      { key: 'consumer_key', label: 'Consumer Key', placeholder: 'ck_...' },
      { key: 'consumer_secret', label: 'Consumer Secret', placeholder: 'cs_...', secret: true }
    ]
  },
  whatsapp_pay: {
    guide: 'Enable native in-chat WhatsApp UPI & Checkout payments! Enter your Meta WhatsApp Manager Payment Configuration name (linked to Razorpay/PayU/UPI) and/or your Merchant UPI ID for instant UPI pay links.',
    fields: [
      { key: 'payment_configuration', label: 'Meta Payment Configuration Name', placeholder: 'e.g. my-razorpay-upi (from WhatsApp Manager)' },
      { key: 'upi_vpa', label: 'Merchant UPI ID / VPA (for instant UPI link)', placeholder: 'yourbusiness@okaxis' },
      { key: 'merchant_name', label: 'Merchant Display Name', placeholder: 'Your Store Name' }
    ]
  },
  razorpay: {
    guide: 'Connect Razorpay to generate instant UPI/Card payment links directly inside WhatsApp chats and E-Commerce Hub.',
    fields: [
      { key: 'key_id', label: 'Razorpay Key ID', placeholder: 'rzp_live_...' },
      { key: 'key_secret', label: 'Razorpay Key Secret', placeholder: 'Key Secret', secret: true }
    ]
  },
  stripe: {
    guide: 'Connect Stripe to generate checkout payment links for international customers on WhatsApp.',
    fields: [
      { key: 'secret_key', label: 'Stripe Secret Key', placeholder: 'sk_live_...', secret: true }
    ]
  },
  slack: {
    guide: 'Connect Slack / MS Teams Incoming Webhook to receive real-time Hot Lead, Meeting, and Paid Order alerts.',
    fields: [
      { key: 'webhook_url', label: 'Incoming Webhook URL', placeholder: 'https://hooks.slack.com/services/...' }
    ]
  },
  zapier_webhook: {
    guide: 'Connect Zapier, Make.com, Pabbly, or n8n to trigger custom external automations on WhatsApp events.',
    fields: [
      { key: 'webhook_url', label: 'Webhook URL', placeholder: 'https://hooks.zapier.com/hooks/catch/...' },
      { key: 'webhook_secret', label: 'Signing Secret (optional)', placeholder: 'Optional secret', secret: true }
    ]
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
  whatsapp_pay: { logo: 'https://api.iconify.design/logos/whatsapp-icon.svg', bg: 'bg-white light:bg-slate-50' },
  razorpay: { logo: 'https://api.iconify.design/simple-icons/razorpay.svg?color=%233395FF', bg: 'bg-white light:bg-slate-50' },
  stripe: { logo: 'https://api.iconify.design/logos/stripe.svg', bg: 'bg-white light:bg-slate-50' },
  slack: { logo: 'https://api.iconify.design/logos/slack-icon.svg', bg: 'bg-white light:bg-slate-50' },
  zapier_webhook: { logo: 'https://api.iconify.design/logos/zapier-icon.svg', bg: 'bg-white light:bg-slate-50' }
}

const brokenLogos = ref<Record<string, boolean>>({})

const DEFAULT_MEETING_TEMPLATE =
  '✅ *Meeting Confirmed!*\n\nHi {{name}}, your meeting has been scheduled.\n\n📅 *Date & Time:* {{date_time}}\n🔗 *Meeting Link:* {{meeting_link}}\n📧 *Calendar Invite Sent To:* {{email}}\n\nWe look forward to speaking with you!'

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
const hasCalendarConnected = computed(() =>
  integrations.value.some(i => i.category === 'calendar' && i.is_enabled) || meetings.value.length > 0
)
const hasCommerceConnected = computed(() =>
  integrations.value.some(i => (i.category === 'ecommerce' || i.category === 'payments') && i.is_enabled)
)

const filteredIntegrations = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  return integrations.value.filter(item => {
    if (activeCategory.value !== 'all' && item.category !== activeCategory.value) return false
    if (q) {
      const hay = `${item.display_name} ${item.provider} ${item.category}`.toLowerCase()
      if (!hay.includes(q)) return false
    }
    return true
  })
})

function openConfigDrawer(item: OrgIntegrationItem) {
  activeProvider.value = item
  formEnabled.value = item.id ? item.is_enabled : true
  formAccountEmail.value = item.account_email || ''
  showManualCreds.value = !oauthProviders[item.provider]
  oauthStoreURL.value = String(item.config?.store_url || item.config?.store_domain || '')

  const saved = item.config || {}
  const cfg: Record<string, any> = {}
  const defs = providerFieldDefs[item.provider]?.fields || []
  for (const f of defs) {
    cfg[f.key] = String(saved[f.key] ?? '')
  }

  // Category-specific inline workflow settings (live inside each connector!)
  if (item.category === 'calendar') {
    cfg.auto_schedule = saved.auto_schedule ?? true
    cfg.default_duration_mins = Number(saved.default_duration_mins) || 30
    cfg.timezone = saved.timezone || 'Asia/Kolkata'
    cfg.cc_team_ids = Array.isArray(saved.cc_team_ids) ? [...saved.cc_team_ids] : []
    cfg.cc_user_ids = Array.isArray(saved.cc_user_ids) ? [...saved.cc_user_ids] : []
    cfg.send_whatsapp_confirm = saved.send_whatsapp_confirm ?? true
    cfg.send_email_invite = saved.send_email_invite ?? true
    cfg.confirmation_template = saved.confirmation_template || DEFAULT_MEETING_TEMPLATE
    formExtraCCEmails.value = Array.isArray(saved.cc_emails) ? saved.cc_emails.join(', ') : ''
  } else if (item.category === 'ecommerce') {
    cfg.auto_sync_products = saved.auto_sync_products ?? true
    cfg.send_order_confirmation = saved.send_order_confirmation ?? true
    cfg.abandoned_cart_reminder = saved.abandoned_cart_reminder ?? false
    cfg.abandoned_cart_delay_mins = Number(saved.abandoned_cart_delay_mins) || 30
  } else if (item.category === 'payments') {
    cfg.auto_send_payment_link = saved.auto_send_payment_link ?? true
    cfg.default_currency = saved.default_currency || (item.provider === 'razorpay' ? 'INR' : 'USD')
    cfg.allow_cod = saved.allow_cod ?? true
    cfg.send_payment_receipt = saved.send_payment_receipt ?? true
  } else if (item.category === 'crm') {
    cfg.sync_scope = saved.sync_scope || 'all_leads'
    cfg.sync_meetings = saved.sync_meetings ?? true
    cfg.sync_orders = saved.sync_orders ?? true
  } else if (item.category === 'notifications') {
    cfg.notify_hot_lead = saved.notify_hot_lead ?? true
    cfg.notify_meeting_booked = saved.notify_meeting_booked ?? true
    cfg.notify_new_order = saved.notify_new_order ?? true
    cfg.notify_payment_paid = saved.notify_payment_paid ?? true
  }

  formConfig.value = cfg
}

// Check whether user has entered at least one credential (or connector is already connected) before unlocking workflow settings
const hasRequiredCredentials = computed(() => {
  if (!activeProvider.value) return false
  if (activeProvider.value.is_enabled) return true
  const defs = providerFieldDefs[activeProvider.value.provider]?.fields || []
  if (defs.length === 0) return true
  return defs.some(f => String(formConfig.value[f.key] || '').trim().length > 0)
})

function toggleTeamCC(teamId: string) {
  const arr: string[] = formConfig.value.cc_team_ids || []
  const idx = arr.indexOf(teamId)
  if (idx >= 0) arr.splice(idx, 1)
  else arr.push(teamId)
  formConfig.value.cc_team_ids = [...arr]
}

function toggleUserCC(userId: string) {
  const arr: string[] = formConfig.value.cc_user_ids || []
  const idx = arr.indexOf(userId)
  if (idx >= 0) arr.splice(idx, 1)
  else arr.push(userId)
  formConfig.value.cc_user_ids = [...arr]
}

function buildPayloadConfig() {
  const cfg = { ...formConfig.value }
  if (activeProvider.value?.category === 'calendar') {
    cfg.cc_emails = formExtraCCEmails.value
      .split(',')
      .map(s => s.trim())
      .filter(Boolean)
  }
  return cfg
}

async function handleOneClickConnect() {
  if (!activeProvider.value) return
  const meta = oauthProviders[activeProvider.value.provider]
  if (meta?.needsStoreURL && !oauthStoreURL.value.trim()) {
    toast.error(`Please enter your ${activeProvider.value.display_name} store URL first`)
    return
  }
  connectingOAuth.value = true
  try {
    const res = await integrationsService.startOAuth(activeProvider.value.provider, oauthStoreURL.value.trim())
    const authURL = (res.data as any)?.data?.auth_url || (res.data as any)?.auth_url
    if (!authURL) {
      toast.error('Could not start approval flow')
      return
    }
    window.location.href = authURL
  } catch (err: any) {
    const msg = err?.response?.data?.message || '1-click approval not configured yet — you can use Advanced manual keys below'
    toast.error(msg)
    showManualCreds.value = true
  } finally {
    connectingOAuth.value = false
  }
}

async function saveProviderConfig() {
  if (!activeProvider.value) return
  saving.value = true
  try {
    await integrationsService.upsert(activeProvider.value.provider, {
      is_enabled: formEnabled.value,
      account_email: formAccountEmail.value,
      config: buildPayloadConfig()
    })
    toast.success(`${activeProvider.value.display_name} connected & rules saved!`)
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
      config: buildPayloadConfig()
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

function formatTime(ts?: string) {
  if (!ts) return '—'
  const d = new Date(ts)
  if (isNaN(d.getTime())) return ts
  return d.toLocaleString([], { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' })
}

onMounted(async () => {
  await loadAll(false)
  const connected = route.query.connected as string | undefined
  const oauthErr = route.query.oauth_error as string | undefined
  if (connected) {
    toast.success(`${connected.replace(/_/g, ' ')} connected successfully!`)
    const match = integrations.value.find(i => i.provider === connected)
    if (match) openConfigDrawer(match)
    router.replace({ path: '/integrations' })
  } else if (oauthErr) {
    toast.error(`Connection cancelled or failed: ${oauthErr}`)
    router.replace({ path: '/integrations' })
  }
})
onActivated(() => loadAll(true))
onDeactivated(() => {
  activeProvider.value = null
})
</script>

<template>
  <div class="p-6 max-w-[1440px] mx-auto space-y-5">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold text-white light:text-slate-900 tracking-tight flex items-center gap-2.5">
          <span class="h-9 w-9 rounded-xl bg-[#0A4740] text-emerald-300 flex items-center justify-center">
            <Plug class="h-5 w-5" />
          </span>
          Integrations
        </h1>
        <p class="text-sm text-slate-400 light:text-slate-500 mt-1">
          Connect apps for your organization — each connector unlocks its own automation rules once connected.
        </p>
      </div>

      <div class="flex items-center gap-2.5 shrink-0 flex-wrap">
        <Button
          v-if="hasCommerceConnected"
          variant="outline"
          size="sm"
          class="h-10 gap-1.5"
          @click="router.push('/ecommerce')"
        >
          <ShoppingBag class="h-3.5 w-3.5 text-emerald-600" />
          Open E-Commerce Hub
        </Button>
        <div class="px-3.5 py-2 rounded-xl bg-white/[0.03] border border-white/[0.08] light:bg-white light:border-slate-200 text-xs flex items-center gap-3">
          <span><strong class="text-emerald-600">{{ connectedCount }}</strong> Connected</span>
        </div>
        <Button variant="outline" size="sm" class="h-10 gap-1.5" @click="loadAll(false)">
          <RefreshCw class="h-3.5 w-3.5" />
          Refresh
        </Button>
      </div>
    </div>

    <!-- Top Tabs (Scheduled Meetings appears only once a Calendar connector is connected) -->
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
        Connectors ({{ integrations.length }})
      </button>
      <button
        v-if="hasCalendarConnected"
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

    <!-- TAB 1: COMPACT BRAND-LOGO CONNECTOR GRID -->
    <div v-if="activeTopTab === 'catalog'" class="space-y-4">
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
          <Input v-model="searchQuery" placeholder="Search apps..." class="pl-9 h-10 text-xs" />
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

    <!-- TAB 2: SCHEDULED MEETINGS DATATABLE (Shown only when Calendar is connected) -->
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
              <td class="py-3.5 px-4 font-semibold text-white light:text-slate-900">{{ m.title }}</td>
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
                  <span :class="['inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10.5px] font-semibold', m.whatsapp_sent ? 'bg-emerald-500/15 text-emerald-600' : 'bg-slate-500/10 text-slate-400']">
                    <MessageSquare class="h-2.5 w-2.5" /> WA {{ m.whatsapp_sent ? 'Sent' : 'No' }}
                  </span>
                  <span :class="['inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10.5px] font-semibold', m.email_invite_sent ? 'bg-teal-500/15 text-teal-600' : 'bg-slate-500/10 text-slate-400']">
                    <Mail class="h-2.5 w-2.5" /> Email {{ m.email_invite_sent ? 'Sent' : 'No' }}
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

    <!-- Right-Side Slide-Over Connector & Inline Workflow Configuration Drawer -->
    <Teleport to="body">
      <div
        v-if="activeProvider"
        class="fixed inset-0 z-50 flex justify-end bg-black/45 backdrop-blur-[2px]"
        @click.self="activeProvider = null"
      >
        <aside class="w-full max-w-lg h-full bg-[#0d121d] light:bg-white border-l border-white/10 light:border-slate-200 shadow-2xl flex flex-col overflow-hidden">
          <!-- Header -->
          <div class="px-6 py-4 bg-[#0A4740] text-white flex items-center justify-between gap-3 shrink-0">
            <div class="flex items-center gap-3 min-w-0">
              <div class="h-9 w-9 rounded-xl bg-white p-1.5 flex items-center justify-center shrink-0">
                <img
                  v-if="providerBrandMeta[activeProvider.provider]?.logo && !brokenLogos[activeProvider.provider]"
                  :src="providerBrandMeta[activeProvider.provider].logo"
                  :alt="activeProvider.display_name"
                  class="h-6 w-6 object-contain"
                />
                <component v-else :is="categoryIcon(activeProvider.category)" class="h-5 w-5 text-emerald-700" />
              </div>
              <div class="min-w-0">
                <h2 class="text-base font-bold text-white truncate">{{ activeProvider.display_name }}</h2>
                <p class="text-[11px] text-emerald-200 capitalize">{{ activeProvider.category }} connector</p>
              </div>
            </div>
            <button
              type="button"
              @click="activeProvider = null"
              class="h-8 w-8 rounded-lg bg-white/10 hover:bg-white/20 text-white flex items-center justify-center"
            >
              <X class="h-4 w-4" />
            </button>
          </div>

          <!-- Body -->
          <div class="flex-1 overflow-y-auto p-6 space-y-5">
            <div class="rounded-xl bg-emerald-500/10 light:bg-emerald-50 border border-emerald-500/20 light:border-emerald-200 p-3.5 text-xs text-emerald-800 light:text-emerald-900 leading-relaxed">
              {{ providerFieldDefs[activeProvider.provider]?.guide || activeProvider.description }}
            </div>

            <!-- Step 1: 1-Click Approval Connect (Zero manual key hunting!) -->
            <div class="space-y-3">
              <div class="text-[11px] font-bold uppercase tracking-wider text-slate-400 light:text-slate-500">
                1. Connect Account
              </div>

              <!-- 1-Click OAuth / Store Approval Card -->
              <div
                v-if="oauthProviders[activeProvider.provider]"
                class="rounded-2xl border border-emerald-500/25 light:border-emerald-200 bg-white/[0.03] light:bg-slate-50 p-4 space-y-3"
              >
                <div v-if="activeProvider.is_enabled && activeProvider.status === 'connected'" class="flex items-center justify-between gap-2 text-xs">
                  <span class="inline-flex items-center gap-1.5 font-semibold text-emerald-600">
                    <CheckCircle2 class="h-4 w-4" />
                    Connected {{ activeProvider.account_email ? '(' + activeProvider.account_email + ')' : '' }}
                  </span>
                  <button type="button" class="text-[11px] font-semibold text-slate-400 hover:text-emerald-600 underline" @click="handleOneClickConnect">
                    Reconnect
                  </button>
                </div>

                <div v-if="oauthProviders[activeProvider.provider]?.needsStoreURL" class="space-y-1">
                  <label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Your Store URL</label>
                  <Input
                    v-model="oauthStoreURL"
                    autocomplete="off"
                    :placeholder="oauthProviders[activeProvider.provider]?.storePlaceholder"
                    class="h-10 text-xs"
                  />
                </div>

                <Button
                  type="button"
                  class="w-full h-11 bg-[#0A4740] hover:bg-[#083832] text-white text-xs font-bold gap-2 rounded-xl"
                  :disabled="connectingOAuth"
                  @click="handleOneClickConnect"
                >
                  <ExternalLink class="h-4 w-4" />
                  {{ connectingOAuth ? 'Redirecting to approval screen...' : oauthProviders[activeProvider.provider].buttonLabel }}
                </Button>

                <div class="text-center">
                  <button
                    type="button"
                    @click="showManualCreds = !showManualCreds"
                    class="text-[11px] font-medium text-slate-400 hover:text-slate-600 underline"
                  >
                    {{ showManualCreds ? 'Hide manual API credentials' : 'Advanced: Connect manually with API keys' }}
                  </button>
                </div>
              </div>

              <!-- Manual Credentials (hidden by default for 1-click OAuth providers; always shown for API-key providers) -->
              <div v-if="showManualCreds" class="space-y-3 pt-1">
                <label class="flex items-center justify-between p-3 rounded-xl border border-white/10 light:border-slate-200 cursor-pointer">
                  <span class="text-xs font-semibold text-white light:text-slate-800">Enable Connector</span>
                  <input type="checkbox" v-model="formEnabled" class="h-4 w-4 accent-emerald-600 rounded" />
                </label>

                <div class="space-y-1">
                  <label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Account Label (optional)</label>
                  <Input
                    v-model="formAccountEmail"
                    autocomplete="off"
                    name="nexwhat_integ_label"
                    placeholder="My Store / Team Calendar"
                    class="h-10 text-xs"
                  />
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
                    :name="'nexwhat_' + activeProvider.provider + '_' + field.key"
                    autocomplete="new-password"
                    :placeholder="field.placeholder"
                    class="h-10 text-xs font-mono"
                  />
                </div>
              </div>
            </div>

            <!-- Step 2: Connector-Specific Workflow Rules (unlocked only once credentials are entered/connected!) -->
            <div class="pt-4 border-t border-white/[0.08] light:border-slate-200 space-y-4">
              <div class="flex items-center justify-between">
                <div class="text-[11px] font-bold uppercase tracking-wider text-emerald-600 flex items-center gap-1.5">
                  <Zap class="h-3.5 w-3.5" />
                  2. Automation &amp; Workflow Rules
                </div>
                <span v-if="!hasRequiredCredentials" class="inline-flex items-center gap-1 text-[10.5px] text-slate-400">
                  <Lock class="h-3 w-3" /> Enter credentials above to unlock
                </span>
              </div>

              <div v-if="!hasRequiredCredentials" class="rounded-xl border border-dashed border-slate-300 light:bg-slate-50 p-4 text-xs text-slate-500 text-center">
                Connect <strong>{{ activeProvider.display_name }}</strong> above to configure its automated workflows.
              </div>

              <!-- CALENDAR WORKFLOW RULES (inside Google Calendar / Outlook / Cal.com / Zoom) -->
              <div v-else-if="activeProvider.category === 'calendar'" class="space-y-4">
                <label class="flex items-center justify-between p-3 rounded-xl border border-emerald-500/25 light:border-emerald-200 bg-emerald-500/5 light:bg-emerald-50/50 cursor-pointer">
                  <div>
                    <div class="text-xs font-bold text-white light:text-slate-900">Auto-Schedule Meetings from WhatsApp</div>
                    <div class="text-[11px] text-slate-400 light:text-slate-500">Automatically book when a lead shares a time slot</div>
                  </div>
                  <input type="checkbox" v-model="formConfig.auto_schedule" class="h-4 w-4 accent-emerald-600 rounded" />
                </label>

                <div class="grid grid-cols-2 gap-3">
                  <div class="space-y-1">
                    <label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Default Duration</label>
                    <select v-model="formConfig.default_duration_mins" class="w-full h-10 rounded-xl border border-white/10 light:border-slate-200 bg-black/30 light:bg-white px-3 text-xs text-white light:text-slate-800">
                      <option :value="15">15 minutes</option>
                      <option :value="30">30 minutes</option>
                      <option :value="45">45 minutes</option>
                      <option :value="60">60 minutes</option>
                    </select>
                  </div>
                  <div class="space-y-1">
                    <label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Timezone</label>
                    <select v-model="formConfig.timezone" class="w-full h-10 rounded-xl border border-white/10 light:border-slate-200 bg-black/30 light:bg-white px-3 text-xs text-white light:text-slate-800">
                      <option value="Asia/Kolkata">Asia/Kolkata (IST)</option>
                      <option value="Asia/Dubai">Asia/Dubai (GST)</option>
                      <option value="Asia/Singapore">Asia/Singapore (SGT)</option>
                      <option value="Europe/London">Europe/London</option>
                      <option value="America/New_York">America/New_York</option>
                      <option value="UTC">UTC</option>
                    </select>
                  </div>
                </div>

                <!-- CC Teams -->
                <div class="space-y-1.5">
                  <label class="text-[11px] font-semibold text-slate-400 light:text-slate-600 flex items-center gap-1.5">
                    <Users class="h-3.5 w-3.5 text-emerald-600" /> CC Organization Teams
                  </label>
                  <div v-if="teams.length === 0" class="text-[11px] text-slate-400">
                    No teams yet (create in Settings → Team &amp; Access).
                  </div>
                  <div v-else class="flex flex-wrap gap-1.5">
                    <button
                      v-for="t in teams"
                      :key="t.id"
                      type="button"
                      @click="toggleTeamCC(t.id)"
                      :class="[
                        'px-2.5 py-1.5 rounded-lg text-[11px] font-semibold border transition',
                        (formConfig.cc_team_ids || []).includes(t.id)
                          ? 'bg-[#0A4740] text-white border-[#0A4740]'
                          : 'bg-white light:bg-white text-slate-700 border-slate-200 hover:border-emerald-400'
                      ]"
                    >
                      {{ t.name }}
                    </button>
                  </div>
                </div>

                <!-- CC Users -->
                <div v-if="users.length > 0" class="space-y-1.5">
                  <label class="text-[11px] font-semibold text-slate-400 light:text-slate-600 flex items-center gap-1.5">
                    <Mail class="h-3.5 w-3.5 text-emerald-600" /> CC Team Members
                  </label>
                  <div class="flex flex-wrap gap-1.5">
                    <button
                      v-for="u in users"
                      :key="u.id"
                      type="button"
                      @click="toggleUserCC(u.id)"
                      :class="[
                        'px-2.5 py-1 rounded-lg text-[11px] font-medium border transition',
                        (formConfig.cc_user_ids || []).includes(u.id)
                          ? 'bg-emerald-600 text-white border-emerald-600'
                          : 'bg-white light:bg-white text-slate-700 border-slate-200 hover:border-emerald-400'
                      ]"
                    >
                      {{ u.name || u.email }}
                    </button>
                  </div>
                </div>

                <div class="space-y-1">
                  <label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Additional CC Emails (comma separated)</label>
                  <Input v-model="formExtraCCEmails" placeholder="founder@company.com, sales@company.com" class="h-10 text-xs" />
                </div>

                <div class="flex items-center gap-5 flex-wrap text-xs text-slate-300 light:text-slate-700 font-medium">
                  <label class="inline-flex items-center gap-1.5 cursor-pointer">
                    <input type="checkbox" v-model="formConfig.send_whatsapp_confirm" class="accent-emerald-600" />
                    WhatsApp Confirmation
                  </label>
                  <label class="inline-flex items-center gap-1.5 cursor-pointer">
                    <input type="checkbox" v-model="formConfig.send_email_invite" class="accent-emerald-600" />
                    Email Invite (.ics)
                  </label>
                </div>

                <div class="space-y-1">
                  <label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">
                    WhatsApp Confirmation Template
                  </label>
                  <textarea
                    v-model="formConfig.confirmation_template"
                    rows="4"
                    class="w-full rounded-xl border border-white/10 light:border-slate-200 bg-black/30 light:bg-white p-3 text-xs text-white light:text-slate-800"
                  />
                </div>
              </div>

              <!-- E-COMMERCE WORKFLOW RULES (inside Shopify / WooCommerce) -->
              <div v-else-if="activeProvider.category === 'ecommerce'" class="space-y-3 text-xs">
                <label class="flex items-center justify-between p-3 rounded-xl border border-white/10 light:border-slate-200 cursor-pointer">
                  <span class="font-semibold text-white light:text-slate-800">Auto-Sync Products into E-Commerce Hub &amp; AI Agents</span>
                  <input type="checkbox" v-model="formConfig.auto_sync_products" class="h-4 w-4 accent-emerald-600" />
                </label>
                <label class="flex items-center justify-between p-3 rounded-xl border border-white/10 light:border-slate-200 cursor-pointer">
                  <span class="font-semibold text-white light:text-slate-800">Send Instant WhatsApp Order Confirmations</span>
                  <input type="checkbox" v-model="formConfig.send_order_confirmation" class="h-4 w-4 accent-emerald-600" />
                </label>
                <label class="flex items-center justify-between p-3 rounded-xl border border-white/10 light:border-slate-200 cursor-pointer">
                  <span class="font-semibold text-white light:text-slate-800">Enable Abandoned Cart WhatsApp Reminder</span>
                  <input type="checkbox" v-model="formConfig.abandoned_cart_reminder" class="h-4 w-4 accent-emerald-600" />
                </label>
              </div>

              <!-- PAYMENT WORKFLOW RULES (inside Razorpay / Stripe) -->
              <div v-else-if="activeProvider.category === 'payments'" class="space-y-3 text-xs">
                <label class="flex items-center justify-between p-3 rounded-xl border border-white/10 light:border-slate-200 cursor-pointer">
                  <span class="font-semibold text-white light:text-slate-800">Auto-Send Payment Link on WhatsApp Orders</span>
                  <input type="checkbox" v-model="formConfig.auto_send_payment_link" class="h-4 w-4 accent-emerald-600" />
                </label>
                <div class="space-y-1">
                  <label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Default Currency</label>
                  <select v-model="formConfig.default_currency" class="w-full h-10 rounded-xl border border-white/10 light:border-slate-200 bg-black/30 light:bg-white px-3 text-xs text-white light:text-slate-800">
                    <option value="INR">INR (₹)</option>
                    <option value="USD">USD ($)</option>
                    <option value="AED">AED</option>
                    <option value="EUR">EUR (€)</option>
                    <option value="GBP">GBP (£)</option>
                  </select>
                </div>
                <label class="flex items-center justify-between p-3 rounded-xl border border-white/10 light:border-slate-200 cursor-pointer">
                  <span class="font-semibold text-white light:text-slate-800">Allow Cash on Delivery (COD) Option</span>
                  <input type="checkbox" v-model="formConfig.allow_cod" class="h-4 w-4 accent-emerald-600" />
                </label>
                <label class="flex items-center justify-between p-3 rounded-xl border border-white/10 light:border-slate-200 cursor-pointer">
                  <span class="font-semibold text-white light:text-slate-800">Send WhatsApp Receipt on Payment Paid</span>
                  <input type="checkbox" v-model="formConfig.send_payment_receipt" class="h-4 w-4 accent-emerald-600" />
                </label>
              </div>

              <!-- CRM & SHEETS WORKFLOW RULES -->
              <div v-else-if="activeProvider.category === 'crm'" class="space-y-3 text-xs">
                <div class="space-y-1">
                  <label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Lead Sync Scope</label>
                  <select v-model="formConfig.sync_scope" class="w-full h-10 rounded-xl border border-white/10 light:border-slate-200 bg-black/30 light:bg-white px-3 text-xs text-white light:text-slate-800">
                    <option value="all_leads">Sync All Captured Leads</option>
                    <option value="hot_only">Sync Hot Leads Only</option>
                  </select>
                </div>
                <label class="flex items-center justify-between p-3 rounded-xl border border-white/10 light:border-slate-200 cursor-pointer">
                  <span class="font-semibold text-white light:text-slate-800">Sync Scheduled Meetings</span>
                  <input type="checkbox" v-model="formConfig.sync_meetings" class="h-4 w-4 accent-emerald-600" />
                </label>
                <label class="flex items-center justify-between p-3 rounded-xl border border-white/10 light:border-slate-200 cursor-pointer">
                  <span class="font-semibold text-white light:text-slate-800">Sync Paid E-Commerce Orders</span>
                  <input type="checkbox" v-model="formConfig.sync_orders" class="h-4 w-4 accent-emerald-600" />
                </label>
              </div>

              <!-- ALERTS & WEBHOOKS WORKFLOW RULES -->
              <div v-else class="space-y-2.5 text-xs">
                <label class="flex items-center justify-between p-3 rounded-xl border border-white/10 light:border-slate-200 cursor-pointer">
                  <span class="font-semibold text-white light:text-slate-800">Notify on Hot Lead Captured</span>
                  <input type="checkbox" v-model="formConfig.notify_hot_lead" class="h-4 w-4 accent-emerald-600" />
                </label>
                <label class="flex items-center justify-between p-3 rounded-xl border border-white/10 light:border-slate-200 cursor-pointer">
                  <span class="font-semibold text-white light:text-slate-800">Notify on Meeting Auto-Scheduled</span>
                  <input type="checkbox" v-model="formConfig.notify_meeting_booked" class="h-4 w-4 accent-emerald-600" />
                </label>
                <label class="flex items-center justify-between p-3 rounded-xl border border-white/10 light:border-slate-200 cursor-pointer">
                  <span class="font-semibold text-white light:text-slate-800">Notify on New Order / Payment Received</span>
                  <input type="checkbox" v-model="formConfig.notify_new_order" class="h-4 w-4 accent-emerald-600" />
                </label>
              </div>
            </div>
          </div>

          <!-- Footer -->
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

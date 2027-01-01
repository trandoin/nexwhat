<script setup lang="ts">
import { ref, computed, onMounted, onActivated, onDeactivated } from 'vue'
import { useRouter } from 'vue-router'
import { leadsService, teamsService, type LeadItem } from '@/services/api'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { toast } from 'vue-sonner'
import {
  Flame,
  Bot,
  Workflow,
  Search,
  Download,
  MessageSquare,
  Trash2,
  UserCheck,
  RefreshCw,
  CheckCircle2,
  AlertCircle,
  Phone,
  Eye,
  X,
  Calendar,
  ExternalLink,
  Mail,
  Users,
  Clock,
  Send,
  Plug,
  ArrowUpDown
} from 'lucide-vue-next'

const router = useRouter()

const loading = ref(true)
const leads = ref<LeadItem[]>([])
const hotCount = ref(0)
const unreadCount = ref(0)
const teams = ref<Array<{ id: string; name: string }>>([])

const activeFilter = ref<'all' | 'hot' | 'meetings' | 'ai_agent' | 'chatbot_workflow' | 'needs_human'>('all')
const stageFilter = ref<string>('all')
const searchQuery = ref('')
const sortField = ref<'last_activity_at' | 'contact_name' | 'intent_level'>('last_activity_at')
const sortDir = ref<'asc' | 'desc'>('desc')

// Right-side Detail Drawer state
const selectedLead = ref<LeadItem | null>(null)
const showScheduleForm = ref(false)
const scheduling = ref(false)
const scheduleForm = ref({
  title: '',
  start_time: '',
  duration_mins: 30,
  client_email: '',
  cc_team_ids: [] as string[],
  cc_emails_text: '',
  send_whatsapp: true,
  send_email_invite: true
})

async function loadLeads(silent = false) {
  if (!silent && leads.value.length === 0) loading.value = true
  try {
    const res = await leadsService.list()
    const payload = (res.data as any)?.data || res.data
    leads.value = payload?.leads || []
    hotCount.value = payload?.hot_count || 0
    unreadCount.value = payload?.unread_count || 0
    if (selectedLead.value) {
      const updated = leads.value.find(l => l.id === selectedLead.value?.id)
      if (updated) selectedLead.value = updated
    }
    if (unreadCount.value > 0) {
      leadsService.markAllRead().catch(() => {})
      window.dispatchEvent(new CustomEvent('nexwhat:leads-read'))
    }
  } catch (err: any) {
    if (!silent) toast.error(err?.response?.data?.message || 'Failed to load leads')
  } finally {
    loading.value = false
  }
}

async function loadTeams() {
  try {
    const res = await teamsService.list()
    const payload = (res.data as any)?.data || res.data
    teams.value = Array.isArray(payload) ? payload : payload?.teams || []
  } catch {
    teams.value = []
  }
}

const meetingsCount = computed(() => leads.value.filter(l => !!l.meeting_link || !!l.meeting_time).length)
const needsHumanCount = computed(() => leads.value.filter(l => l.needs_human).length)

function extractEmail(lead: LeadItem): string {
  if (lead.meeting_attendees?.client_email) return lead.meeting_attendees.client_email
  const data = lead.extracted_data || {}
  for (const val of Object.values(data)) {
    const s = String(val || '')
    const m = s.match(/[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}/)
    if (m) return m[0]
  }
  const m = String(lead.summary || '').match(/[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}/)
  return m ? m[0] : ''
}

function extractSlot(lead: LeadItem): string {
  const data = lead.extracted_data || {}
  for (const k of ['callback_slot', 'meeting_time', 'preferred_time', 'appointment_time', 'slot', 'schedule', 'date_time']) {
    if (data[k]) return String(data[k])
  }
  return ''
}

const filteredLeads = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  const intentRank: Record<string, number> = { hot: 3, qualified: 2, enquiry: 1 }

  const list = leads.value.filter(l => {
    if (activeFilter.value === 'hot' && l.intent_level !== 'hot') return false
    if (activeFilter.value === 'meetings' && !l.meeting_link && !l.meeting_time) return false
    if (activeFilter.value === 'ai_agent' && l.source_type !== 'ai_agent') return false
    if (activeFilter.value === 'chatbot_workflow' && l.source_type !== 'chatbot_workflow') return false
    if (activeFilter.value === 'needs_human' && !l.needs_human) return false
    if (stageFilter.value !== 'all' && (l.stage || 'new') !== stageFilter.value) return false
    if (q) {
      const extractedText = l.extracted_data ? Object.values(l.extracted_data).join(' ') : ''
      const hay = `${l.contact_name} ${l.phone_number} ${l.summary} ${l.last_message} ${l.source_name} ${l.stage} ${extractedText}`.toLowerCase()
      if (!hay.includes(q)) return false
    }
    return true
  })

  return [...list].sort((a, b) => {
    let cmp = 0
    if (sortField.value === 'contact_name') {
      cmp = (a.contact_name || a.phone_number || '').localeCompare(b.contact_name || b.phone_number || '')
    } else if (sortField.value === 'intent_level') {
      cmp = (intentRank[a.intent_level] || 0) - (intentRank[b.intent_level] || 0)
    } else {
      const ta = new Date(a.last_activity_at || a.updated_at || 0).getTime()
      const tb = new Date(b.last_activity_at || b.updated_at || 0).getTime()
      cmp = ta - tb
    }
    return sortDir.value === 'asc' ? cmp : -cmp
  })
})

function toggleSort(field: 'last_activity_at' | 'contact_name' | 'intent_level') {
  if (sortField.value === field) {
    sortDir.value = sortDir.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortField.value = field
    sortDir.value = field === 'contact_name' ? 'asc' : 'desc'
  }
}

function openLeadDrawer(lead: LeadItem, autoOpenSchedule = false) {
  selectedLead.value = lead
  showScheduleForm.value = autoOpenSchedule
  scheduleForm.value = {
    title: `Meeting with ${lead.contact_name || lead.phone_number}`,
    start_time: extractSlot(lead) || 'Tomorrow 11 AM',
    duration_mins: 30,
    client_email: extractEmail(lead),
    cc_team_ids: [],
    cc_emails_text: '',
    send_whatsapp: true,
    send_email_invite: true
  }
}

function closeDrawer() {
  selectedLead.value = null
  showScheduleForm.value = false
}

function toggleTeamCC(teamId: string) {
  const idx = scheduleForm.value.cc_team_ids.indexOf(teamId)
  if (idx >= 0) scheduleForm.value.cc_team_ids.splice(idx, 1)
  else scheduleForm.value.cc_team_ids.push(teamId)
}

async function submitScheduleMeeting() {
  if (!selectedLead.value) return
  scheduling.value = true
  try {
    const extraEmails = scheduleForm.value.cc_emails_text
      .split(',')
      .map(s => s.trim())
      .filter(Boolean)

    const res = await leadsService.scheduleMeeting(selectedLead.value.id, {
      title: scheduleForm.value.title,
      start_time: scheduleForm.value.start_time,
      duration_mins: Number(scheduleForm.value.duration_mins) || 30,
      client_email: scheduleForm.value.client_email,
      cc_team_ids: scheduleForm.value.cc_team_ids,
      cc_emails: extraEmails,
      send_whatsapp: scheduleForm.value.send_whatsapp,
      send_email_invite: scheduleForm.value.send_email_invite
    })
    const payload = (res.data as any)?.data || res.data
    if (payload?.lead) {
      const idx = leads.value.findIndex(l => l.id === selectedLead.value?.id)
      if (idx >= 0) leads.value[idx] = payload.lead
      selectedLead.value = payload.lead
    } else {
      await loadLeads(true)
    }
    showScheduleForm.value = false
    toast.success('Meeting scheduled & confirmation sent on WhatsApp!')
  } catch (err: any) {
    toast.error(err?.response?.data?.message || 'Failed to schedule meeting')
  } finally {
    scheduling.value = false
  }
}

async function updateStage(lead: LeadItem, stage: string) {
  const prev = lead.stage
  lead.stage = stage as any
  try {
    await leadsService.update(lead.id, { stage, is_read: true })
    toast.success(`Lead moved to ${stage}`)
  } catch {
    lead.stage = prev
    toast.error('Failed to update lead stage')
  }
}

async function deleteLead(lead: LeadItem) {
  if (!confirm(`Remove lead "${lead.contact_name || lead.phone_number}"?`)) return
  try {
    await leadsService.delete(lead.id)
    leads.value = leads.value.filter(l => l.id !== lead.id)
    if (selectedLead.value?.id === lead.id) closeDrawer()
    toast.success('Lead removed')
  } catch {
    toast.error('Failed to delete lead')
  }
}

function openChat(lead: LeadItem) {
  closeDrawer()
  router.push(`/chat/${lead.contact_id}`)
}

function exportCSV() {
  const rows = [
    ['Name', 'Phone', 'Email', 'Intent', 'Source', 'What They Want', 'Meeting Time', 'Meeting Link', 'Stage', 'Last Activity']
  ]
  for (const l of filteredLeads.value) {
    rows.push([
      l.contact_name || '',
      l.phone_number || '',
      extractEmail(l),
      l.intent_level || '',
      l.source_name || l.source_type || '',
      (l.summary || l.last_message || '').replace(/\r?\n/g, ' '),
      l.meeting_time || '',
      l.meeting_link || '',
      l.stage || 'new',
      l.last_activity_at || l.updated_at || ''
    ])
  }
  const csv = rows.map(r => r.map(v => `"${String(v).replace(/"/g, '""')}"`).join(',')).join('\n')
  const blob = new Blob([csv], { type: 'text/csv;charset=utf-8;' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `nexwhat-leads-${new Date().toISOString().slice(0, 10)}.csv`
  a.click()
  URL.revokeObjectURL(url)
}

function formatTime(ts?: string) {
  if (!ts) return '—'
  const d = new Date(ts)
  if (isNaN(d.getTime())) return ts
  return d.toLocaleString([], { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' })
}

function fieldEntries(data?: Record<string, any>) {
  if (!data || typeof data !== 'object') return []
  return Object.entries(data).filter(([k, v]) => !k.startsWith('_') && v !== null && String(v).trim() !== '')
}

function initials(name?: string, phone?: string) {
  const base = (name || phone || '?').trim()
  const parts = base.split(/\s+/)
  if (parts.length >= 2) return (parts[0][0] + parts[1][0]).toUpperCase()
  return base.slice(0, 2).toUpperCase()
}

onMounted(() => {
  loadLeads(false)
  loadTeams()
})
onActivated(() => loadLeads(true))
onDeactivated(() => closeDrawer())
</script>

<template>
  <div class="p-6 max-w-[1440px] mx-auto space-y-5">
    <!-- Top Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold text-white light:text-slate-900 tracking-tight flex items-center gap-2.5">
          <span class="h-9 w-9 rounded-xl bg-[#0A4740] text-emerald-300 flex items-center justify-center">
            <Flame class="h-5 w-5" />
          </span>
          Leads &amp; Client Intent
        </h1>
        <p class="text-sm text-slate-400 light:text-slate-500 mt-1">
          Searchable leads table captured from AI Agents &amp; Chatbot Workflows — click any row to inspect full details or book meetings.
        </p>
      </div>

      <div class="flex items-center gap-2 flex-wrap shrink-0">
        <Button variant="outline" size="sm" class="h-10 gap-1.5" @click="router.push('/integrations')">
          <Plug class="h-3.5 w-3.5 text-emerald-600" />
          Integrations &amp; Auto-Meet
        </Button>
        <Button variant="outline" size="sm" class="h-10 gap-1.5" @click="loadLeads(false)">
          <RefreshCw class="h-3.5 w-3.5" />
          Refresh
        </Button>
        <Button variant="outline" size="sm" class="h-10 gap-1.5" :disabled="filteredLeads.length === 0" @click="exportCSV">
          <Download class="h-3.5 w-3.5" />
          Export CSV
        </Button>
      </div>
    </div>

    <!-- Compact KPI Bar -->
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
      <div class="rounded-2xl border border-white/[0.08] light:border-slate-200 bg-[#0d121d] light:bg-white px-4 py-3.5 flex items-center justify-between">
        <div>
          <div class="text-[11px] font-semibold uppercase tracking-wider text-slate-400 light:text-slate-500">Total Leads</div>
          <div class="text-2xl font-bold text-white light:text-slate-900 mt-0.5">{{ leads.length }}</div>
        </div>
        <span class="h-9 w-9 rounded-xl bg-emerald-500/10 text-emerald-600 flex items-center justify-center">
          <UserCheck class="h-4.5 w-4.5" />
        </span>
      </div>
      <div class="rounded-2xl border border-white/[0.08] light:border-slate-200 bg-[#0d121d] light:bg-white px-4 py-3.5 flex items-center justify-between">
        <div>
          <div class="text-[11px] font-semibold uppercase tracking-wider text-slate-400 light:text-slate-500">Hot Leads</div>
          <div class="text-2xl font-bold text-amber-500 mt-0.5">{{ hotCount }}</div>
        </div>
        <span class="h-9 w-9 rounded-xl bg-amber-500/10 text-amber-500 flex items-center justify-center">
          <Flame class="h-4.5 w-4.5" />
        </span>
      </div>
      <div class="rounded-2xl border border-white/[0.08] light:border-slate-200 bg-[#0d121d] light:bg-white px-4 py-3.5 flex items-center justify-between">
        <div>
          <div class="text-[11px] font-semibold uppercase tracking-wider text-slate-400 light:text-slate-500">Meetings Booked</div>
          <div class="text-2xl font-bold text-emerald-600 mt-0.5">{{ meetingsCount }}</div>
        </div>
        <span class="h-9 w-9 rounded-xl bg-teal-500/10 text-teal-600 flex items-center justify-center">
          <Calendar class="h-4.5 w-4.5" />
        </span>
      </div>
      <div class="rounded-2xl border border-white/[0.08] light:border-slate-200 bg-[#0d121d] light:bg-white px-4 py-3.5 flex items-center justify-between">
        <div>
          <div class="text-[11px] font-semibold uppercase tracking-wider text-slate-400 light:text-slate-500">Needs Human</div>
          <div class="text-2xl font-bold text-rose-500 mt-0.5">{{ needsHumanCount }}</div>
        </div>
        <span class="h-9 w-9 rounded-xl bg-rose-500/10 text-rose-500 flex items-center justify-center">
          <AlertCircle class="h-4.5 w-4.5" />
        </span>
      </div>
    </div>

    <!-- Toolbar: Filter Pills + Stage Filter + Search -->
    <div class="flex flex-col lg:flex-row lg:items-center justify-between gap-3">
      <div class="flex items-center gap-1.5 flex-wrap">
        <button
          v-for="tab in [
            { id: 'all', label: 'All Leads' },
            { id: 'hot', label: 'Hot Leads' },
            { id: 'meetings', label: 'Meetings Booked' },
            { id: 'ai_agent', label: 'AI Agent' },
            { id: 'chatbot_workflow', label: 'Chatbot' },
            { id: 'needs_human', label: 'Needs Human' }
          ]"
          :key="tab.id"
          type="button"
          @click="activeFilter = tab.id as any"
          :class="[
            'px-3.5 h-9 rounded-xl text-xs font-semibold transition-colors border',
            activeFilter === tab.id
              ? 'bg-[#0A4740] text-white border-[#0A4740]'
              : 'bg-white/[0.03] light:bg-white border-white/10 light:border-slate-200 text-slate-400 light:text-slate-600 hover:border-emerald-400'
          ]"
        >
          {{ tab.label }}
        </button>
      </div>

      <div class="flex items-center gap-2.5 flex-wrap">
        <select
          v-model="stageFilter"
          class="h-10 rounded-xl border border-white/10 light:border-slate-200 bg-[#0d121d] light:bg-white px-3 text-xs font-medium text-white light:text-slate-700 focus:outline-none focus:ring-2 focus:ring-emerald-500/30"
        >
          <option value="all">All Stages</option>
          <option value="new">New</option>
          <option value="contacted">Contacted</option>
          <option value="converted">Converted</option>
          <option value="closed">Closed</option>
        </select>

        <div class="relative w-full sm:w-72">
          <Search class="h-4 w-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
          <Input
            v-model="searchQuery"
            placeholder="Search name, phone, email, wants..."
            class="pl-9 h-10 text-xs"
          />
        </div>
      </div>
    </div>

    <!-- DataTable Container -->
    <div class="rounded-2xl border border-white/[0.08] light:border-slate-200 bg-[#0d121d] light:bg-white overflow-hidden shadow-xs">
      <div v-if="loading" class="py-16 text-center text-sm text-slate-400 light:text-slate-500">
        Loading leads table...
      </div>

      <div v-else-if="filteredLeads.length === 0" class="p-14 text-center space-y-2">
        <UserCheck class="h-10 w-10 text-emerald-500/60 mx-auto" />
        <div class="text-sm font-semibold text-white light:text-slate-900">No leads match this search or filter</div>
        <p class="text-xs text-slate-400 light:text-slate-500 max-w-md mx-auto">
          Leads from your AI Agents and Chatbot Workflows appear here automatically with full extracted requirements and meeting status.
        </p>
      </div>

      <div v-else class="overflow-x-auto">
        <table class="w-full text-left border-collapse">
          <thead>
            <tr class="border-b border-white/[0.08] light:border-slate-200 bg-white/[0.02] light:bg-slate-50/90 text-[11px] font-semibold uppercase tracking-wider text-slate-400 light:text-slate-500">
              <th class="py-3.5 px-4 cursor-pointer select-none hover:text-emerald-600" @click="toggleSort('contact_name')">
                <span class="inline-flex items-center gap-1">Lead / Contact <ArrowUpDown class="h-3 w-3" /></span>
              </th>
              <th class="py-3.5 px-3 cursor-pointer select-none hover:text-emerald-600" @click="toggleSort('intent_level')">
                <span class="inline-flex items-center gap-1">Intent <ArrowUpDown class="h-3 w-3" /></span>
              </th>
              <th class="py-3.5 px-3 min-w-[260px]">What Client Wants</th>
              <th class="py-3.5 px-3">Meeting</th>
              <th class="py-3.5 px-3">Source</th>
              <th class="py-3.5 px-3">Stage</th>
              <th class="py-3.5 px-3 cursor-pointer select-none hover:text-emerald-600" @click="toggleSort('last_activity_at')">
                <span class="inline-flex items-center gap-1">Activity <ArrowUpDown class="h-3 w-3" /></span>
              </th>
              <th class="py-3.5 px-4 text-right">Actions</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-white/[0.06] light:divide-slate-100 text-xs">
            <tr
              v-for="lead in filteredLeads"
              :key="lead.id"
              @click="openLeadDrawer(lead)"
              :class="[
                'cursor-pointer transition-colors hover:bg-emerald-500/[0.05] light:hover:bg-emerald-50/60',
                selectedLead?.id === lead.id ? 'bg-emerald-500/10 light:bg-emerald-50/90' : ''
              ]"
            >
              <!-- Contact -->
              <td class="py-3.5 px-4 align-middle">
                <div class="flex items-center gap-3 min-w-[180px]">
                  <div class="h-9 w-9 rounded-xl bg-[#0A4740] text-white text-xs font-bold flex items-center justify-center shrink-0">
                    {{ initials(lead.contact_name, lead.phone_number) }}
                  </div>
                  <div class="min-w-0">
                    <div class="font-semibold text-slate-900 dark:text-white truncate max-w-[170px]">
                      {{ lead.contact_name || lead.phone_number }}
                    </div>
                    <div class="text-[11px] text-slate-400 light:text-slate-500 font-mono flex items-center gap-1">
                      <Phone class="h-2.5 w-2.5" />
                      {{ lead.phone_number }}
                    </div>
                    <div v-if="extractEmail(lead)" class="text-[10.5px] text-emerald-600 truncate max-w-[170px]">
                      {{ extractEmail(lead) }}
                    </div>
                  </div>
                </div>
              </td>

              <!-- Intent -->
              <td class="py-3.5 px-3 align-middle whitespace-nowrap">
                <div class="flex flex-col items-start gap-1">
                  <span
                    :class="[
                      'inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-[11px] font-semibold',
                      lead.intent_level === 'hot'
                        ? 'bg-amber-500/15 text-amber-600 border border-amber-500/30 light:bg-amber-50 light:text-amber-700 light:border-amber-200'
                        : lead.intent_level === 'qualified'
                          ? 'bg-emerald-500/15 text-emerald-600 border border-emerald-500/30 light:bg-emerald-50 light:text-emerald-700 light:border-emerald-200'
                          : 'bg-slate-500/15 text-slate-400 border border-slate-500/20 light:bg-slate-100 light:text-slate-700'
                    ]"
                  >
                    <Flame v-if="lead.intent_level === 'hot'" class="h-3 w-3" />
                    <CheckCircle2 v-else class="h-3 w-3" />
                    {{ lead.intent_level === 'hot' ? 'Hot Lead' : lead.intent_level === 'qualified' ? 'Qualified' : 'Enquiry' }}
                  </span>
                  <span
                    v-if="lead.needs_human"
                    class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-semibold bg-rose-500/15 text-rose-600 light:bg-rose-50 light:text-rose-700"
                  >
                    <AlertCircle class="h-2.5 w-2.5" />
                    Needs Human
                  </span>
                </div>
              </td>

              <!-- What Client Wants -->
              <td class="py-3.5 px-3 align-middle max-w-[340px]">
                <div class="text-slate-200 light:text-slate-800 line-clamp-2 leading-relaxed">
                  {{ lead.summary || lead.last_message || 'Expressed interest via WhatsApp' }}
                </div>
                <div v-if="fieldEntries(lead.extracted_data).length > 0" class="text-[10.5px] text-emerald-600 font-medium mt-0.5">
                  {{ fieldEntries(lead.extracted_data).length }} captured detail{{ fieldEntries(lead.extracted_data).length > 1 ? 's' : '' }}
                </div>
              </td>

              <!-- Meeting Status -->
              <td class="py-3.5 px-3 align-middle whitespace-nowrap" @click.stop>
                <div v-if="lead.meeting_link || lead.meeting_time" class="space-y-1">
                  <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[11px] font-semibold bg-emerald-500/15 text-emerald-600 light:bg-emerald-50 light:text-emerald-700">
                    <Calendar class="h-3 w-3" />
                    {{ formatTime(lead.meeting_time) }}
                  </span>
                  <div>
                    <a
                      v-if="lead.meeting_link"
                      :href="lead.meeting_link"
                      target="_blank"
                      rel="noopener"
                      class="inline-flex items-center gap-1 text-[11px] font-semibold text-teal-600 hover:underline"
                    >
                      Join Link <ExternalLink class="h-2.5 w-2.5" />
                    </a>
                  </div>
                </div>
                <button
                  v-else
                  type="button"
                  @click="openLeadDrawer(lead, true)"
                  class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-[11px] font-semibold border border-dashed border-emerald-500/40 text-emerald-600 hover:bg-emerald-500/10 transition"
                >
                  <Calendar class="h-3 w-3" />
                  Schedule
                </button>
              </td>

              <!-- Source -->
              <td class="py-3.5 px-3 align-middle whitespace-nowrap">
                <span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg text-[11px] font-medium bg-white/[0.05] light:bg-slate-100 text-slate-300 light:text-slate-700">
                  <Bot v-if="lead.source_type === 'ai_agent'" class="h-3 w-3 text-emerald-600" />
                  <Workflow v-else class="h-3 w-3 text-purple-600" />
                  {{ lead.source_name || (lead.source_type === 'ai_agent' ? 'AI Agent' : 'Chatbot') }}
                </span>
              </td>

              <!-- Stage -->
              <td class="py-3.5 px-3 align-middle whitespace-nowrap" @click.stop>
                <select
                  :value="lead.stage || 'new'"
                  @change="updateStage(lead, ($event.target as HTMLSelectElement).value)"
                  class="h-8 min-w-[110px] rounded-lg border border-slate-300 dark:border-white/15 bg-white dark:bg-slate-900 px-2.5 text-xs font-semibold text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-emerald-500/30"
                >
                  <option value="new">New</option>
                  <option value="contacted">Contacted</option>
                  <option value="converted">Converted</option>
                  <option value="closed">Closed</option>
                </select>
              </td>

              <!-- Activity -->
              <td class="py-3.5 px-3 align-middle whitespace-nowrap text-[11px] text-slate-400 light:text-slate-500">
                {{ formatTime(lead.last_activity_at || lead.updated_at) }}
              </td>

              <!-- Actions -->
              <td class="py-3.5 px-4 align-middle whitespace-nowrap text-right" @click.stop>
                <div class="inline-flex items-center gap-1.5">
                  <Button
                    size="sm"
                    variant="outline"
                    class="h-8 px-2.5 text-xs gap-1"
                    @click="openLeadDrawer(lead)"
                  >
                    <Eye class="h-3.5 w-3.5" />
                    View
                  </Button>
                  <Button
                    size="sm"
                    class="h-8 px-2.5 text-xs gap-1 bg-[#0A4740] hover:bg-[#083832] text-white"
                    @click="openChat(lead)"
                  >
                    <MessageSquare class="h-3.5 w-3.5" />
                    Chat
                  </Button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Right-Side Slide-Over Lead Detail Sidebar -->
    <Teleport to="body">
      <div
        v-if="selectedLead"
        class="fixed inset-0 z-50 flex justify-end bg-black/45 backdrop-blur-[2px]"
      >
        <aside class="w-full max-w-lg h-full bg-[#0d121d] light:bg-white border-l border-white/10 light:border-slate-200 shadow-2xl flex flex-col overflow-hidden">
          <!-- Drawer Header -->
          <div class="px-6 py-4 bg-[#0A4740] text-white flex items-center justify-between gap-3 shrink-0">
            <div class="flex items-center gap-3 min-w-0">
              <div class="h-10 w-10 rounded-xl bg-white/15 text-white font-bold text-sm flex items-center justify-center shrink-0">
                {{ initials(selectedLead.contact_name, selectedLead.phone_number) }}
              </div>
              <div class="min-w-0">
                <h2 class="text-base font-bold text-white truncate">
                  {{ selectedLead.contact_name || selectedLead.phone_number }}
                </h2>
                <div class="text-xs text-emerald-200 font-mono flex items-center gap-2">
                  <span>{{ selectedLead.phone_number }}</span>
                  <span v-if="extractEmail(selectedLead)">• {{ extractEmail(selectedLead) }}</span>
                </div>
              </div>
            </div>
            <button
              type="button"
              @click="closeDrawer"
              class="h-8 w-8 rounded-lg bg-white/10 hover:bg-white/20 text-white flex items-center justify-center transition"
            >
              <X class="h-4 w-4" />
            </button>
          </div>

          <!-- Drawer Body -->
          <div class="flex-1 overflow-y-auto p-6 space-y-5">
            <!-- Quick Status & Actions -->
            <div class="flex items-center justify-between gap-2 flex-wrap">
              <div class="flex items-center gap-2 flex-wrap">
                <span
                  :class="[
                    'inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-semibold',
                    selectedLead.intent_level === 'hot'
                      ? 'bg-amber-500/15 text-amber-600 light:bg-amber-50 light:text-amber-700'
                      : 'bg-emerald-500/15 text-emerald-600 light:bg-emerald-50 light:text-emerald-700'
                  ]"
                >
                  <Flame v-if="selectedLead.intent_level === 'hot'" class="h-3.5 w-3.5" />
                  {{ selectedLead.intent_level === 'hot' ? 'Hot Lead' : selectedLead.intent_level === 'qualified' ? 'Qualified' : 'Enquiry' }}
                </span>
                <span class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-medium bg-white/[0.05] light:bg-slate-100 text-slate-300 light:text-slate-700">
                  <Bot v-if="selectedLead.source_type === 'ai_agent'" class="h-3.5 w-3.5 text-emerald-600" />
                  <Workflow v-else class="h-3.5 w-3.5 text-purple-600" />
                  {{ selectedLead.source_name || selectedLead.source_type }}
                </span>
              </div>

              <select
                :value="selectedLead.stage || 'new'"
                @change="updateStage(selectedLead, ($event.target as HTMLSelectElement).value)"
                class="h-9 rounded-xl border border-white/10 light:border-slate-200 bg-black/30 light:bg-white px-3 text-xs font-semibold text-white light:text-slate-800"
              >
                <option value="new">Stage: New</option>
                <option value="contacted">Stage: Contacted</option>
                <option value="converted">Stage: Converted</option>
                <option value="closed">Stage: Closed</option>
              </select>
            </div>

            <!-- Scheduled Meeting Card OR 1-Click Scheduler -->
            <div class="rounded-2xl border border-emerald-500/25 light:border-emerald-200 bg-emerald-500/[0.06] light:bg-emerald-50/60 p-4 space-y-3">
              <div class="flex items-center justify-between gap-2">
                <div class="flex items-center gap-2 text-xs font-bold uppercase tracking-wider text-emerald-700">
                  <Calendar class="h-4 w-4" />
                  Meeting &amp; Calendar
                </div>
                <button
                  type="button"
                  @click="showScheduleForm = !showScheduleForm"
                  class="text-xs font-semibold text-emerald-700 hover:underline"
                >
                  {{ showScheduleForm ? 'Cancel' : (selectedLead.meeting_link ? 'Reschedule' : '+ Schedule Now') }}
                </button>
              </div>

              <!-- Existing Scheduled Meeting Info -->
              <div v-if="selectedLead.meeting_link && !showScheduleForm" class="space-y-2 text-xs">
                <div class="flex items-center gap-2 text-slate-200 light:text-slate-800 font-semibold">
                  <Clock class="h-3.5 w-3.5 text-emerald-600" />
                  {{ formatTime(selectedLead.meeting_time) }}
                  <span class="px-2 py-0.5 rounded-md bg-emerald-600/15 text-emerald-700 text-[10.5px] uppercase">
                    {{ (selectedLead.meeting_provider || 'calendar').replace(/_/g, ' ') }}
                  </span>
                </div>
                <a
                  :href="selectedLead.meeting_link"
                  target="_blank"
                  rel="noopener"
                  class="inline-flex items-center gap-1.5 text-xs font-semibold text-emerald-700 bg-white px-3 py-1.5 rounded-lg border border-emerald-200 hover:bg-emerald-50 transition"
                >
                  <ExternalLink class="h-3.5 w-3.5" />
                  {{ selectedLead.meeting_link }}
                </a>
                <div v-if="selectedLead.meeting_attendees?.client_email" class="flex items-center gap-1.5 text-slate-400 light:text-slate-600">
                  <Mail class="h-3.5 w-3.5" />
                  Client: <strong>{{ selectedLead.meeting_attendees.client_email }}</strong>
                </div>
                <div v-if="selectedLead.meeting_attendees?.cc_teams?.length || selectedLead.meeting_attendees?.cc_emails?.length" class="flex items-center gap-1.5 flex-wrap text-slate-400 light:text-slate-600">
                  <Users class="h-3.5 w-3.5" />
                  CC:
                  <span
                    v-for="t in (selectedLead.meeting_attendees?.cc_teams || [])"
                    :key="'t-'+t"
                    class="px-2 py-0.5 rounded-md bg-white light:border light:border-slate-200 text-[11px] font-semibold text-slate-700"
                  >
                    Team: {{ t }}
                  </span>
                  <span
                    v-for="e in (selectedLead.meeting_attendees?.cc_emails || [])"
                    :key="'e-'+e"
                    class="px-2 py-0.5 rounded-md bg-white light:border light:border-slate-200 text-[11px] text-slate-700"
                  >
                    {{ e }}
                  </span>
                </div>
              </div>

              <!-- Empty state before scheduling -->
              <div v-else-if="!showScheduleForm" class="text-xs text-slate-400 light:text-slate-600">
                No meeting booked yet. Click <strong>+ Schedule Now</strong> to book via your connected Calendar (Google / Outlook / Zoom / ICS) and send an instant WhatsApp confirmation with meeting link.
              </div>

              <!-- Inline Schedule Meeting Form -->
              <div v-if="showScheduleForm" class="space-y-3 pt-1">
                <div class="space-y-1">
                  <label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Meeting Title</label>
                  <Input v-model="scheduleForm.title" class="h-9 text-xs bg-white light:bg-white" />
                </div>
                <div class="grid grid-cols-2 gap-2.5">
                  <div class="space-y-1">
                    <label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Date &amp; Time (e.g. Tomorrow 11 AM)</label>
                    <Input v-model="scheduleForm.start_time" placeholder="Tomorrow 11 AM" class="h-9 text-xs bg-white light:bg-white" />
                  </div>
                  <div class="space-y-1">
                    <label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Duration</label>
                    <select
                      v-model="scheduleForm.duration_mins"
                      class="w-full h-9 rounded-lg border border-slate-200 bg-white px-2.5 text-xs text-slate-800"
                    >
                      <option :value="15">15 minutes</option>
                      <option :value="30">30 minutes</option>
                      <option :value="45">45 minutes</option>
                      <option :value="60">60 minutes</option>
                    </select>
                  </div>
                </div>
                <div class="space-y-1">
                  <label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Client Email (for calendar invite)</label>
                  <Input v-model="scheduleForm.client_email" placeholder="client@example.com" class="h-9 text-xs bg-white light:bg-white" />
                </div>

                <!-- CC Teams from Organization Teams -->
                <div v-if="teams.length > 0" class="space-y-1.5">
                  <label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">CC Teams (auto-invites all members)</label>
                  <div class="flex flex-wrap gap-1.5">
                    <button
                      v-for="t in teams"
                      :key="t.id"
                      type="button"
                      @click="toggleTeamCC(t.id)"
                      :class="[
                        'px-2.5 py-1 rounded-lg text-[11px] font-semibold border transition',
                        scheduleForm.cc_team_ids.includes(t.id)
                          ? 'bg-[#0A4740] text-white border-[#0A4740]'
                          : 'bg-white text-slate-700 border-slate-200 hover:border-emerald-400'
                      ]"
                    >
                      {{ t.name }}
                    </button>
                  </div>
                </div>

                <div class="space-y-1">
                  <label class="text-[11px] font-semibold text-slate-400 light:text-slate-600">Additional CC Emails (comma separated)</label>
                  <Input v-model="scheduleForm.cc_emails_text" placeholder="sales@company.com, manager@company.com" class="h-9 text-xs bg-white light:bg-white" />
                </div>

                <div class="flex items-center gap-4 text-xs text-slate-600">
                  <label class="inline-flex items-center gap-1.5 cursor-pointer">
                    <input type="checkbox" v-model="scheduleForm.send_whatsapp" class="rounded accent-emerald-600" />
                    Send WhatsApp confirmation
                  </label>
                  <label class="inline-flex items-center gap-1.5 cursor-pointer">
                    <input type="checkbox" v-model="scheduleForm.send_email_invite" class="rounded accent-emerald-600" />
                    Send Email invite (.ics)
                  </label>
                </div>

                <Button
                  class="w-full h-10 bg-[#0A4740] hover:bg-[#083832] text-white gap-2 text-xs font-semibold"
                  :disabled="scheduling"
                  @click="submitScheduleMeeting"
                >
                  <Send class="h-3.5 w-3.5" />
                  {{ scheduling ? 'Scheduling & Sending...' : 'Book Meeting & Send Confirmation' }}
                </Button>
              </div>
            </div>

            <!-- What the Client Wants -->
            <div class="space-y-1.5">
              <div class="text-[11px] font-bold uppercase tracking-wider text-slate-400 light:text-slate-500">
                What Client Wants
              </div>
              <div class="rounded-xl border border-white/[0.08] light:border-slate-200 bg-white/[0.02] light:bg-slate-50 p-3.5 text-sm text-slate-200 light:text-slate-800 leading-relaxed">
                {{ selectedLead.summary || selectedLead.last_message || 'No summary captured yet.' }}
              </div>
            </div>

            <!-- All Captured Fields -->
            <div v-if="fieldEntries(selectedLead.extracted_data).length > 0" class="space-y-2">
              <div class="text-[11px] font-bold uppercase tracking-wider text-slate-400 light:text-slate-500">
                Captured Details ({{ fieldEntries(selectedLead.extracted_data).length }})
              </div>
              <div class="rounded-xl border border-white/[0.08] light:border-slate-200 overflow-hidden divide-y divide-white/[0.06] light:divide-slate-100">
                <div
                  v-for="[key, val] in fieldEntries(selectedLead.extracted_data)"
                  :key="key"
                  class="px-3.5 py-2.5 flex flex-col sm:flex-row sm:items-start justify-between gap-1 text-xs bg-white/[0.01] light:bg-white"
                >
                  <span class="font-semibold text-slate-400 light:text-slate-500 capitalize shrink-0">
                    {{ key.replace(/_/g, ' ') }}
                  </span>
                  <span class="text-white light:text-slate-900 sm:text-right break-words font-medium">
                    {{ val }}
                  </span>
                </div>
              </div>
            </div>

            <!-- Latest Message -->
            <div v-if="selectedLead.last_message" class="space-y-1.5">
              <div class="text-[11px] font-bold uppercase tracking-wider text-slate-400 light:text-slate-500">
                Latest WhatsApp Message
              </div>
              <div class="rounded-xl border border-white/[0.08] light:border-slate-200 bg-white/[0.02] light:bg-slate-50 p-3.5 text-xs text-slate-300 light:text-slate-700 whitespace-pre-wrap">
                {{ selectedLead.last_message }}
              </div>
            </div>
          </div>

          <!-- Drawer Footer -->
          <div class="px-6 py-4 border-t border-white/[0.08] light:border-slate-200 bg-white/[0.02] light:bg-slate-50 flex items-center justify-between gap-3 shrink-0">
            <Button
              variant="ghost"
              size="sm"
              class="h-10 text-rose-500 hover:text-rose-600 hover:bg-rose-500/10 gap-1.5"
              @click="deleteLead(selectedLead)"
            >
              <Trash2 class="h-4 w-4" />
              Delete
            </Button>
            <Button
              class="h-10 px-5 bg-[#0A4740] hover:bg-[#083832] text-white gap-2 font-semibold"
              @click="openChat(selectedLead)"
            >
              <MessageSquare class="h-4 w-4" />
              Open WhatsApp Chat
            </Button>
          </div>
        </aside>
      </div>
    </Teleport>
  </div>
</template>

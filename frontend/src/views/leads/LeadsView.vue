<script setup lang="ts">
import { ref, computed, onMounted, onActivated } from 'vue'
import { useRouter } from 'vue-router'
import { leadsService, type LeadItem } from '@/services/api'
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
  Phone
} from 'lucide-vue-next'

const router = useRouter()

const loading = ref(true)
const leads = ref<LeadItem[]>([])
const hotCount = ref(0)
const unreadCount = ref(0)

const activeFilter = ref<'all' | 'hot' | 'ai_agent' | 'chatbot_workflow' | 'needs_human'>('all')
const searchQuery = ref('')

async function loadLeads(silent = false) {
  if (!silent && leads.value.length === 0) loading.value = true
  try {
    const res = await leadsService.list()
    const payload = (res.data as any)?.data || res.data
    leads.value = payload?.leads || []
    hotCount.value = payload?.hot_count || 0
    unreadCount.value = payload?.unread_count || 0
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

const filteredLeads = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  return leads.value.filter(l => {
    if (activeFilter.value === 'hot' && l.intent_level !== 'hot') return false
    if (activeFilter.value === 'ai_agent' && l.source_type !== 'ai_agent') return false
    if (activeFilter.value === 'chatbot_workflow' && l.source_type !== 'chatbot_workflow') return false
    if (activeFilter.value === 'needs_human' && !l.needs_human) return false
    if (q) {
      const hay = `${l.contact_name} ${l.phone_number} ${l.summary} ${l.last_message} ${l.source_name}`.toLowerCase()
      if (!hay.includes(q)) return false
    }
    return true
  })
})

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
    toast.success('Lead removed')
  } catch {
    toast.error('Failed to delete lead')
  }
}

function openChat(lead: LeadItem) {
  router.push(`/chat/${lead.contact_id}`)
}

function exportCSV() {
  const rows = [
    ['Name', 'Phone', 'Intent', 'Source Type', 'Source Name', 'What They Want', 'Stage', 'Last Activity']
  ]
  for (const l of filteredLeads.value) {
    rows.push([
      l.contact_name || '',
      l.phone_number || '',
      l.intent_level || '',
      l.source_type || '',
      l.source_name || '',
      (l.summary || l.last_message || '').replace(/\r?\n/g, ' '),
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
  if (!ts) return ''
  const d = new Date(ts)
  if (isNaN(d.getTime())) return ''
  return d.toLocaleString([], { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' })
}

function fieldEntries(data?: Record<string, any>) {
  if (!data || typeof data !== 'object') return []
  return Object.entries(data).filter(([k, v]) => !k.startsWith('_') && v !== null && String(v).trim() !== '')
}

onMounted(() => loadLeads(false))
onActivated(() => loadLeads(true))
</script>

<template>
  <div class="p-6 max-w-7xl mx-auto space-y-6">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold text-white light:text-slate-900 tracking-tight flex items-center gap-2.5">
          <span class="h-9 w-9 rounded-xl bg-[#0A4740] text-emerald-300 flex items-center justify-center">
            <Flame class="h-5 w-5" />
          </span>
          Leads &amp; Client Intent
        </h1>
        <p class="text-sm text-slate-400 light:text-slate-500 mt-1">
          Interested prospects automatically captured from your AI Agents and Chatbot Workflows — see what each client wants in 1 line.
        </p>
      </div>

      <div class="flex items-center gap-2.5 shrink-0">
        <div class="px-3.5 py-2 rounded-xl bg-white/[0.03] border border-white/[0.08] light:bg-white light:border-slate-200 text-xs flex items-center gap-3">
          <span><strong class="text-emerald-600">{{ leads.length }}</strong> Total</span>
          <span class="text-slate-300">|</span>
          <span><strong class="text-amber-600">{{ hotCount }}</strong> Hot</span>
        </div>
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

    <!-- Filter Pills + Search -->
    <div class="flex flex-col md:flex-row md:items-center justify-between gap-3">
      <div class="flex items-center gap-1.5 flex-wrap">
        <button
          v-for="tab in [
            { id: 'all', label: 'All Leads' },
            { id: 'hot', label: 'Hot / Interested' },
            { id: 'ai_agent', label: 'AI Agent' },
            { id: 'chatbot_workflow', label: 'Chatbot Workflow' },
            { id: 'needs_human', label: 'Needs Human' }
          ]"
          :key="tab.id"
          type="button"
          @click="activeFilter = tab.id as any"
          :class="[
            'px-3.5 py-2 rounded-xl text-xs font-semibold transition-colors border',
            activeFilter === tab.id
              ? 'bg-[#0A4740] text-white border-[#0A4740]'
              : 'bg-white/[0.03] light:bg-white border-white/10 light:border-slate-200 text-slate-400 light:text-slate-600 hover:border-emerald-400'
          ]"
        >
          {{ tab.label }}
        </button>
      </div>

      <div class="relative w-full md:w-72">
        <Search class="h-4 w-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
        <Input
          v-model="searchQuery"
          placeholder="Search name, phone, requirement..."
          class="pl-9 h-10 text-xs"
        />
      </div>
    </div>

    <!-- Leads List -->
    <div v-if="loading" class="py-16 text-center text-sm text-slate-400 light:text-slate-500">
      Loading captured leads...
    </div>

    <div
      v-else-if="filteredLeads.length === 0"
      class="rounded-2xl border border-dashed border-white/10 light:border-slate-300 bg-white/[0.02] light:bg-white p-12 text-center space-y-2"
    >
      <UserCheck class="h-10 w-10 text-emerald-500/60 mx-auto" />
      <div class="text-sm font-semibold text-white light:text-slate-900">No leads match this filter yet</div>
      <p class="text-xs text-slate-400 light:text-slate-500 max-w-md mx-auto">
        Whenever a WhatsApp customer asks about pricing/services, submits details in a Chatbot Workflow, or talks to your AI Agent, they automatically appear here with a summary of what they want.
      </p>
    </div>

    <div v-else class="space-y-3">
      <div
        v-for="lead in filteredLeads"
        :key="lead.id"
        class="rounded-2xl border border-white/[0.08] light:border-slate-200 bg-[#0d121d] light:bg-white p-4 sm:p-5 shadow-xs hover:border-emerald-400/60 transition"
      >
        <div class="flex flex-col lg:flex-row lg:items-center justify-between gap-4">
          <!-- Left: Identity + Intent + What They Want -->
          <div class="min-w-0 flex-1 space-y-2">
            <div class="flex items-center gap-2 flex-wrap">
              <!-- Intent Pill -->
              <span
                :class="[
                  'inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-[11px] font-semibold',
                  lead.intent_level === 'hot'
                    ? 'bg-amber-500/15 text-amber-600 border border-amber-500/30 light:bg-amber-50 light:text-amber-700 light:border-amber-200'
                    : lead.intent_level === 'qualified'
                      ? 'bg-emerald-500/15 text-emerald-600 border border-emerald-500/30 light:bg-emerald-50 light:text-emerald-700 light:border-emerald-200'
                      : 'bg-slate-500/15 text-slate-500 border border-slate-300 light:bg-slate-100 light:text-slate-700'
                ]"
              >
                <Flame v-if="lead.intent_level === 'hot'" class="h-3 w-3" />
                <CheckCircle2 v-else class="h-3 w-3" />
                {{ lead.intent_level === 'hot' ? 'Hot Lead' : lead.intent_level === 'qualified' ? 'Qualified' : 'Enquiry' }}
              </span>

              <span
                v-if="lead.needs_human"
                class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-[11px] font-semibold bg-rose-500/15 text-rose-600 border border-rose-500/30 light:bg-rose-50 light:text-rose-700 light:border-rose-200"
              >
                <AlertCircle class="h-3 w-3" />
                Needs Human
              </span>

              <!-- Source Pill -->
              <span class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-[11px] font-medium bg-white/[0.05] light:bg-slate-100 text-slate-300 light:text-slate-700">
                <Bot v-if="lead.source_type === 'ai_agent'" class="h-3 w-3 text-emerald-600" />
                <Workflow v-else class="h-3 w-3 text-purple-600" />
                {{ lead.source_name || (lead.source_type === 'ai_agent' ? 'AI Agent' : 'Chatbot') }}
              </span>

              <span class="text-[11px] text-slate-400 light:text-slate-500 ml-auto lg:ml-0">
                {{ formatTime(lead.last_activity_at || lead.updated_at) }}
              </span>
            </div>

            <!-- Name & Phone -->
            <div class="flex items-center gap-3 flex-wrap">
              <span class="text-base font-bold text-white light:text-slate-900">
                {{ lead.contact_name || lead.phone_number }}
              </span>
              <span class="inline-flex items-center gap-1 text-xs text-slate-400 light:text-slate-500 font-mono">
                <Phone class="h-3 w-3" />
                {{ lead.phone_number }}
              </span>
            </div>

            <!-- What They Want (1-line clean summary) -->
            <div class="text-sm text-slate-200 light:text-slate-800 leading-relaxed">
              <span class="text-xs font-semibold uppercase tracking-wider text-emerald-600 mr-1.5">Wants:</span>
              {{ lead.summary || lead.last_message || 'Expressed interest via WhatsApp' }}
            </div>

            <!-- Extracted Fields Chips -->
            <div v-if="fieldEntries(lead.extracted_data).length > 0" class="flex items-center gap-1.5 flex-wrap pt-0.5">
              <span
                v-for="[key, val] in fieldEntries(lead.extracted_data)"
                :key="key"
                class="px-2 py-0.5 rounded-md text-[11px] bg-emerald-500/10 light:bg-emerald-50 text-emerald-700 border border-emerald-500/20 light:border-emerald-200"
              >
                <strong class="capitalize">{{ key.replace(/_/g, ' ') }}:</strong> {{ val }}
              </span>
            </div>
          </div>

          <!-- Right: Stage + Open Chat -->
          <div class="flex items-center gap-2 shrink-0">
            <select
              :value="lead.stage || 'new'"
              @change="updateStage(lead, ($event.target as HTMLSelectElement).value)"
              class="h-9 rounded-xl border border-white/10 light:border-slate-300 bg-black/30 light:bg-white px-3 text-xs font-semibold text-white light:text-slate-800 focus:outline-none"
            >
              <option value="new">New</option>
              <option value="contacted">Contacted</option>
              <option value="converted">Converted</option>
              <option value="closed">Closed</option>
            </select>

            <Button
              size="sm"
              class="h-9 px-4 rounded-xl bg-[#0A4740] hover:bg-[#0d5a51] text-white font-semibold text-xs gap-1.5"
              @click="openChat(lead)"
            >
              <MessageSquare class="h-3.5 w-3.5" />
              Open Chat
            </Button>

            <Button
              variant="ghost"
              size="icon"
              class="h-9 w-9 text-slate-400 hover:text-rose-500"
              title="Delete lead"
              @click="deleteLead(lead)"
            >
              <Trash2 class="h-4 w-4" />
            </Button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

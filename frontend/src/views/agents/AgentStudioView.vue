<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { agentsService, accountsService, knowledgeRagService, type KnowledgeDocumentItem } from '@/services/api'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { toast } from 'vue-sonner'
import {
  ArrowLeft,
  Bot,
  Sparkles,
  Workflow,
  Send,
  RotateCcw,
  CheckCircle2,
  Loader2,
  Plus,
  Trash2,
  AlertTriangle,
  Play,
  BookOpen,
  Save,
  ShieldAlert,
  MessageSquare,
  ArrowDown,
  ShieldCheck,
  SlidersHorizontal
} from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const agentId = computed(() => String(route.params.id || ''))

const isLoading = ref(true)
const isSaving = ref(false)
const isRefining = ref(false)
const isSimulating = ref(false)
const isConvertingFlow = ref(false)

const agent = ref<any>(null)
const accounts = ref<Array<{ id: string; name: string }>>([])
const ragDocuments = ref<KnowledgeDocumentItem[]>([])
const ragTotalChunks = ref(0)
const activeTab = ref<'for' | 'steps' | 'finds' | 'knows' | 'limits' | 'talks'>('steps')
const showManualEditor = ref(false)
const rightTab = ref<'chat' | 'flow'>('chat')

// Conversational AI Builder Co-Pilot (answers questions directly, asks approval before applying changes)
const changeInstruction = ref('')
const lastChangeSummary = ref('')
const aiActionLog = ref<Array<{
  instruction: string
  action: 'answer' | 'propose_change' | 'applied' | 'discarded'
  reply: string
  summary?: string
  proposedPlaybook?: any
  time: string
}>>([])
const isApplyingProposal = ref(false)

function agentChatKey() {
  return `nexwhat_agent_chat_${agentId.value}`
}

function loadSavedAgentChat() {
  // Prefer DB-backed builder_chat from PostgreSQL (preserved across browsers & devices), fallback to localStorage
  const dbChat = agent.value?.playbook?.builder_chat
  if (Array.isArray(dbChat) && dbChat.length > 0) {
    aiActionLog.value = dbChat.map((t: any) => ({
      instruction: t.instruction || '',
      action: t.action || 'answer',
      reply: t.reply || t.summary || '',
      summary: t.summary || '',
      time: t.time || ''
    }))
    return
  }
  try {
    const raw = localStorage.getItem(agentChatKey())
    if (!raw) return
    const parsed = JSON.parse(raw)
    if (Array.isArray(parsed)) {
      aiActionLog.value = parsed
    }
  } catch {
    // ignore
  }
}

watch(aiActionLog, (val) => {
  try {
    localStorage.setItem(agentChatKey(), JSON.stringify(val.slice(-30)))
  } catch {
    // ignore
  }
}, { deep: true })

// Live Simulator ("Try") state
const simMessages = ref<Array<{ role: 'customer' | 'agent'; text: string; handover?: boolean; handoverReason?: string }>>([])
const simInput = ref('')
const foundFields = ref<Record<string, string>>({})
const simStaleNotice = ref(false)

const playbook = computed(() => {
  if (!agent.value) return null
  if (!agent.value.playbook) {
    agent.value.playbook = {
      goal: '',
      greeting: '',
      steps: [],
      fields_to_extract: [],
      limits: [],
      tone: 'warm',
      reply_length: 'balanced',
      handover_rules: []
    }
  }
  return agent.value.playbook
})

const quickChangeChips = [
  'Make the replies shorter',
  'Also collect email and delivery address',
  'Never promise discounts not approved by admin',
  'Switch tone to formal'
]

async function loadStudioData() {
  isLoading.value = true
  try {
    const [agentRes, accRes, kbRes] = await Promise.allSettled([
      agentsService.get(agentId.value),
      accountsService.list(),
      knowledgeRagService.list()
    ])
    if (agentRes.status === 'fulfilled') {
      agent.value = agentRes.value.data?.data || agentRes.value.data
      loadSavedAgentChat()
    } else {
      toast.error('Agent not found')
      router.push('/agents')
      return
    }
    if (accRes.status === 'fulfilled') {
      const list = accRes.value.data?.data?.accounts || accRes.value.data?.accounts || accRes.value.data?.data || []
      if (Array.isArray(list)) accounts.value = list
    }
    if (kbRes.status === 'fulfilled') {
      const payload = (kbRes.value.data as any)?.data || kbRes.value.data
      ragDocuments.value = payload?.documents || []
      ragTotalChunks.value = payload?.total_chunks || 0
    }
  } finally {
    isLoading.value = false
  }
}

async function saveAgent(newStatus?: 'draft' | 'live' | 'paused') {
  if (!agent.value) return
  isSaving.value = true
  try {
    const payload: any = {
      name: agent.value.name,
      whatsapp_account: agent.value.whatsapp_account,
      playbook: agent.value.playbook,
      knowledge_ids: agent.value.knowledge_ids || []
    }
    if (newStatus) payload.status = newStatus
    const res = await agentsService.update(agent.value.id, payload)
    agent.value = res.data?.data || res.data
    if (simMessages.value.length > 0) simStaleNotice.value = true
    toast.success(newStatus === 'live' ? 'Agent saved & published LIVE!' : 'Agent playbook saved')
  } catch (err: any) {
    toast.error(err?.response?.data?.message || 'Failed to save agent')
  } finally {
    isSaving.value = false
  }
}

async function applyChangeInstruction(text?: string) {
  const instr = (text ?? changeInstruction.value).trim()
  if (!instr || !agent.value) return
  isRefining.value = true
  try {
    const history: Array<{ role: string; text: string }> = []
    for (const item of aiActionLog.value.slice(-16)) {
      history.push({ role: 'user', text: item.instruction })
      const statusTag = item.status === 'applied' ? ' [Approved & Applied]' : item.status === 'discarded' ? ' [Discarded]' : ''
      history.push({ role: 'assistant', text: item.reply + statusTag })
    }
    const res = await agentsService.refine(agent.value.id, instr, true, history)
    const data = res.data?.data || res.data
    const now = new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
    if (data.action === 'answer') {
      aiActionLog.value.push({
        instruction: instr,
        action: 'answer',
        reply: data.reply || 'Here is how your agent is currently configured.',
        time: now
      })
    } else if (data.action === 'propose_change' && data.proposed_playbook) {
      aiActionLog.value.push({
        instruction: instr,
        action: 'propose_change',
        reply: data.reply || data.summary || 'Ready to apply this update.',
        summary: data.summary || 'Proposed playbook update',
        proposedPlaybook: data.proposed_playbook,
        time: now
      })
    } else {
      if (data.agent) agent.value = data.agent
      lastChangeSummary.value = data.summary || 'Playbook updated.'
      aiActionLog.value.push({
        instruction: instr,
        action: 'applied',
        reply: data.reply || lastChangeSummary.value,
        summary: lastChangeSummary.value,
        time: now
      })
      if (simMessages.value.length > 0) simStaleNotice.value = true
      toast.success(lastChangeSummary.value)
    }
    changeInstruction.value = ''
  } catch (err: any) {
    toast.error(err?.response?.data?.message || 'Failed to get AI response')
  } finally {
    isRefining.value = false
  }
}

async function approveProposal(idx: number) {
  const item = aiActionLog.value[idx]
  if (!item || !item.proposedPlaybook || !agent.value || isApplyingProposal.value) return
  isApplyingProposal.value = true
  try {
    const res = await agentsService.update(agent.value.id, {
      name: agent.value.name,
      whatsapp_account: agent.value.whatsapp_account,
      playbook: item.proposedPlaybook,
      knowledge_ids: agent.value.knowledge_ids || []
    })
    agent.value = res.data?.data || res.data
    item.action = 'applied'
    if (simMessages.value.length > 0) simStaleNotice.value = true
    toast.success(item.summary || 'Change approved and applied!')
  } catch (err: any) {
    toast.error(err?.response?.data?.message || 'Failed to apply approved change')
  } finally {
    isApplyingProposal.value = false
  }
}

function discardProposal(idx: number) {
  const item = aiActionLog.value[idx]
  if (item) {
    item.action = 'discarded'
  }
}

async function setActivationMode(mode: 'chatbot' | 'direct') {
  if (!agent.value || !playbook.value) return
  playbook.value.activation_mode = mode
  await saveAgent()
  toast.success(
    mode === 'direct'
      ? 'Agent set to Direct mode — it will reply to all incoming WhatsApp messages.'
      : 'Agent bound to Chatbot mode — it starts when selected via a Chatbot Workflow.'
  )
}

async function openVisualFlow() {
  if (!agent.value) return
  isConvertingFlow.value = true
  try {
    const res = await agentsService.toFlow(agent.value.id)
    const data = res.data?.data || res.data
    const flowId = data?.flow?.id
    if (flowId) {
      toast.success('Synced Playbook to Visual Flow Builder!')
      router.push(`/chatbot/flows/${flowId}/edit`)
    }
  } catch (err: any) {
    toast.error(err?.response?.data?.message || 'Failed to generate visual flow')
  } finally {
    isConvertingFlow.value = false
  }
}

function formatRichMessage(text: string): string {
  if (!text) return ''
  const escaped = text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
  return escaped
    .replace(/^[\t ]*[*-][\t ]+/gm, '• ')
    .replace(/\*\*([^*]+)\*\*/g, '<strong class="font-semibold">$1</strong>')
    .replace(/(^|[\s(])\*([^*\n]+)\*(?=[\s.,!?:;)]|$)/g, '$1<strong class="font-semibold">$2</strong>')
}

function resetSimulator() {
  simMessages.value = []
  foundFields.value = {}
  simStaleNotice.value = false
}

async function sendSimMessage(customText?: string) {
  const text = (customText ?? simInput.value).trim()
  if (!text || !agent.value || isSimulating.value) return
  simInput.value = ''
  simMessages.value.push({ role: 'customer', text })
  isSimulating.value = true
  try {
    const history = simMessages.value.slice(0, -1).map(m => ({ role: m.role, text: m.text }))
    const res = await agentsService.simulate(agent.value.id, {
      message: text,
      history,
      found_fields: foundFields.value
    })
    const data = res.data?.data || res.data
    if (data.found_fields) {
      foundFields.value = data.found_fields
    }
    simMessages.value.push({
      role: 'agent',
      text: data.reply || '...',
      handover: !!data.handover,
      handoverReason: data.handover_reason
    })
  } catch (err: any) {
    toast.error(err?.response?.data?.message || 'Simulation failed')
  } finally {
    isSimulating.value = false
  }
}

async function playOutDemo() {
  resetSimulator()
  const sampleTurns = [
    'Hi',
    'My name is Rohan Sharma, mobile 9876543210 and email rohan@example.com',
    'Can I get a custom bulk quote? Please connect me to a human.'
  ]
  for (const turn of sampleTurns) {
    await sendSimMessage(turn)
  }
}

function addStep() {
  playbook.value.steps.push({
    id: `step_${Date.now()}`,
    kind: 'do',
    title: 'New instruction step',
    detail: ''
  })
}

function removeStep(idx: number) {
  playbook.value.steps.splice(idx, 1)
}

function addField() {
  playbook.value.fields_to_extract.push({
    key: `field_${playbook.value.fields_to_extract.length + 1}`,
    label: 'New Field',
    type: 'text',
    prompt_hint: '',
    required: true
  })
}

function removeField(idx: number) {
  playbook.value.fields_to_extract.splice(idx, 1)
}

function addLimit() {
  playbook.value.limits.push('Never share unverified pricing or internal policies')
}

function removeLimit(idx: number) {
  playbook.value.limits.splice(idx, 1)
}

function toggleKnowledge(id: string) {
  if (!agent.value.knowledge_ids) agent.value.knowledge_ids = []
  const idx = agent.value.knowledge_ids.indexOf(id)
  if (idx >= 0) {
    agent.value.knowledge_ids.splice(idx, 1)
  } else {
    agent.value.knowledge_ids.push(id)
  }
}

onMounted(loadStudioData)
</script>

<template>
  <div v-if="isLoading" class="flex items-center justify-center h-full text-slate-400 text-sm gap-2">
    <Loader2 class="h-4 w-4 animate-spin text-emerald-400" />
    Loading Agent Studio...
  </div>

  <div v-else-if="agent && playbook" class="flex flex-col h-full bg-[#080c14] light:bg-[#f5f8fa] text-slate-100 light:text-slate-900">
    <!-- Top Studio Header -->
    <header class="shrink-0 h-16 px-4 sm:px-6 border-b border-white/[0.08] light:border-slate-200 flex items-center justify-between gap-3 bg-[#0d121d] light:bg-white">
      <div class="flex items-center gap-3 min-w-0">
        <Button variant="ghost" size="icon" class="h-9 w-9 text-slate-400 hover:text-white light:text-slate-500 light:hover:text-slate-900" @click="router.push('/agents')">
          <ArrowLeft class="h-4 w-4" />
        </Button>
        <div class="h-9 w-9 rounded-xl bg-[#0A4740] text-emerald-300 flex items-center justify-center shrink-0">
          <Bot class="h-4 w-4" />
        </div>
        <div class="min-w-0">
          <input
            v-model="agent.name"
            class="bg-transparent text-sm sm:text-base font-bold text-white light:text-slate-900 focus:outline-none focus:border-b border-emerald-500/60 truncate !min-h-0 !border-0 !bg-transparent !px-0"
          />
          <div class="text-[11px] text-slate-400 light:text-slate-500 flex items-center gap-2">
            <span class="capitalize">{{ agent.status }}</span>
            <span>•</span>
            <span>v{{ agent.version }}</span>
          </div>
        </div>
      </div>

      <div class="flex items-center gap-2 shrink-0">
        <select
          v-if="accounts.length > 0"
          v-model="agent.whatsapp_account"
          class="hidden md:block h-9 rounded-xl bg-white/[0.04] border border-white/10 light:bg-white light:border-slate-300 px-3 text-xs text-slate-200 light:text-slate-800 focus:outline-none"
        >
          <option value="">All WhatsApp Lines</option>
          <option v-for="acc in accounts" :key="acc.id" :value="acc.name">{{ acc.name }}</option>
        </select>

        <Button
          variant="outline"
          size="sm"
          :disabled="isSaving"
          class="h-9 px-3.5 rounded-xl text-xs gap-1.5"
          @click="saveAgent()"
        >
          <Save class="h-3.5 w-3.5" />
          Save
        </Button>

        <Button
          size="sm"
          :disabled="isSaving"
          class="h-9 px-4 rounded-xl bg-[#0A4740] hover:bg-[#0d5a51] text-white font-semibold text-xs gap-1.5"
          @click="saveAgent(agent.status === 'live' ? 'paused' : 'live')"
        >
          {{ agent.status === 'live' ? 'Pause Agent' : 'Save & Go Live' }}
        </Button>
      </div>
    </header>

    <!-- Split Workspace: AI Builder Co-Pilot (Left) + Live Chat / Visual Flow Tabs (Right) -->
    <div class="flex-1 grid grid-cols-1 lg:grid-cols-12 overflow-hidden">
      <!-- Left: AI-First Builder (with Compact Summary + "Open All to Edit" Manual Mode) -->
      <div class="lg:col-span-7 flex flex-col border-r border-white/[0.08] light:border-slate-200 bg-[#080c14] light:bg-[#f5f8fa] overflow-hidden">
        <!-- Compact Auto-Configured Summary Strip (Default AI Mode) -->
        <div
          v-if="!showManualEditor"
          class="shrink-0 px-5 py-3 border-b border-white/[0.08] light:border-slate-200 bg-[#0d121d]/80 light:bg-white flex items-center justify-between gap-3 flex-wrap"
        >
          <div class="flex items-center gap-2 flex-wrap text-xs">
            <span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-emerald-500/15 text-emerald-300 light:bg-emerald-50 light:text-[#0A4740] border border-emerald-500/25 light:border-emerald-200 font-semibold">
              <CheckCircle2 class="h-3.5 w-3.5" />
              Auto-configured
            </span>
            <span class="px-2.5 py-1 rounded-lg bg-white/[0.04] light:bg-slate-100 text-slate-300 light:text-slate-700 font-medium">
              {{ playbook.steps.length }} Steps
            </span>
            <span class="px-2.5 py-1 rounded-lg bg-white/[0.04] light:bg-slate-100 text-slate-300 light:text-slate-700 font-medium">
              {{ playbook.fields_to_extract.length }} Fields
            </span>
            <span class="px-2.5 py-1 rounded-lg bg-white/[0.04] light:bg-slate-100 text-slate-300 light:text-slate-700 font-medium capitalize">
              {{ playbook.tone || 'warm' }} tone
            </span>
            <div class="inline-flex items-center rounded-lg bg-white/[0.04] light:bg-slate-100 p-0.5 border border-white/10 light:border-slate-200" title="Choose whether this agent starts via Chatbot Workflow menu or replies directly to all messages">
              <button
                type="button"
                @click="setActivationMode('chatbot')"
                :class="[
                  'px-2.5 py-1 rounded-md text-[11px] font-semibold transition',
                  (playbook.activation_mode || 'chatbot') === 'chatbot'
                    ? 'bg-[#0A4740] text-white'
                    : 'text-slate-400 light:text-slate-600 hover:text-slate-900'
                ]"
              >
                Via Chatbot
              </button>
              <button
                type="button"
                @click="setActivationMode('direct')"
                :class="[
                  'px-2.5 py-1 rounded-md text-[11px] font-semibold transition',
                  playbook.activation_mode === 'direct'
                    ? 'bg-[#0A4740] text-white'
                    : 'text-slate-400 light:text-slate-600 hover:text-slate-900'
                ]"
              >
                Direct
              </button>
            </div>
          </div>

          <Button
            variant="outline"
            size="sm"
            class="h-8 px-3 rounded-xl text-xs font-semibold gap-1.5 shrink-0"
            @click="showManualEditor = true"
          >
            <SlidersHorizontal class="h-3.5 w-3.5" />
            Open All to Edit
          </Button>
        </div>

        <!-- Full Manual Editor Tabs (Only when user clicks "Open All to Edit") -->
        <div
          v-else
          class="shrink-0 px-5 py-3 border-b border-white/[0.06] light:border-slate-200 bg-[#0d121d]/60 light:bg-white flex items-center justify-between gap-2 overflow-x-auto"
        >
          <div class="flex items-center gap-1.5">
            <button
              v-for="tab in [
                { id: 'for', label: 'For' },
                { id: 'steps', label: 'Steps' },
                { id: 'finds', label: 'Finds out' },
                { id: 'knows', label: 'Knows' },
                { id: 'limits', label: 'Limits' },
                { id: 'talks', label: 'Talks' }
              ]"
              :key="tab.id"
              @click="activeTab = tab.id as any"
              :class="[
                'px-3.5 py-1.5 rounded-lg text-xs font-semibold transition-colors whitespace-nowrap',
                activeTab === tab.id
                  ? 'bg-emerald-500/15 text-emerald-300 border border-emerald-500/30 light:bg-emerald-50 light:text-[#0A4740] light:border-emerald-300'
                  : 'text-slate-400 hover:text-white hover:bg-white/[0.04] light:text-slate-600 light:hover:text-slate-900 light:hover:bg-slate-100'
              ]"
            >
              {{ tab.label }}
            </button>
          </div>

          <Button
            variant="ghost"
            size="sm"
            class="h-8 px-3 rounded-xl text-xs font-semibold text-emerald-400 light:text-[#0A4740] hover:bg-emerald-500/10 gap-1.5 shrink-0"
            @click="showManualEditor = false"
          >
            <ArrowLeft class="h-3.5 w-3.5" />
            AI Assistant
          </Button>
        </div>

        <!-- DEFAULT VIEW: Conversational AI Agent Builder -->
        <div v-if="!showManualEditor" class="flex-1 overflow-y-auto p-5 space-y-4">
          <!-- Initial Auto-Configured Card -->
          <div class="flex items-start gap-3">
            <div class="h-8 w-8 rounded-xl bg-[#0A4740] text-emerald-300 flex items-center justify-center shrink-0 mt-0.5">
              <Bot class="h-4 w-4" />
            </div>
            <div class="flex-1 rounded-2xl rounded-tl-md border border-white/[0.08] light:border-slate-200 bg-[#0d121d] light:bg-white p-4 space-y-3 shadow-xs">
              <div class="text-sm font-semibold text-white light:text-slate-900">
                I've automatically configured {{ agent.name }} for you
              </div>
              <p class="text-xs text-slate-300 light:text-slate-600 leading-relaxed">
                {{ playbook.goal || 'Your WhatsApp AI Agent is ready to greet customers, answer questions from your Knowledge Base, capture lead details, and hand over complex requests to your team.' }}
              </p>

              <!-- Compact Clickable Quick-Jump Preview -->
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-2 pt-1">
                <button
                  type="button"
                  @click="activeTab = 'steps'; showManualEditor = true"
                  class="text-left p-2.5 rounded-xl border border-white/[0.06] light:border-slate-200 bg-white/[0.02] light:bg-slate-50 hover:border-emerald-500/40 transition"
                >
                  <div class="text-[11px] font-semibold text-slate-400 light:text-slate-500">Conversation Flow</div>
                  <div class="text-xs font-semibold text-white light:text-slate-900 mt-0.5 truncate">
                    {{ playbook.steps.length }} steps configured
                  </div>
                </button>
                <button
                  type="button"
                  @click="activeTab = 'finds'; showManualEditor = true"
                  class="text-left p-2.5 rounded-xl border border-white/[0.06] light:border-slate-200 bg-white/[0.02] light:bg-slate-50 hover:border-emerald-500/40 transition"
                >
                  <div class="text-[11px] font-semibold text-slate-400 light:text-slate-500">Lead Capture</div>
                  <div class="text-xs font-semibold text-white light:text-slate-900 mt-0.5 truncate">
                    {{ playbook.fields_to_extract.map((f: any) => f.label).slice(0, 3).join(', ') || 'Auto-detect details' }}
                  </div>
                </button>
              </div>

              <div class="text-xs text-slate-400 light:text-slate-500 pt-1">
                Tell me what to change below — I'll update the steps, rules, and Visual Flow automatically.
              </div>
            </div>
          </div>

          <!-- Conversation History with AI Builder -->
          <template v-for="(act, idx) in aiActionLog" :key="idx">
            <!-- User Instruction Bubble -->
            <div class="flex justify-end">
              <div class="max-w-[82%] rounded-2xl rounded-br-md bg-[#0A4740] text-white px-4 py-2.5 text-xs leading-relaxed shadow-xs">
                {{ act.instruction }}
              </div>
            </div>

            <!-- AI Answer / Approval Proposal Bubble -->
            <div class="flex items-start gap-3">
              <div
                :class="[
                  'h-8 w-8 rounded-xl flex items-center justify-center shrink-0 mt-0.5 border',
                  act.action === 'applied'
                    ? 'bg-emerald-500/15 light:bg-emerald-50 text-emerald-500 light:text-[#0A4740] border-emerald-500/25 light:border-emerald-200'
                    : 'bg-[#0A4740] text-emerald-300 border-[#0A4740]'
                ]"
              >
                <CheckCircle2 v-if="act.action === 'applied'" class="h-4 w-4" />
                <Bot v-else class="h-4 w-4" />
              </div>

              <div
                :class="[
                  'max-w-[85%] rounded-2xl rounded-tl-md border px-4 py-3 space-y-2.5',
                  act.action === 'applied'
                    ? 'border-emerald-500/25 light:border-emerald-200 bg-emerald-500/10 light:bg-emerald-50/70'
                    : act.action === 'propose_change'
                      ? 'border-amber-500/30 light:border-amber-300 bg-amber-500/5 light:bg-amber-50/50'
                      : 'border-white/[0.08] light:border-slate-200 bg-[#0d121d] light:bg-white'
                ]"
              >
                <div class="flex items-center justify-between gap-3">
                  <span class="text-[11px] font-semibold text-emerald-300 light:text-[#0A4740]">
                    {{
                      act.action === 'answer'
                        ? 'NexWhat AI'
                        : act.action === 'propose_change'
                          ? 'Proposed Change (Needs Approval)'
                          : act.action === 'discarded'
                            ? 'Proposal Discarded'
                            : 'Approved & Updated'
                    }}
                  </span>
                  <span class="text-[10px] text-slate-400 light:text-slate-500">{{ act.time }}</span>
                </div>

                <div
                  class="text-xs text-slate-200 light:text-slate-800 leading-relaxed whitespace-pre-line"
                  v-html="formatRichMessage(act.reply)"
                />

                <!-- Approval Buttons (only shown while awaiting approval) -->
                <div v-if="act.action === 'propose_change'" class="flex items-center gap-2 pt-1">
                  <Button
                    size="sm"
                    :disabled="isApplyingProposal"
                    class="h-8 px-3.5 rounded-lg bg-[#0A4740] hover:bg-[#0d5a51] text-white text-xs font-semibold gap-1.5"
                    @click="approveProposal(idx)"
                  >
                    <Loader2 v-if="isApplyingProposal" class="h-3.5 w-3.5 animate-spin" />
                    <CheckCircle2 v-else class="h-3.5 w-3.5" />
                    Approve &amp; Apply
                  </Button>
                  <Button
                    variant="outline"
                    size="sm"
                    :disabled="isApplyingProposal"
                    class="h-8 px-3 rounded-lg text-xs"
                    @click="discardProposal(idx)"
                  >
                    Discard
                  </Button>
                </div>
              </div>
            </div>
          </template>

          <!-- Live Updating Indicator -->
          <div v-if="isRefining" class="flex items-center gap-2.5 text-xs text-emerald-400 light:text-[#0A4740] pl-11">
            <Loader2 class="h-3.5 w-3.5 animate-spin" />
            <span>NexWhat AI is updating your agent &amp; flow...</span>
          </div>
        </div>

        <!-- MANUAL EDITOR BODY (Only shown when user clicks "Open All to Edit") -->
        <div v-else class="flex-1 overflow-y-auto p-6 space-y-5">
          <!-- FOR -->
          <div v-if="activeTab === 'for'" class="space-y-4">
            <div class="rounded-2xl border border-white/[0.08] light:border-slate-200 bg-[#0d121d] light:bg-white p-4 space-y-2">
              <label class="text-xs font-semibold text-slate-400 light:text-slate-600 uppercase tracking-wider">What it's for</label>
              <textarea
                v-model="playbook.goal"
                rows="3"
                class="w-full rounded-xl bg-white/[0.03] border border-white/10 light:bg-white light:border-slate-300 p-3 text-sm text-white light:text-slate-900 focus:outline-none focus:border-emerald-500"
              />
            </div>
            <div class="rounded-2xl border border-white/[0.08] light:border-slate-200 bg-[#0d121d] light:bg-white p-4 space-y-2">
              <label class="text-xs font-semibold text-slate-400 light:text-slate-600 uppercase tracking-wider">Opening Greeting</label>
              <textarea
                v-model="playbook.greeting"
                rows="2"
                class="w-full rounded-xl bg-white/[0.03] border border-white/10 light:bg-white light:border-slate-300 p-3 text-sm text-white light:text-slate-900 focus:outline-none focus:border-emerald-500"
              />
            </div>
          </div>

          <!-- STEPS -->
          <div v-else-if="activeTab === 'steps'" class="space-y-3">
            <div class="flex items-center justify-between">
              <span class="text-xs font-semibold text-slate-400 light:text-slate-600 uppercase tracking-wider">Steps it follows</span>
              <Button variant="ghost" size="sm" class="h-8 text-xs text-emerald-400 light:text-[#0A4740] hover:bg-emerald-500/10 gap-1" @click="addStep">
                <Plus class="h-3.5 w-3.5" /> Add Step
              </Button>
            </div>
            <div
              v-for="(step, idx) in playbook.steps"
              :key="step.id || idx"
              class="rounded-2xl border border-white/[0.08] bg-[#0d121d] light:bg-white light:border-slate-200 light:shadow-sm p-4 space-y-2.5"
            >
              <div class="flex items-center gap-2">
                <span class="h-6 w-6 rounded-lg bg-emerald-500/15 light:bg-[#0A4740] text-[11px] font-bold flex items-center justify-center text-emerald-300 light:text-white shrink-0">
                  {{ idx + 1 }}
                </span>
                <select
                  v-model="step.kind"
                  class="h-9 rounded-xl bg-black/50 border border-white/10 light:bg-slate-50 light:border-slate-300 px-3 text-xs text-emerald-300 light:text-[#0A4740] font-semibold"
                >
                  <option value="do">Does</option>
                  <option value="ask">Asks</option>
                  <option value="conditional">Only when</option>
                  <option value="handover">Hands over</option>
                </select>
                <Input
                  v-if="step.kind === 'conditional' || step.kind === 'handover'"
                  v-model="step.condition"
                  placeholder="Condition (e.g. customer asks for discount)"
                  class="h-9 text-xs flex-1"
                />
                <Button variant="ghost" size="icon" class="h-7 w-7 text-slate-500 hover:text-rose-400 ml-auto" @click="removeStep(idx)">
                  <Trash2 class="h-3.5 w-3.5" />
                </Button>
              </div>
              <Input v-model="step.title" class="h-9 text-xs bg-black/30 border-white/10 text-white light:bg-white light:border-slate-300 light:text-slate-900 font-medium" />
            </div>
          </div>

          <!-- FINDS OUT -->
          <div v-else-if="activeTab === 'finds'" class="space-y-3">
            <div class="flex items-center justify-between">
              <span class="text-xs font-semibold text-slate-400 light:text-slate-600 uppercase tracking-wider">What it finds out (Structured Lead Extraction)</span>
              <Button variant="ghost" size="sm" class="h-8 text-xs text-emerald-400 light:text-[#0A4740] gap-1" @click="addField">
                <Plus class="h-3.5 w-3.5" /> Add Field
              </Button>
            </div>
            <div
              v-for="(field, idx) in playbook.fields_to_extract"
              :key="idx"
              class="rounded-xl border border-white/[0.08] bg-white/[0.02] light:bg-white light:border-slate-200 p-3.5 grid grid-cols-1 sm:grid-cols-12 gap-2 items-center"
            >
              <Input v-model="field.label" placeholder="Label (e.g. Email)" class="sm:col-span-4 h-9 text-xs" />
              <select v-model="field.type" class="sm:col-span-2 h-9 rounded-lg bg-black/50 border border-white/10 light:bg-slate-50 light:border-slate-300 px-2 text-xs text-slate-200 light:text-slate-800">
                <option value="text">Text</option>
                <option value="phone">Phone</option>
                <option value="email">Email</option>
                <option value="number">Number</option>
                <option value="date">Date</option>
              </select>
              <Input v-model="field.prompt_hint" placeholder="How to ask naturally" class="sm:col-span-5 h-9 text-xs" />
              <Button variant="ghost" size="icon" class="sm:col-span-1 h-8 w-8 text-slate-500 hover:text-rose-500" @click="removeField(idx)">
                <Trash2 class="h-3.5 w-3.5" />
              </Button>
            </div>
          </div>

          <!-- KNOWS -->
          <div v-else-if="activeTab === 'knows'" class="space-y-4">
            <div class="p-4 rounded-2xl bg-emerald-500/10 border border-emerald-500/25 light:bg-emerald-50 light:border-emerald-200 flex items-center justify-between gap-3">
              <div>
                <div class="text-xs font-bold text-emerald-300 light:text-[#0A4740]">Business Knowledge Base (Vector RAG — Auto-Linked)</div>
                <div class="text-xs text-slate-300 light:text-slate-600 mt-0.5">
                  All websites, PDFs, and FAQs in your Business Knowledge Base are automatically searched by this agent on every WhatsApp reply.
                </div>
              </div>
              <RouterLink
                to="/knowledge-base"
                class="px-3.5 py-2 rounded-xl bg-[#0A4740] hover:bg-[#0d5a51] text-white text-xs font-semibold shrink-0 transition"
              >
                Manage Knowledge
              </RouterLink>
            </div>

            <div class="flex items-center justify-between">
              <span class="text-xs font-semibold text-slate-400 light:text-slate-600 uppercase tracking-wider">
                Active Knowledge Sources ({{ ragDocuments.length }} • {{ ragTotalChunks }} chunks)
              </span>
            </div>

            <div
              v-if="ragDocuments.length === 0"
              class="rounded-2xl border border-dashed border-white/10 light:border-slate-300 bg-white/[0.02] light:bg-white p-6 text-center text-xs text-slate-400 light:text-slate-500"
            >
              No websites or PDFs indexed yet. Click <strong>Manage Knowledge</strong> above to crawl your website or upload brochures.
            </div>
            <div v-else class="space-y-2.5">
              <div
                v-for="doc in ragDocuments"
                :key="doc.id"
                class="flex items-center justify-between gap-3 p-3.5 rounded-xl border border-white/[0.08] bg-white/[0.02] light:bg-white light:border-slate-200"
              >
                <div class="min-w-0">
                  <div class="flex items-center gap-2">
                    <BookOpen class="h-4 w-4 text-emerald-500 shrink-0" />
                    <span class="text-xs font-semibold text-white light:text-slate-900 truncate">{{ doc.title }}</span>
                    <span class="px-2 py-0.5 rounded text-[10px] font-semibold uppercase bg-white/[0.06] text-slate-300 light:bg-slate-100 light:text-slate-700">
                      {{ doc.source_type }}
                    </span>
                  </div>
                  <div class="text-[11px] text-slate-400 light:text-slate-500 mt-0.5 truncate">
                    {{ doc.source_url || doc.file_name || 'Business Knowledge Note' }}
                  </div>
                </div>
                <span class="px-2.5 py-1 rounded-full text-[11px] font-semibold bg-emerald-500/15 text-emerald-300 light:bg-emerald-50 light:text-emerald-700 border border-emerald-500/25 light:border-emerald-200 shrink-0">
                  {{ doc.chunk_count }} chunks active
                </span>
              </div>
            </div>
          </div>

          <!-- LIMITS -->
          <div v-else-if="activeTab === 'limits'" class="space-y-3">
            <div class="flex items-center justify-between">
              <span class="text-xs font-semibold text-slate-400 light:text-slate-600 uppercase tracking-wider">Strict Guardrails &amp; Limits</span>
              <Button variant="ghost" size="sm" class="h-8 text-xs text-emerald-400 light:text-[#0A4740] gap-1" @click="addLimit">
                <Plus class="h-3.5 w-3.5" /> Add Limit
              </Button>
            </div>
            <div
              v-for="(_, idx) in playbook.limits"
              :key="idx"
              class="flex items-center gap-2 rounded-xl border border-rose-500/25 bg-rose-500/[0.04] light:bg-rose-50/70 light:border-rose-200 p-2.5"
            >
              <ShieldAlert class="h-4 w-4 text-rose-500 shrink-0" />
              <Input v-model="playbook.limits[idx]" class="h-9 text-xs bg-transparent border-0 focus-visible:ring-0 text-slate-200 light:text-slate-900" />
              <Button variant="ghost" size="icon" class="h-7 w-7 text-slate-500 hover:text-rose-500" @click="removeLimit(idx)">
                <Trash2 class="h-3.5 w-3.5" />
              </Button>
            </div>
          </div>

          <!-- TALKS -->
          <div v-else-if="activeTab === 'talks'" class="space-y-4">
            <div class="flex items-center justify-between p-4 rounded-2xl border border-white/[0.08] bg-white/[0.02] light:bg-white light:border-slate-200">
              <div>
                <div class="text-sm font-semibold text-white light:text-slate-900">Tone</div>
                <div class="text-xs text-slate-400 light:text-slate-500">How friendly or formal the agent sounds</div>
              </div>
              <div class="inline-flex rounded-xl bg-black/50 light:bg-slate-100 p-1 border border-white/10 light:border-slate-200">
                <button
                  v-for="t in ['formal', 'warm', 'casual']"
                  :key="t"
                  @click="playbook.tone = t"
                  :class="[
                    'px-3.5 py-1.5 rounded-lg text-xs font-semibold capitalize transition-colors',
                    playbook.tone === t
                      ? 'bg-[#0A4740] text-white shadow-xs'
                      : 'text-slate-400 hover:text-white light:text-slate-600 light:hover:text-slate-900'
                  ]"
                >
                  {{ t }}
                </button>
              </div>
            </div>

            <div class="flex items-center justify-between p-4 rounded-2xl border border-white/[0.08] bg-white/[0.02] light:bg-white light:border-slate-200">
              <div>
                <div class="text-sm font-semibold text-white light:text-slate-900">Reply Length</div>
                <div class="text-xs text-slate-400 light:text-slate-500">How much detail the agent sends per message</div>
              </div>
              <div class="inline-flex rounded-xl bg-black/50 light:bg-slate-100 p-1 border border-white/10 light:border-slate-200">
                <button
                  v-for="l in ['short', 'balanced', 'detailed']"
                  :key="l"
                  @click="playbook.reply_length = l"
                  :class="[
                    'px-3.5 py-1.5 rounded-lg text-xs font-semibold capitalize transition-colors',
                    playbook.reply_length === l
                      ? 'bg-[#0A4740] text-white shadow-xs'
                      : 'text-slate-400 hover:text-white light:text-slate-600 light:hover:text-slate-900'
                  ]"
                >
                  {{ l }}
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- Sticky Bottom: AI Builder Assistant Input -->
        <div class="shrink-0 p-4 border-t border-white/[0.08] light:border-slate-200 bg-[#0d121d] light:bg-white space-y-2.5">
          <div class="flex items-center gap-1.5 flex-wrap">
            <span class="text-[11px] font-semibold text-slate-400 light:text-slate-600 mr-1">Try asking:</span>
            <button
              v-for="chip in quickChangeChips"
              :key="chip"
              type="button"
              class="text-[11px] font-medium px-2.5 py-1 rounded-full bg-white/[0.04] hover:bg-emerald-500/15 hover:text-emerald-300 border border-white/[0.08] text-slate-300 light:bg-slate-100 light:border-slate-200 light:text-slate-700 light:hover:bg-emerald-50 light:hover:border-emerald-300 light:hover:text-[#0A4740] transition-colors"
              @click="applyChangeInstruction(chip)"
            >
              {{ chip }}
            </button>
          </div>
          <form class="flex items-center gap-2" @submit.prevent="applyChangeInstruction()">
            <Input
              v-model="changeInstruction"
              placeholder="Ask NexWhat AI a question or describe what to change..."
              class="h-10 text-sm"
            />
            <Button type="submit" size="sm" :disabled="isRefining || !changeInstruction.trim()" class="h-10 px-5 rounded-xl bg-[#0A4740] hover:bg-[#0d5a51] text-white font-semibold text-xs gap-1.5 shrink-0">
              <Loader2 v-if="isRefining" class="h-3.5 w-3.5 animate-spin" />
              <Send v-else class="h-3.5 w-3.5" />
              {{ isRefining ? 'Thinking...' : 'Send' }}
            </Button>
          </form>
        </div>
      </div>

      <!-- Right: 2 Live Tabs — Live Chat Sandbox + Auto-Updating Visual Flow -->
      <div class="lg:col-span-5 flex flex-col bg-[#080a0f] light:bg-white overflow-hidden">
        <!-- Right Panel Tab Header -->
        <div class="shrink-0 px-4 py-2.5 border-b border-white/[0.08] light:border-slate-200 bg-[#0d121d] light:bg-white flex items-center justify-between gap-2">
          <div class="inline-flex rounded-xl bg-white/[0.04] light:bg-slate-100 p-1 border border-white/[0.08] light:border-slate-200">
            <button
              type="button"
              @click="rightTab = 'chat'"
              :class="[
                'inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold transition-all',
                rightTab === 'chat'
                  ? 'bg-emerald-500/20 text-emerald-300 light:bg-white light:text-[#0A4740] light:shadow-sm'
                  : 'text-slate-400 hover:text-white light:text-slate-600 light:hover:text-slate-900'
              ]"
            >
              <MessageSquare class="h-3.5 w-3.5" />
              Live Chat
            </button>
            <button
              type="button"
              @click="rightTab = 'flow'"
              :class="[
                'inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold transition-all',
                rightTab === 'flow'
                  ? 'bg-emerald-500/20 text-emerald-300 light:bg-white light:text-[#0A4740] light:shadow-sm'
                  : 'text-slate-400 hover:text-white light:text-slate-600 light:hover:text-slate-900'
              ]"
            >
              <Workflow class="h-3.5 w-3.5" />
              Visual Flow
              <span class="px-1.5 py-0.2 rounded-full text-[10px] font-mono bg-emerald-500/20 text-emerald-300 light:bg-emerald-100 light:text-[#0A4740]">
                {{ playbook.steps.length }}
              </span>
            </button>
          </div>

          <div v-if="rightTab === 'chat'" class="flex items-center gap-1.5">
            <Button variant="outline" size="sm" class="h-8 text-[11px] gap-1" @click="playOutDemo">
              <Play class="h-3 w-3 text-emerald-500" /> Play it out
            </Button>
            <Button variant="ghost" size="icon" class="h-8 w-8 text-slate-400 hover:text-white light:hover:text-slate-900" title="Reset chat" @click="resetSimulator">
              <RotateCcw class="h-3.5 w-3.5" />
            </Button>
          </div>
          <div v-else class="flex items-center gap-1.5">
            <Button variant="outline" size="sm" :disabled="isConvertingFlow" class="h-8 text-[11px] gap-1.5" @click="openVisualFlow">
              <Loader2 v-if="isConvertingFlow" class="h-3 w-3 animate-spin" />
              <Workflow v-else class="h-3 w-3 text-emerald-600" />
              Open Full Editor
            </Button>
          </div>
        </div>

        <!-- TAB 1: LIVE CHAT SANDBOX -->
        <template v-if="rightTab === 'chat'">
          <!-- Live "Found so far" Extraction Bar -->
          <div class="shrink-0 px-4 py-2.5 border-b border-white/[0.06] light:border-slate-200 bg-white/[0.015] light:bg-slate-50 flex items-center gap-1.5 flex-wrap">
            <span class="text-[10px] font-semibold uppercase tracking-wider text-slate-500 mr-1">Found so far:</span>
            <span
              v-for="field in playbook.fields_to_extract"
              :key="field.key"
              :class="[
                'text-[11px] px-2.5 py-0.5 rounded-full border flex items-center gap-1',
                foundFields[field.key]
                  ? 'bg-emerald-500/15 border-emerald-500/30 text-emerald-300 light:bg-emerald-50 light:border-emerald-300 light:text-[#0A4740] font-semibold'
                  : 'bg-white/[0.03] border-white/[0.08] text-slate-500 light:bg-white light:border-slate-200 light:text-slate-500'
              ]"
            >
              <CheckCircle2 v-if="foundFields[field.key]" class="h-3 w-3 text-emerald-500" />
              <span>{{ field.label }}<template v-if="foundFields[field.key]">: {{ foundFields[field.key] }}</template></span>
            </span>
          </div>

          <!-- Stale Playbook Notice -->
          <div v-if="simStaleNotice" class="mx-4 mt-3 p-2.5 rounded-xl bg-amber-500/10 border border-amber-500/30 text-[11px] text-amber-200 light:text-amber-800 flex items-center justify-between gap-2">
            <span>Playbook changed since this test started.</span>
            <button class="underline font-bold" @click="resetSimulator">Start again</button>
          </div>

          <!-- Chat Bubbles -->
          <div class="flex-1 overflow-y-auto p-4 space-y-3 bg-[#080a0f] light:bg-[#F2F6F5]">
            <div v-if="simMessages.length === 0" class="h-full flex flex-col items-center justify-center text-center px-6 text-slate-500 space-y-2">
              <div class="h-12 w-12 rounded-2xl bg-[#0A4740]/15 light:bg-emerald-100 flex items-center justify-center text-emerald-500 light:text-[#0A4740]">
                <Bot class="h-6 w-6" />
              </div>
              <div class="text-sm font-semibold text-slate-200 light:text-slate-800">You're the customer</div>
              <p class="text-xs text-slate-400 light:text-slate-500">Send a WhatsApp message below (or click <strong>Play it out</strong>) to test how {{ agent.name }} replies and extracts fields.</p>
            </div>

            <template v-for="(m, i) in simMessages" :key="i">
              <div
                :class="[
                  'max-w-[85%] rounded-2xl px-3.5 py-2.5 text-xs leading-relaxed shadow-sm',
                  m.role === 'customer'
                    ? 'ml-auto bg-emerald-600/30 border border-emerald-500/30 text-white light:bg-[#D9FDD3] light:border-emerald-200 light:text-slate-900 rounded-tr-none'
                    : 'bg-white/[0.06] border border-white/[0.08] text-slate-200 light:bg-white light:border-slate-200 light:text-slate-800 rounded-tl-none'
                ]"
              >
                <div v-if="m.role === 'agent'" class="text-[10px] font-bold text-emerald-400 light:text-[#0A4740] mb-1 flex items-center gap-1">
                  <Bot class="h-3 w-3" /> NexWhat AI
                </div>
                <div class="whitespace-pre-line" v-html="formatRichMessage(m.text)" />
              </div>

              <div
                v-if="m.handover"
                class="rounded-xl bg-amber-500/10 border border-amber-500/30 p-2.5 text-[11px] text-amber-200 light:text-amber-800 flex items-center gap-2"
              >
                <AlertTriangle class="h-3.5 w-3.5 text-amber-500 shrink-0" />
                <span><strong>Handed over to human:</strong> {{ m.handoverReason || 'Escalation rule triggered' }}</span>
              </div>
            </template>

            <div v-if="isSimulating" class="inline-flex items-center gap-2 text-xs text-slate-400 light:text-slate-600 bg-white/[0.04] light:bg-white border light:border-slate-200 px-3 py-2 rounded-xl">
              <Loader2 class="h-3.5 w-3.5 animate-spin text-emerald-500" />
              NexWhat AI is typing...
            </div>
          </div>

          <!-- Simulator Input -->
          <form class="shrink-0 p-3 border-t border-white/[0.08] light:border-slate-200 bg-[#0d121d] light:bg-white flex items-center gap-2" @submit.prevent="sendSimMessage()">
            <Input
              v-model="simInput"
              placeholder="Write as the customer..."
              class="h-10 text-sm"
            />
            <Button type="submit" size="icon" :disabled="isSimulating || !simInput.trim()" class="h-10 w-10 rounded-xl bg-[#0A4740] hover:bg-[#0d5a51] text-white shrink-0">
              <Send class="h-4 w-4" />
            </Button>
          </form>
        </template>

        <!-- TAB 2: LIVE AUTO-UPDATING VISUAL FLOW -->
        <div v-else class="flex-1 overflow-y-auto p-5 bg-[#080a0f] light:bg-[#F5F8FA]">
          <div class="max-w-md mx-auto flex flex-col items-center space-y-2">
            <!-- Live Sync Pill -->
            <div class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-emerald-500/10 border border-emerald-500/25 light:bg-emerald-50 light:border-emerald-200 text-[11px] font-semibold text-emerald-300 light:text-[#0A4740] mb-2">
              <span class="h-2 w-2 rounded-full bg-emerald-500 animate-pulse" />
              Auto-syncs live as AI updates your playbook
            </div>

            <!-- Node 0: Trigger -->
            <div class="w-full rounded-2xl border border-emerald-500/40 bg-[#0A4740] text-white p-3.5 shadow-sm">
              <div class="text-[10px] font-mono uppercase tracking-wider text-emerald-200">Trigger</div>
              <div class="text-xs font-bold mt-0.5">Incoming WhatsApp Message</div>
            </div>

            <ArrowDown class="h-4 w-4 text-slate-400" />

            <!-- Node 1: Greeting -->
            <div v-if="playbook.greeting" class="w-full rounded-2xl border border-white/[0.1] light:border-slate-200 bg-[#0d121d] light:bg-white p-3.5 shadow-sm">
              <div class="text-[10px] font-mono uppercase tracking-wider text-emerald-400 light:text-emerald-700">Opening Greeting</div>
              <div class="text-xs text-slate-200 light:text-slate-700 mt-1 leading-relaxed">{{ playbook.greeting }}</div>
            </div>
            <ArrowDown v-if="playbook.greeting" class="h-4 w-4 text-slate-400" />

            <!-- Dynamic Step Nodes -->
            <template v-for="(step, idx) in playbook.steps" :key="step.id || idx">
              <div
                :class="[
                  'w-full rounded-2xl border p-3.5 shadow-sm transition-all',
                  step.kind === 'handover'
                    ? 'border-amber-500/40 bg-amber-500/10 light:bg-amber-50 light:border-amber-300'
                    : step.kind === 'conditional'
                      ? 'border-blue-500/30 bg-blue-500/10 light:bg-blue-50 light:border-blue-200'
                      : 'border-white/[0.1] bg-[#0d121d] light:bg-white light:border-slate-200'
                ]"
              >
                <div class="flex items-center justify-between gap-2">
                  <span
                    :class="[
                      'text-[10px] font-mono font-bold uppercase tracking-wider px-2 py-0.5 rounded-md',
                      step.kind === 'handover'
                        ? 'bg-amber-500/20 text-amber-300 light:bg-amber-100 light:text-amber-800'
                        : step.kind === 'conditional'
                          ? 'bg-blue-500/20 text-blue-300 light:bg-blue-100 light:text-blue-800'
                          : 'bg-emerald-500/15 text-emerald-300 light:bg-emerald-50 light:text-[#0A4740]'
                    ]"
                  >
                    Step {{ idx + 1 }} • {{ step.kind === 'do' ? 'Action' : step.kind === 'ask' ? 'Collect Info' : step.kind === 'conditional' ? 'Condition' : 'Human Handover' }}
                  </span>
                </div>
                <div v-if="step.condition" class="text-[11px] font-semibold text-amber-300 light:text-amber-800 mt-1.5">
                  When: {{ step.condition }}
                </div>
                <div class="text-xs text-slate-200 light:text-slate-800 mt-1 leading-relaxed">
                  {{ step.title || 'Untitled step' }}
                </div>
              </div>
              <ArrowDown v-if="idx < playbook.steps.length - 1" class="h-4 w-4 text-slate-400" />
            </template>

            <!-- Guardrails + RAG Footer Node -->
            <div class="w-full pt-2">
              <div class="rounded-2xl border border-emerald-500/25 light:border-emerald-200 bg-emerald-500/5 light:bg-emerald-50/70 p-3 flex items-center justify-between gap-2 text-[11px] text-emerald-300 light:text-[#0A4740]">
                <span class="flex items-center gap-1.5 font-semibold">
                  <ShieldCheck class="h-4 w-4 shrink-0" />
                  8-Layer NexWhat AI Guardrails + Vector RAG Active
                </span>
                <span class="font-mono text-[10px]">{{ playbook.fields_to_extract.length }} fields</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

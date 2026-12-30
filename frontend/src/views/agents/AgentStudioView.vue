<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { agentsService, accountsService, chatbotService } from '@/services/api'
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
  ShieldAlert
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
const knowledgeList = ref<Array<{ id: string; name: string; description?: string }>>([])
const activeTab = ref<'for' | 'steps' | 'finds' | 'knows' | 'limits' | 'talks'>('steps')

// "Ask for a change" natural-language editor
const changeInstruction = ref('')
const lastChangeSummary = ref('')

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
    const [agentRes, accRes, ctxRes] = await Promise.allSettled([
      agentsService.get(agentId.value),
      accountsService.list(),
      chatbotService.listAIContexts()
    ])
    if (agentRes.status === 'fulfilled') {
      agent.value = agentRes.value.data?.data || agentRes.value.data
    } else {
      toast.error('Agent not found')
      router.push('/agents')
      return
    }
    if (accRes.status === 'fulfilled') {
      const list = accRes.value.data?.data?.accounts || accRes.value.data?.accounts || accRes.value.data?.data || []
      if (Array.isArray(list)) accounts.value = list
    }
    if (ctxRes.status === 'fulfilled') {
      const list = ctxRes.value.data?.data?.contexts || ctxRes.value.data?.contexts || []
      if (Array.isArray(list)) knowledgeList.value = list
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
    const res = await agentsService.refine(agent.value.id, instr)
    const data = res.data?.data || res.data
    if (data.agent) {
      agent.value = data.agent
    }
    lastChangeSummary.value = data.summary || 'Playbook updated.'
    changeInstruction.value = ''
    if (simMessages.value.length > 0) simStaleNotice.value = true
    toast.success(lastChangeSummary.value)
  } catch (err: any) {
    toast.error(err?.response?.data?.message || 'Failed to refine playbook')
  } finally {
    isRefining.value = false
  }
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

  <div v-else-if="agent && playbook" class="flex flex-col h-full bg-[#0a0a0b] text-slate-100">
    <!-- Top Studio Header -->
    <header class="shrink-0 h-14 px-4 sm:px-6 border-b border-white/[0.08] flex items-center justify-between gap-3 bg-[#0c0e14]">
      <div class="flex items-center gap-3 min-w-0">
        <Button variant="ghost" size="icon" class="h-8 w-8 text-slate-400 hover:text-white" @click="router.push('/agents')">
          <ArrowLeft class="h-4 w-4" />
        </Button>
        <div class="h-8 w-8 rounded-lg bg-emerald-500/15 border border-emerald-500/30 flex items-center justify-center text-emerald-400 shrink-0">
          <Bot class="h-4 w-4" />
        </div>
        <div class="min-w-0">
          <input
            v-model="agent.name"
            class="bg-transparent text-sm sm:text-base font-bold text-white focus:outline-none focus:border-b border-emerald-500/60 truncate"
          />
          <div class="text-[11px] text-slate-400 flex items-center gap-2">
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
          class="hidden md:block h-8 rounded-lg bg-white/[0.04] border border-white/10 px-2.5 text-xs text-slate-200 focus:outline-none"
        >
          <option value="">All WhatsApp Lines</option>
          <option v-for="acc in accounts" :key="acc.id" :value="acc.name">{{ acc.name }}</option>
        </select>

        <Button
          variant="outline"
          size="sm"
          :disabled="isConvertingFlow"
          class="h-8 text-xs border-white/10 hover:bg-white/10 gap-1.5"
          @click="openVisualFlow"
        >
          <Loader2 v-if="isConvertingFlow" class="h-3.5 w-3.5 animate-spin" />
          <Workflow v-else class="h-3.5 w-3.5 text-emerald-400" />
          See the Flow
        </Button>

        <Button
          variant="outline"
          size="sm"
          :disabled="isSaving"
          class="h-8 text-xs border-white/10 hover:bg-white/10 gap-1.5"
          @click="saveAgent()"
        >
          <Save class="h-3.5 w-3.5" />
          Save
        </Button>

        <Button
          size="sm"
          :disabled="isSaving"
          class="h-8 text-xs bg-emerald-500 hover:bg-emerald-400 text-black font-bold gap-1.5"
          @click="saveAgent(agent.status === 'live' ? 'paused' : 'live')"
        >
          <Sparkles class="h-3.5 w-3.5" />
          {{ agent.status === 'live' ? 'Pause Agent' : 'Save & Go Live' }}
        </Button>
      </div>
    </header>

    <!-- Split Workspace: Playbook Editor (Left) + Live WhatsApp Simulator (Right) -->
    <div class="flex-1 grid grid-cols-1 lg:grid-cols-12 overflow-hidden">
      <!-- Left: Playbook + Ask for a Change -->
      <div class="lg:col-span-7 flex flex-col border-r border-white/[0.08] overflow-hidden">
        <!-- Playbook Section Tabs -->
        <div class="shrink-0 px-6 pt-4 pb-2 border-b border-white/[0.06] flex items-center gap-1 overflow-x-auto">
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
              'px-3 py-1.5 rounded-lg text-xs font-semibold transition-colors',
              activeTab === tab.id
                ? 'bg-emerald-500/15 text-emerald-300 border border-emerald-500/30'
                : 'text-slate-400 hover:text-white hover:bg-white/[0.04]'
            ]"
          >
            {{ tab.label }}
          </button>
        </div>

        <!-- Playbook Body -->
        <div class="flex-1 overflow-y-auto p-6 space-y-5">
          <!-- FOR -->
          <div v-if="activeTab === 'for'" class="space-y-4">
            <div>
              <label class="text-xs font-semibold text-slate-400 uppercase tracking-wider">What it's for</label>
              <textarea
                v-model="playbook.goal"
                rows="3"
                class="mt-1.5 w-full rounded-xl bg-white/[0.03] border border-white/10 p-3 text-sm text-white focus:outline-none focus:border-emerald-500/50"
              />
            </div>
            <div>
              <label class="text-xs font-semibold text-slate-400 uppercase tracking-wider">Opening Greeting</label>
              <textarea
                v-model="playbook.greeting"
                rows="2"
                class="mt-1.5 w-full rounded-xl bg-white/[0.03] border border-white/10 p-3 text-sm text-white focus:outline-none focus:border-emerald-500/50"
              />
            </div>
          </div>

          <!-- STEPS -->
          <div v-else-if="activeTab === 'steps'" class="space-y-3">
            <div class="flex items-center justify-between">
              <span class="text-xs font-semibold text-slate-400 uppercase tracking-wider">Steps it follows</span>
              <Button variant="ghost" size="sm" class="h-7 text-xs text-emerald-400 hover:text-emerald-300 gap-1" @click="addStep">
                <Plus class="h-3.5 w-3.5" /> Add Step
              </Button>
            </div>
            <div
              v-for="(step, idx) in playbook.steps"
              :key="step.id || idx"
              class="rounded-xl border border-white/[0.08] bg-white/[0.02] p-3.5 space-y-2"
            >
              <div class="flex items-center gap-2">
                <span class="h-5 w-5 rounded-md bg-white/10 text-[11px] font-bold flex items-center justify-center text-slate-300">
                  {{ idx + 1 }}
                </span>
                <select
                  v-model="step.kind"
                  class="rounded-md bg-black/50 border border-white/10 px-2 py-1 text-[11px] text-emerald-300 font-semibold"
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
                  class="h-7 text-xs bg-black/40 border-white/10 flex-1"
                />
                <Button variant="ghost" size="icon" class="h-7 w-7 text-slate-500 hover:text-rose-400 ml-auto" @click="removeStep(idx)">
                  <Trash2 class="h-3.5 w-3.5" />
                </Button>
              </div>
              <Input v-model="step.title" class="h-8 text-xs bg-black/30 border-white/10 text-white font-medium" />
            </div>
          </div>

          <!-- FINDS OUT -->
          <div v-else-if="activeTab === 'finds'" class="space-y-3">
            <div class="flex items-center justify-between">
              <span class="text-xs font-semibold text-slate-400 uppercase tracking-wider">What it finds out (Structured Lead Extraction)</span>
              <Button variant="ghost" size="sm" class="h-7 text-xs text-emerald-400 gap-1" @click="addField">
                <Plus class="h-3.5 w-3.5" /> Add Field
              </Button>
            </div>
            <div
              v-for="(field, idx) in playbook.fields_to_extract"
              :key="idx"
              class="rounded-xl border border-white/[0.08] bg-white/[0.02] p-3.5 grid grid-cols-1 sm:grid-cols-12 gap-2 items-center"
            >
              <Input v-model="field.label" placeholder="Label (e.g. Email)" class="sm:col-span-4 h-8 text-xs bg-black/40 border-white/10" />
              <select v-model="field.type" class="sm:col-span-2 h-8 rounded-md bg-black/50 border border-white/10 px-2 text-xs text-slate-200">
                <option value="text">Text</option>
                <option value="phone">Phone</option>
                <option value="email">Email</option>
                <option value="number">Number</option>
                <option value="date">Date</option>
              </select>
              <Input v-model="field.prompt_hint" placeholder="How to ask naturally" class="sm:col-span-5 h-8 text-xs bg-black/40 border-white/10" />
              <Button variant="ghost" size="icon" class="sm:col-span-1 h-8 w-8 text-slate-500 hover:text-rose-400" @click="removeField(idx)">
                <Trash2 class="h-3.5 w-3.5" />
              </Button>
            </div>
          </div>

          <!-- KNOWS -->
          <div v-else-if="activeTab === 'knows'" class="space-y-3">
            <div class="p-3.5 rounded-xl bg-emerald-500/10 border border-emerald-500/25 flex items-center justify-between gap-3">
              <div>
                <div class="text-xs font-bold text-emerald-300">Per-Business Vector RAG (PDFs, Docs &amp; URLs)</div>
                <div class="text-[11px] text-slate-300 mt-0.5">
                  Upload PDF brochures, price lists, or website URLs — this agent automatically searches them on every WhatsApp reply.
                </div>
              </div>
              <RouterLink
                to="/knowledge-base"
                class="px-3 py-1.5 rounded-lg bg-emerald-500 hover:bg-emerald-400 text-black text-xs font-bold shrink-0 transition"
              >
                Upload PDFs
              </RouterLink>
            </div>
            <div class="flex items-center justify-between pt-1">
              <span class="text-xs font-semibold text-slate-400 uppercase tracking-wider">Attached AI Contexts</span>
              <RouterLink to="/chatbot/ai" class="text-xs text-emerald-400 hover:underline flex items-center gap-1">
                <BookOpen class="h-3.5 w-3.5" /> Manage AI Contexts
              </RouterLink>
            </div>
            <div v-if="knowledgeList.length === 0" class="rounded-xl border border-dashed border-white/10 p-6 text-center text-xs text-slate-400">
              No Knowledge Library items yet. Create one in Chatbot → AI Contexts to attach product catalogs, FAQs, or policies.
            </div>
            <div v-else class="space-y-2">
              <label
                v-for="item in knowledgeList"
                :key="item.id"
                class="flex items-center justify-between p-3 rounded-xl border border-white/[0.08] bg-white/[0.02] hover:bg-white/[0.04] cursor-pointer"
              >
                <div>
                  <div class="text-xs font-bold text-white">{{ item.name }}</div>
                  <div class="text-[11px] text-slate-400">{{ item.description || 'AI Knowledge Context' }}</div>
                </div>
                <input
                  type="checkbox"
                  :checked="(agent.knowledge_ids || []).includes(item.id)"
                  class="accent-emerald-500 h-4 w-4"
                  @change="toggleKnowledge(item.id)"
                />
              </label>
            </div>
          </div>

          <!-- LIMITS -->
          <div v-else-if="activeTab === 'limits'" class="space-y-3">
            <div class="flex items-center justify-between">
              <span class="text-xs font-semibold text-slate-400 uppercase tracking-wider">Strict Guardrails & Limits</span>
              <Button variant="ghost" size="sm" class="h-7 text-xs text-emerald-400 gap-1" @click="addLimit">
                <Plus class="h-3.5 w-3.5" /> Add Limit
              </Button>
            </div>
            <div
              v-for="(_, idx) in playbook.limits"
              :key="idx"
              class="flex items-center gap-2 rounded-xl border border-rose-500/20 bg-rose-500/[0.04] p-2.5"
            >
              <ShieldAlert class="h-4 w-4 text-rose-400 shrink-0" />
              <Input v-model="playbook.limits[idx]" class="h-8 text-xs bg-transparent border-0 focus-visible:ring-0 text-slate-200" />
              <Button variant="ghost" size="icon" class="h-7 w-7 text-slate-500 hover:text-rose-400" @click="removeLimit(idx)">
                <Trash2 class="h-3.5 w-3.5" />
              </Button>
            </div>
          </div>

          <!-- TALKS -->
          <div v-else-if="activeTab === 'talks'" class="space-y-5">
            <div class="flex items-center justify-between p-4 rounded-xl border border-white/[0.08] bg-white/[0.02]">
              <div>
                <div class="text-xs font-bold text-white">Tone</div>
                <div class="text-[11px] text-slate-400">How friendly or formal the agent sounds</div>
              </div>
              <div class="inline-flex rounded-lg bg-black/50 p-1 border border-white/10">
                <button
                  v-for="t in ['formal', 'warm', 'casual']"
                  :key="t"
                  @click="playbook.tone = t"
                  :class="[
                    'px-3 py-1 rounded-md text-xs font-semibold capitalize transition-colors',
                    playbook.tone === t ? 'bg-emerald-500 text-black' : 'text-slate-400 hover:text-white'
                  ]"
                >
                  {{ t }}
                </button>
              </div>
            </div>

            <div class="flex items-center justify-between p-4 rounded-xl border border-white/[0.08] bg-white/[0.02]">
              <div>
                <div class="text-xs font-bold text-white">Reply Length</div>
                <div class="text-[11px] text-slate-400">How much detail the agent sends per message</div>
              </div>
              <div class="inline-flex rounded-lg bg-black/50 p-1 border border-white/10">
                <button
                  v-for="l in ['short', 'balanced', 'detailed']"
                  :key="l"
                  @click="playbook.reply_length = l"
                  :class="[
                    'px-3 py-1 rounded-md text-xs font-semibold capitalize transition-colors',
                    playbook.reply_length === l ? 'bg-emerald-500 text-black' : 'text-slate-400 hover:text-white'
                  ]"
                >
                  {{ l }}
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- Sticky Bottom: "Ask for a change" Natural Language Playbook Editor -->
        <div class="shrink-0 p-4 border-t border-white/[0.08] bg-[#0d1017] space-y-2.5">
          <div class="flex items-center gap-1.5 flex-wrap">
            <span class="text-[11px] font-semibold text-slate-400 mr-1">Ask for a change:</span>
            <button
              v-for="chip in quickChangeChips"
              :key="chip"
              type="button"
              class="text-[11px] px-2.5 py-1 rounded-full bg-white/[0.04] hover:bg-emerald-500/15 hover:text-emerald-300 border border-white/[0.08] text-slate-300 transition-colors"
              @click="applyChangeInstruction(chip)"
            >
              {{ chip }}
            </button>
          </div>
          <div v-if="lastChangeSummary" class="text-[11px] text-emerald-400 flex items-center gap-1.5">
            <CheckCircle2 class="h-3.5 w-3.5" />
            <span>{{ lastChangeSummary }}</span>
          </div>
          <form class="flex items-center gap-2" @submit.prevent="applyChangeInstruction()">
            <Input
              v-model="changeInstruction"
              placeholder="Say what to change, in your words (e.g. 'also collect pincode and product size')..."
              class="h-9 text-xs bg-black/50 border-white/10 text-white"
            />
            <Button type="submit" size="sm" :disabled="isRefining || !changeInstruction.trim()" class="h-9 px-4 bg-emerald-500 hover:bg-emerald-400 text-black font-bold text-xs gap-1">
              <Loader2 v-if="isRefining" class="h-3.5 w-3.5 animate-spin" />
              <Sparkles v-else class="h-3.5 w-3.5" />
              Update
            </Button>
          </form>
        </div>
      </div>

      <!-- Right: Live WhatsApp Simulator ("Try") -->
      <div class="lg:col-span-5 flex flex-col bg-[#080a0f] overflow-hidden">
        <div class="shrink-0 px-4 py-3 border-b border-white/[0.08] flex items-center justify-between">
          <div class="flex items-center gap-2">
            <span class="h-2 w-2 rounded-full bg-emerald-400" />
            <span class="text-xs font-bold text-white">Try Agent (Live Sandbox)</span>
          </div>
          <div class="flex items-center gap-1.5">
            <Button variant="outline" size="sm" class="h-7 text-[11px] border-white/10 gap-1" @click="playOutDemo">
              <Play class="h-3 w-3 text-emerald-400" /> Play it out
            </Button>
            <Button variant="ghost" size="icon" class="h-7 w-7 text-slate-400 hover:text-white" title="Reset chat" @click="resetSimulator">
              <RotateCcw class="h-3.5 w-3.5" />
            </Button>
          </div>
        </div>

        <!-- Live "Found so far" Extraction Bar -->
        <div class="shrink-0 px-4 py-2.5 border-b border-white/[0.06] bg-white/[0.015] flex items-center gap-1.5 flex-wrap">
          <span class="text-[10px] font-semibold uppercase tracking-wider text-slate-500 mr-1">Found so far:</span>
          <span
            v-for="field in playbook.fields_to_extract"
            :key="field.key"
            :class="[
              'text-[11px] px-2 py-0.5 rounded-full border flex items-center gap-1',
              foundFields[field.key]
                ? 'bg-emerald-500/15 border-emerald-500/30 text-emerald-300 font-semibold'
                : 'bg-white/[0.03] border-white/[0.08] text-slate-500'
            ]"
          >
            <CheckCircle2 v-if="foundFields[field.key]" class="h-3 w-3 text-emerald-400" />
            <span>{{ field.label }}<template v-if="foundFields[field.key]">: {{ foundFields[field.key] }}</template></span>
          </span>
        </div>

        <!-- Stale Playbook Notice -->
        <div v-if="simStaleNotice" class="mx-4 mt-3 p-2.5 rounded-xl bg-amber-500/10 border border-amber-500/30 text-[11px] text-amber-200 flex items-center justify-between gap-2">
          <span>Playbook changed since this test started.</span>
          <button class="underline font-bold text-amber-300" @click="resetSimulator">Start again</button>
        </div>

        <!-- Chat Bubbles -->
        <div class="flex-1 overflow-y-auto p-4 space-y-3">
          <div v-if="simMessages.length === 0" class="h-full flex flex-col items-center justify-center text-center px-6 text-slate-500 space-y-2">
            <Bot class="h-8 w-8 text-emerald-500/40" />
            <div class="text-xs font-semibold text-slate-300">You're the customer</div>
            <p class="text-[11px]">Send a WhatsApp message below (or click <strong>Play it out</strong>) to test how {{ agent.name }} replies and extracts fields.</p>
          </div>

          <template v-for="(m, i) in simMessages" :key="i">
            <div
              :class="[
                'max-w-[85%] rounded-2xl px-3.5 py-2.5 text-xs leading-relaxed',
                m.role === 'customer'
                  ? 'ml-auto bg-emerald-600/30 border border-emerald-500/30 text-white rounded-tr-none'
                  : 'bg-white/[0.06] border border-white/[0.08] text-slate-200 rounded-tl-none'
              ]"
            >
              <div v-if="m.role === 'agent'" class="text-[10px] font-bold text-emerald-400 mb-1 flex items-center gap-1">
                <Bot class="h-3 w-3" /> Agent
              </div>
              {{ m.text }}
            </div>

            <div
              v-if="m.handover"
              class="rounded-xl bg-amber-500/10 border border-amber-500/30 p-2.5 text-[11px] text-amber-200 flex items-center gap-2"
            >
              <AlertTriangle class="h-3.5 w-3.5 text-amber-400 shrink-0" />
              <span><strong>Handed over to human:</strong> {{ m.handoverReason || 'Escalation rule triggered' }}</span>
            </div>
          </template>

          <div v-if="isSimulating" class="inline-flex items-center gap-2 text-xs text-slate-400 bg-white/[0.04] px-3 py-2 rounded-xl">
            <Loader2 class="h-3.5 w-3.5 animate-spin text-emerald-400" />
            Agent is typing...
          </div>
        </div>

        <!-- Simulator Input -->
        <form class="shrink-0 p-3 border-t border-white/[0.08] flex items-center gap-2" @submit.prevent="sendSimMessage()">
          <Input
            v-model="simInput"
            placeholder="Write as the customer..."
            class="h-9 text-xs bg-white/[0.04] border-white/10 text-white"
          />
          <Button type="submit" size="icon" :disabled="isSimulating || !simInput.trim()" class="h-9 w-9 bg-emerald-500 hover:bg-emerald-400 text-black shrink-0">
            <Send class="h-4 w-4" />
          </Button>
        </form>
      </div>
    </div>
  </div>
</template>

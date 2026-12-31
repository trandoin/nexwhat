<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { agentsService, accountsService, knowledgeRagService } from '@/services/api'
import { Button } from '@/components/ui/button'
import { toast } from 'vue-sonner'
import {
  Bot,
  Plus,
  ArrowRight,
  Loader2,
  Trash2,
  CheckCircle2,
  PauseCircle,
  MessageSquare,
  AlertCircle,
  Mic,
  MicOff,
  ArrowLeft
} from 'lucide-vue-next'

interface AIAgentItem {
  id: string
  name: string
  description: string
  goal: string
  status: 'draft' | 'live' | 'paused'
  whatsapp_account: string
  version: number
  chats_handled: number
  needs_human_count: number
  updated_at: string
}

const router = useRouter()
const agents = ref<AIAgentItem[]>([])
const accounts = ref<Array<{ id: string; name: string }>>([])
const selectedAccount = ref('')
const isLoading = ref(true)
const isGenerating = ref(false)
const showSetupForm = ref(false)

// Clean "Set up your AI Agent" form fields
const agentDescription = ref('')
const websiteUrl = ref('')
const businessType = ref('E-commerce')
const specialInstructions = ref('')
const agentName = ref('')
const greetingMessage = ref('')

// Voice-to-text ("Hold to talk")
const isListening = ref(false)
let speechRec: any = null

const businessTypes = [
  {
    value: 'E-commerce',
    hint: 'Your agent can recommend products, answer order queries, and qualify buyers.'
  },
  {
    value: 'Real Estate',
    hint: 'Your agent can answer property questions, qualify budget, and book site visits.'
  },
  {
    value: 'Clinic & Healthcare',
    hint: 'Your agent can share timings & fees and book patient appointments.'
  },
  {
    value: 'Coaching & EdTech',
    hint: 'Your agent can share course details, fees, and register students for demo classes.'
  },
  {
    value: 'Salon & Services',
    hint: 'Your agent can share service menus, prices, and book appointment slots.'
  },
  {
    value: 'Logistics & Courier',
    hint: 'Your agent can handle pickup bookings, tracking queries, and support handovers.'
  },
  {
    value: 'General Business',
    hint: 'Your agent answers customer FAQs, captures leads, and hands over complex queries.'
  }
]

const currentBusinessHint = computed(() => {
  return businessTypes.find(b => b.value === businessType.value)?.hint || ''
})

const jobTemplates = [
  {
    title: 'Real Estate',
    businessType: 'Real Estate',
    agentName: 'Real Estate Enquiry Assistant',
    subtitle: 'Enquiries to site visits',
    bubbleUser: '2BHK Baner mein kitne ka hai?',
    bubbleAi: '2BHK ₹90L–1.1Cr tak hai. Kya aap is Saturday site visit book karna chahenge?',
    greeting: 'Hi! Welcome! Looking for a 2BHK, 3BHK, or commercial property? Tell me your preferred location and budget.',
    prompt: 'Answer property enquiries, find out flat size (2BHK/3BHK), budget, and when they plan to buy, then book a site visit. Hand over to a human if someone asks for a special discount.'
  },
  {
    title: 'Clinic & Healthcare',
    businessType: 'Clinic & Healthcare',
    agentName: 'Clinic Appointment Assistant',
    subtitle: 'Appointments, timings & fees',
    bubbleUser: 'Dr. Mehta kal available hain?',
    bubbleAi: 'Haan, kal 11:30 AM ya 4:00 PM slot available hai. Kaunsa book kar doon?',
    greeting: 'Hello! Welcome to our clinic. Would you like to book an appointment or check consultation timings?',
    prompt: 'Handle clinic appointment requests, share consultation timings and fees, collect patient name, mobile number, and preferred slot, and hand over urgent medical queries to a receptionist.'
  },
  {
    title: 'Coaching & EdTech',
    businessType: 'Coaching & EdTech',
    agentName: 'Admissions & Coaching Counsellor',
    subtitle: 'Courses to demo class',
    bubbleUser: 'Class 11 JEE batch fees kya hai?',
    bubbleAi: 'Fees ₹45,000/year hai. Kya aap kal ka free demo class join karna chahenge?',
    greeting: 'Hi! Looking for course details, batch timings, or a free demo class? Tell me which exam/class you are preparing for.',
    prompt: 'Answer course, batch timing, and fee questions for a coaching institute, collect student name, course interest, and phone number, and book a free demo class.'
  },
  {
    title: 'D2C Online Store',
    businessType: 'E-commerce',
    agentName: 'D2C Store & Order Assistant',
    subtitle: 'Orders, COD & product discovery',
    bubbleUser: 'COD milega? Size M chahiye',
    bubbleAi: 'Haan, COD available hai! Apna naam, mobile aur delivery pincode bhej dijiye.',
    greeting: 'Hey! Welcome to our store. Tell me what product you are looking for and I will help you pick the best option.',
    prompt: 'Assist customers with product inquiries for a D2C brand, recommend options, collect customer name, mobile number, email, delivery address, and product interest. Hand over custom bulk orders or refunds to a human.'
  },
  {
    title: 'Logistics & Courier',
    businessType: 'Logistics & Courier',
    agentName: 'Logistics & Tracking Assistant',
    subtitle: 'Pickups, tracking & delays',
    bubbleUser: 'Shipment #4021 abhi tak deliver nahi hua',
    bubbleAi: 'Tracking check kar raha hoon — parcel aapke city hub pahunch gaya hai, aaj shaam tak deliver ho jayega.',
    greeting: 'Hi! Need to track a shipment or book a pickup? Share your AWB/order number or pickup city.',
    prompt: 'Handle shipment tracking enquiries, pickup bookings, and delivery delay updates. Collect AWB/order number, customer name, and phone. Escalate damaged or lost parcel complaints to support.'
  },
  {
    title: 'Home Services',
    businessType: 'Salon & Services',
    agentName: 'Home Services Booking Assistant',
    subtitle: 'Repairs to booked slots',
    bubbleUser: 'AC thanda nahi kar raha',
    bubbleAi: 'Samajh gaya. Aaj 4 PM ya kal 11 AM technician bhej sakte hain. Kaunsa slot theek rahega?',
    greeting: 'Hi! Need a technician or service visit? Tell me the issue and your preferred time slot.',
    prompt: 'Book home appliance repair and maintenance visits. Collect customer name, appliance issue, address, and preferred time slot, and confirm technician visit.'
  }
]

function useTemplate(tpl: (typeof jobTemplates)[number]) {
  agentDescription.value = tpl.prompt
  businessType.value = tpl.businessType
  agentName.value = tpl.agentName
  greetingMessage.value = tpl.greeting
  specialInstructions.value = ''
  websiteUrl.value = ''
  showSetupForm.value = true
}

function startVoiceInput() {
  const SR = (window as any).SpeechRecognition || (window as any).webkitSpeechRecognition
  if (!SR) {
    toast.error('Voice input is not supported in this browser.')
    return
  }
  try {
    speechRec = new SR()
    speechRec.lang = 'en-IN'
    speechRec.interimResults = false
    speechRec.onresult = (event: any) => {
      const transcript = event.results?.[0]?.[0]?.transcript || ''
      if (transcript) {
        agentDescription.value = agentDescription.value
          ? `${agentDescription.value.trim()} ${transcript}`
          : transcript
      }
    }
    speechRec.onend = () => {
      isListening.value = false
    }
    speechRec.onerror = () => {
      isListening.value = false
    }
    isListening.value = true
    speechRec.start()
  } catch {
    isListening.value = false
  }
}

function stopVoiceInput() {
  if (speechRec && isListening.value) {
    try {
      speechRec.stop()
    } catch {
      // ignore
    }
  }
  isListening.value = false
}

async function loadAgents() {
  isLoading.value = true
  try {
    const [agentsRes, accRes] = await Promise.allSettled([
      agentsService.list(),
      accountsService.list()
    ])
    if (agentsRes.status === 'fulfilled') {
      const data = agentsRes.value.data?.data || agentsRes.value.data
      agents.value = data?.agents || []
      if (agents.value.length === 0) {
        showSetupForm.value = true
      }
    }
    if (accRes.status === 'fulfilled') {
      const accData = accRes.value.data?.data?.accounts || accRes.value.data?.accounts || accRes.value.data?.data || []
      if (Array.isArray(accData)) {
        accounts.value = accData
        if (!selectedAccount.value && accData.length > 0) {
          selectedAccount.value = accData[0].name
        }
      }
    }
  } catch (err) {
    console.error('Failed to load agents', err)
  } finally {
    isLoading.value = false
  }
}

async function createAgent() {
  const desc = agentDescription.value.trim()
  const site = websiteUrl.value.trim()
  if (!desc && !site) {
    toast.error('Please describe your agent or enter your website URL')
    return
  }

  isGenerating.value = true
  try {
    // 1. If website URL provided, trigger automatic multi-page Vector RAG indexing in background
    if (site && (site.startsWith('http://') || site.startsWith('https://'))) {
      let hostTitle = site
      try {
        hostTitle = new URL(site).hostname.replace(/^www\./, '')
      } catch {
        // keep raw
      }
      knowledgeRagService
        .addSource({
          source_type: 'url',
          title: hostTitle,
          source_url: site
        })
        .catch(() => {
          // non-blocking: user can also re-index from Knowledge Base
        })
    }

    // 2. Compose structured brief for Playbook generation
    const parts: string[] = []
    if (agentName.value.trim()) parts.push(`Business / Agent Name: ${agentName.value.trim()}.`)
    parts.push(`Business Type: ${businessType.value}.`)
    if (desc) parts.push(desc)
    if (site) parts.push(`Website: ${site}.`)
    if (specialInstructions.value.trim()) {
      parts.push(`Special rules and offers: ${specialInstructions.value.trim()}.`)
    }
    if (greetingMessage.value.trim()) {
      parts.push(`Use this exact greeting message: "${greetingMessage.value.trim()}".`)
    }

    const res = await agentsService.generate({
      prompt: parts.join(' '),
      whatsapp_account: selectedAccount.value || undefined
    })
    const created = res.data?.data || res.data

    // Apply custom name / greeting if provided
    if (created?.id && (agentName.value.trim() || greetingMessage.value.trim())) {
      const updatedPlaybook = { ...(created.playbook || {}) }
      if (greetingMessage.value.trim()) {
        updatedPlaybook.greeting = greetingMessage.value.trim()
      }
      await agentsService
        .update(created.id, {
          name: agentName.value.trim() || created.name,
          playbook: updatedPlaybook
        })
        .catch(() => {})
    }

    toast.success(`Agent "${agentName.value.trim() || created.name}" is ready!`)
    router.push(`/agents/${created.id}`)
  } catch (err: any) {
    toast.error(err?.response?.data?.message || 'Failed to create AI agent')
  } finally {
    isGenerating.value = false
  }
}

async function toggleAgentStatus(agent: AIAgentItem, e: Event) {
  e.stopPropagation()
  const nextStatus = agent.status === 'live' ? 'paused' : 'live'
  try {
    await agentsService.update(agent.id, { status: nextStatus })
    agent.status = nextStatus
    toast.success(nextStatus === 'live' ? `${agent.name} is now LIVE on WhatsApp!` : `${agent.name} paused`)
  } catch (err: any) {
    toast.error(err?.response?.data?.message || 'Failed to update agent status')
  }
}

async function deleteAgent(agent: AIAgentItem, e: Event) {
  e.stopPropagation()
  if (!confirm(`Delete agent "${agent.name}"?`)) return
  try {
    await agentsService.delete(agent.id)
    agents.value = agents.value.filter(a => a.id !== agent.id)
    if (agents.value.length === 0) showSetupForm.value = true
    toast.success('Agent deleted')
  } catch {
    toast.error('Failed to delete agent')
  }
}

onMounted(loadAgents)
</script>

<template>
  <div class="min-h-full bg-[#080c14] light:bg-[#f5f8fa] text-slate-100 light:text-slate-900 px-4 sm:px-8 py-6 max-w-6xl mx-auto space-y-6">
    <!-- Centered Clean "Set up your AI Agent" Card (AiSensy-inspired zero-friction setup) -->
    <div v-if="showSetupForm" class="py-2 sm:py-6">
      <div class="max-w-[560px] mx-auto">
        <button
          v-if="agents.length > 0"
          type="button"
          class="mb-4 inline-flex items-center gap-1.5 text-xs font-medium text-slate-400 hover:text-white light:text-slate-500 light:hover:text-slate-900 transition"
          @click="showSetupForm = false"
        >
          <ArrowLeft class="h-3.5 w-3.5" />
          Back to Your Agents
        </button>

        <form
          class="rounded-2xl border border-white/[0.08] bg-[#0d121d] light:bg-white light:border-slate-200 light:shadow-lg p-6 sm:p-7 space-y-5"
          @submit.prevent="createAgent"
        >
          <!-- Card Header -->
          <div class="flex items-center gap-3">
            <div class="h-9 w-9 rounded-xl bg-[#0A4740] text-emerald-300 flex items-center justify-center shrink-0">
              <Bot class="h-5 w-5" />
            </div>
            <h1 class="text-lg font-bold text-white light:text-[#0A4740] tracking-tight">
              Set up your AI Agent
            </h1>
          </div>

          <!-- 1. Describe your agent + Hold to talk -->
          <div class="space-y-1.5">
            <div class="flex items-center justify-between gap-2">
              <label class="text-xs font-semibold text-slate-200 light:text-slate-800">
                Describe your agent
              </label>
              <button
                type="button"
                @mousedown="startVoiceInput"
                @mouseup="stopVoiceInput"
                @mouseleave="stopVoiceInput"
                @click.prevent="isListening ? stopVoiceInput() : startVoiceInput()"
                :class="[
                  'inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-medium transition',
                  isListening
                    ? 'bg-rose-500/20 text-rose-400 border border-rose-500/40'
                    : 'bg-emerald-500/10 text-emerald-400 border border-emerald-500/20 light:bg-emerald-50 light:text-[#0A4740] light:border-emerald-200 hover:brightness-95'
                ]"
              >
                <MicOff v-if="isListening" class="h-3.5 w-3.5" />
                <Mic v-else class="h-3.5 w-3.5" />
                {{ isListening ? 'Listening...' : 'Hold to talk' }}
              </button>
            </div>
            <textarea
              v-model="agentDescription"
              rows="4"
              placeholder="e.g. We're Glow Studio, a salon in Pune for haircuts, colour and bridal makeup. The agent should answer prices, book appointments, and hand bridal enquiries to our team. Keep replies short and friendly."
              class="w-full rounded-xl border border-white/[0.12] bg-white/[0.04] px-3.5 py-2.5 text-sm text-white placeholder:text-slate-500 focus:outline-none focus:ring-2 focus:ring-emerald-500/25 focus:border-emerald-500 light:bg-white light:border-slate-300 light:text-slate-900 light:placeholder:text-slate-400 resize-none"
            />
            <p class="text-[11px] text-slate-400 light:text-slate-500">
              What you sell, who you serve, and what the agent should do. Without a website, this becomes its first knowledge page.
            </p>
          </div>

          <!-- 2. Website -->
          <div class="space-y-1.5">
            <label class="block text-xs font-semibold text-slate-200 light:text-slate-800">
              Website <span class="text-slate-400 font-normal">(recommended)</span>
            </label>
            <input
              v-model="websiteUrl"
              type="url"
              placeholder="https://yourstore.com"
              class="w-full h-10 rounded-xl border border-white/[0.12] bg-white/[0.04] px-3.5 text-sm text-white placeholder:text-slate-500 focus:outline-none focus:ring-2 focus:ring-emerald-500/25 focus:border-emerald-500 light:bg-white light:border-slate-300 light:text-slate-900 light:placeholder:text-slate-400"
            />
            <p class="text-[11px] text-slate-400 light:text-slate-500">
              We'll automatically crawl this to build your agent's knowledge.
            </p>
          </div>

          <!-- 3. Business type -->
          <div class="space-y-1.5">
            <label class="block text-xs font-semibold text-slate-200 light:text-slate-800">
              Business type
            </label>
            <select
              v-model="businessType"
              class="w-full h-10 rounded-xl border border-white/[0.12] bg-white/[0.04] px-3.5 text-sm text-white focus:outline-none focus:ring-2 focus:ring-emerald-500/25 focus:border-emerald-500 light:bg-white light:border-slate-300 light:text-slate-900"
            >
              <option v-for="bt in businessTypes" :key="bt.value" :value="bt.value">
                {{ bt.value }}
              </option>
            </select>
            <p class="text-[11px] text-slate-400 light:text-slate-500">
              {{ currentBusinessHint }}
            </p>
          </div>

          <!-- 4. Anything special it should know? -->
          <div class="space-y-1.5">
            <label class="block text-xs font-semibold text-slate-200 light:text-slate-800">
              Anything special it should know?
            </label>
            <textarea
              v-model="specialInstructions"
              rows="3"
              placeholder="Optional instructions — e.g. Never promise same-day delivery. Always mention the festive 15% off above ₹1,000."
              class="w-full rounded-xl border border-white/[0.12] bg-white/[0.04] px-3.5 py-2.5 text-sm text-white placeholder:text-slate-500 focus:outline-none focus:ring-2 focus:ring-emerald-500/25 focus:border-emerald-500 light:bg-white light:border-slate-300 light:text-slate-900 light:placeholder:text-slate-400 resize-none"
            />
          </div>

          <!-- 5. Agent / business name -->
          <div class="space-y-1.5">
            <label class="block text-xs font-semibold text-slate-200 light:text-slate-800">
              Agent / business name
            </label>
            <input
              v-model="agentName"
              type="text"
              placeholder="How the agent introduces itself"
              class="w-full h-10 rounded-xl border border-white/[0.12] bg-white/[0.04] px-3.5 text-sm text-white placeholder:text-slate-500 focus:outline-none focus:ring-2 focus:ring-emerald-500/25 focus:border-emerald-500 light:bg-white light:border-slate-300 light:text-slate-900 light:placeholder:text-slate-400"
            />
          </div>

          <!-- 6. Greeting message -->
          <div class="space-y-1.5">
            <label class="block text-xs font-semibold text-slate-200 light:text-slate-800">
              Greeting message
            </label>
            <input
              v-model="greetingMessage"
              type="text"
              placeholder="Sent word-for-word as the first message (optional)"
              class="w-full h-10 rounded-xl border border-white/[0.12] bg-white/[0.04] px-3.5 text-sm text-white placeholder:text-slate-500 focus:outline-none focus:ring-2 focus:ring-emerald-500/25 focus:border-emerald-500 light:bg-white light:border-slate-300 light:text-slate-900 light:placeholder:text-slate-400"
            />
          </div>

          <!-- Footer Action -->
          <div class="pt-3 border-t border-white/[0.08] light:border-slate-100 flex items-center justify-end">
            <Button
              type="submit"
              :disabled="isGenerating || (!agentDescription.trim() && !websiteUrl.trim())"
              class="h-10 px-6 rounded-xl bg-[#0A4740] hover:bg-[#0d5a51] text-white font-semibold text-sm gap-2 shadow-sm disabled:opacity-50"
            >
              <Loader2 v-if="isGenerating" class="h-4 w-4 animate-spin" />
              {{ isGenerating ? 'Creating agent...' : 'Create agent' }}
            </Button>
          </div>
        </form>
      </div>
    </div>

    <!-- Existing Agents List View -->
    <template v-else>
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div class="flex items-center gap-3">
          <div class="h-10 w-10 rounded-xl bg-[#0A4740] text-emerald-300 flex items-center justify-center shrink-0">
            <Bot class="h-5 w-5" />
          </div>
          <div>
            <h1 class="text-xl font-bold tracking-tight text-white light:text-slate-900">AI Agents</h1>
            <p class="text-xs text-slate-400 light:text-slate-500">
              {{ agents.length }} total • {{ agents.filter(a => a.status === 'live').length }} live on WhatsApp
            </p>
          </div>
        </div>

        <Button
          class="h-10 px-5 rounded-xl bg-[#0A4740] hover:bg-[#0d5a51] text-white font-semibold text-xs gap-1.5"
          @click="showSetupForm = true"
        >
          <Plus class="h-4 w-4" />
          New AI Agent
        </Button>
      </div>

      <div class="rounded-2xl border border-white/[0.08] bg-[#0d121d] light:bg-white light:border-slate-200 light:shadow-sm divide-y divide-white/[0.06] light:divide-slate-100 overflow-hidden">
        <div
          v-for="agent in agents"
          :key="agent.id"
          class="p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-4 hover:bg-white/[0.03] light:hover:bg-slate-50 transition-colors cursor-pointer"
          @click="router.push(`/agents/${agent.id}`)"
        >
          <div class="flex items-start gap-3.5 min-w-0">
            <div
              :class="[
                'h-10 w-10 rounded-xl flex items-center justify-center shrink-0 border',
                agent.status === 'live'
                  ? 'bg-emerald-500/15 border-emerald-500/30 text-emerald-400 light:bg-emerald-50 light:border-emerald-200 light:text-emerald-700'
                  : 'bg-white/[0.04] border-white/10 text-slate-400 light:bg-slate-100 light:border-slate-200 light:text-slate-500'
              ]"
            >
              <Bot class="h-5 w-5" />
            </div>
            <div class="min-w-0">
              <div class="flex items-center gap-2 flex-wrap">
                <span class="font-bold text-sm text-white light:text-slate-900 truncate">{{ agent.name }}</span>
                <span class="text-[10px] font-mono px-1.5 py-0.5 rounded bg-white/[0.05] text-slate-400 light:bg-slate-100 light:text-slate-600">v{{ agent.version }}</span>
                <span
                  v-if="agent.status === 'live'"
                  class="inline-flex items-center gap-1 text-[10px] font-bold uppercase px-2 py-0.5 rounded-full bg-emerald-500/20 text-emerald-400 border border-emerald-500/30 light:bg-emerald-50 light:text-emerald-700 light:border-emerald-200"
                >
                  <span class="h-1.5 w-1.5 rounded-full bg-emerald-500 animate-pulse" />
                  Live
                </span>
                <span
                  v-else-if="agent.status === 'paused'"
                  class="inline-flex items-center gap-1 text-[10px] font-bold uppercase px-2 py-0.5 rounded-full bg-amber-500/15 text-amber-400 border border-amber-500/30 light:bg-amber-50 light:text-amber-700 light:border-amber-200"
                >
                  Paused
                </span>
                <span
                  v-else
                  class="inline-flex items-center gap-1 text-[10px] font-bold uppercase px-2 py-0.5 rounded-full bg-white/10 text-slate-400 light:bg-slate-100 light:text-slate-600"
                >
                  Draft
                </span>
              </div>
              <p class="text-xs text-slate-400 light:text-slate-500 mt-0.5 line-clamp-1">{{ agent.goal || agent.description }}</p>
            </div>
          </div>

          <div class="flex items-center gap-4 shrink-0">
            <div class="flex items-center gap-3 text-xs text-slate-400 light:text-slate-500">
              <span class="flex items-center gap-1" title="Conversations handled">
                <MessageSquare class="h-3.5 w-3.5" />
                {{ agent.chats_handled || 0 }}
              </span>
              <span
                v-if="agent.needs_human_count > 0"
                class="flex items-center gap-1 text-amber-500 font-semibold"
                title="Needs human handover"
              >
                <AlertCircle class="h-3.5 w-3.5" />
                {{ agent.needs_human_count }} need you
              </span>
            </div>

            <div class="flex items-center gap-1.5">
              <Button
                variant="outline"
                size="sm"
                class="h-9 text-xs"
                @click="toggleAgentStatus(agent, $event)"
              >
                <PauseCircle v-if="agent.status === 'live'" class="h-3.5 w-3.5 mr-1 text-amber-500" />
                <CheckCircle2 v-else class="h-3.5 w-3.5 mr-1 text-emerald-600" />
                {{ agent.status === 'live' ? 'Pause' : 'Go Live' }}
              </Button>
              <Button
                variant="ghost"
                size="icon"
                class="h-9 w-9 text-slate-400 hover:text-rose-500"
                @click="deleteAgent(agent, $event)"
              >
                <Trash2 class="h-3.5 w-3.5" />
              </Button>
              <ArrowRight class="h-4 w-4 text-slate-400" />
            </div>
          </div>
        </div>
      </div>

      <!-- Ready-Made Industry Templates -->
      <div class="pt-4 space-y-4">
        <div>
          <h2 class="text-base font-bold text-white light:text-slate-900">Start from a premade template</h2>
          <p class="text-xs text-slate-400 light:text-slate-500">
            Pick an industry template, add your website URL if you have one, and go live in under 60 seconds.
          </p>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          <div
            v-for="tpl in jobTemplates"
            :key="tpl.title"
            class="rounded-2xl border border-white/[0.08] bg-[#0d121d] light:bg-white light:border-slate-200 light:shadow-sm hover:border-emerald-500/50 light:hover:border-emerald-500 p-4 flex flex-col justify-between gap-4 transition-all group"
          >
            <!-- Mini WhatsApp Chat Preview -->
            <div class="space-y-2 rounded-xl bg-black/40 border border-white/[0.05] light:bg-[#F2F6F5] light:border-slate-200/70 p-3 text-[11px]">
              <div class="bg-white/[0.08] text-slate-200 light:bg-white light:text-slate-800 light:shadow-sm px-2.5 py-1.5 rounded-lg rounded-tl-none max-w-[88%]">
                {{ tpl.bubbleUser }}
              </div>
              <div class="bg-emerald-600/25 border border-emerald-500/20 text-emerald-100 light:bg-[#D9FDD3] light:border-emerald-200/70 light:text-slate-900 px-2.5 py-1.5 rounded-lg rounded-tr-none max-w-[92%] ml-auto">
                {{ tpl.bubbleAi }}
              </div>
            </div>

            <div class="flex items-center justify-between gap-2 pt-1">
              <div>
                <div class="text-sm font-bold text-white light:text-slate-900">{{ tpl.title }}</div>
                <div class="text-[11px] text-slate-400 light:text-slate-500">{{ tpl.subtitle }}</div>
              </div>
              <Button
                size="sm"
                variant="outline"
                :disabled="isGenerating"
                class="h-8 text-xs group-hover:border-emerald-500 group-hover:text-emerald-600 dark:group-hover:text-emerald-300 gap-1"
                @click="useTemplate(tpl)"
              >
                Use template
                <ArrowRight class="h-3 w-3" />
              </Button>
            </div>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

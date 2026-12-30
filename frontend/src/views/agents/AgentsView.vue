<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { agentsService, accountsService } from '@/services/api'
import { Button } from '@/components/ui/button'
import { toast } from 'vue-sonner'
import {
  Bot,
  Sparkles,
  Plus,
  ArrowRight,
  Loader2,
  Trash2,
  CheckCircle2,
  PauseCircle,
  MessageSquare,
  AlertCircle,
  Wand2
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
const promptInput = ref('')

const jobTemplates = [
  {
    title: 'Real Estate',
    subtitle: 'Enquiries to site visits',
    bubbleUser: '2BHK Baner mein kitne ka hai?',
    bubbleAi: '2BHK 90L–1.1Cr tak hai. Kya aap is Saturday site visit book karna chahenge?',
    prompt: 'Answer property enquiries, find out flat size (2BHK/3BHK), budget, and when they plan to buy, then book a site visit. Hand over to a human if someone asks for a special discount.'
  },
  {
    title: 'Clinic & Healthcare',
    subtitle: 'Appointments, timings & fees',
    bubbleUser: 'Dr. Mehta kal available hain?',
    bubbleAi: 'Haan, kal 11:30 AM ya 4:00 PM slot available hai. Kaunsa book kar doon?',
    prompt: 'Handle clinic appointment requests, share consultation timings and fees, collect patient name, mobile number, and preferred slot, and hand over urgent medical queries to a receptionist.'
  },
  {
    title: 'Coaching & EdTech',
    subtitle: 'Courses to demo class',
    bubbleUser: 'Class 11 JEE batch fees kya hai?',
    bubbleAi: 'Fees ₹45,000/year hai. Kya aap kal ka free demo class join karna chahenge?',
    prompt: 'Answer course, batch timing, and fee questions for a coaching institute, collect student name, course interest, and phone number, and book a free demo class.'
  },
  {
    title: 'D2C Online Store',
    subtitle: 'Orders, COD & product discovery',
    bubbleUser: 'COD milega? Size M chahiye',
    bubbleAi: 'Haan, COD available hai! Apna naam, mobile aur delivery pincode bhej dijiye.',
    prompt: 'Assist customers with product inquiries for a D2C brand, recommend options, collect customer name, mobile number, email, delivery address, and product interest. Hand over custom bulk orders or refunds to a human.'
  },
  {
    title: 'Logistics & Courier',
    subtitle: 'Pickups, tracking & delays',
    bubbleUser: 'Shipment #4021 abhi tak deliver nahi hua',
    bubbleAi: 'Tracking check kar raha hoon — parcel aapke city hub pahunch gaya hai, aaj shaam tak deliver ho jayega.',
    prompt: 'Handle shipment tracking enquiries, pickup bookings, and delivery delay updates. Collect AWB/order number, customer name, and phone. Escalate damaged or lost parcel complaints to support.'
  },
  {
    title: 'Home Services',
    subtitle: 'Repairs to booked slots',
    bubbleUser: 'AC thanda nahi kar raha',
    bubbleAi: 'Samajh gaya. Aaj 4 PM ya kal 11 AM technician bhej sakte hain. Kaunsa slot theek rahega?',
    prompt: 'Book home appliance repair and maintenance visits. Collect customer name, appliance issue, address, and preferred time slot, and confirm technician visit.'
  }
]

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

async function createFromPrompt(customPrompt?: string) {
  const brief = (customPrompt ?? promptInput.value).trim()
  if (!brief) {
    toast.error('Please describe what your AI agent should do')
    return
  }
  isGenerating.value = true
  try {
    const res = await agentsService.generate({
      prompt: brief,
      whatsapp_account: selectedAccount.value || undefined
    })
    const created = res.data?.data || res.data
    toast.success(`Agent "${created.name}" generated!`)
    router.push(`/agents/${created.id}`)
  } catch (err: any) {
    toast.error(err?.response?.data?.message || 'Failed to generate AI agent')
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
    toast.success('Agent deleted')
  } catch {
    toast.error('Failed to delete agent')
  }
}

onMounted(loadAgents)
</script>

<template>
  <div class="min-h-full bg-[#0a0a0b] text-slate-100 px-4 sm:px-8 py-6 max-w-[1360px] mx-auto space-y-8">
    <!-- Top Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <div class="flex items-center gap-2.5">
          <div class="h-10 w-10 rounded-2xl bg-gradient-to-br from-emerald-500/20 to-teal-500/10 border border-emerald-500/30 flex items-center justify-center text-emerald-400">
            <Bot class="h-5 w-5" />
          </div>
          <div>
            <h1 class="text-2xl font-bold tracking-tight text-white">AI Agents</h1>
            <p class="text-xs text-slate-400">
              {{ agents.length }} total • {{ agents.filter(a => a.status === 'live').length }} live on WhatsApp
            </p>
          </div>
        </div>
      </div>

      <Button
        class="bg-gradient-to-r from-emerald-500 to-teal-400 hover:brightness-110 text-black font-bold text-xs gap-1.5 h-9 px-4 shadow-lg shadow-emerald-500/20 border-0"
        @click="() => { const el = document.getElementById('agent-brief-input'); el?.focus() }"
      >
        <Plus class="h-4 w-4" />
        New AI Agent
      </Button>
    </div>

    <!-- Prompt-to-Agent Creator Card -->
    <div class="rounded-2xl border border-emerald-500/25 bg-gradient-to-b from-[#0f141e] to-[#0b0d14] p-6 shadow-2xl space-y-4">
      <div class="flex items-center justify-between gap-3 flex-wrap">
        <div>
          <h2 class="text-lg font-bold text-white flex items-center gap-2">
            <Wand2 class="h-4 w-4 text-emerald-400" />
            What should your agent do?
          </h2>
          <p class="text-xs text-slate-400 mt-0.5">
            Describe your business in plain English — NexWhat will build the full Playbook, lead-extraction fields, guardrails, and visual flow automatically.
          </p>
        </div>
        <div v-if="accounts.length > 0" class="flex items-center gap-2 text-xs">
          <span class="text-slate-400">WhatsApp Line:</span>
          <select
            v-model="selectedAccount"
            class="bg-black/40 border border-white/10 rounded-lg px-2.5 py-1.5 text-xs text-white focus:outline-none focus:border-emerald-500/50"
          >
            <option v-for="acc in accounts" :key="acc.id" :value="acc.name">{{ acc.name }}</option>
          </select>
        </div>
      </div>

      <div class="relative">
        <textarea
          id="agent-brief-input"
          v-model="promptInput"
          rows="3"
          placeholder="Example: I run a D2C toy brand. Answer product questions, recommend age-appropriate toys, collect customer name, phone, email, and delivery address. Hand over bulk orders or refund requests to a human."
          class="w-full rounded-xl bg-black/50 border border-white/10 px-4 py-3 text-sm text-white placeholder:text-slate-500 focus:outline-none focus:border-emerald-500/60 resize-none"
          @keydown.ctrl.enter="createFromPrompt()"
        />
        <div class="mt-3 flex items-center justify-between gap-3 flex-wrap">
          <span class="text-[11px] text-slate-500">Press Ctrl + Enter or click Build Agent</span>
          <Button
            :disabled="isGenerating || !promptInput.trim()"
            class="bg-emerald-500 hover:bg-emerald-400 text-black font-bold text-xs gap-1.5 px-5 h-9"
            @click="createFromPrompt()"
          >
            <Loader2 v-if="isGenerating" class="h-4 w-4 animate-spin" />
            <Sparkles v-else class="h-4 w-4" />
            {{ isGenerating ? 'Building Playbook...' : 'Build Agent Playbook' }}
          </Button>
        </div>
      </div>
    </div>

    <!-- Active Agents List -->
    <div v-if="agents.length > 0" class="space-y-3">
      <div class="flex items-center justify-between">
        <h3 class="text-xs font-semibold uppercase tracking-wider text-slate-400">Your Agents</h3>
      </div>

      <div class="rounded-2xl border border-white/[0.08] bg-white/[0.02] divide-y divide-white/[0.06] overflow-hidden">
        <div
          v-for="agent in agents"
          :key="agent.id"
          class="p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-4 hover:bg-white/[0.03] transition-colors cursor-pointer"
          @click="router.push(`/agents/${agent.id}`)"
        >
          <div class="flex items-start gap-3.5 min-w-0">
            <div
              :class="[
                'h-10 w-10 rounded-xl flex items-center justify-center shrink-0 border',
                agent.status === 'live'
                  ? 'bg-emerald-500/15 border-emerald-500/30 text-emerald-400'
                  : 'bg-white/[0.04] border-white/10 text-slate-400'
              ]"
            >
              <Bot class="h-5 w-5" />
            </div>
            <div class="min-w-0">
              <div class="flex items-center gap-2 flex-wrap">
                <span class="font-bold text-sm text-white truncate">{{ agent.name }}</span>
                <span class="text-[10px] font-mono px-1.5 py-0.5 rounded bg-white/[0.05] text-slate-400">v{{ agent.version }}</span>
                <span
                  v-if="agent.status === 'live'"
                  class="inline-flex items-center gap-1 text-[10px] font-bold uppercase px-2 py-0.5 rounded-full bg-emerald-500/20 text-emerald-400 border border-emerald-500/30"
                >
                  <span class="h-1.5 w-1.5 rounded-full bg-emerald-400 animate-pulse" />
                  Live
                </span>
                <span
                  v-else-if="agent.status === 'paused'"
                  class="inline-flex items-center gap-1 text-[10px] font-bold uppercase px-2 py-0.5 rounded-full bg-amber-500/15 text-amber-400 border border-amber-500/30"
                >
                  Paused
                </span>
                <span
                  v-else
                  class="inline-flex items-center gap-1 text-[10px] font-bold uppercase px-2 py-0.5 rounded-full bg-white/10 text-slate-400"
                >
                  Draft
                </span>
              </div>
              <p class="text-xs text-slate-400 mt-0.5 line-clamp-1">{{ agent.goal || agent.description }}</p>
            </div>
          </div>

          <div class="flex items-center gap-4 shrink-0">
            <div class="flex items-center gap-3 text-xs text-slate-400">
              <span class="flex items-center gap-1" title="Conversations handled">
                <MessageSquare class="h-3.5 w-3.5 text-slate-500" />
                {{ agent.chats_handled || 0 }}
              </span>
              <span
                v-if="agent.needs_human_count > 0"
                class="flex items-center gap-1 text-amber-400 font-semibold"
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
                class="h-8 text-xs border-white/10 hover:bg-white/10"
                @click="toggleAgentStatus(agent, $event)"
              >
                <PauseCircle v-if="agent.status === 'live'" class="h-3.5 w-3.5 mr-1 text-amber-400" />
                <CheckCircle2 v-else class="h-3.5 w-3.5 mr-1 text-emerald-400" />
                {{ agent.status === 'live' ? 'Pause' : 'Go Live' }}
              </Button>
              <Button
                variant="ghost"
                size="icon"
                class="h-8 w-8 text-slate-500 hover:text-rose-400"
                @click="deleteAgent(agent, $event)"
              >
                <Trash2 class="h-3.5 w-3.5" />
              </Button>
              <ArrowRight class="h-4 w-4 text-slate-500" />
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Start from a Job Templates -->
    <div class="space-y-4">
      <div>
        <h3 class="text-sm font-bold text-white">Start from a job</h3>
        <p class="text-xs text-slate-400">Pick one, customize in plain English, and go live in under 60 seconds.</p>
      </div>

      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
        <div
          v-for="tpl in jobTemplates"
          :key="tpl.title"
          class="rounded-2xl border border-white/[0.08] bg-white/[0.02] hover:border-emerald-500/40 p-4 flex flex-col justify-between gap-4 transition-all group"
        >
          <!-- Mini WhatsApp Preview Bubbles -->
          <div class="space-y-2 rounded-xl bg-black/40 border border-white/[0.05] p-3 text-[11px]">
            <div class="bg-white/[0.08] text-slate-200 px-2.5 py-1.5 rounded-lg rounded-tl-none max-w-[88%]">
              {{ tpl.bubbleUser }}
            </div>
            <div class="bg-emerald-600/25 border border-emerald-500/20 text-emerald-100 px-2.5 py-1.5 rounded-lg rounded-tr-none max-w-[92%] ml-auto">
              {{ tpl.bubbleAi }}
            </div>
          </div>

          <div class="flex items-center justify-between gap-2 pt-1">
            <div>
              <div class="text-sm font-bold text-white">{{ tpl.title }}</div>
              <div class="text-[11px] text-slate-400">{{ tpl.subtitle }}</div>
            </div>
            <Button
              size="sm"
              variant="outline"
              :disabled="isGenerating"
              class="h-8 text-xs border-white/10 group-hover:border-emerald-500/50 group-hover:text-emerald-300 gap-1"
              @click="createFromPrompt(tpl.prompt)"
            >
              Use this
              <ArrowRight class="h-3 w-3" />
            </Button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

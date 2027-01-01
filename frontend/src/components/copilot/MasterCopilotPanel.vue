<script setup lang="ts">
import { ref, computed, nextTick, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { copilotService, flowsService } from '@/services/api'
import { Button } from '@/components/ui/button'
import { toast } from 'vue-sonner'
import {
  Sparkles,
  X,
  Send,
  Trash2,
  CheckCircle2,
  Copy,
  ArrowRight,
  Wand2,
  Loader2
} from 'lucide-vue-next'

interface CopilotAction {
  type: 'create_whatsapp_form' | 'apply_form_screens' | 'insert_chat_reply' | 'create_template' | 'navigate' | string
  label: string
  payload: Record<string, any>
  executed?: boolean
}

interface CopilotMsg {
  id: string
  role: 'user' | 'assistant'
  text: string
  actions?: CopilotAction[]
  time: string
}

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const isOpen = ref(false)
const inputText = ref('')
const sending = ref(false)
const executingActionKey = ref<string | null>(null)
const scrollContainer = ref<HTMLElement | null>(null)

function getStorageKey() {
  const orgId = authStore.currentOrganization?.id || authStore.user?.organization_id || 'default'
  return `nexwhat_master_copilot_${orgId}_v1`
}

function loadHistory(): CopilotMsg[] {
  try {
    const raw = localStorage.getItem(getStorageKey())
    if (raw) {
      const parsed = JSON.parse(raw)
      if (Array.isArray(parsed)) return parsed.slice(-50)
    }
  } catch {
    // ignore storage errors
  }
  return []
}

const messages = ref<CopilotMsg[]>(loadHistory())

// Reload org-scoped Co-Pilot history whenever the user switches organizations
watch(
  () => authStore.currentOrganization?.id,
  () => {
    messages.value = loadHistory()
  }
)

watch(
  messages,
  (val) => {
    try {
      localStorage.setItem(getStorageKey(), JSON.stringify(val.slice(-50)))
    } catch {
      // ignore
    }
  },
  { deep: true }
)

// Hide floating trigger on pages that already have their own dedicated full-height Co-Pilot panel
const hasDedicatedCopilot = computed(() =>
  route.path.startsWith('/chatbot/flows/') || route.path.startsWith('/agents/')
)

const pageContextLabel = computed(() => {
  const p = route.path
  if (p.startsWith('/flows')) return 'WhatsApp Forms Mode'
  if (p.startsWith('/chat')) return 'Inbox Reply Mode'
  if (p.startsWith('/templates') || p.startsWith('/campaigns')) return 'Templates & Campaigns Mode'
  if (p.startsWith('/leads')) return 'Leads Intelligence Mode'
  if (p.startsWith('/ecommerce')) return 'E-Commerce Mode'
  if (p.startsWith('/integrations')) return 'Integrations Mode'
  return 'Master Cross-Platform Mode'
})

const quickPrompts = computed(() => {
  const p = route.path
  if (p.startsWith('/flows')) {
    return [
      'Create a 2-screen Lead Capture WhatsApp Form for our business',
      'Create an Appointment Booking WhatsApp Form with DatePicker & Service dropdown'
    ]
  }
  if (p.startsWith('/chat')) {
    return [
      'Draft a polite reply to this customer using our Knowledge Base',
      'Suggest our relevant products & pricing for this customer'
    ]
  }
  if (p.startsWith('/templates') || p.startsWith('/campaigns')) {
    return [
      'Write a Meta-compliant promotional WhatsApp Template for our services',
      'Draft a follow-up Utility template for warm leads'
    ]
  }
  if (p.startsWith('/leads')) {
    return [
      'Summarize my recent leads and suggest the best follow-up message',
      'Draft a WhatsApp callback confirmation message'
    ]
  }
  return [
    'Create a Lead Capture WhatsApp Form tailored to our business',
    'Write a WhatsApp broadcast template for our top offerings',
    'Summarize my recent hot leads'
  ]
})

function formatRichMessage(text: string): string {
  const escaped = text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
  return escaped
    .replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>')
    .replace(/\*([^*\n]+?)\*/g, '<strong>$1</strong>')
    .replace(/`([^`]+?)`/g, '<code class="px-1 py-0.5 rounded bg-black/10 text-[11px] font-mono">$1</code>')
    .replace(/\n/g, '<br />')
}

async function scrollToBottom() {
  await nextTick()
  if (scrollContainer.value) {
    scrollContainer.value.scrollTop = scrollContainer.value.scrollHeight
  }
}

async function sendMessage(overridePrompt?: string) {
  const prompt = (overridePrompt ?? inputText.value).trim()
  if (!prompt || sending.value) return

  inputText.value = ''
  const nowStr = new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
  messages.value.push({
    id: `u-${Date.now()}`,
    role: 'user',
    text: prompt,
    time: nowStr
  })
  await scrollToBottom()

  sending.value = true
  try {
    // Send full recent multi-turn history (up to 20 turns) including executed action outcomes
    const history = messages.value.slice(-21, -1).map(m => {
      let text = m.text
      if (m.actions && m.actions.length > 0) {
        const done = m.actions.filter(a => a.executed).map(a => a.label)
        if (done.length > 0) text += `\n[Executed actions: ${done.join(', ')}]`
      }
      return { role: m.role, text }
    })
    const contactId = typeof route.params.contactId === 'string' ? route.params.contactId : ''

    const res = await copilotService.assist({
      prompt,
      current_route: route.path,
      contact_id: contactId,
      history
    })
    const payload = (res.data as any)?.data || res.data
    messages.value.push({
      id: `a-${Date.now()}`,
      role: 'assistant',
      text: payload?.reply || 'Done!',
      actions: Array.isArray(payload?.actions) ? payload.actions : [],
      time: new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
    })
    await scrollToBottom()
  } catch (err: any) {
    toast.error(err?.response?.data?.message || 'Master Co-Pilot could not respond right now')
  } finally {
    sending.value = false
  }
}

async function executeAction(msgId: string, idx: number, action: CopilotAction) {
  const key = `${msgId}-${idx}`
  executingActionKey.value = key
  try {
    if (action.type === 'apply_form_screens') {
      window.dispatchEvent(new CustomEvent('nexwhat:apply-form-screens', { detail: action.payload }))
      action.executed = true
      toast.success('Form screens applied to your WhatsApp Form editor!')
      return
    }

    if (action.type === 'create_whatsapp_form') {
      const p = action.payload || {}
      const flowJson = {
        version: '5.0',
        screens: Array.isArray(p.screens) ? p.screens : []
      }
      await flowsService.create({
        name: p.name || 'AI Lead Form',
        whatsapp_account: p.whatsapp_account || '',
        categories: [p.category || 'LEAD_GENERATION'],
        flow_json: JSON.stringify(flowJson)
      })
      action.executed = true
      toast.success(`WhatsApp Form "${p.name || 'AI Lead Form'}" created!`)
      if (!route.path.startsWith('/flows')) {
        router.push('/flows')
      } else {
        window.dispatchEvent(new CustomEvent('nexwhat:refresh-flows'))
      }
      return
    }

    if (action.type === 'insert_chat_reply') {
      const replyText = String(action.payload?.text || '')
      if (replyText) {
        window.dispatchEvent(new CustomEvent('nexwhat:insert-chat-reply', { detail: { text: replyText } }))
        navigator.clipboard.writeText(replyText).catch(() => {})
        action.executed = true
        toast.success('Reply inserted & copied to clipboard!')
      }
      return
    }

    if (action.type === 'create_template') {
      const p = action.payload || {}
      const text = [p.header_text, p.body_text, p.footer_text].filter(Boolean).join('\n\n')
      if (text) {
        navigator.clipboard.writeText(text).catch(() => {})
      }
      action.executed = true
      toast.success(`Template "${p.name || 'Draft'}" copied — ready to paste in Templates!`)
      if (!route.path.startsWith('/templates')) {
        router.push('/templates')
      }
      return
    }

    if (action.type === 'navigate' && action.payload?.path) {
      action.executed = true
      router.push(String(action.payload.path))
    }
  } catch (err: any) {
    toast.error(err?.response?.data?.message || 'Could not execute action')
  } finally {
    executingActionKey.value = null
  }
}

function clearHistory() {
  messages.value = []
  localStorage.removeItem(getStorageKey())
}

function handleKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter' && !e.shiftKey) {
    e.preventDefault()
    sendMessage()
  }
}
</script>

<template>
  <!-- Floating Right-Edge Co-Pilot Trigger Pill (always accessible on every page) -->
  <button
    v-if="!isOpen && !hasDedicatedCopilot"
    type="button"
    @click="isOpen = true"
    class="fixed right-0 top-1/2 -translate-y-1/2 z-40 flex items-center gap-1.5 pl-3 pr-2.5 py-2.5 rounded-l-2xl bg-[#0A4740] hover:bg-[#083832] text-white shadow-xl border border-r-0 border-emerald-400/30 transition-all hover:pl-4"
    title="Open Master AI Co-Pilot"
  >
    <Sparkles class="h-4 w-4 text-emerald-300 shrink-0" />
    <span class="text-xs font-bold tracking-tight">Co-Pilot</span>
  </button>

  <!-- Inbuilt Right-Side Docked Co-Pilot Panel (pushes content smoothly, never closes on outside click) -->
  <aside
    v-if="isOpen && !hasDedicatedCopilot"
    class="w-[380px] max-w-[92vw] h-full shrink-0 border-l border-white/10 light:border-slate-200 bg-[#0b1019] light:bg-white flex flex-col overflow-hidden shadow-2xl z-30"
  >
    <!-- Header -->
    <div class="px-4 py-3.5 bg-[#0A4740] text-white flex items-center justify-between gap-2 shrink-0">
      <div class="flex items-center gap-2.5 min-w-0">
        <div class="h-8 w-8 rounded-xl bg-white/15 flex items-center justify-center shrink-0">
          <Sparkles class="h-4 w-4 text-emerald-200" />
        </div>
        <div class="min-w-0">
          <div class="text-sm font-bold text-white leading-tight truncate">NexWhat Co-Pilot</div>
          <div class="text-[10.5px] text-emerald-200 truncate">{{ pageContextLabel }}</div>
        </div>
      </div>
      <div class="flex items-center gap-1 shrink-0">
        <button
          v-if="messages.length > 0"
          type="button"
          @click="clearHistory"
          class="h-7 w-7 rounded-lg bg-white/10 hover:bg-white/20 text-white flex items-center justify-center"
          title="Clear chat"
        >
          <Trash2 class="h-3.5 w-3.5" />
        </button>
        <button
          type="button"
          @click="isOpen = false"
          class="h-7 w-7 rounded-lg bg-white/10 hover:bg-white/20 text-white flex items-center justify-center"
          title="Close Co-Pilot"
        >
          <X class="h-4 w-4" />
        </button>
      </div>
    </div>

    <!-- Messages Area -->
    <div ref="scrollContainer" class="flex-1 overflow-y-auto p-4 space-y-3.5">
      <!-- Welcome / Context Quick Prompts -->
      <div v-if="messages.length === 0" class="space-y-3 pt-2">
        <div class="rounded-2xl border border-emerald-500/20 light:border-emerald-200 bg-emerald-500/5 light:bg-emerald-50/70 p-3.5 text-xs text-slate-200 light:text-slate-700 leading-relaxed">
          Hi! I'm your inbuilt <strong>Master AI Co-Pilot</strong>. I know your Knowledge Base, E-Commerce Products, WhatsApp Forms, AI Agents, and Leads — ask me to build, draft, or connect anything from right here.
        </div>

        <div class="space-y-1.5">
          <div class="text-[10.5px] font-bold uppercase tracking-wider text-slate-400 light:text-slate-500 px-1">
            Quick Actions for this Page
          </div>
          <button
            v-for="qp in quickPrompts"
            :key="qp"
            type="button"
            @click="sendMessage(qp)"
            class="w-full text-left px-3 py-2.5 rounded-xl border border-white/10 light:border-slate-200 bg-white/[0.02] light:bg-slate-50 hover:border-emerald-500/50 text-xs text-slate-200 light:text-slate-700 transition flex items-center justify-between gap-2"
          >
            <span class="line-clamp-2">{{ qp }}</span>
            <ArrowRight class="h-3.5 w-3.5 text-emerald-600 shrink-0" />
          </button>
        </div>
      </div>

      <!-- Conversation Turns -->
      <div
        v-for="msg in messages"
        :key="msg.id"
        :class="['flex flex-col gap-1.5', msg.role === 'user' ? 'items-end' : 'items-start']"
      >
        <div
          :class="[
            'max-w-[92%] rounded-2xl px-3.5 py-2.5 text-xs leading-relaxed',
            msg.role === 'user'
              ? 'bg-[#0A4740] text-white rounded-br-sm'
              : 'bg-white/[0.05] light:bg-slate-100 text-slate-100 light:text-slate-800 border border-white/[0.06] light:border-slate-200 rounded-bl-sm'
          ]"
        >
          <div v-html="formatRichMessage(msg.text)" />

          <!-- 1-Click Action Cards -->
          <div v-if="msg.actions && msg.actions.length > 0" class="mt-3 pt-2.5 border-t border-black/10 space-y-1.5">
            <Button
              v-for="(act, idx) in msg.actions"
              :key="idx"
              size="sm"
              :disabled="executingActionKey === `${msg.id}-${idx}`"
              :class="[
                'w-full h-8 text-[11.5px] font-semibold justify-between gap-2',
                act.executed
                  ? 'bg-emerald-600/15 text-emerald-700 border border-emerald-500/30 hover:bg-emerald-600/20'
                  : 'bg-[#0A4740] hover:bg-[#083832] text-white'
              ]"
              @click="executeAction(msg.id, idx, act)"
            >
              <span class="inline-flex items-center gap-1.5 truncate">
                <Loader2 v-if="executingActionKey === `${msg.id}-${idx}`" class="h-3.5 w-3.5 animate-spin shrink-0" />
                <CheckCircle2 v-else-if="act.executed" class="h-3.5 w-3.5 shrink-0" />
                <Copy v-else-if="act.type === 'insert_chat_reply' || act.type === 'create_template'" class="h-3.5 w-3.5 shrink-0" />
                <Wand2 v-else class="h-3.5 w-3.5 shrink-0" />
                <span class="truncate">{{ act.executed ? 'Done — ' + act.label : act.label }}</span>
              </span>
              <ArrowRight v-if="!act.executed" class="h-3.5 w-3.5 shrink-0" />
            </Button>
          </div>
        </div>
        <span class="text-[10px] text-slate-400 px-1">{{ msg.time }}</span>
      </div>

      <div v-if="sending" class="flex items-center gap-2 text-xs text-emerald-600 px-1">
        <Loader2 class="h-3.5 w-3.5 animate-spin" />
        Thinking with your workspace context...
      </div>
    </div>

    <!-- Input Composer -->
    <div class="p-3 border-t border-white/10 light:border-slate-200 bg-white/[0.02] light:bg-slate-50 shrink-0">
      <div class="flex items-end gap-2">
        <textarea
          v-model="inputText"
          rows="2"
          placeholder="Ask Co-Pilot to build a form, draft a reply, write a template..."
          class="flex-1 resize-none rounded-xl border border-white/10 light:border-slate-300 bg-black/30 light:bg-white px-3 py-2 text-xs text-white light:text-slate-900 focus:outline-none focus:ring-2 focus:ring-emerald-500/30"
          @keydown="handleKeydown"
        />
        <Button
          size="sm"
          class="h-10 w-10 p-0 bg-[#0A4740] hover:bg-[#083832] text-white shrink-0 rounded-xl"
          :disabled="sending || !inputText.trim()"
          @click="sendMessage()"
        >
          <Send class="h-4 w-4" />
        </Button>
      </div>
    </div>
  </aside>
</template>

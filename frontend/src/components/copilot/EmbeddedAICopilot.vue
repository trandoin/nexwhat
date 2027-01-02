<script setup lang="ts">
import { ref, nextTick, watch } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { copilotService } from '@/services/api'
import { Button } from '@/components/ui/button'
import { toast } from 'vue-sonner'
import {
  Sparkles,
  Send,
  Trash2,
  CheckCircle2,
  ArrowRight,
  Wand2,
  Loader2,
  ChevronRight,
  ChevronLeft
} from 'lucide-vue-next'

export interface EmbeddedCopilotAction {
  type: string
  label: string
  payload: Record<string, any>
  executed?: boolean
}

interface CopilotMsg {
  id: string
  role: 'user' | 'assistant'
  text: string
  actions?: EmbeddedCopilotAction[]
  time: string
}

const props = withDefaults(
  defineProps<{
    routeContext: string
    title: string
    subtitle: string
    storageKey: string
    quickPrompts: string[]
    placeholder?: string
    defaultCollapsed?: boolean
  }>(),
  {
    placeholder: 'Describe what you want AI Co-Pilot to build or update...',
    defaultCollapsed: false
  }
)

const emit = defineEmits<{
  (e: 'apply-action', action: EmbeddedCopilotAction): void
}>()

const authStore = useAuthStore()
const collapsed = ref(props.defaultCollapsed)
const inputText = ref('')
const sending = ref(false)
const scrollContainer = ref<HTMLElement | null>(null)

function getFullStorageKey() {
  const orgId = authStore.currentOrganization?.id || authStore.user?.organization_id || 'default'
  return `nexwhat_copilot_${props.storageKey}_${orgId}_v1`
}

function loadHistory(): CopilotMsg[] {
  try {
    const raw = localStorage.getItem(getFullStorageKey())
    if (raw) {
      const parsed = JSON.parse(raw)
      if (Array.isArray(parsed)) return parsed.slice(-40)
    }
  } catch {
    // ignore
  }
  return []
}

const messages = ref<CopilotMsg[]>(loadHistory())

watch(
  () => [props.storageKey, authStore.currentOrganization?.id],
  () => {
    messages.value = loadHistory()
  }
)

watch(
  messages,
  (val) => {
    try {
      localStorage.setItem(getFullStorageKey(), JSON.stringify(val.slice(-40)))
    } catch {
      // ignore
    }
  },
  { deep: true }
)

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
  messages.value.push({
    id: `u-${Date.now()}`,
    role: 'user',
    text: prompt,
    time: new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
  })
  await scrollToBottom()

  sending.value = true
  try {
    const history = messages.value.slice(-21, -1).map(m => {
      let text = m.text
      if (m.actions && m.actions.length > 0) {
        const done = m.actions.filter(a => a.executed).map(a => a.label)
        if (done.length > 0) text += `\n[Applied: ${done.join(', ')}]`
      }
      return { role: m.role, text }
    })

    const res = await copilotService.assist({
      prompt,
      current_route: props.routeContext,
      history
    })
    const payload = (res.data as any)?.data || res.data
    messages.value.push({
      id: `a-${Date.now()}`,
      role: 'assistant',
      text: payload?.reply || 'Ready!',
      actions: Array.isArray(payload?.actions) ? payload.actions : [],
      time: new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
    })
    await scrollToBottom()
  } catch (err: any) {
    toast.error(err?.response?.data?.message || 'AI Co-Pilot could not respond right now')
  } finally {
    sending.value = false
  }
}

function handleActionClick(act: EmbeddedCopilotAction) {
  act.executed = true
  emit('apply-action', act)
}

function clearHistory() {
  messages.value = []
  localStorage.removeItem(getFullStorageKey())
}

function handleKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter' && !e.shiftKey) {
    e.preventDefault()
    sendMessage()
  }
}
</script>

<template>
  <!-- Collapsed thin rail -->
  <div
    v-if="collapsed"
    class="w-11 h-full shrink-0 border-l border-white/10 light:border-slate-200 bg-[#0b1019] light:bg-white flex flex-col items-center py-3 gap-3"
  >
    <button
      type="button"
      @click="collapsed = false"
      class="h-8 w-8 rounded-xl bg-[#0A4740] text-emerald-200 hover:bg-[#083832] flex items-center justify-center shadow-sm"
      :title="'Expand ' + title"
    >
      <ChevronLeft class="h-4 w-4" />
    </button>
    <Sparkles class="h-4 w-4 text-emerald-600" />
  </div>

  <!-- Full-Height Native Right-Side Co-Pilot Panel -->
  <aside
    v-else
    class="w-[360px] xl:w-[380px] h-full shrink-0 border-l border-white/10 light:border-slate-200 bg-[#0b1019] light:bg-white flex flex-col overflow-hidden"
  >
    <!-- Header -->
    <div class="px-4 py-3 bg-[#0A4740] text-white flex items-center justify-between gap-2 shrink-0">
      <div class="flex items-center gap-2.5 min-w-0">
        <div class="h-8 w-8 rounded-xl bg-white/15 flex items-center justify-center shrink-0">
          <Sparkles class="h-4 w-4 text-emerald-200" />
        </div>
        <div class="min-w-0">
          <div class="text-xs font-bold text-white leading-tight truncate">{{ title }}</div>
          <div class="text-[10.5px] text-emerald-200 truncate">{{ subtitle }}</div>
        </div>
      </div>
      <div class="flex items-center gap-1 shrink-0">
        <button
          v-if="messages.length > 0"
          type="button"
          @click="clearHistory"
          class="h-7 w-7 rounded-lg bg-white/10 hover:bg-white/20 text-white flex items-center justify-center"
          title="Clear history"
        >
          <Trash2 class="h-3.5 w-3.5" />
        </button>
        <button
          type="button"
          @click="collapsed = true"
          class="h-7 w-7 rounded-lg bg-white/10 hover:bg-white/20 text-white flex items-center justify-center"
          title="Collapse Co-Pilot"
        >
          <ChevronRight class="h-4 w-4" />
        </button>
      </div>
    </div>

    <!-- Messages -->
    <div ref="scrollContainer" class="flex-1 overflow-y-auto p-3.5 space-y-3">
      <div v-if="messages.length === 0" class="space-y-2.5 pt-1">
        <div class="rounded-xl border border-emerald-500/20 light:border-emerald-200 bg-emerald-500/5 light:bg-emerald-50/70 p-3 text-xs text-slate-200 light:text-slate-700 leading-relaxed">
          Describe what you want in plain language — I'll use your Business Knowledge Base &amp; Products to generate it and apply it directly here.
        </div>

        <button
          v-for="qp in quickPrompts"
          :key="qp"
          type="button"
          @click="sendMessage(qp)"
          class="w-full text-left px-3 py-2 rounded-xl border border-white/10 light:border-slate-200 bg-white/[0.02] light:bg-slate-50 hover:border-emerald-500/50 text-xs text-slate-200 light:text-slate-700 transition flex items-center justify-between gap-2"
        >
          <span class="line-clamp-2">{{ qp }}</span>
          <ArrowRight class="h-3.5 w-3.5 text-emerald-600 shrink-0" />
        </button>
      </div>

      <div
        v-for="msg in messages"
        :key="msg.id"
        :class="['flex flex-col gap-1', msg.role === 'user' ? 'items-end' : 'items-start']"
      >
        <div
          :class="[
            'max-w-[94%] rounded-2xl px-3.5 py-2.5 text-xs leading-relaxed',
            msg.role === 'user'
              ? 'bg-[#0A4740] text-white rounded-br-sm'
              : 'bg-white/[0.05] light:bg-slate-100 text-slate-100 light:text-slate-800 border border-white/[0.06] light:border-slate-200 rounded-bl-sm'
          ]"
        >
          <div v-html="formatRichMessage(msg.text)" />

          <div v-if="msg.actions && msg.actions.length > 0" class="mt-2.5 pt-2 border-t border-black/10 space-y-1.5">
            <Button
              v-for="(act, idx) in msg.actions"
              :key="idx"
              size="sm"
              :class="[
                'w-full h-8 text-[11.5px] font-semibold justify-between gap-2',
                act.executed
                  ? 'bg-emerald-600/15 text-emerald-700 border border-emerald-500/30 hover:bg-emerald-600/20'
                  : 'bg-[#0A4740] hover:bg-[#083832] text-white'
              ]"
              @click="handleActionClick(act)"
            >
              <span class="inline-flex items-center gap-1.5 truncate">
                <CheckCircle2 v-if="act.executed" class="h-3.5 w-3.5 shrink-0" />
                <Wand2 v-else class="h-3.5 w-3.5 shrink-0" />
                <span class="truncate">{{ act.executed ? 'Applied — ' + act.label : act.label }}</span>
              </span>
              <ArrowRight v-if="!act.executed" class="h-3.5 w-3.5 shrink-0" />
            </Button>
          </div>
        </div>
        <span class="text-[10px] text-slate-400 px-1">{{ msg.time }}</span>
      </div>

      <div v-if="sending" class="flex items-center gap-2 text-xs text-emerald-600 px-1">
        <Loader2 class="h-3.5 w-3.5 animate-spin" />
        Generating with your business context...
      </div>
    </div>

    <!-- Composer -->
    <div class="p-3 border-t border-white/10 light:border-slate-200 bg-white/[0.02] light:bg-slate-50 shrink-0">
      <div class="flex items-end gap-2">
        <textarea
          v-model="inputText"
          rows="2"
          :placeholder="placeholder"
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

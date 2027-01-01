<script setup lang="ts">
import { ref, computed, onMounted, markRaw, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { useVueFlow, MarkerType, type NodeMouseEvent, type Edge, type EdgeMouseEvent, type Connection } from '@vue-flow/core'
import { toast } from 'vue-sonner'

import FlowCanvas from '@/components/shared/FlowCanvas.vue'
import { chatbotService } from '@/services/api'
import type { ChatFlowGraph, ChatNode, ChatEdge, ChatNodeType } from '@/services/api'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Card, CardHeader, CardTitle } from '@/components/ui/card'
import { Separator } from '@/components/ui/separator'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import {
  ArrowLeft,
  Save,
  MessageSquare,
  MousePointerClick,
  Globe,
  MessageCircle,
  Users,
  GitBranch,
  Clock,
  ExternalLink,
  StopCircle,
  ChevronDown,
  ChevronRight,
  Plus,
  Trash2,
  Play,
  Sparkles,
  Loader2,
  Wand2,
  Send,
  Bot,
  SlidersHorizontal,
  CheckCircle2,
  ImagePlus,
  X,
  RotateCcw,
} from 'lucide-vue-next'

import AuditLogPanel from '@/components/shared/AuditLogPanel.vue'
import MetadataPanel from '@/components/shared/MetadataPanel.vue'
import UnsavedChangesDialog from '@/components/shared/UnsavedChangesDialog.vue'
import ConfirmDialog from '@/components/shared/ConfirmDialog.vue'
import ErrorState from '@/components/shared/ErrorState.vue'
import ChatNodeProperties from '@/components/chatbot/ChatNodeProperties.vue'
import PanelConfigEditor from '@/components/chatbot/PanelConfigEditor.vue'
import type { PanelConfig, AvailableVariable } from '@/components/chatbot/PanelConfigEditor.vue'

import ChatbotTextNode from '@/components/chatbot/nodes/ChatbotTextNode.vue'
import ChatbotButtonsNode from '@/components/chatbot/nodes/ChatbotButtonsNode.vue'
import ChatbotApiNode from '@/components/chatbot/nodes/ChatbotApiNode.vue'
import ChatbotWhatsAppFlowNode from '@/components/chatbot/nodes/ChatbotWhatsAppFlowNode.vue'
import ChatbotTransferNode from '@/components/chatbot/nodes/ChatbotTransferNode.vue'
import ChatbotConditionNode from '@/components/chatbot/nodes/ChatbotConditionNode.vue'
import ChatbotTimingNode from '@/components/chatbot/nodes/ChatbotTimingNode.vue'
import ChatbotGotoFlowNode from '@/components/chatbot/nodes/ChatbotGotoFlowNode.vue'
import ChatbotEndNode from '@/components/chatbot/nodes/ChatbotEndNode.vue'
import ChatbotStartNode from '@/components/chatbot/nodes/ChatbotStartNode.vue'

import InteractivePreview from '@/components/chatbot/flow-preview/InteractivePreview.vue'
import { Dialog, DialogContent, DialogTitle } from '@/components/ui/dialog'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

const flowId = computed(() => (route.params.id as string) || '')
const isNewFlow = computed(() => !flowId.value || route.path.endsWith('/new'))

// Top-level flow metadata
const name = ref('')
const description = ref('')
const enabled = ref(true)
const triggerKeywords = ref('')
const initialMessage = ref('Hi! Let me help you with that.')
const completionMessage = ref('Thank you! We have all the information we need.')
const onCompleteAction = ref<'none' | 'webhook'>('none')
const completionConfig = ref<{
  url: string
  method: string
  headers: Record<string, string>
  body: string
}>({ url: '', method: 'POST', headers: {}, body: '' })
const panelConfig = ref<PanelConfig>({ sections: [] })

const isLoading = ref(true)
const loadError = ref(false)
const isSaving = ref(false)
const hasUnsavedChanges = ref(false)
const showDeleteNodeConfirm = ref(false)
const cancelDialogOpen = ref(false)
const showPreview = ref(false)
const auditRefreshKey = ref(0)
const completionConfigOpen = ref(false)
const panelConfigOpen = ref(false)
const activityOpen = ref(false)

const createdAt = ref('')
const updatedAt = ref('')
const createdByName = ref('')
const updatedByName = ref('')

// All flows for goto_flow target picker
const availableFlows = ref<{ id: string; name: string }[]>([])

// Vue Flow custom node types (cast to `any` to bypass strict NodeComponent check)
const START_NODE_ID = '__start__'

const nodeTypes: any = {
  start: markRaw(ChatbotStartNode),
  message: markRaw(ChatbotTextNode),
  prompt: markRaw(ChatbotTextNode),
  buttons: markRaw(ChatbotButtonsNode),
  api_call: markRaw(ChatbotApiNode),
  whatsapp_flow: markRaw(ChatbotWhatsAppFlowNode),
  transfer: markRaw(ChatbotTransferNode),
  condition: markRaw(ChatbotConditionNode),
  timing: markRaw(ChatbotTimingNode),
  goto_flow: markRaw(ChatbotGotoFlowNode),
  end: markRaw(ChatbotEndNode),
  webhook: markRaw(ChatbotApiNode),
}

// Palette: 'prompt' and 'webhook' are internal-only — a Text node
// becomes a prompt when the author sets an expected response.
const palette: { type: ChatNodeType; label: string; icon: any; color: string }[] = [
  { type: 'message', label: 'Text', icon: MessageSquare, color: 'bg-blue-600' },
  { type: 'buttons', label: 'Buttons', icon: MousePointerClick, color: 'bg-purple-600' },
  { type: 'api_call', label: 'API', icon: Globe, color: 'bg-orange-600' },
  { type: 'whatsapp_flow', label: 'WA Flow', icon: MessageCircle, color: 'bg-green-600' },
  { type: 'transfer', label: 'Transfer', icon: Users, color: 'bg-amber-600' },
  { type: 'condition', label: 'Condition', icon: GitBranch, color: 'bg-indigo-600' },
  { type: 'timing', label: 'Timing', icon: Clock, color: 'bg-cyan-600' },
  { type: 'goto_flow', label: 'Go to Flow', icon: ExternalLink, color: 'bg-teal-600' },
  { type: 'end', label: 'End', icon: StopCircle, color: 'bg-slate-600' },
]

const {
  nodes,
  edges,
  addNodes,
  addEdges,
  setNodes,
  setEdges,
  removeNodes,
  removeEdges,
  onConnect,
  project,
  fitView,
} = useVueFlow({
  defaultEdgeOptions: {
    type: 'default',
    animated: true,
    markerEnd: MarkerType.ArrowClosed,
  },
})

const entryNodeId = ref<string>('')
const selectedNodeId = ref<string | null>(null)

const selectedNode = computed(() => {
  if (!selectedNodeId.value) return null
  return nodes.value.find((n) => n.id === selectedNodeId.value) || null
})

// Properties panel reads a ChatNode-shaped object derived from the Vue Flow node.
const selectedChatNode = computed<ChatNode | null>(() => {
  const node = selectedNode.value
  if (!node) return null
  return {
    id: node.id,
    type: node.type as ChatNodeType,
    label: node.data?.label || '',
    position: node.position,
    config: node.data?.config || {},
  }
})

function onNodeClick(event: NodeMouseEvent) {
  selectedNodeId.value = event.node.id
}

function onPaneClick() {
  selectedNodeId.value = null
}

let nodeCounter = 0

function defaultConfigFor(type: ChatNodeType): Record<string, any> {
  switch (type) {
    case 'message':
      return { message: '' }
    case 'prompt':
      return { body: '', store_as: '', validation_regex: '', validation_error: 'Invalid input. Please try again.', max_retries: 3 }
    case 'buttons':
      return { body: '', buttons: [] }
    case 'api_call':
      return { url: '', method: 'GET', headers: {}, body: '', response_mapping: {}, message_template: '' }
    case 'whatsapp_flow':
      return { flow_id: '', header: '', body: '', cta: 'Open' }
    case 'transfer':
      return { body: '', team_id: '_general', notes: '' }
    case 'condition':
      return { expression: '' }
    case 'timing':
      return {
        schedule: [
          { day: 'monday', enabled: true, start_time: '09:00', end_time: '18:00' },
          { day: 'tuesday', enabled: true, start_time: '09:00', end_time: '18:00' },
          { day: 'wednesday', enabled: true, start_time: '09:00', end_time: '18:00' },
          { day: 'thursday', enabled: true, start_time: '09:00', end_time: '18:00' },
          { day: 'friday', enabled: true, start_time: '09:00', end_time: '18:00' },
          { day: 'saturday', enabled: false, start_time: '09:00', end_time: '18:00' },
          { day: 'sunday', enabled: false, start_time: '09:00', end_time: '18:00' },
        ],
      }
    case 'goto_flow':
      return { flow_id: '' }
    case 'webhook':
      return { url: '', method: 'POST', headers: {}, body: '' }
    case 'end':
      return { message: '' }
    default:
      return {}
  }
}

const paletteLabels: Record<string, string> = {
  message: 'Message',
  prompt: 'Prompt',
  buttons: 'Buttons',
  api_call: 'API',
  whatsapp_flow: 'WhatsApp Flow',
  transfer: 'Transfer',
  condition: 'Condition',
  timing: 'Timing',
  goto_flow: 'Go to Flow',
  webhook: 'Webhook',
  end: 'End',
}

function addNodeFromPalette(type: ChatNodeType) {
  const pos = project({ x: window.innerWidth / 2 - 200, y: window.innerHeight / 2 - 200 })
  const id = `node_${Date.now()}_${nodeCounter++}`
  addNodes([
    {
      id,
      type,
      position: { x: pos.x, y: pos.y },
      data: {
        label: paletteLabels[type] || type,
        config: defaultConfigFor(type),
        isEntryNode: false,
      },
    },
  ])
  // First action node added → wire start → it so the flow has an entry
  // path. Subsequent nodes are wired manually.
  const startHasOutgoing = edges.value.some((e) => e.source === START_NODE_ID)
  if (!startHasOutgoing && nodes.value.some((n) => n.id === START_NODE_ID)) {
    addEdges([{
      id: `edge_start_${id}`,
      source: START_NODE_ID,
      target: id,
      sourceHandle: undefined,
      type: 'default',
      animated: true,
      markerEnd: MarkerType.ArrowClosed,
      label: '',
    }])
  }
  selectedNodeId.value = id
  hasUnsavedChanges.value = true
}

function ensureStartNode() {
  if (nodes.value.some((n) => n.type === 'start')) return
  addNodes([
    {
      id: START_NODE_ID,
      type: 'start',
      position: { x: 100, y: 100 },
      data: { label: 'Start', config: {}, isEntryNode: true },
      deletable: false,
    },
  ])
  entryNodeId.value = START_NODE_ID
}

onConnect((params) => {
  // Enforce single edge per source handle.
  const existing = edges.value.filter(
    (e) => e.source === params.source && e.sourceHandle === params.sourceHandle,
  )
  if (existing.length > 0) removeEdges(existing)

  addEdges([
    {
      ...params,
      type: 'default',
      animated: true,
      markerEnd: MarkerType.ArrowClosed,
      label: params.sourceHandle || 'default',
    },
  ])
  spreadParallelLabels()
  hasUnsavedChanges.value = true
})

function spreadParallelLabels() {
  const groups = new Map<string, Edge[]>()
  for (const e of edges.value) {
    const key = `${e.source}→${e.target}`
    if (!groups.has(key)) groups.set(key, [])
    groups.get(key)!.push(e)
  }
  for (const group of groups.values()) {
    for (let i = 0; i < group.length; i++) {
      const yOffset = group.length > 1 ? (i - (group.length - 1) / 2) * 22 : 0
      group[i].labelStyle = { transform: `translateY(${yOffset}px)` }
      group[i].labelBgStyle = { fill: 'none', fillOpacity: 0 }
      group[i].labelBgPadding = [0, 0] as [number, number]
    }
  }
}

function onEdgeClick({ edge }: EdgeMouseEvent) {
  nodes.value.forEach((n) => (n.selected = false))
  edges.value.forEach((e) => (e.selected = false))
  edge.selected = true
  selectedNodeId.value = null
}

function onEdgeUpdate({ edge, connection }: { edge: Edge; connection: Connection }) {
  removeEdges([edge])
  addEdges([
    {
      ...connection,
      type: 'default',
      animated: true,
      markerEnd: MarkerType.ArrowClosed,
      label: connection.sourceHandle || 'default',
    },
  ])
  spreadParallelLabels()
  hasUnsavedChanges.value = true
}

function onUpdateNode(updated: ChatNode) {
  const node = nodes.value.find((n) => n.id === updated.id)
  if (!node) return
  if (updated.type !== node.type) {
    // "Text" nodes flip between v2 message / prompt when the author
    // sets an expected response. Vue Flow keys components off node.type
    // so this swap has to land back in the canvas state too.
    node.type = updated.type
  }
  node.data = {
    ...node.data,
    label: updated.label,
    config: updated.config,
  }
  hasUnsavedChanges.value = true
}

function requestDeleteSelectedNode() {
  if (!selectedNode.value) return
  if (selectedNode.value.type === 'start') return // Start node is fixed.
  showDeleteNodeConfirm.value = true
}

function confirmDeleteSelectedNode() {
  const node = selectedNode.value
  if (!node) return
  if (node.type === 'start') return
  const nodeId = node.id
  const connected = edges.value.filter((e) => e.source === nodeId || e.target === nodeId)
  if (connected.length > 0) removeEdges(connected)
  removeNodes([nodeId])
  selectedNodeId.value = null
  showDeleteNodeConfirm.value = false
  hasUnsavedChanges.value = true
}

// Track node moves so unsaved-changes nags appear.
function onNodeDragStop() {
  hasUnsavedChanges.value = true
}

// Build the v2 graph payload to ship to the API.
function toGraphPayload(): ChatFlowGraph {
  const ivrNodes: ChatNode[] = nodes.value.map((n) => ({
    id: n.id,
    type: n.type as ChatNodeType,
    label: n.data?.label || '',
    position: { x: n.position.x, y: n.position.y },
    config: n.data?.config || {},
  }))

  const ivrEdges: ChatEdge[] = edges.value.map((e) => ({
    from: e.source,
    to: e.target,
    condition: e.sourceHandle || (e as any).label || 'default',
  }))

  // Entry node is always the start sentinel when present. Fall back to
  // the node without incoming edges for any legacy graph that doesn't
  // have one (loadGraph will have repaired most of those already).
  const start = ivrNodes.find((n) => n.type === 'start')
  let entry: string
  if (start) {
    entry = start.id
  } else {
    const nodesWithIncoming = new Set(ivrEdges.map((e) => e.to))
    entry = ivrNodes.find((n) => !nodesWithIncoming.has(n.id))?.id || ivrNodes[0]?.id || ''
  }

  return {
    version: 2,
    nodes: ivrNodes,
    edges: ivrEdges,
    entry_node: entry,
  }
}

// Variables available to the contact-panel editor — captured from
// prompt nodes (store_as) and api_call nodes (response_mapping keys).
const availableVariables = computed<AvailableVariable[]>(() => {
  const out: AvailableVariable[] = []
  for (const n of nodes.value) {
    const cfg = (n.data?.config || {}) as Record<string, any>
    if (n.type === 'prompt' && typeof cfg.store_as === 'string' && cfg.store_as.trim()) {
      out.push({ key: cfg.store_as.trim(), source: 'Store as', stepName: n.id })
    }
    if (n.type === 'api_call' && cfg.response_mapping && typeof cfg.response_mapping === 'object') {
      for (const k of Object.keys(cfg.response_mapping)) {
        if (k && k.trim()) out.push({ key: k.trim(), source: 'Response mapping', stepName: n.id })
      }
    }
  }
  return out
})

// Reactive preview graph — InteractivePreview consumes this for simulation.
const previewGraph = computed<ChatFlowGraph | null>(() => {
  if (nodes.value.length === 0) return null
  return toGraphPayload()
})

// AI Workflow Co-Pilot Chatbot (Full Right-Side Panel, supports multiline + image upload/paste)
const rightPanelTab = ref<'copilot' | 'settings'>('copilot')
const aiFlowPrompt = ref('')
const isGeneratingFlow = ref(false)
const aiImagePreview = ref<string | null>(null)
const aiImageData = ref<{ base64: string; mime: string; name: string } | null>(null)
const aiImageInputRef = ref<HTMLInputElement | null>(null)

interface DraftSnapshot {
  graph: ChatFlowGraph
  name: string
  description: string
  time: string
}
const draftHistory = ref<DraftSnapshot[]>([])

const aiCopilotMessages = ref<Array<{
  role: 'user' | 'assistant'
  text: string
  image?: string
  time: string
  nodeCount?: number
  snapshotIndex?: number
}>>([
  {
    role: 'assistant',
    text: 'Hi! Describe the WhatsApp workflow you want in plain language — or paste/upload a reference image — and I will build the complete flow on the canvas for you.',
    time: new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
  }
])

function storageKey(): string {
  return `nexwhat_flow_state_${flowId.value || 'new'}`
}

function persistFlowState() {
  try {
    const payload = {
      messages: aiCopilotMessages.value.slice(-30).map(m => ({
        role: m.role,
        text: m.text,
        time: m.time,
        nodeCount: m.nodeCount,
        snapshotIndex: m.snapshotIndex
      })),
      draftHistory: draftHistory.value.slice(-15),
      unsavedDraft: hasUnsavedChanges.value && nodes.value.length > 0
        ? {
            graph: toGraphPayload(),
            name: name.value,
            description: description.value,
            triggerKeywords: triggerKeywords.value,
          }
        : null
    }
    localStorage.setItem(storageKey(), JSON.stringify(payload))
  } catch {
    // ignore storage quota errors
  }
}

function restoreFlowState(): boolean {
  try {
    const raw = localStorage.getItem(storageKey())
    if (!raw) return false
    const parsed = JSON.parse(raw)
    if (Array.isArray(parsed.messages) && parsed.messages.length > 0) {
      aiCopilotMessages.value = parsed.messages
    }
    if (Array.isArray(parsed.draftHistory)) {
      draftHistory.value = parsed.draftHistory
    }
    if (parsed.unsavedDraft?.graph?.nodes?.length) {
      loadGraph(parsed.unsavedDraft.graph)
      if (parsed.unsavedDraft.name) name.value = parsed.unsavedDraft.name
      if (parsed.unsavedDraft.description !== undefined) description.value = parsed.unsavedDraft.description
      if (parsed.unsavedDraft.triggerKeywords !== undefined) triggerKeywords.value = parsed.unsavedDraft.triggerKeywords
      hasUnsavedChanges.value = true
      toast.info('Restored your unsaved draft & Co-Pilot history')
      return true
    }
  } catch {
    // ignore malformed storage
  }
  return false
}

watch([aiCopilotMessages, draftHistory, hasUnsavedChanges, name, description, triggerKeywords], () => {
  if (!isLoading.value) {
    persistFlowState()
  }
}, { deep: true })

function revertToSnapshot(idx: number) {
  const snap = draftHistory.value[idx]
  if (!snap) return
  loadGraph(JSON.parse(JSON.stringify(snap.graph)))
  name.value = snap.name
  description.value = snap.description
  hasUnsavedChanges.value = true
  toast.success(`Reverted draft back to version from ${snap.time}`)
}

function undoLastAIChange() {
  const last = draftHistory.value.pop()
  if (!last) return
  loadGraph(JSON.parse(JSON.stringify(last.graph)))
  name.value = last.name
  description.value = last.description
  hasUnsavedChanges.value = true
  toast.success(`Reverted to previous draft (${last.time})`)
}

function attachImageFile(file: File) {
  if (!file.type.startsWith('image/')) {
    toast.error('Please select an image file (PNG, JPG, WEBP)')
    return
  }
  if (file.size > 5 * 1024 * 1024) {
    toast.error('Image must be under 5 MB')
    return
  }
  const reader = new FileReader()
  reader.onload = () => {
    const dataUrl = String(reader.result || '')
    const base64 = dataUrl.includes(',') ? dataUrl.split(',')[1] : dataUrl
    aiImagePreview.value = dataUrl
    aiImageData.value = { base64, mime: file.type, name: file.name || 'image.png' }
  }
  reader.readAsDataURL(file)
}

function onCopilotImageSelect(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (file) attachImageFile(file)
  input.value = ''
}

function onCopilotPaste(e: ClipboardEvent) {
  const items = e.clipboardData?.items
  if (!items) return
  for (const item of Array.from(items)) {
    if (item.type.startsWith('image/')) {
      const file = item.getAsFile()
      if (file) {
        e.preventDefault()
        attachImageFile(file)
        break
      }
    }
  }
}

function clearCopilotImage() {
  aiImagePreview.value = null
  aiImageData.value = null
}

function onCopilotKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter' && !e.shiftKey) {
    e.preventDefault()
    generateFlowWithAI()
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

function openAICopilot() {
  selectedNodeId.value = null
  rightPanelTab.value = 'copilot'
}

async function generateFlowWithAI(customPrompt?: string) {
  const prompt = (customPrompt ?? aiFlowPrompt.value).trim()
  const attachedImage = customPrompt ? undefined : aiImageData.value
  const attachedPreview = customPrompt ? undefined : aiImagePreview.value
  if ((!prompt && !attachedImage) || isGeneratingFlow.value) return
  selectedNodeId.value = null
  rightPanelTab.value = 'copilot'
  aiFlowPrompt.value = ''
  clearCopilotImage()
  const now = new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
  aiCopilotMessages.value.push({
    role: 'user',
    text: prompt || 'Build workflow from attached image',
    image: attachedPreview || undefined,
    time: now
  })
  isGeneratingFlow.value = true
  try {
    const currentGraph = nodes.value.length > 1 ? toGraphPayload() : undefined
    const history = aiCopilotMessages.value
      .slice(-21, -1)
      .map(m => ({ role: m.role, text: m.text }))
    const res = await chatbotService.generateFlow(
      prompt,
      currentGraph,
      attachedImage ? { base64: attachedImage.base64, mime: attachedImage.mime } : undefined,
      history
    )
    const data = res.data?.data || res.data
    if (data?.graph?.nodes?.length) {
      // Save draft snapshot BEFORE replacing canvas so user can revert in 1 click
      let snapIdx: number | undefined
      if (nodes.value.length > 0) {
        draftHistory.value.push({
          graph: JSON.parse(JSON.stringify(toGraphPayload())),
          name: name.value,
          description: description.value,
          time: new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
        })
        snapIdx = draftHistory.value.length - 1
      }
      loadGraph(data.graph as ChatFlowGraph)
      if (data.name && (!name.value || name.value === 'New Flow' || name.value === 'Sample')) {
        name.value = data.name
      }
      if (data.description && (!description.value || description.value === 'Sample')) {
        description.value = data.description
      }
      if (Array.isArray(data.trigger_keywords) && data.trigger_keywords.length && !triggerKeywords.value) {
        triggerKeywords.value = data.trigger_keywords.join(', ')
      }
      hasUnsavedChanges.value = true
      const count = data.graph.nodes.length
      aiCopilotMessages.value.push({
        role: 'assistant',
        text: data.reply || `Done! I've built "${data.name || name.value || 'your workflow'}" with ${count} nodes on the canvas. Click any node to tweak it or click Save Flow when ready.`,
        time: new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }),
        nodeCount: count,
        snapshotIndex: snapIdx
      })
      toast.success('AI Workflow generated on canvas! Review and click Save Flow.')
    } else {
      aiCopilotMessages.value.push({
        role: 'assistant',
        text: 'I could not generate workflow nodes from that prompt. Try describing the steps or button options in a bit more detail.',
        time: new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
      })
      toast.error('AI could not generate workflow nodes. Try a more detailed description.')
    }
  } catch (err: any) {
    const msg = err?.response?.data?.message || 'Failed to generate workflow with AI'
    aiCopilotMessages.value.push({
      role: 'assistant',
      text: `Error: ${msg}`,
      time: new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
    })
    toast.error(msg)
  } finally {
    isGeneratingFlow.value = false
  }
}

function loadGraph(graph: ChatFlowGraph) {
  // Legacy graphs (saved before the start sentinel landed) may have an
  // entry_node that points at a real action node. Inject a start node
  // and rewire so the editor always shows a fixed entry point.
  const hasStart = graph.nodes.some((n) => n.type === 'start')
  const originalEntry = graph.entry_node || graph.nodes[0]?.id || ''
  // Once we inject a start, only the start is the entry — the legacy
  // entry node needs its target handle restored so the edge can land.
  const effectiveEntry = hasStart ? graph.entry_node : START_NODE_ID

  const vfNodes = graph.nodes.map((n) => ({
    id: n.id,
    type: n.type,
    position: { x: n.position?.x ?? 0, y: n.position?.y ?? 0 },
    data: {
      label: n.label,
      config: n.config,
      isEntryNode: n.id === effectiveEntry,
    },
    deletable: n.type !== 'start',
  }))

  // Self-heal legacy button edges saved before the handle carried the
  // "button:" prefix: any non-default edge leaving a buttons node whose
  // condition is a bare button id is normalized to "button:<id>" so it
  // attaches to the prefixed handle and re-saves in canonical form.
  const buttonNodeIds = new Set(
    graph.nodes.filter((n) => n.type === 'buttons').map((n) => n.id),
  )
  const normalizeCondition = (e: ChatEdge) => {
    if (
      e.condition !== 'default' &&
      e.condition &&
      !e.condition.startsWith('button:') &&
      buttonNodeIds.has(e.from)
    ) {
      return `button:${e.condition}`
    }
    return e.condition
  }

  const vfEdges = (graph.edges || []).map((e, idx) => {
    const condition = normalizeCondition(e)
    return {
      id: `edge_${idx}`,
      source: e.from,
      target: e.to,
      // BaseNode's plain source handle has no id, so only attach a
      // sourceHandle for branch conditions (button:*, true/false,
      // in_hours/out_of_hours). Plain "default" edges leave it
      // undefined and Vue Flow routes to the node's only target.
      sourceHandle: condition !== 'default' ? condition : undefined,
      type: 'default' as const,
      animated: true,
      markerEnd: MarkerType.ArrowClosed,
      label: condition !== 'default' ? condition : '',
    }
  })

  if (!hasStart) {
    // Place start directly above the original entry so the auto-wired
    // edge flows top → bottom naturally on the canvas.
    const entry = graph.nodes.find((n) => n.id === originalEntry)
    const startPos = entry
      ? { x: entry.position?.x ?? 100, y: (entry.position?.y ?? 100) - 140 }
      : { x: 100, y: 100 }
    vfNodes.unshift({
      id: START_NODE_ID,
      type: 'start',
      position: startPos,
      data: { label: 'Start', config: {}, isEntryNode: true },
      deletable: false,
    })
    if (originalEntry) {
      vfEdges.unshift({
        id: 'edge_start',
        source: START_NODE_ID,
        target: originalEntry,
        sourceHandle: undefined,
        type: 'default' as const,
        animated: true,
        markerEnd: MarkerType.ArrowClosed,
        label: '',
      })
    }
    entryNodeId.value = START_NODE_ID
  } else {
    entryNodeId.value = graph.entry_node || ''
  }

  setNodes(vfNodes)
  setEdges(vfEdges)
  spreadParallelLabels()

  setTimeout(() => fitView({ padding: 0.2 }), 100)
}

async function loadFlow() {
  if (isNewFlow.value) {
    if (!restoreFlowState()) {
      ensureStartNode()
    }
    isLoading.value = false
    return
  }
  isLoading.value = true
  loadError.value = false
  try {
    const response = await chatbotService.getFlow(flowId.value)
    const flow = response.data.data || response.data

    name.value = flow.name || flow.Name || ''
    description.value = flow.description || flow.Description || ''
    enabled.value = flow.is_enabled ?? flow.IsEnabled ?? flow.enabled ?? true
    triggerKeywords.value = (flow.trigger_keywords || flow.TriggerKeywords || []).join(', ')
    initialMessage.value = flow.initial_message || flow.InitialMessage || ''
    completionMessage.value = flow.completion_message || flow.CompletionMessage || ''
    onCompleteAction.value = (flow.on_complete_action || flow.OnCompleteAction || 'none') as 'none' | 'webhook'
    const wc = flow.completion_config || flow.CompletionConfig || {}
    completionConfig.value = {
      url: wc.url || '',
      method: wc.method || 'POST',
      headers: wc.headers || {},
      body: wc.body || '',
    }
    const pc = flow.panel_config || flow.PanelConfig || { sections: [] }
    panelConfig.value = { sections: pc.sections || [] }

    createdAt.value = flow.created_at || ''
    updatedAt.value = flow.updated_at || ''
    createdByName.value = flow.created_by_name || flow.created_by?.full_name || ''
    updatedByName.value = flow.updated_by_name || flow.updated_by?.full_name || ''

    const restoredDraft = restoreFlowState()
    if (!restoredDraft) {
      const graph = flow.graph || flow.Graph
      if (graph && graph.version === 2) {
        loadGraph(graph)
      }
    }
  } catch {
    loadError.value = true
  } finally {
    isLoading.value = false
  }
}

async function loadAvailableFlows() {
  try {
    const res = await chatbotService.listFlows({ limit: 200 })
    const list = (res.data as any)?.data?.flows || (res.data as any)?.flows || []
    availableFlows.value = list.map((f: any) => ({ id: f.id || f.ID, name: f.name || f.Name }))
  } catch {
    availableFlows.value = []
  }
}

async function saveFlow() {
  if (!name.value.trim()) {
    toast.error(t('flowBuilder.nameRequired', 'Name is required'))
    return
  }

  isSaving.value = true
  try {
    const graph = toGraphPayload()
    const data: Record<string, any> = {
      name: name.value,
      description: description.value,
      trigger_keywords: triggerKeywords.value.split(',').map((k) => k.trim()).filter(Boolean),
      initial_message: initialMessage.value,
      completion_message: completionMessage.value,
      on_complete_action: onCompleteAction.value,
      completion_config: onCompleteAction.value === 'webhook' ? completionConfig.value : {},
      panel_config: panelConfig.value,
      enabled: enabled.value,
      graph,
    }

    if (isNewFlow.value) {
      const response = await chatbotService.createFlow(data)
      const newFlow = response.data.data || response.data
      toast.success(t('common.createdSuccess', { resource: t('resources.Flow') }))
      router.replace(`/chatbot/flows/${newFlow.id}/edit`)
    } else {
      await chatbotService.updateFlow(flowId.value, data)
      toast.success(t('common.savedSuccess', { resource: t('resources.Flow') }))
    }

    hasUnsavedChanges.value = false
    persistFlowState()
    auditRefreshKey.value++
  } catch {
    toast.error(t('common.failedSave', { resource: t('resources.flow') }))
  } finally {
    isSaving.value = false
  }
}

function handleCancel() {
  if (hasUnsavedChanges.value) {
    cancelDialogOpen.value = true
  } else {
    router.push('/chatbot/flows')
  }
}

function confirmCancel() {
  hasUnsavedChanges.value = false
  persistFlowState()
  cancelDialogOpen.value = false
  router.push('/chatbot/flows')
}

// Webhook headers helpers (flow-level completion)
function addCompletionHeader() {
  completionConfig.value.headers = { ...(completionConfig.value.headers || {}), '': '' }
  hasUnsavedChanges.value = true
}

function updateCompletionHeaderKey(oldKey: string, newKey: string) {
  if (oldKey === newKey) return
  const h = { ...(completionConfig.value.headers || {}) }
  h[newKey] = h[oldKey]
  delete h[oldKey]
  completionConfig.value.headers = h
  hasUnsavedChanges.value = true
}

function updateCompletionHeaderValue(key: string, value: string) {
  completionConfig.value.headers = { ...(completionConfig.value.headers || {}), [key]: value }
  hasUnsavedChanges.value = true
}

function removeCompletionHeader(key: string) {
  const h = { ...(completionConfig.value.headers || {}) }
  delete h[key]
  completionConfig.value.headers = h
  hasUnsavedChanges.value = true
}

// Mark changes from text inputs.
watch([name, description, enabled, triggerKeywords, initialMessage, completionMessage, onCompleteAction, panelConfig], () => {
  if (!isLoading.value) hasUnsavedChanges.value = true
})

onMounted(async () => {
  loadAvailableFlows()
  await loadFlow()
})
</script>

<template>
  <div class="flex flex-col h-full overflow-hidden bg-muted/30">
    <!-- Header -->
    <header class="border-b bg-background px-4 py-3 flex-shrink-0">
      <div class="flex items-center gap-4">
        <Button variant="ghost" size="icon" @click="handleCancel">
          <ArrowLeft class="h-5 w-5" />
        </Button>

        <div class="flex-1 flex items-center gap-6">
          <div class="flex items-center gap-2">
            <Label class="text-sm text-muted-foreground whitespace-nowrap">{{ $t('flowBuilder.name') }}</Label>
            <Input v-model="name" :placeholder="$t('flowBuilder.namePlaceholder')" class="w-48 font-medium" />
          </div>
          <div class="flex items-center gap-2">
            <Label class="text-sm text-muted-foreground whitespace-nowrap">{{ $t('flowBuilder.description') }}</Label>
            <Input v-model="description" :placeholder="$t('flowBuilder.optional')" class="w-64" />
          </div>
        </div>

        <div class="flex items-center gap-3">
          <div class="flex items-center gap-2">
            <Switch :checked="enabled" @update:checked="enabled = $event" />
            <span class="text-sm">{{ enabled ? $t('flowBuilder.enabled') : $t('flowBuilder.disabled') }}</span>
          </div>

          <Button
            v-if="draftHistory.length > 0"
            variant="outline"
            size="sm"
            class="gap-1.5"
            title="Revert to previous draft version"
            @click="undoLastAIChange"
          >
            <RotateCcw class="h-3.5 w-3.5" />
            Undo ({{ draftHistory.length }})
          </Button>
          <Button variant="outline" size="sm" @click="showPreview = true" :disabled="nodes.length === 0">
            <Play class="h-4 w-4 mr-1" />
            {{ $t('flowBuilder.preview', 'Preview') }}
          </Button>
          <Button variant="outline" @click="handleCancel">{{ $t('flowBuilder.cancel') }}</Button>
          <Button @click="saveFlow" :disabled="isSaving">
            <Save class="h-4 w-4 mr-2" />
            {{ isSaving ? $t('flowBuilder.saving') + '...' : $t('flowBuilder.saveFlow') }}
          </Button>
        </div>
      </div>
    </header>

    <!-- Node palette -->
    <div class="flex items-center gap-2 px-4 py-2 border-b bg-muted/30 overflow-x-auto shrink-0">
      <Button
        variant="outline"
        size="sm"
        class="h-8 text-xs font-semibold gap-1.5 shrink-0 border-emerald-500/40 bg-emerald-500/10 text-emerald-300 hover:bg-emerald-500/20 light:bg-emerald-50 light:border-emerald-300 light:text-[#0A4740] light:hover:bg-emerald-100"
        @click="openAICopilot"
      >
        <Wand2 class="w-3.5 h-3.5" />
        AI Co-Pilot
      </Button>
      <span class="text-xs text-muted-foreground shrink-0 ml-1">Add node:</span>
      <Button
        v-for="p in palette"
        :key="p.type"
        variant="outline"
        size="sm"
        class="h-7 text-xs gap-1.5 shrink-0"
        @click="addNodeFromPalette(p.type)"
      >
        <div :class="['w-2 h-2 rounded-full', p.color]" />
        <component :is="p.icon" class="w-3 h-3" />
        {{ p.label }}
      </Button>
    </div>

    <!-- Main: canvas + full-height right panel (AI Co-Pilot Chatbot / Flow Settings / Node Properties) -->
    <div class="flex-1 flex overflow-hidden">
      <!-- Canvas -->
      <div class="flex-1 relative">
        <div v-if="isLoading" class="absolute inset-0 flex items-center justify-center bg-background/80 z-10">
          <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary" />
        </div>
        <ErrorState
          v-else-if="loadError"
          :title="$t('flowBuilder.loadFailed', 'Failed to load flow')"
          :description="$t('flowBuilder.loadFailedDesc', 'Try reloading or go back to the flow list.')"
          class="absolute inset-0 z-10 bg-background"
        >
          <template #action>
            <div class="flex gap-2">
              <Button variant="outline" size="sm" @click="router.push('/chatbot/flows')">
                {{ $t('common.goBack', 'Go back') }}
              </Button>
              <Button size="sm" @click="loadFlow">
                {{ $t('common.retry') }}
              </Button>
            </div>
          </template>
        </ErrorState>
        <FlowCanvas
          :node-types="nodeTypes"
          edge-type="default"
          @node-click="onNodeClick"
          @pane-click="onPaneClick"
          @edge-click="onEdgeClick"
          @edge-update="onEdgeUpdate"
          @node-drag-stop="onNodeDragStop"
        />
      </div>

      <!-- Right panel: Full-Height AI Co-Pilot Chatbot + Flow Settings / Node Properties -->
      <Card class="w-[420px] min-w-0 border-y-0 border-r-0 rounded-none shrink-0 flex flex-col bg-background">
        <!-- Right Panel Mode Tabs -->
        <div class="shrink-0 px-3 py-2.5 border-b border-border flex items-center justify-between gap-2 bg-card">
          <div class="inline-flex rounded-xl bg-muted/60 p-1 border border-border/60 w-full">
            <button
              type="button"
              @click="openAICopilot"
              :class="[
                'flex-1 inline-flex items-center justify-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold transition-all',
                (!selectedChatNode || selectedChatNode.type === 'start') && rightPanelTab === 'copilot'
                  ? 'bg-[#0A4740] text-white shadow-xs'
                  : 'text-muted-foreground hover:text-foreground'
              ]"
            >
              <Bot class="h-3.5 w-3.5" />
              AI Co-Pilot
            </button>
            <button
              type="button"
              @click="selectedNodeId = null; rightPanelTab = 'settings'"
              :class="[
                'flex-1 inline-flex items-center justify-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold transition-all',
                (selectedChatNode && selectedChatNode.type !== 'start') || rightPanelTab === 'settings'
                  ? 'bg-[#0A4740] text-white shadow-xs'
                  : 'text-muted-foreground hover:text-foreground'
              ]"
            >
              <SlidersHorizontal class="h-3.5 w-3.5" />
              {{ selectedChatNode && selectedChatNode.type !== 'start' ? 'Node Properties' : 'Flow Settings' }}
            </button>
          </div>
        </div>

        <!-- Node properties when a node is selected -->
        <div v-if="selectedChatNode && selectedChatNode.type !== 'start'" class="flex-1 overflow-y-auto">
          <ChatNodeProperties
            :node="selectedChatNode"
            :current-flow-id="flowId"
            :available-flows="availableFlows"
            @update:node="onUpdateNode"
            @delete="requestDeleteSelectedNode"
          />
        </div>

        <!-- Full-Height AI Co-Pilot Chatbot -->
        <div v-else-if="rightPanelTab === 'copilot'" class="flex-1 flex flex-col min-h-0">
          <!-- Chat Messages Feed -->
          <div class="flex-1 overflow-y-auto p-4 space-y-3.5">
            <div
              v-for="(msg, idx) in aiCopilotMessages"
              :key="idx"
              :class="['flex', msg.role === 'user' ? 'justify-end' : 'justify-start items-start gap-2.5']"
            >
              <div
                v-if="msg.role === 'assistant'"
                class="h-7 w-7 rounded-xl bg-[#0A4740] text-emerald-300 flex items-center justify-center shrink-0 mt-0.5"
              >
                <CheckCircle2 v-if="msg.nodeCount" class="h-3.5 w-3.5" />
                <Bot v-else class="h-3.5 w-3.5" />
              </div>

              <div
                :class="[
                  'max-w-[85%] rounded-2xl px-3.5 py-2.5 text-xs leading-relaxed space-y-1',
                  msg.role === 'user'
                    ? 'bg-[#0A4740] text-white rounded-br-md shadow-xs'
                    : msg.nodeCount
                      ? 'bg-emerald-500/10 border border-emerald-500/25 light:bg-emerald-50 light:border-emerald-200 text-foreground rounded-tl-md'
                      : 'bg-muted/60 border border-border/60 text-foreground rounded-tl-md'
                ]"
              >
                <img
                  v-if="msg.image"
                  :src="msg.image"
                  alt="Attached reference"
                  class="max-h-40 rounded-lg border border-white/15 mb-1.5 object-contain bg-black/20"
                />
                <div class="whitespace-pre-line" v-html="formatRichMessage(msg.text)" />
                <div class="flex items-center justify-between gap-2 pt-0.5">
                  <div :class="['text-[10px]', msg.role === 'user' ? 'text-white/70 text-right' : 'text-muted-foreground']">
                    {{ msg.time }}
                  </div>
                  <button
                    v-if="msg.role === 'assistant' && msg.snapshotIndex !== undefined"
                    type="button"
                    class="inline-flex items-center gap-1 text-[10px] font-semibold text-emerald-700 hover:underline"
                    @click="revertToSnapshot(msg.snapshotIndex)"
                  >
                    <RotateCcw class="h-3 w-3" />
                    Revert before this
                  </button>
                </div>
              </div>
            </div>

            <!-- Live Building Indicator -->
            <div v-if="isGeneratingFlow" class="flex items-center gap-2 text-xs text-emerald-600 pl-9">
              <Loader2 class="h-3.5 w-3.5 animate-spin" />
              <span>Building workflow nodes on canvas...</span>
            </div>
          </div>

          <!-- Quick Starter Chips + Chat Input -->
          <div class="shrink-0 p-3.5 border-t border-border bg-card space-y-2.5">
            <div class="flex items-center gap-1.5 flex-wrap">
              <button
                type="button"
                class="px-2.5 py-1 rounded-full text-[11px] font-medium border border-border bg-muted/40 hover:bg-emerald-50 hover:border-emerald-300 hover:text-[#0A4740] transition"
                @click="generateFlowWithAI('Lead qualification workflow: greet customer, ask name, product interest, and budget, then confirm and hand over hot leads to sales')"
              >
                Lead Qualification
              </button>
              <button
                type="button"
                class="px-2.5 py-1 rounded-full text-[11px] font-medium border border-border bg-muted/40 hover:bg-emerald-50 hover:border-emerald-300 hover:text-[#0A4740] transition"
                @click="generateFlowWithAI('Customer support workflow: greet customer, offer menu for Order Status, Refund Request, or Talk to Human, collect order ID and transfer refunds to a human agent')"
              >
                Support &amp; Handoff
              </button>
              <button
                type="button"
                class="px-2.5 py-1 rounded-full text-[11px] font-medium border border-border bg-muted/40 hover:bg-emerald-50 hover:border-emerald-300 hover:text-[#0A4740] transition"
                @click="generateFlowWithAI('Appointment booking workflow: greet customer, ask full name, preferred date and time slot, confirm booking and send confirmation summary')"
              >
                Appointment Booking
              </button>
            </div>

            <!-- Attached Image Thumbnail Preview -->
            <div v-if="aiImagePreview" class="relative inline-flex items-center gap-2 p-1.5 rounded-xl border border-border bg-muted/40">
              <img :src="aiImagePreview" alt="Attachment preview" class="h-12 w-12 rounded-lg object-cover" />
              <span class="text-[11px] text-muted-foreground max-w-[180px] truncate">{{ aiImageData?.name }}</span>
              <button
                type="button"
                @click="clearCopilotImage"
                class="h-5 w-5 rounded-full bg-background border border-border flex items-center justify-center text-muted-foreground hover:text-destructive"
                title="Remove image"
              >
                <X class="h-3 w-3" />
              </button>
            </div>

            <form class="flex items-end gap-2" @submit.prevent="generateFlowWithAI()">
              <input
                ref="aiImageInputRef"
                type="file"
                accept="image/*"
                class="hidden"
                @change="onCopilotImageSelect"
              />
              <Button
                type="button"
                variant="outline"
                size="icon"
                class="h-10 w-10 rounded-xl shrink-0"
                title="Attach reference image (or paste with Ctrl+V)"
                @click="aiImageInputRef?.click()"
              >
                <ImagePlus class="h-4 w-4 text-muted-foreground" />
              </Button>
              <textarea
                v-model="aiFlowPrompt"
                rows="2"
                placeholder="Describe your workflow (Shift+Enter for new line, Ctrl+V to paste an image)..."
                class="flex-1 min-h-[42px] max-h-36 resize-y rounded-xl border border-input bg-background px-3 py-2 text-xs text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-1 focus:ring-ring"
                @keydown="onCopilotKeydown"
                @paste="onCopilotPaste"
              />
              <Button
                type="submit"
                size="icon"
                :disabled="isGeneratingFlow || (!aiFlowPrompt.trim() && !aiImageData)"
                class="h-10 w-10 rounded-xl bg-[#0A4740] hover:bg-[#0d5a51] text-white shrink-0"
                title="Generate workflow"
              >
                <Loader2 v-if="isGeneratingFlow" class="h-4 w-4 animate-spin" />
                <Send v-else class="h-4 w-4" />
              </Button>
            </form>
          </div>
        </div>

        <!-- Flow settings tab -->
        <ScrollArea v-else orientation="vertical" class="flex-1">
          <div class="p-4 space-y-4 min-w-0">
            <CardHeader class="p-0 pb-2">
              <CardTitle class="text-sm font-medium">{{ $t('flowBuilder.flowSettings') }}</CardTitle>
            </CardHeader>

            <!-- Trigger keywords -->
            <div class="space-y-1.5">
              <Label class="text-xs">{{ $t('flowBuilder.triggerKeywords') }}</Label>
              <Input v-model="triggerKeywords" :placeholder="$t('flowBuilder.triggerKeywordsPlaceholder')" class="h-8 text-xs" />
              <p class="text-[10px] text-muted-foreground">{{ $t('flowBuilder.triggerKeywordsHint') }}</p>
            </div>

            <Separator />

            <!-- Initial message -->
            <div class="space-y-1.5">
              <Label class="text-xs">{{ $t('flowBuilder.initialMessage') }}</Label>
              <Textarea v-model="initialMessage" :placeholder="$t('flowBuilder.initialMessagePlaceholder')" :rows="2" class="text-xs" />
            </div>

            <!-- Completion message -->
            <div class="space-y-1.5">
              <Label class="text-xs">{{ $t('flowBuilder.completionMessage') }}</Label>
              <Textarea v-model="completionMessage" :placeholder="$t('flowBuilder.completionMessagePlaceholder')" :rows="2" class="text-xs" />
            </div>

            <Separator />

            <!-- On complete action -->
            <Collapsible v-model:open="completionConfigOpen">
              <CollapsibleTrigger class="flex items-center justify-between w-full py-1 text-sm font-medium">
                {{ $t('flowBuilder.onCompletion') }}
                <component :is="completionConfigOpen ? ChevronDown : ChevronRight" class="h-4 w-4" />
              </CollapsibleTrigger>
              <CollapsibleContent class="pt-3 space-y-3">
                <div class="space-y-1.5">
                  <Label class="text-xs">{{ $t('flowBuilder.action') }}</Label>
                  <Select v-model="onCompleteAction">
                    <SelectTrigger class="h-8 text-xs"><SelectValue /></SelectTrigger>
                    <SelectContent>
                      <SelectItem value="none">{{ $t('flowBuilder.noAction') }}</SelectItem>
                      <SelectItem value="webhook">{{ $t('flowBuilder.sendToWebhook') }}</SelectItem>
                    </SelectContent>
                  </Select>
                </div>

                <template v-if="onCompleteAction === 'webhook'">
                  <div class="space-y-3 p-3 border rounded-lg bg-muted/30">
                    <div class="flex gap-2">
                      <div class="w-20">
                        <Label class="text-[10px]">{{ $t('flowBuilder.method') }}</Label>
                        <Select v-model="completionConfig.method">
                          <SelectTrigger class="h-7 text-xs"><SelectValue /></SelectTrigger>
                          <SelectContent>
                            <SelectItem value="GET">GET</SelectItem>
                            <SelectItem value="POST">POST</SelectItem>
                            <SelectItem value="PUT">PUT</SelectItem>
                            <SelectItem value="PATCH">PATCH</SelectItem>
                          </SelectContent>
                        </Select>
                      </div>
                      <div class="flex-1">
                        <Label class="text-[10px]">URL</Label>
                        <Input v-model="completionConfig.url" placeholder="https://example.com/hook" class="h-7 text-xs font-mono" />
                      </div>
                    </div>
                    <div class="space-y-2">
                      <div class="flex items-center justify-between">
                        <Label class="text-[10px]">{{ $t('flowBuilder.headers') }}</Label>
                        <Button variant="ghost" size="sm" class="h-5 text-[10px] px-1" @click="addCompletionHeader">
                          <Plus class="h-3 w-3" />
                        </Button>
                      </div>
                      <div v-for="(val, key) in completionConfig.headers" :key="key" class="flex gap-1">
                        <Input
                          :model-value="String(key)"
                          @update:model-value="(v: string) => updateCompletionHeaderKey(String(key), v)"
                          placeholder="Key"
                          class="h-6 text-[10px] flex-1"
                        />
                        <Input
                          :model-value="String(val)"
                          @update:model-value="(v: string) => updateCompletionHeaderValue(String(key), v)"
                          placeholder="Value"
                          class="h-6 text-[10px] flex-1"
                        />
                        <Button variant="ghost" size="icon" class="h-5 w-5" @click="removeCompletionHeader(String(key))">
                          <Trash2 class="h-3 w-3 text-destructive" />
                        </Button>
                      </div>
                    </div>
                    <div class="space-y-1">
                      <Label class="text-[10px]">Body</Label>
                      <Textarea v-model="completionConfig.body" :rows="2" class="text-[10px] font-mono" />
                    </div>
                  </div>
                </template>
              </CollapsibleContent>
            </Collapsible>

            <Separator />

            <!-- Contact panel display config -->
            <Collapsible v-model:open="panelConfigOpen">
              <CollapsibleTrigger class="flex items-center justify-between w-full py-1 text-sm font-medium">
                Contact panel display
                <component :is="panelConfigOpen ? ChevronDown : ChevronRight" class="h-4 w-4" />
              </CollapsibleTrigger>
              <CollapsibleContent class="pt-3">
                <PanelConfigEditor
                  :panel-config="panelConfig"
                  :available-variables="availableVariables"
                  @update:panel-config="panelConfig = $event"
                />
              </CollapsibleContent>
            </Collapsible>

            <template v-if="!isNewFlow">
              <Separator />
              <Collapsible v-model:open="activityOpen">
                <CollapsibleTrigger class="flex items-center justify-between w-full py-1 text-sm font-medium">
                  Activity
                  <component :is="activityOpen ? ChevronDown : ChevronRight" class="h-4 w-4" />
                </CollapsibleTrigger>
                <CollapsibleContent class="pt-3 space-y-3">
                  <MetadataPanel
                    :created-at="createdAt"
                    :updated-at="updatedAt"
                    :created-by-name="createdByName"
                    :updated-by-name="updatedByName"
                  />
                  <AuditLogPanel :key="auditRefreshKey" resource-type="chatbot_flow" :resource-id="flowId" />
                </CollapsibleContent>
              </Collapsible>
            </template>
          </div>
        </ScrollArea>
      </Card>
    </div>

    <!-- Preview overlay -->
    <Dialog v-model:open="showPreview">
      <DialogContent class="max-w-[1100px] w-[95vw] h-[92vh] p-0 flex flex-col">
        <DialogTitle class="sr-only">Flow preview</DialogTitle>
        <InteractivePreview
          :graph="previewGraph"
          :flow-data="{ name, description, trigger_keywords: triggerKeywords, initial_message: initialMessage, completion_message: completionMessage, enabled, steps: [] } as any"
        />
      </DialogContent>
    </Dialog>

    <!-- Dialogs -->
    <ConfirmDialog
      v-model:open="showDeleteNodeConfirm"
      :title="$t('flowBuilder.deleteNodeConfirmTitle', 'Delete node?')"
      :description="$t('flowBuilder.deleteNodeConfirmDesc', 'The node and all its connections will be removed.')"
      :confirm-label="$t('common.delete')"
      variant="destructive"
      @confirm="confirmDeleteSelectedNode"
    />
    <UnsavedChangesDialog :open="cancelDialogOpen" @stay="cancelDialogOpen = false" @leave="confirmCancel" />
  </div>
</template>

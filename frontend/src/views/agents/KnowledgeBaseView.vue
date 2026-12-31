<script setup lang="ts">
import { ref, onMounted, onActivated } from 'vue'
import { knowledgeRagService, type KnowledgeDocumentItem, type RAGSearchMatch } from '@/services/api'
import {
  BookOpen,
  Upload,
  FileText,
  Globe,
  MessageSquareText,
  Trash2,
  Search,
  CheckCircle2,
  AlertCircle,
  Loader2,
  Sparkles,
  Database
} from 'lucide-vue-next'

const loading = ref(true)
const documents = ref<KnowledgeDocumentItem[]>([])
const totalChunks = ref(0)

const activeTab = ref<'upload' | 'url' | 'text'>('upload')

// Upload state
const selectedFile = ref<File | null>(null)
const uploading = ref(false)
const dragActive = ref(false)

// URL / Text state
const sourceUrl = ref('')
const textContent = ref('')
const addingSource = ref(false)

// Feedback banner
const toast = ref<{ type: 'success' | 'error'; message: string } | null>(null)

// RAG Search test
const searchQuery = ref('')
const searching = ref(false)
const searchMatches = ref<RAGSearchMatch[]>([])
const hasSearched = ref(false)

async function loadDocuments(silent = false) {
  if (!silent && documents.value.length === 0) {
    loading.value = true
  }
  try {
    const resp = await knowledgeRagService.list()
    const payload = (resp.data as any)?.data || resp.data
    documents.value = payload?.documents || []
    totalChunks.value = payload?.total_chunks || 0
  } catch (err: any) {
    if (!silent) {
      toast.value = { type: 'error', message: err?.response?.data?.message || 'Failed to load knowledge documents' }
    }
  } finally {
    loading.value = false
  }
}

function handleFileInput(e: Event) {
  const input = e.target as HTMLInputElement
  const f = input.files?.[0]
  if (f) {
    selectedFile.value = f
  }
}

function handleDrop(e: DragEvent) {
  dragActive.value = false
  const f = e.dataTransfer?.files?.[0]
  if (f) {
    selectedFile.value = f
  }
}

async function submitUpload() {
  if (!selectedFile.value) return
  uploading.value = true
  toast.value = null
  try {
    const autoTitle = selectedFile.value.name.replace(/\.[^.]+$/, '')
    await knowledgeRagService.upload(selectedFile.value, autoTitle)
    toast.value = { type: 'success', message: `"${selectedFile.value.name}" automatically extracted and indexed into your Knowledge Base.` }
    selectedFile.value = null
    await loadDocuments()
  } catch (err: any) {
    toast.value = { type: 'error', message: err?.response?.data?.message || 'Failed to upload & index file' }
  } finally {
    uploading.value = false
  }
}

async function submitUrl() {
  if (!sourceUrl.value.trim()) return
  addingSource.value = true
  toast.value = null
  try {
    let autoTitle = sourceUrl.value.trim()
    try {
      autoTitle = new URL(autoTitle).hostname.replace(/^www\./, '')
    } catch {
      // keep raw URL
    }
    await knowledgeRagService.addSource({
      source_type: 'url',
      title: autoTitle,
      source_url: sourceUrl.value.trim()
    })
    toast.value = { type: 'success', message: `Website "${autoTitle}" automatically crawled and indexed into your Knowledge Base.` }
    sourceUrl.value = ''
    await loadDocuments()
  } catch (err: any) {
    toast.value = { type: 'error', message: err?.response?.data?.message || 'Failed to crawl website' }
  } finally {
    addingSource.value = false
  }
}

async function submitText() {
  if (!textContent.value.trim()) return
  addingSource.value = true
  toast.value = null
  try {
    const firstLine = textContent.value.trim().split('\n')[0].slice(0, 60)
    await knowledgeRagService.addSource({
      source_type: 'text',
      title: firstLine || 'Business Knowledge Note',
      content: textContent.value.trim()
    })
    toast.value = { type: 'success', message: 'Business knowledge saved and indexed automatically.' }
    textContent.value = ''
    await loadDocuments()
  } catch (err: any) {
    toast.value = { type: 'error', message: err?.response?.data?.message || 'Failed to save knowledge text' }
  } finally {
    addingSource.value = false
  }
}

async function deleteDoc(doc: KnowledgeDocumentItem) {
  if (!confirm(`Delete "${doc.title}" and all ${doc.chunk_count} indexed RAG chunks?`)) return
  try {
    await knowledgeRagService.delete(doc.id)
    documents.value = documents.value.filter(d => d.id !== doc.id)
    totalChunks.value = Math.max(0, totalChunks.value - (doc.chunk_count || 0))
    toast.value = { type: 'success', message: `"${doc.title}" removed from your Vector RAG database.` }
  } catch (err: any) {
    toast.value = { type: 'error', message: err?.response?.data?.message || 'Failed to delete document' }
  }
}

async function runRagSearch() {
  if (!searchQuery.value.trim()) return
  searching.value = true
  hasSearched.value = true
  try {
    const resp = await knowledgeRagService.search(searchQuery.value.trim(), 5)
    const payload = (resp.data as any)?.data || resp.data
    searchMatches.value = payload?.matches || []
  } catch (err: any) {
    toast.value = { type: 'error', message: err?.response?.data?.message || 'RAG search failed' }
  } finally {
    searching.value = false
  }
}

function formatBytes(bytes: number) {
  if (!bytes) return '—'
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`
}

onMounted(() => loadDocuments(false))
onActivated(() => loadDocuments(true))
</script>

<template>
  <div class="p-6 max-w-7xl mx-auto space-y-6">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <div class="inline-flex items-center gap-2 px-2.5 py-1 rounded-full bg-emerald-500/10 border border-emerald-500/20 text-emerald-400 light:bg-emerald-50 light:border-emerald-200 light:text-emerald-700 text-[11px] font-mono uppercase tracking-wider mb-2">
          <Database class="w-3.5 h-3.5" />
          Per-Business Vector RAG
        </div>
        <h1 class="text-2xl font-bold text-white light:text-slate-900 tracking-tight">Business Knowledge Base</h1>
        <p class="text-sm text-slate-400 light:text-slate-500 mt-1">
          Upload your brochures, PDF price lists, catalogs, website URLs, or FAQs. Your WhatsApp AI Agents automatically retrieve exact facts from these documents instead of giving generic replies.
        </p>
      </div>

      <div class="flex items-center gap-3 shrink-0">
        <div class="px-4 py-2.5 rounded-xl bg-white/[0.03] border border-white/[0.08] light:bg-white light:border-slate-200 light:shadow-sm text-right">
          <div class="text-[11px] text-slate-400 light:text-slate-500 uppercase tracking-wider">Indexed Vectors</div>
          <div class="text-lg font-bold text-emerald-400 light:text-emerald-600 font-mono">{{ totalChunks }} chunks</div>
        </div>
      </div>
    </div>

    <!-- Toast -->
    <div
      v-if="toast"
      :class="[
        'p-3.5 rounded-xl border text-xs font-medium flex items-center gap-2.5',
        toast.type === 'success'
          ? 'bg-emerald-500/10 border-emerald-500/30 text-emerald-300 light:bg-emerald-50 light:border-emerald-200 light:text-emerald-800'
          : 'bg-rose-500/10 border-rose-500/30 text-rose-300 light:bg-rose-50 light:border-rose-200 light:text-rose-800'
      ]"
    >
      <CheckCircle2 v-if="toast.type === 'success'" class="w-4 h-4 shrink-0" />
      <AlertCircle v-else class="w-4 h-4 shrink-0" />
      <span>{{ toast.message }}</span>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <!-- Left 2 Columns: Add Knowledge + Document List -->
      <div class="lg:col-span-2 space-y-6">
        <!-- Ingestion Card -->
        <div class="rounded-2xl bg-[#0e121b] border border-white/[0.08] light:bg-white light:border-slate-200 light:shadow-sm p-5 space-y-4">
          <div class="flex items-center gap-2 border-b border-white/[0.06] light:border-slate-200 pb-3">
            <button
              @click="activeTab = 'upload'"
              :class="[
                'px-3.5 py-2 rounded-xl text-xs font-semibold flex items-center gap-2 transition-colors',
                activeTab === 'upload'
                  ? 'bg-emerald-500/15 text-emerald-300 border border-emerald-500/30 light:bg-emerald-50 light:text-[#0A4740] light:border-emerald-300'
                  : 'text-slate-400 hover:text-white hover:bg-white/[0.04] border border-transparent light:text-slate-600 light:hover:text-[#0A4740] light:hover:bg-slate-100'
              ]"
            >
              <Upload class="w-3.5 h-3.5" />
              Upload PDF / Docs
            </button>
            <button
              @click="activeTab = 'url'"
              :class="[
                'px-3.5 py-2 rounded-xl text-xs font-semibold flex items-center gap-2 transition-colors',
                activeTab === 'url'
                  ? 'bg-emerald-500/15 text-emerald-300 border border-emerald-500/30 light:bg-emerald-50 light:text-[#0A4740] light:border-emerald-300'
                  : 'text-slate-400 hover:text-white hover:bg-white/[0.04] border border-transparent light:text-slate-600 light:hover:text-[#0A4740] light:hover:bg-slate-100'
              ]"
            >
              <Globe class="w-3.5 h-3.5" />
              Website URL
            </button>
            <button
              @click="activeTab = 'text'"
              :class="[
                'px-3.5 py-2 rounded-xl text-xs font-semibold flex items-center gap-2 transition-colors',
                activeTab === 'text'
                  ? 'bg-emerald-500/15 text-emerald-300 border border-emerald-500/30 light:bg-emerald-50 light:text-[#0A4740] light:border-emerald-300'
                  : 'text-slate-400 hover:text-white hover:bg-white/[0.04] border border-transparent light:text-slate-600 light:hover:text-[#0A4740] light:hover:bg-slate-100'
              ]"
            >
              <MessageSquareText class="w-3.5 h-3.5" />
              Paste Q&amp;A / Policy
            </button>
          </div>

          <!-- Tab 1: File Upload -->
          <div v-if="activeTab === 'upload'" class="space-y-4">
            <div
              @dragover.prevent="dragActive = true"
              @dragleave.prevent="dragActive = false"
              @drop.prevent="handleDrop"
              :class="[
                'border-2 border-dashed rounded-2xl p-8 text-center transition cursor-pointer',
                dragActive
                  ? 'border-emerald-400 bg-emerald-500/10 light:bg-emerald-50'
                  : 'border-white/[0.12] hover:border-emerald-500/40 bg-white/[0.02] light:border-slate-300 light:bg-slate-50/70 light:hover:border-emerald-500'
              ]"
            >
              <input
                id="kb-file-input"
                type="file"
                accept=".pdf,.txt,.md,.csv"
                class="hidden"
                @change="handleFileInput"
              />
              <label for="kb-file-input" class="cursor-pointer block space-y-2">
                <div class="w-12 h-12 rounded-2xl bg-emerald-500/10 border border-emerald-500/20 light:bg-emerald-50 light:border-emerald-200 flex items-center justify-center mx-auto text-emerald-500">
                  <Upload class="w-6 h-6" />
                </div>
                <div class="text-sm font-semibold text-white light:text-slate-900">
                  {{ selectedFile ? selectedFile.name : 'Drop your PDF brochure, price list, or catalog here' }}
                </div>
                <div class="text-xs text-slate-400 light:text-slate-500">
                  Supports PDF (including scanned PDFs), TXT, Markdown, CSV — up to 15 MB
                </div>
              </label>
            </div>

            <div v-if="selectedFile" class="flex items-center justify-between gap-3 p-3 rounded-xl bg-emerald-500/10 border border-emerald-500/25 light:bg-emerald-50 light:border-emerald-200">
              <div class="flex items-center gap-2 min-w-0">
                <FileText class="w-4 h-4 text-emerald-500 shrink-0" />
                <span class="text-xs font-semibold text-white light:text-slate-900 truncate">{{ selectedFile.name }}</span>
                <span class="text-[11px] text-slate-400 light:text-slate-600 shrink-0">({{ formatBytes(selectedFile.size) }})</span>
              </div>
              <button
                @click="submitUpload"
                :disabled="uploading"
                class="px-5 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-xs uppercase tracking-wider transition flex items-center justify-center gap-2 disabled:opacity-50 shrink-0"
              >
                <Loader2 v-if="uploading" class="w-4 h-4 animate-spin" />
                {{ uploading ? 'Indexing...' : 'Add to Knowledge Base' }}
              </button>
            </div>
          </div>

          <!-- Tab 2: Website URL (Zero-friction: just paste URL, system auto-crawls full site) -->
          <div v-else-if="activeTab === 'url'" class="space-y-3">
            <div class="flex flex-col sm:flex-row gap-3">
              <input
                v-model="sourceUrl"
                type="url"
                placeholder="Paste your website URL (e.g. https://yourbusiness.com)"
                class="flex-1 h-10 px-3.5 rounded-xl bg-black/40 border border-white/[0.1] text-sm text-white placeholder:text-slate-500 focus:outline-none focus:border-emerald-500/60 light:bg-white light:border-slate-300 light:text-slate-900 light:placeholder:text-slate-400"
              />
              <button
                @click="submitUrl"
                :disabled="!sourceUrl.trim() || addingSource"
                class="h-10 px-6 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-xs uppercase tracking-wider transition flex items-center justify-center gap-2 disabled:opacity-50 shrink-0"
              >
                <Loader2 v-if="addingSource" class="w-4 h-4 animate-spin" />
                <Globe v-else class="w-4 h-4" />
                {{ addingSource ? 'Crawling Site...' : 'Add Website' }}
              </button>
            </div>
            <p class="text-xs text-slate-400 light:text-slate-500">
              NexWhat automatically discovers and crawls up to 25 pages across your website (Home, Pricing, Services, Products, About, FAQs &amp; Policies) for complete AI understanding.
            </p>
          </div>

          <!-- Tab 3: Raw Text / Q&A (Zero-friction: paste & save, title auto-generated) -->
          <div v-else class="space-y-3">
            <textarea
              v-model="textContent"
              rows="5"
              placeholder="Paste your FAQs, product catalog details, store timings, pricing tiers, or policies here..."
              class="w-full px-4 py-3 rounded-xl bg-black/40 border border-white/[0.1] text-sm text-white placeholder:text-slate-500 focus:outline-none focus:border-emerald-500/60 light:bg-white light:border-slate-300 light:text-slate-900 light:placeholder:text-slate-400"
            />
            <div class="flex justify-end">
              <button
                @click="submitText"
                :disabled="!textContent.trim() || addingSource"
                class="h-10 px-6 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-xs uppercase tracking-wider transition flex items-center justify-center gap-2 disabled:opacity-50"
              >
                <Loader2 v-if="addingSource" class="w-4 h-4 animate-spin" />
                {{ addingSource ? 'Indexing...' : 'Save Knowledge' }}
              </button>
            </div>
          </div>
        </div>

        <!-- Indexed Documents List -->
        <div class="rounded-2xl bg-[#0e121b] border border-white/[0.08] light:bg-white light:border-slate-200 light:shadow-sm p-5 space-y-4">
          <div class="flex items-center justify-between">
            <h2 class="text-sm font-bold text-white light:text-slate-900 flex items-center gap-2">
              <BookOpen class="w-4 h-4 text-emerald-500" />
              Uploaded Knowledge Sources ({{ documents.length }})
            </h2>
          </div>

          <div v-if="loading" class="py-10 text-center text-xs text-slate-400 light:text-slate-500">
            Loading knowledge sources...
          </div>

          <div
            v-else-if="documents.length === 0"
            class="py-10 text-center border border-dashed border-white/[0.08] light:border-slate-200 rounded-xl text-xs text-slate-400 light:text-slate-500"
          >
            No business documents uploaded yet. Upload your first PDF or paste your FAQs above so your WhatsApp AI Agents answer with your exact business facts.
          </div>

          <div v-else class="space-y-3">
            <div
              v-for="doc in documents"
              :key="doc.id"
              class="p-4 rounded-xl bg-white/[0.02] border border-white/[0.06] light:bg-slate-50/70 light:border-slate-200 flex items-start justify-between gap-4"
            >
              <div class="min-w-0 space-y-1.5">
                <div class="flex items-center gap-2 flex-wrap">
                  <FileText class="w-4 h-4 text-emerald-500 shrink-0" />
                  <span class="text-sm font-semibold text-white light:text-slate-900 truncate">{{ doc.title }}</span>
                  <span class="px-2 py-0.5 rounded text-[10px] font-semibold uppercase bg-white/[0.06] text-slate-300 light:bg-slate-200/80 light:text-slate-700">
                    {{ doc.source_type }}
                  </span>
                  <span
                    :class="[
                      'px-2.5 py-0.5 rounded-full text-[11px] font-semibold',
                      doc.status === 'indexed'
                        ? 'bg-emerald-500/15 text-emerald-300 border border-emerald-500/30 light:bg-emerald-50 light:text-emerald-700 light:border-emerald-200'
                        : 'bg-rose-500/15 text-rose-300 border border-rose-500/30 light:bg-rose-50 light:text-rose-700 light:border-rose-200'
                    ]"
                  >
                    {{ doc.status === 'indexed' ? `Indexed • ${doc.chunk_count} chunks` : doc.status }}
                  </span>
                </div>
                <p v-if="doc.raw_preview" class="text-xs text-slate-400 light:text-slate-600 line-clamp-2 leading-relaxed">
                  {{ doc.raw_preview }}
                </p>
                <div class="text-xs text-slate-500 light:text-slate-500">
                  Size: {{ formatBytes(doc.file_size) }}
                  <span v-if="doc.source_url"> • {{ doc.source_url }}</span>
                </div>
              </div>

              <button
                @click="deleteDoc(doc)"
                class="p-2 rounded-lg text-slate-400 hover:text-rose-500 hover:bg-rose-500/10 light:text-slate-500 light:hover:text-rose-600 light:hover:bg-rose-50 transition shrink-0"
                title="Delete document"
              >
                <Trash2 class="w-4 h-4" />
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Right Column: Live RAG Retrieval Tester -->
      <div class="space-y-4">
        <div class="rounded-2xl bg-[#0e121b] border border-white/[0.08] light:bg-white light:border-slate-200 light:shadow-sm p-5 space-y-4">
          <div class="flex items-center gap-2">
            <Search class="w-4 h-4 text-emerald-500" />
            <h3 class="text-sm font-bold text-white light:text-slate-900">Test Vector RAG Retrieval</h3>
          </div>
          <p class="text-xs text-slate-400 light:text-slate-500 leading-relaxed">
            Ask a real customer question (e.g. "What is the fee structure?" or "What is your refund policy?") to verify which exact PDF chunks your WhatsApp AI Agent will pull.
          </p>

          <form @submit.prevent="runRagSearch" class="space-y-2.5">
            <input
              v-model="searchQuery"
              type="text"
              placeholder="Type a customer question..."
              class="w-full h-10 px-3.5 rounded-xl bg-black/40 border border-white/[0.1] text-sm text-white placeholder:text-slate-500 focus:outline-none focus:border-emerald-500/60 light:bg-white light:border-slate-300 light:text-slate-900 light:placeholder:text-slate-400"
            />
            <button
              type="submit"
              :disabled="!searchQuery.trim() || searching"
              class="w-full h-10 px-4 rounded-xl bg-emerald-500/15 border border-emerald-500/30 text-emerald-300 hover:bg-emerald-500/25 light:bg-emerald-50 light:border-emerald-200 light:text-[#0A4740] light:hover:bg-emerald-100 text-xs font-semibold transition flex items-center justify-center gap-2 disabled:opacity-50"
            >
              <Loader2 v-if="searching" class="w-3.5 h-3.5 animate-spin" />
              <Search v-else class="w-3.5 h-3.5" />
              {{ searching ? 'Searching Vectors...' : 'Test Retrieval' }}
            </button>
          </form>

          <div v-if="hasSearched && !searching" class="space-y-2.5 pt-2">
            <div v-if="searchMatches.length === 0" class="text-xs text-slate-400 light:text-slate-500 p-3 rounded-xl bg-white/[0.02] border border-white/[0.06] light:bg-slate-50 light:border-slate-200">
              No matching chunks found. Upload a PDF or Q&amp;A containing this topic.
            </div>
            <div
              v-for="(m, idx) in searchMatches"
              :key="`${m.document_id}-${m.chunk_index}-${idx}`"
              class="p-3 rounded-xl bg-black/40 border border-white/[0.08] light:bg-slate-50 light:border-slate-200 space-y-1.5"
            >
              <div class="flex items-center justify-between gap-2">
                <span class="text-xs font-semibold text-emerald-300 light:text-[#0A4740] truncate">{{ m.document_title }}</span>
                <span class="text-[11px] font-semibold px-2 py-0.5 rounded bg-emerald-500/15 text-emerald-300 light:bg-emerald-100 light:text-emerald-800 shrink-0">
                  {{ Math.round(m.score * 100) }}% match
                </span>
              </div>
              <p class="text-xs text-slate-300 light:text-slate-700 leading-relaxed whitespace-pre-line">
                {{ m.content }}
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

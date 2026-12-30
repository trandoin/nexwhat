<script setup lang="ts">
import { ref, onMounted } from 'vue'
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
const uploadTitle = ref('')
const uploading = ref(false)
const dragActive = ref(false)

// URL / Text state
const urlTitle = ref('')
const sourceUrl = ref('')
const maxPages = ref(8)
const textTitle = ref('')
const textContent = ref('')
const addingSource = ref(false)

// Feedback banner
const toast = ref<{ type: 'success' | 'error'; message: string } | null>(null)

// RAG Search test
const searchQuery = ref('')
const searching = ref(false)
const searchMatches = ref<RAGSearchMatch[]>([])
const hasSearched = ref(false)

async function loadDocuments() {
  loading.value = true
  try {
    const resp = await knowledgeRagService.list()
    const payload = (resp.data as any)?.data || resp.data
    documents.value = payload?.documents || []
    totalChunks.value = payload?.total_chunks || 0
  } catch (err: any) {
    toast.value = { type: 'error', message: err?.response?.data?.message || 'Failed to load knowledge documents' }
  } finally {
    loading.value = false
  }
}

function handleFileInput(e: Event) {
  const input = e.target as HTMLInputElement
  const f = input.files?.[0]
  if (f) {
    selectedFile.value = f
    if (!uploadTitle.value) {
      uploadTitle.value = f.name.replace(/\.[^.]+$/, '')
    }
  }
}

function handleDrop(e: DragEvent) {
  dragActive.value = false
  const f = e.dataTransfer?.files?.[0]
  if (f) {
    selectedFile.value = f
    if (!uploadTitle.value) {
      uploadTitle.value = f.name.replace(/\.[^.]+$/, '')
    }
  }
}

async function submitUpload() {
  if (!selectedFile.value) return
  uploading.value = true
  toast.value = null
  try {
    await knowledgeRagService.upload(selectedFile.value, uploadTitle.value.trim() || undefined)
    toast.value = { type: 'success', message: `"${selectedFile.value.name}" extracted, chunked, and indexed into your business Vector RAG database.` }
    selectedFile.value = null
    uploadTitle.value = ''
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
    await knowledgeRagService.addSource({
      source_type: 'url',
      title: urlTitle.value.trim() || sourceUrl.value.trim(),
      source_url: sourceUrl.value.trim(),
      max_pages: maxPages.value
    })
    toast.value = { type: 'success', message: `Website crawled (up to ${maxPages.value} pages via Jina Reader + Sitemap) and indexed into your Vector RAG database.` }
    urlTitle.value = ''
    sourceUrl.value = ''
    await loadDocuments()
  } catch (err: any) {
    toast.value = { type: 'error', message: err?.response?.data?.message || 'Failed to scrape URL' }
  } finally {
    addingSource.value = false
  }
}

async function submitText() {
  if (!textContent.value.trim()) return
  addingSource.value = true
  toast.value = null
  try {
    await knowledgeRagService.addSource({
      source_type: 'text',
      title: textTitle.value.trim() || 'Business Q&A / Policy',
      content: textContent.value.trim()
    })
    toast.value = { type: 'success', message: 'Business knowledge saved and embedded into your Vector RAG database.' }
    textTitle.value = ''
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

onMounted(loadDocuments)
</script>

<template>
  <div class="p-6 max-w-7xl mx-auto space-y-6">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <div class="inline-flex items-center gap-2 px-2.5 py-1 rounded-full bg-emerald-500/10 border border-emerald-500/20 text-emerald-400 text-[11px] font-mono uppercase tracking-wider mb-2">
          <Database class="w-3.5 h-3.5" />
          Per-Business Vector RAG
        </div>
        <h1 class="text-2xl font-bold text-white tracking-tight">Business Knowledge Base</h1>
        <p class="text-sm text-slate-400 mt-1">
          Upload your brochures, PDF price lists, catalogs, website URLs, or FAQs. Your WhatsApp AI Agents automatically retrieve exact facts from these documents instead of giving generic replies.
        </p>
      </div>

      <div class="flex items-center gap-3 shrink-0">
        <div class="px-4 py-2.5 rounded-xl bg-white/[0.03] border border-white/[0.08] text-right">
          <div class="text-[11px] text-slate-400 uppercase tracking-wider">Indexed Vectors</div>
          <div class="text-lg font-bold text-emerald-400 font-mono">{{ totalChunks }} chunks</div>
        </div>
      </div>
    </div>

    <!-- Toast -->
    <div
      v-if="toast"
      :class="[
        'p-3.5 rounded-xl border text-xs flex items-center gap-2.5',
        toast.type === 'success'
          ? 'bg-emerald-500/10 border-emerald-500/30 text-emerald-300'
          : 'bg-rose-500/10 border-rose-500/30 text-rose-300'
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
        <div class="rounded-2xl bg-[#0e121b] border border-white/[0.08] p-5 space-y-4">
          <div class="flex items-center gap-2 border-b border-white/[0.06] pb-3">
            <button
              @click="activeTab = 'upload'"
              :class="[
                'px-3.5 py-2 rounded-xl text-xs font-semibold flex items-center gap-2 transition',
                activeTab === 'upload'
                  ? 'bg-emerald-500/15 text-emerald-300 border border-emerald-500/30'
                  : 'text-slate-400 hover:text-white hover:bg-white/[0.04]'
              ]"
            >
              <Upload class="w-3.5 h-3.5" />
              Upload PDF / Docs
            </button>
            <button
              @click="activeTab = 'url'"
              :class="[
                'px-3.5 py-2 rounded-xl text-xs font-semibold flex items-center gap-2 transition',
                activeTab === 'url'
                  ? 'bg-emerald-500/15 text-emerald-300 border border-emerald-500/30'
                  : 'text-slate-400 hover:text-white hover:bg-white/[0.04]'
              ]"
            >
              <Globe class="w-3.5 h-3.5" />
              Website URL
            </button>
            <button
              @click="activeTab = 'text'"
              :class="[
                'px-3.5 py-2 rounded-xl text-xs font-semibold flex items-center gap-2 transition',
                activeTab === 'text'
                  ? 'bg-emerald-500/15 text-emerald-300 border border-emerald-500/30'
                  : 'text-slate-400 hover:text-white hover:bg-white/[0.04]'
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
                  ? 'border-emerald-400 bg-emerald-500/10'
                  : 'border-white/[0.12] hover:border-emerald-500/40 bg-white/[0.02]'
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
                <div class="w-12 h-12 rounded-2xl bg-emerald-500/10 border border-emerald-500/20 flex items-center justify-center mx-auto text-emerald-400">
                  <Upload class="w-6 h-6" />
                </div>
                <div class="text-sm font-semibold text-white">
                  {{ selectedFile ? selectedFile.name : 'Drop your PDF brochure, price list, or catalog here' }}
                </div>
                <div class="text-xs text-slate-400">
                  Supports PDF (including scanned PDFs), TXT, Markdown, CSV — up to 15 MB
                </div>
              </label>
            </div>

            <div class="flex flex-col sm:flex-row gap-3">
              <input
                v-model="uploadTitle"
                type="text"
                placeholder="Document title (e.g. 2026 Product Pricing & Brochure)"
                class="flex-1 px-3.5 py-2.5 rounded-xl bg-black/40 border border-white/[0.1] text-sm text-white placeholder:text-slate-500 focus:outline-none focus:border-emerald-500/60"
              />
              <button
                @click="submitUpload"
                :disabled="!selectedFile || uploading"
                class="px-5 py-2.5 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-black font-bold text-xs uppercase tracking-wider transition flex items-center justify-center gap-2 disabled:opacity-50"
              >
                <Loader2 v-if="uploading" class="w-4 h-4 animate-spin" />
                <Sparkles v-else class="w-4 h-4" />
                {{ uploading ? 'Extracting & Embedding...' : 'Index into RAG' }}
              </button>
            </div>
          </div>

          <!-- Tab 2: Website URL -->
          <div v-else-if="activeTab === 'url'" class="space-y-3">
            <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
              <input
                v-model="urlTitle"
                type="text"
                placeholder="Title (e.g. Company Website & Pricing)"
                class="sm:col-span-2 px-3.5 py-2.5 rounded-xl bg-black/40 border border-white/[0.1] text-sm text-white placeholder:text-slate-500 focus:outline-none focus:border-emerald-500/60"
              />
              <select
                v-model.number="maxPages"
                class="px-3.5 py-2.5 rounded-xl bg-black/40 border border-white/[0.1] text-xs text-white focus:outline-none focus:border-emerald-500/60"
              >
                <option :value="1">Single page only</option>
                <option :value="5">Crawl up to 5 pages</option>
                <option :value="8">Crawl up to 8 pages (Recommended)</option>
                <option :value="15">Deep crawl up to 15 pages</option>
              </select>
            </div>
            <div class="flex flex-col sm:flex-row gap-3">
              <input
                v-model="sourceUrl"
                type="url"
                placeholder="https://yourbusiness.com"
                class="flex-1 px-3.5 py-2.5 rounded-xl bg-black/40 border border-white/[0.1] text-sm text-white placeholder:text-slate-500 focus:outline-none focus:border-emerald-500/60"
              />
              <button
                @click="submitUrl"
                :disabled="!sourceUrl.trim() || addingSource"
                class="px-5 py-2.5 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-black font-bold text-xs uppercase tracking-wider transition flex items-center justify-center gap-2 disabled:opacity-50"
              >
                <Loader2 v-if="addingSource" class="w-4 h-4 animate-spin" />
                <Globe v-else class="w-4 h-4" />
                {{ addingSource ? 'Crawling Site...' : 'Crawl & Index' }}
              </button>
            </div>
            <p class="text-[11px] text-slate-400">
              Powered by Jina Reader + Sitemap Discovery — renders React, Next.js, Shopify &amp; WordPress sites into clean Markdown and prioritizes Pricing, Services, About &amp; FAQ pages.
            </p>
          </div>

          <!-- Tab 3: Raw Text / Q&A -->
          <div v-else class="space-y-3">
            <input
              v-model="textTitle"
              type="text"
              placeholder="Title (e.g. Return Policy & Delivery Timings)"
              class="w-full px-3.5 py-2.5 rounded-xl bg-black/40 border border-white/[0.1] text-sm text-white placeholder:text-slate-500 focus:outline-none focus:border-emerald-500/60"
            />
            <textarea
              v-model="textContent"
              rows="5"
              placeholder="Paste your FAQs, product catalog details, store timings, pricing tiers, or policies here..."
              class="w-full px-3.5 py-2.5 rounded-xl bg-black/40 border border-white/[0.1] text-sm text-white placeholder:text-slate-500 focus:outline-none focus:border-emerald-500/60"
            />
            <div class="flex justify-end">
              <button
                @click="submitText"
                :disabled="!textContent.trim() || addingSource"
                class="px-5 py-2.5 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-black font-bold text-xs uppercase tracking-wider transition flex items-center gap-2 disabled:opacity-50"
              >
                <Loader2 v-if="addingSource" class="w-4 h-4 animate-spin" />
                <Sparkles v-else class="w-4 h-4" />
                {{ addingSource ? 'Indexing...' : 'Save & Embed' }}
              </button>
            </div>
          </div>
        </div>

        <!-- Indexed Documents List -->
        <div class="rounded-2xl bg-[#0e121b] border border-white/[0.08] p-5 space-y-4">
          <div class="flex items-center justify-between">
            <h2 class="text-sm font-bold text-white flex items-center gap-2">
              <BookOpen class="w-4 h-4 text-emerald-400" />
              Uploaded Knowledge Sources ({{ documents.length }})
            </h2>
          </div>

          <div v-if="loading" class="py-10 text-center text-xs text-slate-400">
            Loading knowledge sources...
          </div>

          <div
            v-else-if="documents.length === 0"
            class="py-10 text-center border border-dashed border-white/[0.08] rounded-xl text-xs text-slate-400"
          >
            No business documents uploaded yet. Upload your first PDF or paste your FAQs above so your WhatsApp AI Agents answer with your exact business facts.
          </div>

          <div v-else class="space-y-3">
            <div
              v-for="doc in documents"
              :key="doc.id"
              class="p-4 rounded-xl bg-white/[0.02] border border-white/[0.06] flex items-start justify-between gap-4"
            >
              <div class="min-w-0 space-y-1">
                <div class="flex items-center gap-2 flex-wrap">
                  <FileText class="w-4 h-4 text-emerald-400 shrink-0" />
                  <span class="text-sm font-semibold text-white truncate">{{ doc.title }}</span>
                  <span class="px-2 py-0.5 rounded text-[10px] font-mono uppercase bg-white/[0.06] text-slate-300">
                    {{ doc.source_type }}
                  </span>
                  <span
                    :class="[
                      'px-2 py-0.5 rounded-full text-[10px] font-mono font-semibold',
                      doc.status === 'indexed'
                        ? 'bg-emerald-500/15 text-emerald-300 border border-emerald-500/30'
                        : 'bg-rose-500/15 text-rose-300 border border-rose-500/30'
                    ]"
                  >
                    {{ doc.status === 'indexed' ? `Indexed • ${doc.chunk_count} chunks` : doc.status }}
                  </span>
                </div>
                <p v-if="doc.raw_preview" class="text-xs text-slate-400 line-clamp-2">
                  {{ doc.raw_preview }}
                </p>
                <div class="text-[11px] text-slate-500 font-mono">
                  Size: {{ formatBytes(doc.file_size) }}
                  <span v-if="doc.source_url"> • {{ doc.source_url }}</span>
                </div>
              </div>

              <button
                @click="deleteDoc(doc)"
                class="p-2 rounded-lg text-slate-400 hover:text-rose-400 hover:bg-rose-500/10 transition shrink-0"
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
        <div class="rounded-2xl bg-[#0e121b] border border-white/[0.08] p-5 space-y-4">
          <div class="flex items-center gap-2">
            <Search class="w-4 h-4 text-emerald-400" />
            <h3 class="text-sm font-bold text-white">Test Vector RAG Retrieval</h3>
          </div>
          <p class="text-xs text-slate-400 leading-relaxed">
            Ask a real customer question (e.g. "What is the fee structure?" or "What is your refund policy?") to verify which exact PDF chunks your WhatsApp AI Agent will pull.
          </p>

          <form @submit.prevent="runRagSearch" class="space-y-2.5">
            <input
              v-model="searchQuery"
              type="text"
              placeholder="Type a customer question..."
              class="w-full px-3.5 py-2.5 rounded-xl bg-black/40 border border-white/[0.1] text-xs text-white placeholder:text-slate-500 focus:outline-none focus:border-emerald-500/60"
            />
            <button
              type="submit"
              :disabled="!searchQuery.trim() || searching"
              class="w-full py-2.5 px-4 rounded-xl bg-emerald-500/15 border border-emerald-500/30 text-emerald-300 hover:bg-emerald-500/25 text-xs font-bold transition flex items-center justify-center gap-2 disabled:opacity-50"
            >
              <Loader2 v-if="searching" class="w-3.5 h-3.5 animate-spin" />
              <Search v-else class="w-3.5 h-3.5" />
              {{ searching ? 'Searching Vectors...' : 'Test Retrieval' }}
            </button>
          </form>

          <div v-if="hasSearched && !searching" class="space-y-2.5 pt-2">
            <div v-if="searchMatches.length === 0" class="text-xs text-slate-400 p-3 rounded-xl bg-white/[0.02] border border-white/[0.06]">
              No matching chunks found. Upload a PDF or Q&amp;A containing this topic.
            </div>
            <div
              v-for="(m, idx) in searchMatches"
              :key="`${m.document_id}-${m.chunk_index}-${idx}`"
              class="p-3 rounded-xl bg-black/40 border border-white/[0.08] space-y-1.5"
            >
              <div class="flex items-center justify-between gap-2">
                <span class="text-[11px] font-semibold text-emerald-300 truncate">{{ m.document_title }}</span>
                <span class="text-[10px] font-mono px-1.5 py-0.5 rounded bg-emerald-500/15 text-emerald-300">
                  {{ Math.round(m.score * 100) }}% match
                </span>
              </div>
              <p class="text-[11px] text-slate-300 leading-relaxed whitespace-pre-line">
                {{ m.content }}
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

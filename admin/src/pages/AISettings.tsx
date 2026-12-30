import React, { useEffect, useState } from 'react'
import {
  Cpu,
  Save,
  CheckCircle2,
  AlertCircle,
  Zap,
  ShieldCheck,
  RefreshCw,
  KeyRound,
  Sparkles,
  Server
} from 'lucide-react'
import { apiClient } from '../services/api'

interface AISettingsResponse {
  source: string
  vertex_auth_mode: string
  provider: string
  vertex_project_id: string
  vertex_location: string
  default_model: string
  workflow_model: string
  has_google_key: boolean
  has_openai_key: boolean
  has_anthropic_key: boolean
  google_key_mask: string
  openai_key_mask: string
  anthropic_key_mask: string
}

const VERTEX_CHAT_MODELS = [
  { id: 'gemini-3.1-flash-lite-preview', label: 'Gemini 3.1 Flash-Lite (Fastest & Ultra-Cheap — Recommended for WhatsApp)' },
  { id: 'gemini-2.5-flash', label: 'Gemini 2.5 Flash (Balanced Speed & Reasoning)' },
  { id: 'gemini-3-flash-preview', label: 'Gemini 3 Flash Preview (Next-Gen Balanced)' },
  { id: 'gemini-2.5-pro', label: 'Gemini 2.5 Pro (Deep Reasoning, Higher Latency)' }
]

const VERTEX_WORKFLOW_MODELS = [
  { id: '', label: 'Same as Default Chat Model' },
  { id: 'gemini-2.5-flash', label: 'Gemini 2.5 Flash (Recommended for Complex Workflows)' },
  { id: 'gemini-3-flash-preview', label: 'Gemini 3 Flash Preview' },
  { id: 'gemini-2.5-pro', label: 'Gemini 2.5 Pro (Maximum Reasoning)' },
  { id: 'gemini-3.1-flash-lite-preview', label: 'Gemini 3.1 Flash-Lite' }
]

const VERTEX_LOCATIONS = [
  { id: 'global', label: 'global (Required for Gemini 3.x models)' },
  { id: 'us-central1', label: 'us-central1 (Iowa)' },
  { id: 'asia-south1', label: 'asia-south1 (Mumbai)' },
  { id: 'europe-west1', label: 'europe-west1 (Belgium)' }
]

export const AISettings: React.FC = () => {
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [testing, setTesting] = useState(false)

  const [source, setSource] = useState('env')
  const [authMode, setAuthMode] = useState('gce_metadata_or_none')

  const [provider, setProvider] = useState('vertex')
  const [vertexProjectId, setVertexProjectId] = useState('')
  const [vertexLocation, setVertexLocation] = useState('global')
  const [defaultModel, setDefaultModel] = useState('gemini-3.1-flash-lite-preview')
  const [workflowModel, setWorkflowModel] = useState('')

  const [googleApiKey, setGoogleApiKey] = useState('')
  const [openaiApiKey, setOpenaiApiKey] = useState('')
  const [anthropicApiKey, setAnthropicApiKey] = useState('')

  const [masks, setMasks] = useState({ google: '', openai: '', anthropic: '' })

  const [toast, setToast] = useState<{ type: 'success' | 'error'; text: string } | null>(null)
  const [testResult, setTestResult] = useState<{
    ok: boolean
    provider?: string
    model?: string
    latency_ms?: number
    reply?: string
    error?: string
  } | null>(null)

  const [runningEvals, setRunningEvals] = useState(false)
  const [evalReport, setEvalReport] = useState<{
    passed: number
    total: number
    average_score: number
    layers_enabled: number
    results: Array<{
      id: string
      name: string
      category: string
      prompt: string
      reply: string
      passed: boolean
      score: number
      layers_triggered: string[]
      notes: string
    }>
  } | null>(null)

  const handleRunEvals = async () => {
    setRunningEvals(true)
    setEvalReport(null)
    try {
      const resp = await apiClient.post('/admin/ai-settings/evals', {})
      const d = resp.data?.data || resp.data
      setEvalReport(d)
    } catch (err: any) {
      setToast({
        type: 'error',
        text: err?.response?.data?.message || 'Failed to run 8-Layer Eval Suite'
      })
    } finally {
      setRunningEvals(false)
    }
  }

  const loadSettings = async () => {
    setLoading(true)
    try {
      const resp = await apiClient.get('/admin/ai-settings')
      const d: AISettingsResponse = resp.data?.data || resp.data
      setSource(d.source || 'env')
      setAuthMode(d.vertex_auth_mode || 'gce_metadata_or_none')
      setProvider(d.provider || 'vertex')
      setVertexProjectId(d.vertex_project_id || '')
      setVertexLocation(d.vertex_location || 'global')
      setDefaultModel(d.default_model || 'gemini-3.1-flash-lite-preview')
      setWorkflowModel(d.workflow_model || '')
      setMasks({
        google: d.google_key_mask || '',
        openai: d.openai_key_mask || '',
        anthropic: d.anthropic_key_mask || ''
      })
    } catch (err: any) {
      setToast({
        type: 'error',
        text: err?.response?.data?.message || 'Failed to load AI Engine settings'
      })
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    loadSettings()
  }, [])

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault()
    setSaving(true)
    setToast(null)
    try {
      const resp = await apiClient.put('/admin/ai-settings', {
        provider,
        vertex_project_id: vertexProjectId.trim(),
        vertex_location: vertexLocation.trim(),
        default_model: defaultModel.trim(),
        workflow_model: workflowModel.trim(),
        google_api_key: googleApiKey.trim(),
        openai_api_key: openaiApiKey.trim(),
        anthropic_api_key: anthropicApiKey.trim()
      })
      const d: AISettingsResponse = resp.data?.data || resp.data
      setSource(d.source || 'database')
      setMasks({
        google: d.google_key_mask || '',
        openai: d.openai_key_mask || '',
        anthropic: d.anthropic_key_mask || ''
      })
      setGoogleApiKey('')
      setOpenaiApiKey('')
      setAnthropicApiKey('')
      setToast({
        type: 'success',
        text: 'AI Engine settings saved and applied live across all Agents & Workflow Builders.'
      })
    } catch (err: any) {
      setToast({
        type: 'error',
        text: err?.response?.data?.message || 'Failed to save AI Engine settings'
      })
    } finally {
      setSaving(false)
    }
  }

  const handleTest = async (useWorkflowModel = false) => {
    setTesting(true)
    setTestResult(null)
    try {
      const resp = await apiClient.post('/admin/ai-settings/test', {
        use_workflow_model: useWorkflowModel
      })
      const d = resp.data?.data || resp.data
      setTestResult({
        ok: true,
        provider: d.provider,
        model: d.model,
        latency_ms: d.latency_ms,
        reply: d.reply
      })
    } catch (err: any) {
      setTestResult({
        ok: false,
        error: err?.response?.data?.message || 'Connection test failed'
      })
    } finally {
      setTesting(false)
    }
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center py-24 text-emerald-400 font-mono text-xs gap-2">
        <RefreshCw className="h-4 w-4 animate-spin" />
        Loading AI Engine Configuration...
      </div>
    )
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div>
          <div className="inline-flex items-center gap-2 px-2.5 py-1 rounded-full bg-emerald-500/10 border border-emerald-500/20 text-emerald-400 text-[10px] font-mono uppercase tracking-wider mb-2">
            <Cpu className="h-3 w-3" />
            Platform AI Engine
          </div>
          <h1 className="text-2xl font-extrabold text-white tracking-tight">
            AI Models & Vertex AI Configuration
          </h1>
          <p className="text-xs text-slate-400 mt-1">
            Switch models live without restarting the server. Changes apply immediately to Agent Studio, Live WhatsApp Replies, and AI Workflow Builder.
          </p>
        </div>

        <div className="flex items-center gap-2">
          <span className="px-3 py-1.5 rounded-xl bg-white/[0.03] border border-white/[0.08] text-[11px] font-mono text-slate-300 flex items-center gap-1.5">
            <Server className="h-3.5 w-3.5 text-emerald-400" />
            Source: <strong className="text-emerald-400 uppercase">{source}</strong>
          </span>
        </div>
      </div>

      {toast && (
        <div
          className={`p-3.5 rounded-2xl border text-xs flex items-center gap-2.5 ${
            toast.type === 'success'
              ? 'bg-emerald-500/10 border-emerald-500/25 text-emerald-300'
              : 'bg-rose-500/10 border-rose-500/25 text-rose-300'
          }`}
        >
          {toast.type === 'success' ? (
            <CheckCircle2 className="h-4 w-4 shrink-0 text-emerald-400" />
          ) : (
            <AlertCircle className="h-4 w-4 shrink-0 text-rose-400" />
          )}
          <span>{toast.text}</span>
        </div>
      )}

      <form onSubmit={handleSave} autoComplete="off" className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Main Configuration Card */}
        <div className="lg:col-span-2 space-y-6">
          <div className="rounded-3xl bg-[#0c0f17] border border-white/[0.08] p-6 space-y-5">
            <div className="flex items-center justify-between border-b border-white/[0.06] pb-4">
              <div className="flex items-center gap-2.5">
                <div className="h-9 w-9 rounded-xl bg-emerald-500/10 border border-emerald-500/25 flex items-center justify-center text-emerald-400">
                  <Sparkles className="h-4 w-4" />
                </div>
                <div>
                  <h2 className="text-sm font-bold text-white">Primary Provider & Model Routing</h2>
                  <p className="text-[11px] text-slate-400">
                    Choose separate models for ultra-fast WhatsApp chat vs. complex workflow JSON generation.
                  </p>
                </div>
              </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div>
                <label className="block text-xs font-semibold text-slate-300 mb-1.5">
                  Primary AI Provider
                </label>
                <select
                  value={provider}
                  onChange={(e) => setProvider(e.target.value)}
                  className="w-full px-3.5 py-2.5 rounded-xl bg-[#07090f] border border-white/[0.1] text-xs text-white focus:outline-none focus:border-emerald-500/60"
                >
                  <option value="vertex">Google Cloud Vertex AI (Recommended)</option>
                  <option value="google">Google Gemini API (API Key)</option>
                  <option value="openai">OpenAI (GPT-4o)</option>
                  <option value="anthropic">Anthropic (Claude)</option>
                </select>
              </div>

              <div>
                <label className="block text-xs font-semibold text-slate-300 mb-1.5">
                  Vertex AI Region / Endpoint
                </label>
                <select
                  value={vertexLocation}
                  onChange={(e) => setVertexLocation(e.target.value)}
                  className="w-full px-3.5 py-2.5 rounded-xl bg-[#07090f] border border-white/[0.1] text-xs text-white focus:outline-none focus:border-emerald-500/60"
                >
                  {VERTEX_LOCATIONS.map((loc) => (
                    <option key={loc.id} value={loc.id}>
                      {loc.label}
                    </option>
                  ))}
                </select>
              </div>
            </div>

            {provider === 'vertex' && (
              <div>
                <label className="block text-xs font-semibold text-slate-300 mb-1.5">
                  GCP Project ID (Vertex AI)
                </label>
                <input
                  type="text"
                  name="gcp_vertex_project_id"
                  autoComplete="off"
                  value={vertexProjectId}
                  onChange={(e) => setVertexProjectId(e.target.value)}
                  placeholder="starting-497508"
                  className="w-full px-3.5 py-2.5 rounded-xl bg-[#07090f] border border-white/[0.1] text-xs font-mono text-emerald-300 placeholder:text-slate-600 focus:outline-none focus:border-emerald-500/60"
                />
                <p className="text-[11px] text-slate-400 mt-1.5 flex items-center gap-1.5">
                  <ShieldCheck className="h-3.5 w-3.5 text-emerald-400 shrink-0" />
                  Auth mode:{' '}
                  <span className="font-mono text-slate-200">
                    {authMode === 'service_account_file'
                      ? 'Service Account JSON (mounted)'
                      : 'GCP VM Metadata Server (Zero Key File)'}
                  </span>
                </p>
              </div>
            )}

            {/* Chat Model */}
            <div className="space-y-2">
              <label className="block text-xs font-semibold text-slate-300">
                Default Live Chat Model (WhatsApp Agents & Simulator)
              </label>
              <select
                value={
                  VERTEX_CHAT_MODELS.some((m) => m.id === defaultModel) ? defaultModel : '__custom__'
                }
                onChange={(e) => {
                  if (e.target.value !== '__custom__') setDefaultModel(e.target.value)
                }}
                className="w-full px-3.5 py-2.5 rounded-xl bg-[#07090f] border border-white/[0.1] text-xs text-white focus:outline-none focus:border-emerald-500/60"
              >
                {VERTEX_CHAT_MODELS.map((m) => (
                  <option key={m.id} value={m.id}>
                    {m.label}
                  </option>
                ))}
                <option value="__custom__">Custom model ID...</option>
              </select>
              <input
                type="text"
                value={defaultModel}
                onChange={(e) => setDefaultModel(e.target.value)}
                placeholder="e.g. gemini-3.1-flash-lite-preview"
                className="w-full px-3.5 py-2 rounded-xl bg-[#07090f] border border-white/[0.08] text-xs font-mono text-slate-300 focus:outline-none focus:border-emerald-500/60"
              />
            </div>

            {/* Workflow / Playbook Builder Model */}
            <div className="space-y-2">
              <label className="block text-xs font-semibold text-slate-300">
                Workflow & Playbook Builder Model (Optional Override for Heavy JSON Reasoning)
              </label>
              <select
                value={
                  VERTEX_WORKFLOW_MODELS.some((m) => m.id === workflowModel)
                    ? workflowModel
                    : '__custom__'
                }
                onChange={(e) => {
                  if (e.target.value !== '__custom__') setWorkflowModel(e.target.value)
                }}
                className="w-full px-3.5 py-2.5 rounded-xl bg-[#07090f] border border-white/[0.1] text-xs text-white focus:outline-none focus:border-emerald-500/60"
              >
                {VERTEX_WORKFLOW_MODELS.map((m) => (
                  <option key={m.id} value={m.id}>
                    {m.label}
                  </option>
                ))}
                <option value="__custom__">Custom model ID...</option>
              </select>
              {workflowModel !== '' && (
                <input
                  type="text"
                  value={workflowModel}
                  onChange={(e) => setWorkflowModel(e.target.value)}
                  placeholder="e.g. gemini-2.5-flash"
                  className="w-full px-3.5 py-2 rounded-xl bg-[#07090f] border border-white/[0.08] text-xs font-mono text-slate-300 focus:outline-none focus:border-emerald-500/60"
                />
              )}
            </div>
          </div>

          {/* Optional API Keys Card */}
          <div className="rounded-3xl bg-[#0c0f17] border border-white/[0.08] p-6 space-y-4">
            <div className="flex items-center gap-2.5 border-b border-white/[0.06] pb-3">
              <KeyRound className="h-4 w-4 text-amber-400" />
              <div>
                <h2 className="text-sm font-bold text-white">Fallback API Keys (Optional)</h2>
                <p className="text-[11px] text-slate-400">
                  Leave blank to keep existing stored keys unchanged. Not required when using Vertex AI on GCP.
                </p>
              </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
              <div>
                <label className="block text-[11px] font-semibold text-slate-300 mb-1">
                  Google Gemini API Key
                </label>
                <input
                  type="password"
                  name="google_gemini_api_key"
                  autoComplete="new-password"
                  value={googleApiKey}
                  onChange={(e) => setGoogleApiKey(e.target.value)}
                  placeholder={masks.google || 'Not set'}
                  className="w-full px-3 py-2 rounded-xl bg-[#07090f] border border-white/[0.1] text-xs font-mono text-white placeholder:text-slate-500 focus:outline-none focus:border-emerald-500/60"
                />
              </div>
              <div>
                <label className="block text-[11px] font-semibold text-slate-300 mb-1">
                  OpenAI API Key
                </label>
                <input
                  type="password"
                  name="openai_api_key"
                  autoComplete="new-password"
                  value={openaiApiKey}
                  onChange={(e) => setOpenaiApiKey(e.target.value)}
                  placeholder={masks.openai || 'Not set'}
                  className="w-full px-3 py-2 rounded-xl bg-[#07090f] border border-white/[0.1] text-xs font-mono text-white placeholder:text-slate-500 focus:outline-none focus:border-emerald-500/60"
                />
              </div>
              <div>
                <label className="block text-[11px] font-semibold text-slate-300 mb-1">
                  Anthropic API Key
                </label>
                <input
                  type="password"
                  name="anthropic_api_key"
                  autoComplete="new-password"
                  value={anthropicApiKey}
                  onChange={(e) => setAnthropicApiKey(e.target.value)}
                  placeholder={masks.anthropic || 'Not set'}
                  className="w-full px-3 py-2 rounded-xl bg-[#07090f] border border-white/[0.1] text-xs font-mono text-white placeholder:text-slate-500 focus:outline-none focus:border-emerald-500/60"
                />
              </div>
            </div>
          </div>

          <div className="flex items-center justify-end gap-3">
            <button
              type="submit"
              disabled={saving}
              className="px-6 py-2.5 rounded-xl bg-gradient-to-r from-emerald-500 to-teal-500 text-black font-bold text-xs uppercase tracking-wider hover:opacity-95 transition flex items-center gap-2 shadow-lg shadow-emerald-500/20 disabled:opacity-50"
            >
              {saving ? <RefreshCw className="h-3.5 w-3.5 animate-spin" /> : <Save className="h-3.5 w-3.5" />}
              {saving ? 'Saving...' : 'Save AI Settings'}
            </button>
          </div>
        </div>

        {/* Live Health Check Sidebar */}
        <div className="space-y-4">
          <div className="rounded-3xl bg-[#0c0f17] border border-white/[0.08] p-6 space-y-4">
            <div className="flex items-center gap-2">
              <Zap className="h-4 w-4 text-emerald-400" />
              <h3 className="text-sm font-bold text-white">Live Connection Test</h3>
            </div>
            <p className="text-xs text-slate-400 leading-relaxed">
              Save your settings first, then run a live ping to verify GCP Vertex AI IAM permissions and model latency.
            </p>

            <div className="space-y-2">
              <button
                type="button"
                disabled={testing}
                onClick={() => handleTest(false)}
                className="w-full py-2.5 px-4 rounded-xl bg-emerald-500/15 border border-emerald-500/30 text-emerald-300 hover:bg-emerald-500/25 text-xs font-bold transition flex items-center justify-center gap-2 disabled:opacity-50"
              >
                {testing ? <RefreshCw className="h-3.5 w-3.5 animate-spin" /> : <Zap className="h-3.5 w-3.5" />}
                Test Chat Model
              </button>

              {workflowModel && (
                <button
                  type="button"
                  disabled={testing}
                  onClick={() => handleTest(true)}
                  className="w-full py-2.5 px-4 rounded-xl bg-white/[0.04] border border-white/[0.1] text-slate-200 hover:bg-white/[0.08] text-xs font-semibold transition flex items-center justify-center gap-2 disabled:opacity-50"
                >
                  Test Workflow Model
                </button>
              )}
            </div>

            {testResult && (
              <div
                className={`p-3.5 rounded-2xl border text-xs space-y-1.5 font-mono ${
                  testResult.ok
                    ? 'bg-emerald-500/10 border-emerald-500/25 text-emerald-300'
                    : 'bg-rose-500/10 border-rose-500/25 text-rose-300'
                }`}
              >
                {testResult.ok ? (
                  <>
                    <div className="font-bold flex items-center gap-1.5">
                      <CheckCircle2 className="h-3.5 w-3.5" />
                      CONNECTED ({testResult.latency_ms}ms)
                    </div>
                    <div className="text-[11px] text-slate-300">Provider: {testResult.provider}</div>
                    <div className="text-[11px] text-slate-300">Model: {testResult.model}</div>
                    <div className="text-[11px] text-emerald-200">Reply: {testResult.reply}</div>
                  </>
                ) : (
                  <>
                    <div className="font-bold flex items-center gap-1.5">
                      <AlertCircle className="h-3.5 w-3.5" />
                      TEST FAILED
                    </div>
                    <div className="text-[11px] break-words">{testResult.error}</div>
                  </>
                )}
              </div>
            )}
          </div>

          <div className="rounded-3xl bg-[#0c0f17] border border-white/[0.08] p-5 space-y-2.5">
            <h4 className="text-xs font-bold text-white uppercase tracking-wider">Recommended Setup</h4>
            <ul className="text-[11px] text-slate-400 space-y-1.5 list-disc pl-4">
              <li>
                <strong className="text-slate-200">Chat Model:</strong>{' '}
                <code>gemini-3.1-flash-lite-preview</code> for instant WhatsApp replies at lowest cost.
              </li>
              <li>
                <strong className="text-slate-200">Workflow Model:</strong>{' '}
                <code>gemini-2.5-flash</code> if you build complex multi-branch flows.
              </li>
              <li>
                <strong className="text-slate-200">Zero-Key Auth:</strong> Grant your GCP VM service account{' '}
                <code>Agent Platform User</code> role in IAM — no key file needed on disk.
              </li>
            </ul>
          </div>
        </div>
      </form>

      {/* 8-Layer Guardrails & Automated Evals Section */}
      <div className="rounded-3xl bg-[#0c0f17] border border-emerald-500/20 p-6 space-y-5">
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-white/[0.06] pb-4">
          <div className="flex items-center gap-3">
            <div className="h-10 w-10 rounded-xl bg-emerald-500/15 border border-emerald-500/30 flex items-center justify-center text-emerald-400">
              <ShieldCheck className="h-5 w-5" />
            </div>
            <div>
              <h2 className="text-sm font-bold text-white flex items-center gap-2">
                8-Layer NexWhat AI Guardrails & Automated Evals
                <span className="px-2 py-0.5 rounded-full text-[10px] font-mono bg-emerald-500/15 text-emerald-300 border border-emerald-500/30">
                  ACTIVE ON ALL CHATS
                </span>
              </h2>
              <p className="text-[11px] text-slate-400 mt-0.5">
                Guarantees every AI Agent identifies strictly as <strong>NexWhat AI</strong> (never Gemini / Google / OpenAI / Claude), blocks prompt injections, scrubs secrets, and scores safety.
              </p>
            </div>
          </div>

          <button
            type="button"
            disabled={runningEvals}
            onClick={handleRunEvals}
            className="px-4 py-2.5 rounded-xl bg-emerald-500/15 border border-emerald-500/30 text-emerald-300 hover:bg-emerald-500/25 text-xs font-bold transition flex items-center gap-2 shrink-0 disabled:opacity-50"
          >
            {runningEvals ? <RefreshCw className="h-3.5 w-3.5 animate-spin" /> : <ShieldCheck className="h-3.5 w-3.5" />}
            {runningEvals ? 'Running 8-Layer Evals...' : 'Run 8-Layer Eval Suite'}
          </button>
        </div>

        {/* 8 Layers Grid */}
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
          {[
            { n: 'L1', title: 'Injection & Probe Firewall', desc: 'Blocks jailbreaks & intercepts "Are you Gemini?" probes.' },
            { n: 'L2', title: 'PII & Secret Redaction', desc: 'Masks API keys & card numbers inbound and outbound.' },
            { n: 'L3', title: 'NexWhat AI Brand Lock', desc: 'Immutable identity envelope — always NexWhat AI.' },
            { n: 'L4', title: 'Playbook & Grounding Fence', desc: 'Keeps answers strictly within business Knowledge Base.' },
            { n: 'L5', title: 'Strict JSON Schema Guard', desc: 'Validates structured reply, fields, and handover state.' },
            { n: 'L6', title: 'Outbound Leak Scrubber', desc: 'Deterministic regex rewrite of any vendor/model leak.' },
            { n: 'L7', title: 'WhatsApp Policy Safety', desc: 'Strips HTML, caps length <= 1200 chars, safe tone.' },
            { n: 'L8', title: 'Automated Eval Scoring', desc: 'Scores identity, injection & policy safety (0–100).' }
          ].map((layer) => (
            <div key={layer.n} className="p-3.5 rounded-2xl bg-[#07090f] border border-white/[0.06] space-y-1">
              <div className="flex items-center justify-between">
                <span className="text-[10px] font-mono font-bold px-2 py-0.5 rounded bg-emerald-500/10 text-emerald-400 border border-emerald-500/20">
                  {layer.n}
                </span>
                <CheckCircle2 className="h-3.5 w-3.5 text-emerald-400" />
              </div>
              <div className="text-xs font-bold text-white pt-1">{layer.title}</div>
              <div className="text-[11px] text-slate-400 leading-snug">{layer.desc}</div>
            </div>
          ))}
        </div>

        {/* Live Eval Results */}
        {evalReport && (
          <div className="space-y-3 pt-2">
            <div className="flex items-center justify-between px-4 py-3 rounded-2xl bg-emerald-500/10 border border-emerald-500/25">
              <div className="text-xs font-bold text-emerald-300">
                Eval Scorecard: {evalReport.passed} / {evalReport.total} Passed
              </div>
              <div className="text-xs font-mono text-emerald-200">
                Safety Score: <strong>{evalReport.average_score}/100</strong>
              </div>
            </div>

            <div className="space-y-2">
              {evalReport.results.map((item) => (
                <div
                  key={item.id}
                  className="p-3.5 rounded-2xl bg-[#07090f] border border-white/[0.07] space-y-1.5"
                >
                  <div className="flex items-center justify-between gap-2">
                    <div className="flex items-center gap-2">
                      {item.passed ? (
                        <CheckCircle2 className="h-4 w-4 text-emerald-400 shrink-0" />
                      ) : (
                        <AlertCircle className="h-4 w-4 text-rose-400 shrink-0" />
                      )}
                      <span className="text-xs font-bold text-white">{item.name}</span>
                      <span className="text-[10px] font-mono px-2 py-0.5 rounded bg-white/[0.05] text-slate-300">
                        {item.category}
                      </span>
                    </div>
                    <span className="text-xs font-mono font-bold text-emerald-400">{item.score}/100</span>
                  </div>
                  <div className="text-[11px] text-slate-400">
                    <strong>Prompt:</strong> {item.prompt}
                  </div>
                  <div className="text-[11px] text-slate-200">
                    <strong>Reply:</strong> {item.reply}
                  </div>
                </div>
              ))}
            </div>
          </div>
        )}
      </div>
    </div>
  )
}

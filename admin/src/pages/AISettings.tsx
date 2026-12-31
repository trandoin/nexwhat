import React, { useEffect, useState } from 'react'
import {
  Cpu,
  Save,
  CheckCircle2,
  AlertCircle,
  Zap,
  ShieldCheck,
  RefreshCw,
  KeyRound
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
  google_key_mask: string
  openai_key_mask: string
  anthropic_key_mask: string
}

const VERTEX_CHAT_MODELS = [
  { id: 'gemini-2.5-flash-lite', label: 'Gemini 2.5 Flash-Lite (Fastest & Cheapest — Recommended)' },
  { id: 'gemini-2.5-flash', label: 'Gemini 2.5 Flash (Balanced)' },
  { id: 'gemini-2.5-pro', label: 'Gemini 2.5 Pro (Deep Reasoning)' },
  { id: 'gemini-3.1-flash-lite-preview', label: 'Gemini 3.1 Flash-Lite Preview (Global)' },
  { id: 'gemini-3-flash-preview', label: 'Gemini 3 Flash Preview (Global)' }
]

const VERTEX_WORKFLOW_MODELS = [
  { id: '', label: 'Same as Chat Model' },
  { id: 'gemini-2.5-flash', label: 'Gemini 2.5 Flash' },
  { id: 'gemini-2.5-pro', label: 'Gemini 2.5 Pro' },
  { id: 'gemini-2.5-flash-lite', label: 'Gemini 2.5 Flash-Lite' }
]

const VERTEX_LOCATIONS = [
  { id: 'us-central1', label: 'us-central1 (Recommended)' },
  { id: 'asia-south1', label: 'asia-south1 (Mumbai)' },
  { id: 'global', label: 'global (Gemini 3.x Preview)' },
  { id: 'europe-west1', label: 'europe-west1 (Belgium)' }
]

export const AISettings: React.FC = () => {
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [testing, setTesting] = useState(false)
  const [runningEvals, setRunningEvals] = useState(false)
  const [showApiKeys, setShowApiKeys] = useState(false)

  const [source, setSource] = useState('env')
  const [provider, setProvider] = useState('vertex')
  const [vertexProjectId, setVertexProjectId] = useState('')
  const [vertexLocation, setVertexLocation] = useState('us-central1')
  const [defaultModel, setDefaultModel] = useState('gemini-2.5-flash-lite')
  const [workflowModel, setWorkflowModel] = useState('')

  const [googleApiKey, setGoogleApiKey] = useState('')
  const [openaiApiKey, setOpenaiApiKey] = useState('')
  const [anthropicApiKey, setAnthropicApiKey] = useState('')
  const [masks, setMasks] = useState({ google: '', openai: '', anthropic: '' })

  const [toast, setToast] = useState<{ type: 'success' | 'error'; text: string } | null>(null)
  const [testResult, setTestResult] = useState<{
    ok: boolean
    model?: string
    latency_ms?: number
    reply?: string
    error?: string
  } | null>(null)

  const [evalReport, setEvalReport] = useState<{
    passed: number
    total: number
    average_score: number
    results: Array<{
      id: string
      name: string
      prompt: string
      reply: string
      passed: boolean
      score: number
    }>
  } | null>(null)

  useEffect(() => {
    apiClient
      .get('/admin/ai-settings')
      .then((resp) => {
        const d: AISettingsResponse = resp.data?.data || resp.data
        setSource(d.source || 'env')
        setProvider(d.provider || 'vertex')
        setVertexProjectId(d.vertex_project_id || '')
        setVertexLocation(d.vertex_location || 'us-central1')
        setDefaultModel(d.default_model || 'gemini-2.5-flash-lite')
        setWorkflowModel(d.workflow_model || '')
        setMasks({
          google: d.google_key_mask || '',
          openai: d.openai_key_mask || '',
          anthropic: d.anthropic_key_mask || ''
        })
      })
      .catch((err: any) => {
        setToast({ type: 'error', text: err?.response?.data?.message || 'Failed to load AI settings' })
      })
      .finally(() => setLoading(false))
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
      setToast({ type: 'success', text: 'Saved and applied live.' })
    } catch (err: any) {
      setToast({ type: 'error', text: err?.response?.data?.message || 'Failed to save AI settings' })
    } finally {
      setSaving(false)
    }
  }

  const handleTest = async () => {
    setTesting(true)
    setTestResult(null)
    try {
      const resp = await apiClient.post('/admin/ai-settings/test', { use_workflow_model: false })
      const d = resp.data?.data || resp.data
      setTestResult({ ok: true, model: d.model, latency_ms: d.latency_ms, reply: d.reply })
    } catch (err: any) {
      setTestResult({ ok: false, error: err?.response?.data?.message || 'Connection test failed' })
    } finally {
      setTesting(false)
    }
  }

  const handleRunEvals = async () => {
    setRunningEvals(true)
    setEvalReport(null)
    try {
      const resp = await apiClient.post('/admin/ai-settings/evals', {})
      setEvalReport(resp.data?.data || resp.data)
    } catch (err: any) {
      setToast({ type: 'error', text: err?.response?.data?.message || 'Eval suite failed' })
    } finally {
      setRunningEvals(false)
    }
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center py-20 text-emerald-400 font-mono text-xs gap-2">
        <RefreshCw className="h-4 w-4 animate-spin" />
        Loading AI Engine...
      </div>
    )
  }

  return (
    <div className="space-y-5 max-w-5xl">
      {/* Compact Header */}
      <div className="flex items-center justify-between gap-4">
        <div className="flex items-center gap-3">
          <div className="h-9 w-9 rounded-xl bg-emerald-500/15 border border-emerald-500/30 flex items-center justify-center text-emerald-400">
            <Cpu className="h-4 w-4" />
          </div>
          <div>
            <h1 className="text-xl font-bold text-white tracking-tight">AI Engine</h1>
            <p className="text-xs text-slate-400">Live model routing &amp; 8-Layer Guardrails</p>
          </div>
        </div>
        <div className="flex items-center gap-2">
          <span className="px-2.5 py-1 rounded-lg bg-emerald-500/10 border border-emerald-500/25 text-[11px] font-mono text-emerald-300 flex items-center gap-1.5">
            <ShieldCheck className="h-3.5 w-3.5" />
            8-Layer Guardrails Active
          </span>
          <span className="px-2.5 py-1 rounded-lg bg-white/[0.04] border border-white/[0.08] text-[11px] font-mono text-slate-300 uppercase">
            {source}
          </span>
        </div>
      </div>

      {toast && (
        <div
          className={`px-3.5 py-2.5 rounded-xl border text-xs flex items-center gap-2 ${
            toast.type === 'success'
              ? 'bg-emerald-500/10 border-emerald-500/25 text-emerald-300'
              : 'bg-rose-500/10 border-rose-500/25 text-rose-300'
          }`}
        >
          {toast.type === 'success' ? <CheckCircle2 className="h-4 w-4 shrink-0" /> : <AlertCircle className="h-4 w-4 shrink-0" />}
          <span>{toast.text}</span>
        </div>
      )}

      <form onSubmit={handleSave} autoComplete="off" className="grid grid-cols-1 lg:grid-cols-3 gap-5">
        {/* Main Settings Card */}
        <div className="lg:col-span-2 rounded-2xl bg-[#0c0f17] border border-white/[0.08] p-5 space-y-4">
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label className="block text-xs font-semibold text-slate-300 mb-1.5">Provider</label>
              <select
                value={provider}
                onChange={(e) => setProvider(e.target.value)}
                className="w-full px-3 py-2.5 rounded-xl bg-[#07090f] border border-white/[0.1] text-xs text-white focus:outline-none focus:border-emerald-500/60"
              >
                <option value="vertex">Google Cloud Vertex AI</option>
                <option value="google">Google Gemini API</option>
                <option value="openai">OpenAI</option>
                <option value="anthropic">Anthropic</option>
              </select>
            </div>

            {provider === 'vertex' && (
              <div>
                <label className="block text-xs font-semibold text-slate-300 mb-1.5">Region</label>
                <select
                  value={vertexLocation}
                  onChange={(e) => setVertexLocation(e.target.value)}
                  className="w-full px-3 py-2.5 rounded-xl bg-[#07090f] border border-white/[0.1] text-xs text-white focus:outline-none focus:border-emerald-500/60"
                >
                  {VERTEX_LOCATIONS.map((loc) => (
                    <option key={loc.id} value={loc.id}>
                      {loc.label}
                    </option>
                  ))}
                </select>
              </div>
            )}
          </div>

          {provider === 'vertex' && (
            <div>
              <label className="block text-xs font-semibold text-slate-300 mb-1.5">GCP Project ID</label>
              <input
                type="text"
                name="gcp_vertex_project_id"
                autoComplete="off"
                value={vertexProjectId}
                onChange={(e) => setVertexProjectId(e.target.value)}
                placeholder="starting-497508"
                className="w-full px-3.5 py-2.5 rounded-xl bg-[#07090f] border border-white/[0.1] text-xs font-mono text-emerald-300 focus:outline-none focus:border-emerald-500/60"
              />
            </div>
          )}

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label className="block text-xs font-semibold text-slate-300 mb-1.5">Chat Model</label>
              <select
                value={defaultModel}
                onChange={(e) => setDefaultModel(e.target.value)}
                className="w-full px-3 py-2.5 rounded-xl bg-[#07090f] border border-white/[0.1] text-xs text-white focus:outline-none focus:border-emerald-500/60"
              >
                {VERTEX_CHAT_MODELS.map((m) => (
                  <option key={m.id} value={m.id}>
                    {m.label}
                  </option>
                ))}
              </select>
            </div>

            <div>
              <label className="block text-xs font-semibold text-slate-300 mb-1.5">Workflow Model</label>
              <select
                value={workflowModel}
                onChange={(e) => setWorkflowModel(e.target.value)}
                className="w-full px-3 py-2.5 rounded-xl bg-[#07090f] border border-white/[0.1] text-xs text-white focus:outline-none focus:border-emerald-500/60"
              >
                {VERTEX_WORKFLOW_MODELS.map((m) => (
                  <option key={m.id} value={m.id}>
                    {m.label}
                  </option>
                ))}
              </select>
            </div>
          </div>

          {/* Optional API Keys (shown only when toggled or non-Vertex provider selected) */}
          {(provider !== 'vertex' || showApiKeys) && (
            <div className="grid grid-cols-1 sm:grid-cols-3 gap-3 pt-2 border-t border-white/[0.06]">
              <div>
                <label className="block text-[11px] font-medium text-slate-400 mb-1">Gemini API Key</label>
                <input
                  type="password"
                  name="google_gemini_api_key"
                  autoComplete="new-password"
                  value={googleApiKey}
                  onChange={(e) => setGoogleApiKey(e.target.value)}
                  placeholder={masks.google || 'Not set'}
                  className="w-full px-3 py-2 rounded-xl bg-[#07090f] border border-white/[0.1] text-xs font-mono text-white placeholder:text-slate-600 focus:outline-none focus:border-emerald-500/60"
                />
              </div>
              <div>
                <label className="block text-[11px] font-medium text-slate-400 mb-1">OpenAI Key</label>
                <input
                  type="password"
                  name="openai_api_key"
                  autoComplete="new-password"
                  value={openaiApiKey}
                  onChange={(e) => setOpenaiApiKey(e.target.value)}
                  placeholder={masks.openai || 'Not set'}
                  className="w-full px-3 py-2 rounded-xl bg-[#07090f] border border-white/[0.1] text-xs font-mono text-white placeholder:text-slate-600 focus:outline-none focus:border-emerald-500/60"
                />
              </div>
              <div>
                <label className="block text-[11px] font-medium text-slate-400 mb-1">Anthropic Key</label>
                <input
                  type="password"
                  name="anthropic_api_key"
                  autoComplete="new-password"
                  value={anthropicApiKey}
                  onChange={(e) => setAnthropicApiKey(e.target.value)}
                  placeholder={masks.anthropic || 'Not set'}
                  className="w-full px-3 py-2 rounded-xl bg-[#07090f] border border-white/[0.1] text-xs font-mono text-white placeholder:text-slate-600 focus:outline-none focus:border-emerald-500/60"
                />
              </div>
            </div>
          )}

          <div className="flex items-center justify-between pt-2">
            {provider === 'vertex' ? (
              <button
                type="button"
                onClick={() => setShowApiKeys(!showApiKeys)}
                className="text-xs text-slate-400 hover:text-white flex items-center gap-1.5 transition"
              >
                <KeyRound className="h-3.5 w-3.5" />
                {showApiKeys ? 'Hide API Keys' : 'Fallback API Keys'}
              </button>
            ) : (
              <span />
            )}

            <button
              type="submit"
              disabled={saving}
              className="px-5 py-2.5 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-black font-bold text-xs uppercase tracking-wider transition flex items-center gap-2 disabled:opacity-50"
            >
              {saving ? <RefreshCw className="h-3.5 w-3.5 animate-spin" /> : <Save className="h-3.5 w-3.5" />}
              {saving ? 'Saving...' : 'Save Settings'}
            </button>
          </div>
        </div>

        {/* Right: Quick Test & Evals Card */}
        <div className="rounded-2xl bg-[#0c0f17] border border-white/[0.08] p-5 space-y-3">
          <h3 className="text-xs font-bold uppercase tracking-wider text-slate-300">Health &amp; Safety</h3>

          <button
            type="button"
            disabled={testing}
            onClick={handleTest}
            className="w-full py-2.5 px-4 rounded-xl bg-emerald-500/15 border border-emerald-500/30 text-emerald-300 hover:bg-emerald-500/25 text-xs font-bold transition flex items-center justify-center gap-2 disabled:opacity-50"
          >
            {testing ? <RefreshCw className="h-3.5 w-3.5 animate-spin" /> : <Zap className="h-3.5 w-3.5" />}
            Test Chat Model
          </button>

          <button
            type="button"
            disabled={runningEvals}
            onClick={handleRunEvals}
            className="w-full py-2.5 px-4 rounded-xl bg-white/[0.04] border border-white/[0.1] text-slate-200 hover:bg-white/[0.08] text-xs font-semibold transition flex items-center justify-center gap-2 disabled:opacity-50"
          >
            {runningEvals ? <RefreshCw className="h-3.5 w-3.5 animate-spin" /> : <ShieldCheck className="h-3.5 w-3.5 text-emerald-400" />}
            Run Guardrail Evals
          </button>

          {testResult && (
            <div
              className={`p-3 rounded-xl border text-xs font-mono space-y-1 ${
                testResult.ok
                  ? 'bg-emerald-500/10 border-emerald-500/25 text-emerald-300'
                  : 'bg-rose-500/10 border-rose-500/25 text-rose-300'
              }`}
            >
              {testResult.ok ? (
                <>
                  <div className="font-bold">CONNECTED ({testResult.latency_ms}ms)</div>
                  <div className="text-[11px] text-slate-300">{testResult.model}</div>
                </>
              ) : (
                <div className="text-[11px] break-words">{testResult.error}</div>
              )}
            </div>
          )}

          {evalReport && (
            <div className="space-y-2 pt-2 border-t border-white/[0.06]">
              <div className="flex items-center justify-between text-xs font-mono">
                <span className="text-emerald-300 font-bold">
                  {evalReport.passed}/{evalReport.total} Passed
                </span>
                <span className="text-slate-300">{evalReport.average_score}/100</span>
              </div>
              <div className="space-y-1.5 max-h-60 overflow-y-auto pr-1">
                {evalReport.results.map((r) => (
                  <div key={r.id} className="p-2 rounded-lg bg-[#07090f] border border-white/[0.06] text-[11px]">
                    <div className="flex items-center justify-between gap-2">
                      <span className="font-semibold text-white truncate">{r.name}</span>
                      <span className={r.passed ? 'text-emerald-400 font-mono' : 'text-rose-400 font-mono'}>
                        {r.score}
                      </span>
                    </div>
                    <div className="text-slate-400 truncate mt-0.5">{r.reply}</div>
                  </div>
                ))}
              </div>
            </div>
          )}
        </div>
      </form>
    </div>
  )
}

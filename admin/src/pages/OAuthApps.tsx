import React, { useEffect, useState } from 'react'
import { apiClient } from '../services/api'
import { Plug, Copy, Check, Save, CheckCircle2, XCircle, Globe } from 'lucide-react'

interface ProviderCard {
  id: string
  name: string
  idKey: string
  secretKey: string
  callbacks: string[]
  portalHint: string
}

const PROVIDERS: ProviderCard[] = [
  {
    id: 'google',
    name: 'Google (Calendar, Meet & Sheets)',
    idKey: 'google_oauth_client_id',
    secretKey: 'google_oauth_client_secret',
    callbacks: [
      '/api/integrations/oauth/google_calendar/callback',
      '/api/integrations/oauth/google_sheets/callback'
    ],
    portalHint: 'Google Cloud Console → APIs & Services → Credentials → OAuth Client ID (Web)'
  },
  {
    id: 'microsoft',
    name: 'Microsoft Outlook & Teams',
    idKey: 'microsoft_oauth_client_id',
    secretKey: 'microsoft_oauth_client_secret',
    callbacks: ['/api/integrations/oauth/outlook_calendar/callback'],
    portalHint: 'Azure Portal → App Registrations → Web Redirect URI'
  },
  {
    id: 'shopify',
    name: 'Shopify',
    idKey: 'shopify_api_key',
    secretKey: 'shopify_api_secret',
    callbacks: ['/api/integrations/oauth/shopify/callback'],
    portalHint: 'Shopify Partners → Apps → Client credentials'
  },
  {
    id: 'hubspot',
    name: 'HubSpot CRM',
    idKey: 'hubspot_client_id',
    secretKey: 'hubspot_client_secret',
    callbacks: ['/api/integrations/oauth/hubspot/callback'],
    portalHint: 'HubSpot Developer Account → Apps → Auth'
  },
  {
    id: 'slack',
    name: 'Slack',
    idKey: 'slack_client_id',
    secretKey: 'slack_client_secret',
    callbacks: ['/api/integrations/oauth/slack/callback'],
    portalHint: 'api.slack.com/apps → OAuth & Permissions (incoming-webhook scope)'
  },
  {
    id: 'zoom',
    name: 'Zoom Meetings',
    idKey: 'zoom_client_id',
    secretKey: 'zoom_client_secret',
    callbacks: ['/api/integrations/oauth/zoom/callback'],
    portalHint: 'Zoom App Marketplace → General App (OAuth)'
  }
]

export const OAuthApps: React.FC = () => {
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [settings, setSettings] = useState<Record<string, string>>({})
  const [configured, setConfigured] = useState<Record<string, boolean>>({})
  const [copiedKey, setCopiedKey] = useState<string | null>(null)
  const [banner, setBanner] = useState<{ type: 'ok' | 'err'; text: string } | null>(null)

  const loadSettings = async () => {
    setLoading(true)
    try {
      const res = await apiClient.get('/admin/oauth-settings')
      const payload = res.data?.data || res.data
      setSettings(payload?.settings || {})
      setConfigured(payload?.configured || {})
    } catch {
      setBanner({ type: 'err', text: 'Failed to load OAuth app settings' })
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    loadSettings()
  }, [])

  const handleSave = async () => {
    setSaving(true)
    setBanner(null)
    try {
      const res = await apiClient.put('/admin/oauth-settings', settings)
      const payload = res.data?.data || res.data
      setSettings(payload?.settings || settings)
      setConfigured(payload?.configured || configured)
      setBanner({ type: 'ok', text: 'Platform OAuth Apps saved! All client organizations can now use 1-Click Connect.' })
    } catch (err: any) {
      setBanner({ type: 'err', text: err?.response?.data?.message || 'Failed to save OAuth settings' })
    } finally {
      setSaving(false)
    }
  }

  const copyText = (text: string, key: string) => {
    navigator.clipboard.writeText(text)
    setCopiedKey(key)
    setTimeout(() => setCopiedKey(null), 1800)
  }

  const baseURL = (settings.app_public_url || 'https://nexwhat.nexteir.in').replace(/\/+$/, '')

  return (
    <div className="space-y-6 max-w-5xl">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-white flex items-center gap-2.5">
            <span className="h-9 w-9 rounded-xl bg-emerald-500/15 border border-emerald-500/30 text-emerald-400 flex items-center justify-center">
              <Plug className="h-5 w-5" />
            </span>
            Platform OAuth Apps (1-Click Connect)
          </h1>
          <p className="text-xs text-slate-400 mt-1">
            Configure your OAuth app credentials once here so every customer organization can connect Google, Outlook, Shopify, HubSpot, Slack &amp; Zoom with a single click. (WooCommerce works automatically without setup.)
          </p>
        </div>

        <button
          onClick={handleSave}
          disabled={saving || loading}
          className="inline-flex items-center gap-2 px-5 h-10 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-bold text-xs transition disabled:opacity-50 shrink-0"
        >
          <Save className="h-4 w-4" />
          {saving ? 'Saving...' : 'Save OAuth Apps'}
        </button>
      </div>

      {banner && (
        <div
          className={`p-3.5 rounded-xl text-xs font-medium border ${
            banner.type === 'ok'
              ? 'bg-emerald-500/10 border-emerald-500/30 text-emerald-300'
              : 'bg-rose-500/10 border-rose-500/30 text-rose-300'
          }`}
        >
          {banner.text}
        </div>
      )}

      {/* Public Base URL */}
      <div className="rounded-2xl bg-[#0d111a] border border-white/[0.08] p-5 space-y-2">
        <label className="text-xs font-bold text-white flex items-center gap-2">
          <Globe className="h-4 w-4 text-emerald-400" />
          Public Platform Base URL
        </label>
        <input
          type="text"
          autoComplete="off"
          value={settings.app_public_url || ''}
          onChange={(e) => setSettings({ ...settings, app_public_url: e.target.value })}
          placeholder="https://nexwhat.nexteir.in"
          className="w-full h-10 px-3.5 rounded-xl bg-black/40 border border-white/10 text-xs font-mono text-white focus:outline-none focus:border-emerald-500"
        />
      </div>

      {loading ? (
        <div className="py-12 text-center text-xs text-slate-400">Loading OAuth configuration...</div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          {PROVIDERS.map((p) => {
            const isReady = Boolean(configured[p.idKey] && configured[p.secretKey])
            return (
              <div key={p.id} className="rounded-2xl bg-[#0d111a] border border-white/[0.08] p-5 space-y-4">
                <div className="flex items-start justify-between gap-2">
                  <div>
                    <h3 className="text-sm font-bold text-white">{p.name}</h3>
                    <p className="text-[11px] text-slate-400 mt-0.5">{p.portalHint}</p>
                  </div>
                  <span
                    className={`inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-[10.5px] font-bold shrink-0 ${
                      isReady
                        ? 'bg-emerald-500/15 text-emerald-300 border border-emerald-500/30'
                        : 'bg-white/5 text-slate-400 border border-white/10'
                    }`}
                  >
                    {isReady ? <CheckCircle2 className="h-3 w-3" /> : <XCircle className="h-3 w-3" />}
                    {isReady ? 'Ready' : 'Not Set'}
                  </span>
                </div>

                {/* Redirect URIs */}
                <div className="space-y-1.5">
                  <div className="text-[10.5px] font-semibold uppercase tracking-wider text-slate-400">
                    Redirect URI{p.callbacks.length > 1 ? 's' : ''}
                  </div>
                  {p.callbacks.map((cb) => {
                    const full = baseURL + cb
                    return (
                      <div key={cb} className="flex items-center gap-2 bg-black/40 border border-white/[0.06] rounded-lg px-2.5 py-1.5">
                        <code className="text-[10.5px] text-emerald-300 truncate flex-1">{full}</code>
                        <button
                          type="button"
                          onClick={() => copyText(full, cb)}
                          className="text-slate-400 hover:text-white shrink-0"
                          title="Copy Redirect URI"
                        >
                          {copiedKey === cb ? <Check className="h-3.5 w-3.5 text-emerald-400" /> : <Copy className="h-3.5 w-3.5" />}
                        </button>
                      </div>
                    )
                  })}
                </div>

                <div className="space-y-2.5">
                  <div>
                    <label className="text-[11px] font-semibold text-slate-300 block mb-1">Client ID / API Key</label>
                    <input
                      type="text"
                      autoComplete="off"
                      value={settings[p.idKey] || ''}
                      onChange={(e) => setSettings({ ...settings, [p.idKey]: e.target.value })}
                      placeholder={`Enter ${p.name} Client ID`}
                      className="w-full h-9 px-3 rounded-lg bg-black/40 border border-white/10 text-xs font-mono text-white focus:outline-none focus:border-emerald-500"
                    />
                  </div>
                  <div>
                    <label className="text-[11px] font-semibold text-slate-300 block mb-1">Client Secret</label>
                    <input
                      type="password"
                      autoComplete="new-password"
                      value={settings[p.secretKey] || ''}
                      onChange={(e) => setSettings({ ...settings, [p.secretKey]: e.target.value })}
                      placeholder={`Enter ${p.name} Client Secret`}
                      className="w-full h-9 px-3 rounded-lg bg-black/40 border border-white/10 text-xs font-mono text-white focus:outline-none focus:border-emerald-500"
                    />
                  </div>
                </div>
              </div>
            )
          })}
        </div>
      )}
    </div>
  )
}

<script setup lang="ts">
import { ref, computed } from 'vue'
import { RouterLink } from 'vue-router'
import PublicNavbar from '@/components/layout/PublicNavbar.vue'
import PublicFooter from '@/components/layout/PublicFooter.vue'
import { toast } from 'vue-sonner'
import {
  BookOpen,
  Check,
  Copy,
  Key,
  Webhook,
  ShieldCheck,
  Send,
  FileCode2,
  ArrowRight,
  Clock,
  Image as ImageIcon,
  Layers,
  AlertCircle,
  Terminal,
  Sparkles,
  ExternalLink
} from 'lucide-vue-next'

type CodeLang = 'curl' | 'node' | 'python'

const defaultOrigin =
  typeof window !== 'undefined' && window.location.origin.startsWith('http')
    ? window.location.origin
    : 'https://nexwhat.nexteir.in'

const baseUrl = ref(defaultOrigin)
const activeLang = ref<CodeLang>('curl')
const copiedId = ref<string | null>(null)

const cleanBaseUrl = computed(() => baseUrl.value.trim().replace(/\/+$/, '') || 'https://nexwhat.nexteir.in')

async function copyCode(id: string, text: string) {
  try {
    await navigator.clipboard.writeText(text)
    copiedId.value = id
    toast.success('Copied to clipboard')
    setTimeout(() => {
      if (copiedId.value === id) copiedId.value = null
    }, 1800)
  } catch {
    toast.error('Failed to copy')
  }
}

const tocItems = [
  { id: 'quickstart', label: '1. Quickstart', icon: Sparkles },
  { id: 'auth', label: '2. Auth & Envelopes', icon: Key },
  { id: 'contacts', label: '3. Contacts API', icon: Layers },
  { id: 'messages', label: '4. Send Messages', icon: Send },
  { id: 'templates', label: '5. Templates (24h+)', icon: FileCode2 },
  { id: 'media', label: '6. Media API', icon: ImageIcon },
  { id: 'scheduling', label: '7. Scheduling & Read', icon: Clock },
  { id: 'webhooks', label: '8. Webhooks & HMAC', icon: Webhook },
  { id: 'blueprint', label: '9. SaaS Bot Blueprint', icon: Terminal },
  { id: 'errors', label: '10. Status & Errors', icon: AlertCircle }
]

const webhookEvents = [
  { event: 'message.incoming', desc: 'A customer sent or forwarded a message, button click, image, PDF, or audio to your WhatsApp number.' },
  { event: 'message.sent', desc: 'An agent or API request dispatched an outbound message.' },
  { event: 'message.outgoing', desc: 'Any outbound message including WhatsApp Business echoes.' },
  { event: 'contact.created', desc: 'A new WhatsApp contact messaged in or was created via API.' },
  { event: 'transfer.created', desc: 'A chatbot flow escalated a conversation to the human agent queue.' },
  { event: 'transfer.assigned', desc: 'A queued transfer was picked up or assigned to a support agent.' },
  { event: 'transfer.resumed', desc: 'An agent closed the handoff and resumed automated chatbot handling.' }
]

const errorRows = [
  { code: '200 / 201', meaning: 'Success', tip: 'Payload is wrapped inside { "status": "success", "data": { ... } }.' },
  { code: '400', meaning: 'Bad Request', tip: 'Check required fields (e.g. phone_number, template_name, or missing template params).' },
  { code: '401', meaning: 'Unauthorized', tip: 'Missing, expired, deactivated, or malformed X-API-Key (must start with whm_).' },
  { code: '402', meaning: 'Payment Required', tip: 'Your organization does not have an active subscription plan. Activate a plan in Settings → Billing.' },
  { code: '403', meaning: 'Forbidden', tip: 'The API key owner role lacks permission for this resource, or your plan tier needs an upgrade (API Keys & Webhooks require Pro Max).' },
  { code: '404', meaning: 'Not Found', tip: 'Contact UUID, template name, or message media ID does not exist in your organization.' },
  { code: '429', meaning: 'Rate Limited', tip: 'Exceeded default 200 req/min limit. Back off briefly and retry.' },
  { code: '500', meaning: 'Server Error', tip: 'Check NexWhat server logs or Meta Cloud API error details in the response message.' }
]

const snippets = computed(() => {
  const base = cleanBaseUrl.value
  return {
    contactsSearch: {
      curl: `curl -X GET "${base}/api/contacts?search=919876543210&limit=5" \\
  -H "X-API-Key: whm_YOUR_API_KEY"`,
      node: `const res = await fetch(\`${base}/api/contacts?search=919876543210&limit=5\`, {
  headers: { 'X-API-Key': process.env.NEXWHAT_API_KEY }
});
const { data } = await res.json();
const contact = data?.contacts?.[0];`,
      python: `import os, requests

res = requests.get(
    "${base}/api/contacts",
    params={"search": "919876543210", "limit": 5},
    headers={"X-API-Key": os.environ["NEXWHAT_API_KEY"]},
)
contact = res.json()["data"]["contacts"][0]`
    },
    contactsCreate: {
      curl: `curl -X POST "${base}/api/contacts" \\
  -H "X-API-Key: whm_YOUR_API_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{
    "phone_number": "919876543210",
    "profile_name": "Rohan Sharma",
    "whatsapp_account": "primary"
  }'`,
      node: `const res = await fetch('${base}/api/contacts', {
  method: 'POST',
  headers: {
    'X-API-Key': process.env.NEXWHAT_API_KEY,
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({
    phone_number: '919876543210',
    profile_name: 'Rohan Sharma',
    whatsapp_account: 'primary'
  })
});
const { data } = await res.json();
const contactId = data.id;`,
      python: `res = requests.post(
    "${base}/api/contacts",
    headers={"X-API-Key": os.environ["NEXWHAT_API_KEY"]},
    json={
        "phone_number": "919876543210",
        "profile_name": "Rohan Sharma",
        "whatsapp_account": "primary",
    },
)
contact_id = res.json()["data"]["id"]`
    },
    sendText: {
      curl: `curl -X POST "${base}/api/contacts/{contact_id}/messages" \\
  -H "X-API-Key: whm_YOUR_API_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{
    "type": "text",
    "content": { "body": "Invoice INV-2026-0418 is ready for review." }
  }'`,
      node: `await fetch(\`${base}/api/contacts/\${contactId}/messages\`, {
  method: 'POST',
  headers: {
    'X-API-Key': process.env.NEXWHAT_API_KEY,
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({
    type: 'text',
    content: { body: 'Invoice INV-2026-0418 is ready for review.' }
  })
});`,
      python: `requests.post(
    f"${base}/api/contacts/{contact_id}/messages",
    headers={"X-API-Key": os.environ["NEXWHAT_API_KEY"]},
    json={
        "type": "text",
        "content": {"body": "Invoice INV-2026-0418 is ready for review."},
    },
)`
    },
    sendButtons: {
      curl: `curl -X POST "${base}/api/contacts/{contact_id}/messages" \\
  -H "X-API-Key: whm_YOUR_API_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{
    "type": "interactive",
    "content": { "body": "Draft Invoice INV-0418 for Rs.59,000 ready. Confirm?" },
    "interactive": {
      "type": "button",
      "body": "Draft Invoice INV-0418 for Rs.59,000 ready. Confirm?",
      "buttons": [
        { "id": "confirm:wad_123", "title": "Confirm & Post" },
        { "id": "discard:wad_123", "title": "Discard" }
      ]
    }
  }'`,
      node: `await fetch(\`${base}/api/contacts/\${contactId}/messages\`, {
  method: 'POST',
  headers: {
    'X-API-Key': process.env.NEXWHAT_API_KEY,
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({
    type: 'interactive',
    content: { body: 'Draft Invoice INV-0418 for Rs.59,000 ready. Confirm?' },
    interactive: {
      type: 'button',
      body: 'Draft Invoice INV-0418 for Rs.59,000 ready. Confirm?',
      buttons: [
        { id: 'confirm:wad_123', title: 'Confirm & Post' }, // max 20 chars
        { id: 'discard:wad_123', title: 'Discard' }
      ]
    }
  })
});`,
      python: `requests.post(
    f"${base}/api/contacts/{contact_id}/messages",
    headers={"X-API-Key": os.environ["NEXWHAT_API_KEY"]},
    json={
        "type": "interactive",
        "content": {"body": "Draft Invoice INV-0418 for Rs.59,000 ready. Confirm?"},
        "interactive": {
            "type": "button",
            "body": "Draft Invoice INV-0418 for Rs.59,000 ready. Confirm?",
            "buttons": [
                {"id": "confirm:wad_123", "title": "Confirm & Post"},
                {"id": "discard:wad_123", "title": "Discard"},
            ],
        },
    },
)`
    },
    sendTemplate: {
      curl: `curl -X POST "${base}/api/messages/template" \\
  -H "X-API-Key: whm_YOUR_API_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{
    "phone_number": "919876543210",
    "template_name": "invoice_payment_reminder",
    "template_params": {
      "customer_name": "Apex Interiors",
      "amount": "59,000"
    },
    "header_media_url": "https://cdn.example.com/invoices/INV-0418.pdf",
    "header_media_filename": "INV-0418.pdf"
  }'`,
      node: `// Auto-creates the contact if phone_number is new
await fetch('${base}/api/messages/template', {
  method: 'POST',
  headers: {
    'X-API-Key': process.env.NEXWHAT_API_KEY,
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({
    phone_number: '919876543210',
    template_name: 'invoice_payment_reminder',
    template_params: {
      customer_name: 'Apex Interiors',
      amount: '59,000'
    },
    header_media_url: 'https://cdn.example.com/invoices/INV-0418.pdf',
    header_media_filename: 'INV-0418.pdf'
  })
});`,
      python: `requests.post(
    "${base}/api/messages/template",
    headers={"X-API-Key": os.environ["NEXWHAT_API_KEY"]},
    json={
        "phone_number": "919876543210",
        "template_name": "invoice_payment_reminder",
        "template_params": {"customer_name": "Apex Interiors", "amount": "59,000"},
        "header_media_url": "https://cdn.example.com/invoices/INV-0418.pdf",
        "header_media_filename": "INV-0418.pdf",
    },
)`
    },
    mediaUpload: {
      curl: `curl -X POST "${base}/api/messages/media" \\
  -H "X-API-Key: whm_YOUR_API_KEY" \\
  -F "contact_id={contact_id}" \\
  -F "type=document" \\
  -F "caption=Tax Invoice INV-0418" \\
  -F "file=@./INV-0418.pdf"`,
      node: `const form = new FormData();
form.append('contact_id', contactId);
form.append('type', 'document');
form.append('caption', 'Tax Invoice INV-0418');
form.append('file', new Blob([pdfBytes], { type: 'application/pdf' }), 'INV-0418.pdf');

await fetch('${base}/api/messages/media', {
  method: 'POST',
  headers: { 'X-API-Key': process.env.NEXWHAT_API_KEY },
  body: form
});`,
      python: `with open("INV-0418.pdf", "rb") as f:
    requests.post(
        "${base}/api/messages/media",
        headers={"X-API-Key": os.environ["NEXWHAT_API_KEY"]},
        data={"contact_id": contact_id, "type": "document", "caption": "Tax Invoice INV-0418"},
        files={"file": ("INV-0418.pdf", f, "application/pdf")},
    )`
    },
    mediaDownload: {
      curl: `curl -X GET "${base}/api/media/{message_id}" \\
  -H "X-API-Key: whm_YOUR_API_KEY" \\
  --output attachment.pdf`,
      node: `const mediaRes = await fetch(\`${base}/api/media/\${messageId}\`, {
  headers: { 'X-API-Key': process.env.NEXWHAT_API_KEY }
});
const mimeType = mediaRes.headers.get('content-type') || 'application/octet-stream';
const buffer = Buffer.from(await mediaRes.arrayBuffer());`,
      python: `media = requests.get(
    f"${base}/api/media/{message_id}",
    headers={"X-API-Key": os.environ["NEXWHAT_API_KEY"]},
)
with open("attachment.pdf", "wb") as f:
    f.write(media.content)`
    },
    schedule: {
      curl: `curl -X POST "${base}/api/campaigns/{campaign_id}/schedule" \\
  -H "X-API-Key: whm_YOUR_API_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{
    "scheduled_at": "2026-12-31T09:00:00Z",
    "delay_seconds": 2
  }'`,
      node: `await fetch(\`${base}/api/campaigns/\${campaignId}/schedule\`, {
  method: 'POST',
  headers: {
    'X-API-Key': process.env.NEXWHAT_API_KEY,
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({
    scheduled_at: '2026-12-31T09:00:00Z',
    delay_seconds: 2
  })
});`,
      python: `requests.post(
    f"${base}/api/campaigns/{campaign_id}/schedule",
    headers={"X-API-Key": os.environ["NEXWHAT_API_KEY"]},
    json={"scheduled_at": "2026-12-31T09:00:00Z", "delay_seconds": 2},
)`
    },
    markRead: {
      curl: `curl -X POST "${base}/api/contacts/{contact_id}/mark-read" \\
  -H "X-API-Key: whm_YOUR_API_KEY"`,
      node: `await fetch(\`${base}/api/contacts/\${contactId}/mark-read\`, {
  method: 'POST',
  headers: { 'X-API-Key': process.env.NEXWHAT_API_KEY }
});`,
      python: `requests.post(
    f"${base}/api/contacts/{contact_id}/mark-read",
    headers={"X-API-Key": os.environ["NEXWHAT_API_KEY"]},
)`
    }
  }
})

const webhookPayloadExample = `{
  "event": "message.incoming",
  "timestamp": "2026-12-30T08:15:22Z",
  "data": {
    "message_id": "9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d",
    "contact_id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
    "contact_phone": "919876543210",
    "contact_name": "Rohan Sharma",
    "message_type": "text",
    "content": "Send GST invoice for 2x Brand Packages @ 25000 + 18% GST",
    "whatsapp_account": "primary",
    "direction": "incoming"
  }
}`

const hmacVerifySnippets = {
  node: `import crypto from 'crypto';

export function verifyNexWhatSignature(rawBody, signatureHeader, secret) {
  if (!signatureHeader?.startsWith('sha256=')) return false;
  const expected =
    'sha256=' + crypto.createHmac('sha256', secret).update(rawBody, 'utf8').digest('hex');
  const a = Buffer.from(signatureHeader);
  const b = Buffer.from(expected);
  return a.length === b.length && crypto.timingSafeEqual(a, b);
}`,
  python: `import hashlib, hmac

def verify_nexwhat_signature(raw_body: bytes, signature_header: str, secret: str) -> bool:
    if not signature_header or not signature_header.startswith("sha256="):
        return False
    expected = "sha256=" + hmac.new(secret.encode(), raw_body, hashlib.sha256).hexdigest()
    return hmac.compare_digest(signature_header, expected)`
}

const envelopeExample = `// Success envelope
{
  "status": "success",
  "data": {
    "id": "f47ac10b-58cc-4372-a567-0e02b2c3d479"
  }
}

// Error envelope
{
  "status": "error",
  "message": "Invalid API key"
}`
</script>

<template>
  <div class="min-h-screen bg-[#07090e] text-slate-100 selection:bg-emerald-500 selection:text-white flex flex-col font-sans">
    <PublicNavbar />

    <main class="flex-1 pt-24 pb-20">
      <!-- Hero / Controls -->
      <section class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pb-10 border-b border-white/[0.07]">
        <div class="flex flex-col lg:flex-row lg:items-end justify-between gap-6">
          <div class="max-w-3xl space-y-4">
            <div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-emerald-500/10 border border-emerald-500/20 text-emerald-400 text-xs font-semibold">
              <BookOpen class="h-3.5 w-3.5" />
              <span>Developer Integration Guide</span>
            </div>
            <h1 class="text-3xl sm:text-5xl font-black text-white tracking-tight leading-tight">
              NexWhat API Documentation
            </h1>
            <p class="text-slate-400 text-sm sm:text-base leading-relaxed">
              Connect any 3rd-party platform — billing apps, CRMs, ERPs, or D2C stores — to your WhatsApp Business number using API keys and HMAC-signed webhooks.
            </p>
          </div>

          <!-- Interactive Base URL + Language Switcher -->
          <div class="w-full lg:w-[400px] p-4 rounded-2xl bg-white/[0.03] border border-white/[0.08] space-y-3">
            <div>
              <label for="base-url-input" class="block text-[11px] font-semibold uppercase tracking-wider text-slate-400 mb-1.5">
                Your NexWhat Base URL
              </label>
              <input
                id="base-url-input"
                v-model="baseUrl"
                type="text"
                placeholder="https://nexwhat.nexteir.in"
                class="w-full h-9 px-3 rounded-lg bg-[#0b0f17] border border-white/10 text-xs font-mono text-emerald-300 focus:outline-none focus:border-emerald-500/60"
              />
            </div>
            <div class="flex items-center justify-between gap-2">
              <span class="text-[11px] font-semibold uppercase tracking-wider text-slate-400">Code Language</span>
              <div class="inline-flex p-0.5 rounded-lg bg-[#0b0f17] border border-white/10">
                <button
                  v-for="lang in (['curl', 'node', 'python'] as CodeLang[])"
                  :key="lang"
                  type="button"
                  @click="activeLang = lang"
                  :class="[
                    'px-2.5 py-1 rounded-md text-[11px] font-semibold transition-colors',
                    activeLang === lang
                      ? 'bg-emerald-500 text-slate-950'
                      : 'text-slate-400 hover:text-white'
                  ]"
                >
                  {{ lang === 'curl' ? 'cURL' : lang === 'node' ? 'Node.js' : 'Python' }}
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- Mobile TOC pills -->
        <div class="lg:hidden flex gap-2 overflow-x-auto pt-6 pb-1 no-scrollbar">
          <a
            v-for="item in tocItems"
            :key="item.id"
            :href="`#${item.id}`"
            class="px-3 py-1.5 rounded-full bg-white/[0.04] border border-white/[0.08] text-xs text-slate-300 whitespace-nowrap hover:border-emerald-500/40"
          >
            {{ item.label }}
          </a>
        </div>
      </section>

      <!-- Main Docs Grid -->
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pt-10 flex gap-10">
        <!-- Sticky Sidebar TOC -->
        <aside class="hidden lg:block w-60 shrink-0">
          <nav class="sticky top-24 space-y-1">
            <div class="text-[10.5px] font-bold uppercase tracking-wider text-slate-500 px-3 mb-2">
              On This Page
            </div>
            <a
              v-for="item in tocItems"
              :key="item.id"
              :href="`#${item.id}`"
              class="flex items-center gap-2.5 px-3 py-2 rounded-lg text-xs font-medium text-slate-400 hover:text-emerald-400 hover:bg-white/[0.04] transition-colors"
            >
              <component :is="item.icon" class="h-3.5 w-3.5 opacity-70" />
              <span>{{ item.label }}</span>
            </a>

            <div class="pt-5 mt-5 border-t border-white/[0.07] space-y-2 px-3">
              <RouterLink
                to="/settings/api-keys"
                class="flex items-center justify-between text-xs font-semibold text-emerald-400 hover:text-emerald-300"
              >
                <span>Manage API Keys</span>
                <ExternalLink class="h-3 w-3" />
              </RouterLink>
              <RouterLink
                to="/settings/webhooks"
                class="flex items-center justify-between text-xs font-semibold text-emerald-400 hover:text-emerald-300"
              >
                <span>Configure Webhooks</span>
                <ExternalLink class="h-3 w-3" />
              </RouterLink>
            </div>
          </nav>
        </aside>

        <!-- Content Sections -->
        <div class="flex-1 min-w-0 space-y-14">
          <!-- 1. Quickstart -->
          <section id="quickstart" class="scroll-mt-24 space-y-5">
            <div>
              <h2 class="text-2xl font-bold text-white tracking-tight">1. Quickstart (5-Minute Integration)</h2>
              <p class="text-sm text-slate-400 mt-1">Follow these 4 steps to connect any external app to your NexWhat WhatsApp number.</p>
            </div>
            <div class="grid sm:grid-cols-2 gap-4">
              <div class="p-5 rounded-2xl bg-white/[0.02] border border-white/[0.07] space-y-2">
                <div class="text-xs font-bold text-emerald-400">STEP 01</div>
                <h3 class="text-sm font-bold text-white">Connect WhatsApp Account</h3>
                <p class="text-xs text-slate-400 leading-relaxed">
                  Open <strong class="text-slate-200">Settings → Accounts</strong> and link your Meta WhatsApp Cloud API phone number (via Embedded Signup or manual credentials).
                </p>
              </div>
              <div class="p-5 rounded-2xl bg-white/[0.02] border border-white/[0.07] space-y-2">
                <div class="text-xs font-bold text-emerald-400">STEP 02</div>
                <h3 class="text-sm font-bold text-white">Generate an API Key</h3>
                <p class="text-xs text-slate-400 leading-relaxed">
                  Go to <strong class="text-slate-200">Settings → API Keys</strong> and create a key (<code class="text-emerald-300">whm_...</code>). Copy it once — keys are bcrypt-hashed and cannot be viewed again.
                </p>
              </div>
              <div class="p-5 rounded-2xl bg-white/[0.02] border border-white/[0.07] space-y-2">
                <div class="text-xs font-bold text-emerald-400">STEP 03</div>
                <h3 class="text-sm font-bold text-white">Register Outbound Webhook</h3>
                <p class="text-xs text-slate-400 leading-relaxed">
                  In <strong class="text-slate-200">Settings → Webhooks</strong>, point your HTTPS endpoint (e.g. your app's <code class="text-emerald-300">/api/webhooks/whatsapp-bot</code>), subscribe to <code class="text-emerald-300">message.incoming</code>, and set a signing secret.
                </p>
              </div>
              <div class="p-5 rounded-2xl bg-white/[0.02] border border-white/[0.07] space-y-2">
                <div class="text-xs font-bold text-emerald-400">STEP 04</div>
                <h3 class="text-sm font-bold text-white">Send &amp; Receive Messages</h3>
                <p class="text-xs text-slate-400 leading-relaxed">
                  Verify HMAC signatures on incoming webhooks, download media via <code class="text-emerald-300">/api/media/{id}</code>, and reply with text, buttons, PDFs, or approved templates.
                </p>
              </div>
            </div>
          </section>

          <!-- 2. Authentication -->
          <section id="auth" class="scroll-mt-24 space-y-4">
            <h2 class="text-2xl font-bold text-white tracking-tight">2. Authentication &amp; Response Envelopes</h2>
            <p class="text-sm text-slate-400 leading-relaxed">
              Pass your API key on every request using the <code class="px-1.5 py-0.5 rounded bg-white/[0.07] text-emerald-300 font-mono text-xs">X-API-Key</code> header. Keys inherit the organization and role permissions of the user who created them and are valid across all <code class="text-slate-200">/api/*</code> routes.
            </p>

            <div class="grid md:grid-cols-2 gap-4">
              <div class="p-4 rounded-xl bg-amber-500/5 border border-amber-500/20 text-xs text-amber-200/90 space-y-1">
                <div class="font-bold text-amber-300">24-Hour WhatsApp Service Window</div>
                <p class="leading-relaxed">
                  Free-form text, media, and interactive buttons work for <strong>24 hours</strong> after a user messages you (₹0 Meta fee). To message a user <em>outside</em> 24 hours, use <code class="text-amber-200">POST /api/messages/template</code>.
                </p>
              </div>
              <div class="p-4 rounded-xl bg-emerald-500/5 border border-emerald-500/20 text-xs text-emerald-200/90 space-y-1">
                <div class="font-bold text-emerald-300">Rate Limits</div>
                <p class="leading-relaxed">
                  Default global API limit is <strong>200 requests / 60s</strong> per API key / user (configurable in server config). Use exponential backoff on HTTP <code class="text-emerald-200">429</code>.
                </p>
              </div>
            </div>

            <div class="rounded-xl bg-[#0b0f17] border border-white/[0.08] overflow-hidden">
              <div class="flex items-center justify-between px-4 py-2.5 border-b border-white/[0.06] bg-white/[0.02]">
                <span class="text-[11px] font-mono text-slate-400">Standard Response Envelope</span>
                <button
                  type="button"
                  @click="copyCode('env', envelopeExample)"
                  class="inline-flex items-center gap-1.5 text-[11px] text-slate-300 hover:text-emerald-400"
                >
                  <Check v-if="copiedId === 'env'" class="h-3.5 w-3.5 text-emerald-400" />
                  <Copy v-else class="h-3.5 w-3.5" />
                  <span>{{ copiedId === 'env' ? 'Copied' : 'Copy' }}</span>
                </button>
              </div>
              <pre class="p-4 text-xs font-mono text-slate-200 overflow-x-auto leading-relaxed"><code>{{ envelopeExample }}</code></pre>
            </div>
          </section>

          <!-- 3. Contacts API -->
          <section id="contacts" class="scroll-mt-24 space-y-5">
            <div>
              <h2 class="text-2xl font-bold text-white tracking-tight">3. Contacts API</h2>
              <p class="text-sm text-slate-400 mt-1">
                Resolve a phone number to a NexWhat <code class="text-emerald-300">contact_id</code> UUID before calling message endpoints. (Incoming webhooks already include <code class="text-emerald-300">data.contact_id</code>.)
              </p>
            </div>

            <!-- Search Contact -->
            <div class="rounded-xl bg-[#0b0f17] border border-white/[0.08] overflow-hidden">
              <div class="flex items-center justify-between gap-3 px-4 py-2.5 border-b border-white/[0.06] bg-white/[0.02]">
                <div class="flex items-center gap-2 min-w-0">
                  <span class="px-2 py-0.5 rounded bg-sky-500/15 text-sky-300 text-[10px] font-bold font-mono">GET</span>
                  <code class="text-xs font-mono text-slate-200 truncate">/api/contacts?search=&lt;phone&gt;&amp;limit=5</code>
                </div>
                <button
                  type="button"
                  @click="copyCode('c-search', snippets.contactsSearch[activeLang])"
                  class="inline-flex items-center gap-1 text-[11px] text-slate-300 hover:text-emerald-400 shrink-0"
                >
                  <Check v-if="copiedId === 'c-search'" class="h-3.5 w-3.5 text-emerald-400" />
                  <Copy v-else class="h-3.5 w-3.5" />
                  <span>Copy</span>
                </button>
              </div>
              <pre class="p-4 text-xs font-mono text-slate-200 overflow-x-auto leading-relaxed"><code>{{ snippets.contactsSearch[activeLang] }}</code></pre>
            </div>

            <!-- Create Contact -->
            <div class="rounded-xl bg-[#0b0f17] border border-white/[0.08] overflow-hidden">
              <div class="flex items-center justify-between gap-3 px-4 py-2.5 border-b border-white/[0.06] bg-white/[0.02]">
                <div class="flex items-center gap-2 min-w-0">
                  <span class="px-2 py-0.5 rounded bg-emerald-500/15 text-emerald-300 text-[10px] font-bold font-mono">POST</span>
                  <code class="text-xs font-mono text-slate-200 truncate">/api/contacts</code>
                </div>
                <button
                  type="button"
                  @click="copyCode('c-create', snippets.contactsCreate[activeLang])"
                  class="inline-flex items-center gap-1 text-[11px] text-slate-300 hover:text-emerald-400 shrink-0"
                >
                  <Check v-if="copiedId === 'c-create'" class="h-3.5 w-3.5 text-emerald-400" />
                  <Copy v-else class="h-3.5 w-3.5" />
                  <span>Copy</span>
                </button>
              </div>
              <pre class="p-4 text-xs font-mono text-slate-200 overflow-x-auto leading-relaxed"><code>{{ snippets.contactsCreate[activeLang] }}</code></pre>
            </div>
          </section>

          <!-- 4. Send Messages -->
          <section id="messages" class="scroll-mt-24 space-y-5">
            <div>
              <h2 class="text-2xl font-bold text-white tracking-tight">4. Send Messages (Text &amp; Interactive Buttons)</h2>
              <p class="text-sm text-slate-400 mt-1">
                Send plain text or interactive messages within the 24-hour customer service window. Also supports <code class="text-slate-200">interactive.type</code> values: <code class="text-emerald-300">button</code>, <code class="text-emerald-300">list</code>, <code class="text-emerald-300">cta_url</code>, and <code class="text-emerald-300">flow</code>.
              </p>
            </div>

            <!-- Plain text -->
            <div class="rounded-xl bg-[#0b0f17] border border-white/[0.08] overflow-hidden">
              <div class="flex items-center justify-between gap-3 px-4 py-2.5 border-b border-white/[0.06] bg-white/[0.02]">
                <div class="flex items-center gap-2 min-w-0">
                  <span class="px-2 py-0.5 rounded bg-emerald-500/15 text-emerald-300 text-[10px] font-bold font-mono">POST</span>
                  <code class="text-xs font-mono text-slate-200 truncate">/api/contacts/{contact_id}/messages</code>
                  <span class="hidden sm:inline text-[10px] text-slate-500">· Text</span>
                </div>
                <button
                  type="button"
                  @click="copyCode('m-text', snippets.sendText[activeLang])"
                  class="inline-flex items-center gap-1 text-[11px] text-slate-300 hover:text-emerald-400 shrink-0"
                >
                  <Check v-if="copiedId === 'm-text'" class="h-3.5 w-3.5 text-emerald-400" />
                  <Copy v-else class="h-3.5 w-3.5" />
                  <span>Copy</span>
                </button>
              </div>
              <pre class="p-4 text-xs font-mono text-slate-200 overflow-x-auto leading-relaxed"><code>{{ snippets.sendText[activeLang] }}</code></pre>
            </div>

            <!-- Interactive Reply Buttons -->
            <div class="rounded-xl bg-[#0b0f17] border border-white/[0.08] overflow-hidden">
              <div class="flex items-center justify-between gap-3 px-4 py-2.5 border-b border-white/[0.06] bg-white/[0.02]">
                <div class="flex items-center gap-2 min-w-0">
                  <span class="px-2 py-0.5 rounded bg-emerald-500/15 text-emerald-300 text-[10px] font-bold font-mono">POST</span>
                  <code class="text-xs font-mono text-slate-200 truncate">/api/contacts/{contact_id}/messages</code>
                  <span class="hidden sm:inline text-[10px] text-slate-500">· Interactive Buttons (max 3, 20 chars)</span>
                </div>
                <button
                  type="button"
                  @click="copyCode('m-btn', snippets.sendButtons[activeLang])"
                  class="inline-flex items-center gap-1 text-[11px] text-slate-300 hover:text-emerald-400 shrink-0"
                >
                  <Check v-if="copiedId === 'm-btn'" class="h-3.5 w-3.5 text-emerald-400" />
                  <Copy v-else class="h-3.5 w-3.5" />
                  <span>Copy</span>
                </button>
              </div>
              <pre class="p-4 text-xs font-mono text-slate-200 overflow-x-auto leading-relaxed"><code>{{ snippets.sendButtons[activeLang] }}</code></pre>
            </div>
          </section>

          <!-- 5. Templates -->
          <section id="templates" class="scroll-mt-24 space-y-4">
            <div>
              <h2 class="text-2xl font-bold text-white tracking-tight">5. Send Approved Templates (Outside 24h Window)</h2>
              <p class="text-sm text-slate-400 mt-1">
                Accepts <code class="text-emerald-300">phone_number</code> directly and auto-creates the contact if new. Supports optional PDF/image headers via <code class="text-slate-200">header_media_url</code> or <code class="text-slate-200">header_media_id</code>.
              </p>
            </div>
            <div class="rounded-xl bg-[#0b0f17] border border-white/[0.08] overflow-hidden">
              <div class="flex items-center justify-between gap-3 px-4 py-2.5 border-b border-white/[0.06] bg-white/[0.02]">
                <div class="flex items-center gap-2 min-w-0">
                  <span class="px-2 py-0.5 rounded bg-emerald-500/15 text-emerald-300 text-[10px] font-bold font-mono">POST</span>
                  <code class="text-xs font-mono text-slate-200 truncate">/api/messages/template</code>
                </div>
                <button
                  type="button"
                  @click="copyCode('m-tpl', snippets.sendTemplate[activeLang])"
                  class="inline-flex items-center gap-1 text-[11px] text-slate-300 hover:text-emerald-400 shrink-0"
                >
                  <Check v-if="copiedId === 'm-tpl'" class="h-3.5 w-3.5 text-emerald-400" />
                  <Copy v-else class="h-3.5 w-3.5" />
                  <span>Copy</span>
                </button>
              </div>
              <pre class="p-4 text-xs font-mono text-slate-200 overflow-x-auto leading-relaxed"><code>{{ snippets.sendTemplate[activeLang] }}</code></pre>
            </div>
          </section>

          <!-- 6. Media API -->
          <section id="media" class="scroll-mt-24 space-y-5">
            <div>
              <h2 class="text-2xl font-bold text-white tracking-tight">6. Media Upload &amp; Download (PDFs, Images, Audio)</h2>
              <p class="text-sm text-slate-400 mt-1">
                Send invoice PDFs/receipts to customers, or download incoming bill photos/PDFs received in <code class="text-emerald-300">message.incoming</code> webhooks for AI OCR processing.
              </p>
            </div>

            <div class="rounded-xl bg-[#0b0f17] border border-white/[0.08] overflow-hidden">
              <div class="flex items-center justify-between gap-3 px-4 py-2.5 border-b border-white/[0.06] bg-white/[0.02]">
                <div class="flex items-center gap-2 min-w-0">
                  <span class="px-2 py-0.5 rounded bg-emerald-500/15 text-emerald-300 text-[10px] font-bold font-mono">POST</span>
                  <code class="text-xs font-mono text-slate-200 truncate">/api/messages/media</code>
                  <span class="hidden sm:inline text-[10px] text-slate-500">· multipart/form-data</span>
                </div>
                <button
                  type="button"
                  @click="copyCode('media-up', snippets.mediaUpload[activeLang])"
                  class="inline-flex items-center gap-1 text-[11px] text-slate-300 hover:text-emerald-400 shrink-0"
                >
                  <Check v-if="copiedId === 'media-up'" class="h-3.5 w-3.5 text-emerald-400" />
                  <Copy v-else class="h-3.5 w-3.5" />
                  <span>Copy</span>
                </button>
              </div>
              <pre class="p-4 text-xs font-mono text-slate-200 overflow-x-auto leading-relaxed"><code>{{ snippets.mediaUpload[activeLang] }}</code></pre>
            </div>

            <div class="rounded-xl bg-[#0b0f17] border border-white/[0.08] overflow-hidden">
              <div class="flex items-center justify-between gap-3 px-4 py-2.5 border-b border-white/[0.06] bg-white/[0.02]">
                <div class="flex items-center gap-2 min-w-0">
                  <span class="px-2 py-0.5 rounded bg-sky-500/15 text-sky-300 text-[10px] font-bold font-mono">GET</span>
                  <code class="text-xs font-mono text-slate-200 truncate">/api/media/{message_id}</code>
                  <span class="hidden sm:inline text-[10px] text-slate-500">· Download attachment bytes</span>
                </div>
                <button
                  type="button"
                  @click="copyCode('media-dl', snippets.mediaDownload[activeLang])"
                  class="inline-flex items-center gap-1 text-[11px] text-slate-300 hover:text-emerald-400 shrink-0"
                >
                  <Check v-if="copiedId === 'media-dl'" class="h-3.5 w-3.5 text-emerald-400" />
                  <Copy v-else class="h-3.5 w-3.5" />
                  <span>Copy</span>
                </button>
              </div>
              <pre class="p-4 text-xs font-mono text-slate-200 overflow-x-auto leading-relaxed"><code>{{ snippets.mediaDownload[activeLang] }}</code></pre>
            </div>
          </section>

          <!-- 7. Scheduling & Read Receipts -->
          <section id="scheduling" class="scroll-mt-24 space-y-5">
            <div>
              <h2 class="text-2xl font-bold text-white tracking-tight">7. Campaign Scheduling &amp; Read Receipts</h2>
              <p class="text-sm text-slate-400 mt-1">
                Scheduled campaigns are picked up automatically by NexWhat's 30-second background scheduler with configurable per-message throttling (<code class="text-emerald-300">delay_seconds</code>).
              </p>
            </div>

            <div class="rounded-xl bg-[#0b0f17] border border-white/[0.08] overflow-hidden">
              <div class="flex items-center justify-between gap-3 px-4 py-2.5 border-b border-white/[0.06] bg-white/[0.02]">
                <div class="flex items-center gap-2 min-w-0">
                  <span class="px-2 py-0.5 rounded bg-emerald-500/15 text-emerald-300 text-[10px] font-bold font-mono">POST</span>
                  <code class="text-xs font-mono text-slate-200 truncate">/api/campaigns/{campaign_id}/schedule</code>
                </div>
                <button
                  type="button"
                  @click="copyCode('sched', snippets.schedule[activeLang])"
                  class="inline-flex items-center gap-1 text-[11px] text-slate-300 hover:text-emerald-400 shrink-0"
                >
                  <Check v-if="copiedId === 'sched'" class="h-3.5 w-3.5 text-emerald-400" />
                  <Copy v-else class="h-3.5 w-3.5" />
                  <span>Copy</span>
                </button>
              </div>
              <pre class="p-4 text-xs font-mono text-slate-200 overflow-x-auto leading-relaxed"><code>{{ snippets.schedule[activeLang] }}</code></pre>
            </div>

            <div class="rounded-xl bg-[#0b0f17] border border-white/[0.08] overflow-hidden">
              <div class="flex items-center justify-between gap-3 px-4 py-2.5 border-b border-white/[0.06] bg-white/[0.02]">
                <div class="flex items-center gap-2 min-w-0">
                  <span class="px-2 py-0.5 rounded bg-emerald-500/15 text-emerald-300 text-[10px] font-bold font-mono">POST</span>
                  <code class="text-xs font-mono text-slate-200 truncate">/api/contacts/{contact_id}/mark-read</code>
                  <span class="hidden sm:inline text-[10px] text-slate-500">· Sends blue ticks if Auto Read Receipt enabled</span>
                </div>
                <button
                  type="button"
                  @click="copyCode('mark-read', snippets.markRead[activeLang])"
                  class="inline-flex items-center gap-1 text-[11px] text-slate-300 hover:text-emerald-400 shrink-0"
                >
                  <Check v-if="copiedId === 'mark-read'" class="h-3.5 w-3.5 text-emerald-400" />
                  <Copy v-else class="h-3.5 w-3.5" />
                  <span>Copy</span>
                </button>
              </div>
              <pre class="p-4 text-xs font-mono text-slate-200 overflow-x-auto leading-relaxed"><code>{{ snippets.markRead[activeLang] }}</code></pre>
            </div>
          </section>

          <!-- 8. Webhooks & HMAC -->
          <section id="webhooks" class="scroll-mt-24 space-y-5">
            <div>
              <h2 class="text-2xl font-bold text-white tracking-tight">8. Incoming Webhooks &amp; HMAC-SHA256 Verification</h2>
              <p class="text-sm text-slate-400 mt-1">
                Every webhook POST includes <code class="text-emerald-300">Content-Type: application/json</code>, <code class="text-emerald-300">User-Agent: Whatomate-Webhook/1.0</code>, and <code class="text-emerald-300">X-Webhook-Signature: sha256=&lt;hex&gt;</code> when a secret is set. Non-2xx responses retry <strong>3 times</strong> with exponential backoff (1s, 2s, 4s).
              </p>
            </div>

            <!-- Events Table -->
            <div class="rounded-xl border border-white/[0.08] overflow-hidden bg-[#0b0f17]">
              <table class="w-full text-left text-xs">
                <thead class="bg-white/[0.03] border-b border-white/[0.07] text-slate-400 uppercase tracking-wider text-[10.5px]">
                  <tr>
                    <th class="px-4 py-3">Event</th>
                    <th class="px-4 py-3">When It Fires</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-white/[0.05]">
                  <tr v-for="ev in webhookEvents" :key="ev.event" class="hover:bg-white/[0.02]">
                    <td class="px-4 py-2.5 font-mono text-emerald-300 whitespace-nowrap">{{ ev.event }}</td>
                    <td class="px-4 py-2.5 text-slate-300">{{ ev.desc }}</td>
                  </tr>
                </tbody>
              </table>
            </div>

            <!-- Webhook Payload -->
            <div class="rounded-xl bg-[#0b0f17] border border-white/[0.08] overflow-hidden">
              <div class="flex items-center justify-between px-4 py-2.5 border-b border-white/[0.06] bg-white/[0.02]">
                <span class="text-[11px] font-mono text-slate-400">Sample OutboundWebhookPayload (message.incoming)</span>
                <button
                  type="button"
                  @click="copyCode('wh-payload', webhookPayloadExample)"
                  class="inline-flex items-center gap-1 text-[11px] text-slate-300 hover:text-emerald-400"
                >
                  <Check v-if="copiedId === 'wh-payload'" class="h-3.5 w-3.5 text-emerald-400" />
                  <Copy v-else class="h-3.5 w-3.5" />
                  <span>Copy</span>
                </button>
              </div>
              <pre class="p-4 text-xs font-mono text-slate-200 overflow-x-auto leading-relaxed"><code>{{ webhookPayloadExample }}</code></pre>
            </div>

            <!-- HMAC verify -->
            <div class="grid md:grid-cols-2 gap-4">
              <div class="rounded-xl bg-[#0b0f17] border border-white/[0.08] overflow-hidden">
                <div class="flex items-center justify-between px-4 py-2.5 border-b border-white/[0.06] bg-white/[0.02]">
                  <span class="text-[11px] font-mono text-emerald-300 flex items-center gap-1.5">
                    <ShieldCheck class="h-3.5 w-3.5" /> Node.js HMAC Verify
                  </span>
                  <button
                    type="button"
                    @click="copyCode('hmac-node', hmacVerifySnippets.node)"
                    class="text-[11px] text-slate-300 hover:text-emerald-400"
                  >
                    {{ copiedId === 'hmac-node' ? 'Copied' : 'Copy' }}
                  </button>
                </div>
                <pre class="p-4 text-[11px] font-mono text-slate-200 overflow-x-auto leading-relaxed"><code>{{ hmacVerifySnippets.node }}</code></pre>
              </div>
              <div class="rounded-xl bg-[#0b0f17] border border-white/[0.08] overflow-hidden">
                <div class="flex items-center justify-between px-4 py-2.5 border-b border-white/[0.06] bg-white/[0.02]">
                  <span class="text-[11px] font-mono text-emerald-300 flex items-center gap-1.5">
                    <ShieldCheck class="h-3.5 w-3.5" /> Python HMAC Verify
                  </span>
                  <button
                    type="button"
                    @click="copyCode('hmac-py', hmacVerifySnippets.python)"
                    class="text-[11px] text-slate-300 hover:text-emerald-400"
                  >
                    {{ copiedId === 'hmac-py' ? 'Copied' : 'Copy' }}
                  </button>
                </div>
                <pre class="p-4 text-[11px] font-mono text-slate-200 overflow-x-auto leading-relaxed"><code>{{ hmacVerifySnippets.python }}</code></pre>
              </div>
            </div>
          </section>

          <!-- 9. SaaS Integration Blueprint -->
          <section id="blueprint" class="scroll-mt-24 space-y-4">
            <h2 class="text-2xl font-bold text-white tracking-tight">9. 3rd-Party SaaS Blueprint (e.g., AI Billing & CRM Bot)</h2>
            <p class="text-sm text-slate-400">
              How external products use NexWhat as their WhatsApp transport layer without creating a separate Meta developer app:
            </p>
            <div class="p-6 rounded-2xl bg-gradient-to-br from-emerald-500/10 via-[#0b0f17] to-[#0b0f17] border border-emerald-500/20 space-y-4">
              <div class="grid md:grid-cols-4 gap-3 text-xs">
                <div class="p-3.5 rounded-xl bg-black/40 border border-white/10 space-y-1">
                  <div class="font-bold text-emerald-400">1. User Forwards</div>
                  <p class="text-slate-300">Founder sends order text, bill photo, or PDF on WhatsApp to your linked NexWhat number.</p>
                </div>
                <div class="p-3.5 rounded-xl bg-black/40 border border-white/10 space-y-1">
                  <div class="font-bold text-emerald-400">2. Signed Webhook</div>
                  <p class="text-slate-300">NexWhat POSTs <code class="text-emerald-300">message.incoming</code> with <code class="text-emerald-300">X-Webhook-Signature</code> to your SaaS API.</p>
                </div>
                <div class="p-3.5 rounded-xl bg-black/40 border border-white/10 space-y-1">
                  <div class="font-bold text-emerald-400">3. Fetch &amp; Parse</div>
                  <p class="text-slate-300">Your SaaS verifies HMAC, downloads attachments via <code class="text-emerald-300">GET /api/media/{id}</code>, and runs AI / DB logic.</p>
                </div>
                <div class="p-3.5 rounded-xl bg-black/40 border border-white/10 space-y-1">
                  <div class="font-bold text-emerald-400">4. Reply with Buttons</div>
                  <p class="text-slate-300">Call <code class="text-emerald-300">POST /api/contacts/{id}/messages</code> with <code class="text-emerald-300">[Confirm &amp; Post]</code> / <code class="text-emerald-300">[Discard]</code>.</p>
                </div>
              </div>
              <div class="flex flex-wrap items-center justify-between gap-3 pt-2 border-t border-white/[0.06] text-xs text-slate-400">
                <span>Tip: Deduplicate webhook retries on <code class="text-emerald-300">data.message_id</code> using Redis (24h TTL) and always return <code class="text-emerald-300">200 OK</code> quickly.</span>
                <RouterLink
                  to="/settings/api-keys"
                  class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-lg bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-bold transition-colors"
                >
                  <span>Create API Key</span>
                  <ArrowRight class="h-3.5 w-3.5" />
                </RouterLink>
              </div>
            </div>
          </section>

          <!-- 10. Status & Errors -->
          <section id="errors" class="scroll-mt-24 space-y-4">
            <h2 class="text-2xl font-bold text-white tracking-tight">10. HTTP Status &amp; Error Reference</h2>
            <div class="rounded-xl border border-white/[0.08] overflow-hidden bg-[#0b0f17]">
              <table class="w-full text-left text-xs">
                <thead class="bg-white/[0.03] border-b border-white/[0.07] text-slate-400 uppercase tracking-wider text-[10.5px]">
                  <tr>
                    <th class="px-4 py-3">Status</th>
                    <th class="px-4 py-3">Meaning</th>
                    <th class="px-4 py-3">Troubleshooting</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-white/[0.05]">
                  <tr v-for="row in errorRows" :key="row.code" class="hover:bg-white/[0.02]">
                    <td class="px-4 py-2.5 font-mono font-bold text-emerald-300 whitespace-nowrap">{{ row.code }}</td>
                    <td class="px-4 py-2.5 text-white font-semibold whitespace-nowrap">{{ row.meaning }}</td>
                    <td class="px-4 py-2.5 text-slate-400">{{ row.tip }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </section>
        </div>
      </div>
    </main>

    <PublicFooter />
  </div>
</template>

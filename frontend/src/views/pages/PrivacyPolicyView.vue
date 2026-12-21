<script setup lang="ts">
import PublicNavbar from '@/components/layout/PublicNavbar.vue'
import PublicFooter from '@/components/layout/PublicFooter.vue'
import { RouterLink } from 'vue-router'
import {
  ShieldCheck,
  Lock,
  Eye,
  Server,
  RefreshCw,
  Mail,
  FileCheck2,
  Database,
  Globe,
  Scale,
  CreditCard,
  UserCheck
} from 'lucide-vue-next'
</script>

<template>
  <div class="min-h-screen bg-[#07090e] text-slate-100 selection:bg-emerald-500 selection:text-white flex flex-col font-sans">
    <PublicNavbar />

    <main class="flex-1 max-w-4xl mx-auto w-full px-4 sm:px-6 lg:px-8 py-12 lg:py-16">
      <div class="mb-10 text-center sm:text-left">
        <div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-emerald-500/10 border border-emerald-500/20 text-emerald-400 text-xs font-medium mb-4">
          <ShieldCheck class="h-3.5 w-3.5" />
          <span>Legal, Privacy & Meta Compliance</span>
        </div>
        <h1 class="text-3xl sm:text-4xl font-extrabold text-white tracking-tight mb-3">
          Privacy Policy
        </h1>
        <p class="text-slate-400 text-sm">
          Effective Date: December 21, 2026 • Version 3.0 • Applicable to NexWhat (nexwhat.nexteir.in)
        </p>
      </div>

      <div class="space-y-6 text-slate-300 text-sm leading-relaxed border-t border-white/[0.06] pt-8">
        <!-- 1. Overview -->
        <section class="p-6 rounded-2xl bg-white/[0.02] border border-white/[0.06]">
          <h2 class="text-lg font-bold text-white mb-3 flex items-center gap-2">
            <Lock class="h-4 w-4 text-emerald-400" />
            1. Overview, Scope & Data Sovereignty
          </h2>
          <p class="mb-3">
            NexWhat ("Platform", "we", "our", or "us"), developed and operated by <strong>NexTeir Technologies</strong> (<a href="https://www.nexteir.in" target="_blank" rel="noopener noreferrer" class="text-emerald-400 hover:underline">nexteir.in</a>), provides multi-tenant WhatsApp Business Cloud API messaging, campaign broadcasting, chatbot automation, and team inbox software.
          </p>
          <p class="mb-3">
            This Privacy Policy explains how we collect, process, store, protect, and delete personal data in accordance with:
          </p>
          <ul class="list-disc pl-5 space-y-1.5 text-slate-300">
            <li><strong>Meta Platforms, Inc.</strong> WhatsApp Business Platform Terms, Developer Policies, and Commerce Policies.</li>
            <li><strong>India's Digital Personal Data Protection Act, 2023 (DPDP Act)</strong> and Information Technology (Reasonable Security Practices and Procedures) Rules.</li>
            <li><strong>EU General Data Protection Regulation (GDPR)</strong> for international business customers and end-users.</li>
          </ul>
          <p class="mt-3 text-emerald-300/90 font-medium">
            Zero Data Exploitation Guarantee: We never sell, rent, broker, or use your customer phone numbers, message content, or contact lists to train external AI models or advertise to your customers.
          </p>
        </section>

        <!-- 2. Information We Collect -->
        <section class="p-6 rounded-2xl bg-white/[0.02] border border-white/[0.06]">
          <h2 class="text-lg font-bold text-white mb-3 flex items-center gap-2">
            <Eye class="h-4 w-4 text-emerald-400" />
            2. Categories of Information We Collect
          </h2>
          <ul class="list-disc pl-5 space-y-2.5">
            <li>
              <strong>Workspace & Account Information:</strong> Full name, business email address, organization/company name, role assignments, password hashes (bcrypt), and workspace preferences provided during signup or team invitation.
            </li>
            <li>
              <strong>WhatsApp Business Cloud API Credentials:</strong> Meta WhatsApp Business Account (WABA) ID, Phone Number ID, App ID, App Secret, and System User Access Tokens needed to transmit messages directly via Meta's official Graph API. All access tokens and secrets are encrypted at rest using <strong>AES-256-GCM</strong>.
            </li>
            <li>
              <strong>End-Customer Contact & Messaging Data (Processed on Your Behalf):</strong> Recipient phone numbers, display names, opt-in/opt-out flags, tags, template parameters, media attachments, delivery receipts (sent/delivered/read/failed), and conversation history. You act as the <em>Data Fiduciary / Controller</em>; NexWhat acts strictly as the <em>Data Processor</em>.
            </li>
            <li>
              <strong>Billing & Subscription Metadata:</strong> Selected plan tier, billing cycle, GSTIN, invoice records, and Razorpay transaction references. We <strong>do not</strong> store raw credit/debit card numbers, CVVs, or UPI PINs — all payment instruments are processed directly by PCI-DSS Level 1 compliant Razorpay servers.
            </li>
            <li>
              <strong>Security & Audit Telemetry:</strong> IP addresses, login timestamps, role permission changes, API key usage logs, and rate-limiting counters used strictly for abuse prevention, security monitoring, and troubleshooting.
            </li>
          </ul>
        </section>

        <!-- 3. How We Use Information -->
        <section class="p-6 rounded-2xl bg-white/[0.02] border border-white/[0.06]">
          <h2 class="text-lg font-bold text-white mb-3 flex items-center gap-2">
            <FileCheck2 class="h-4 w-4 text-emerald-400" />
            3. Purpose & Legal Basis of Processing
          </h2>
          <ul class="list-disc pl-5 space-y-2">
            <li><strong>Service Delivery (Contractual Necessity):</strong> Delivering WhatsApp templates, scheduled broadcast campaigns, chatbot workflows, voice/IVR routing, and real-time team inbox updates.</li>
            <li><strong>Compliance & Opt-Out Enforcement:</strong> Automatically honoring customer marketing opt-outs so opted-out recipients do not receive promotional broadcasts.</li>
            <li><strong>Account Security & Fraud Prevention (Legitimate Interest):</strong> Enforcing multi-tenant data isolation, webhook HMAC-SHA256 signature verification, CSRF protection, and one-time password (OTP) verification for administrative access.</li>
            <li><strong>Billing & Tax Compliance (Legal Obligation):</strong> Issuing GST-compliant tax invoices and maintaining statutory financial records.</li>
          </ul>
        </section>

        <!-- 4. Meta WhatsApp Cloud API & Direct Billing -->
        <section class="p-6 rounded-2xl bg-white/[0.02] border border-white/[0.06]">
          <h2 class="text-lg font-bold text-white mb-3 flex items-center gap-2">
            <Server class="h-4 w-4 text-emerald-400" />
            4. Meta WhatsApp Business API & Direct Billing Architecture
          </h2>
          <p class="mb-3">
            NexWhat connects directly to Meta's official WhatsApp Business Cloud API. When you send or receive a message:
          </p>
          <ul class="list-disc pl-5 space-y-2">
            <li>Messages travel over TLS-encrypted channels directly between your NexWhat workspace and Meta Platforms, Inc.</li>
            <li>Incoming Meta webhooks are cryptographically verified using your Meta App Secret (<code>X-Hub-Signature-256</code>) before processing.</li>
            <li><strong>Direct Meta Billing (0% Markup):</strong> WhatsApp conversation fees are billed directly by Meta through your Meta Business Manager payment method. NexWhat charges only a transparent SaaS platform subscription fee.</li>
            <li>Organizations using NexWhat must obtain explicit user opt-in prior to initiating marketing or utility WhatsApp messages in compliance with Meta's WhatsApp Business Messaging Policy.</li>
          </ul>
        </section>

        <!-- 5. Security Controls -->
        <section class="p-6 rounded-2xl bg-white/[0.02] border border-white/[0.06]">
          <h2 class="text-lg font-bold text-white mb-3 flex items-center gap-2">
            <Database class="h-4 w-4 text-emerald-400" />
            5. Technical & Organizational Security Safeguards
          </h2>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 mt-3">
            <div class="p-3.5 rounded-xl bg-black/30 border border-white/[0.06]">
              <div class="font-semibold text-white text-xs mb-1">Encryption in Transit & At Rest</div>
              <p class="text-xs text-slate-400">HTTPS/TLS 1.3 enforced across all endpoints; AES-256 encryption for stored Meta access tokens and secrets; bcrypt hashing for passwords.</p>
            </div>
            <div class="p-3.5 rounded-xl bg-black/30 border border-white/[0.06]">
              <div class="font-semibold text-white text-xs mb-1">Strict Multi-Tenant Isolation</div>
              <p class="text-xs text-slate-400">Every database query is strictly scoped to your authenticated Organization ID with granular Role-Based Access Control (RBAC).</p>
            </div>
            <div class="p-3.5 rounded-xl bg-black/30 border border-white/[0.06]">
              <div class="font-semibold text-white text-xs mb-1">Session & Token Hardening</div>
              <p class="text-xs text-slate-400">HttpOnly, Secure, SameSite cookies with single-use rotating refresh tokens stored in Redis, plus strict API rate limiting.</p>
            </div>
            <div class="p-3.5 rounded-xl bg-black/30 border border-white/[0.06]">
              <div class="font-semibold text-white text-xs mb-1">Zero-Trust Admin Access</div>
              <p class="text-xs text-slate-400">Administrative portals are non-indexable (noindex/robots-blocked) and protected by server-verified passcodes and single-use Email OTPs.</p>
            </div>
          </div>
        </section>

        <!-- 6. Sub-Processors -->
        <section class="p-6 rounded-2xl bg-white/[0.02] border border-white/[0.06]">
          <h2 class="text-lg font-bold text-white mb-3 flex items-center gap-2">
            <Globe class="h-4 w-4 text-emerald-400" />
            6. Authorized Sub-Processors & Third Parties
          </h2>
          <p class="mb-3">We share data only with essential infrastructure and integration partners bound by strict confidentiality:</p>
          <ul class="list-disc pl-5 space-y-1.5">
            <li><strong>Meta Platforms, Inc.:</strong> Official WhatsApp Cloud API message delivery and template/flow management.</li>
            <li><strong>Razorpay Software Pvt. Ltd.:</strong> Subscription payment processing and GST invoice settlement.</li>
            <li><strong>Cloud Infrastructure Providers:</strong> Managed compute, PostgreSQL database, Redis cache, and encrypted object storage.</li>
            <li><strong>Optional AI Providers (Opt-In Only):</strong> Only if you explicitly configure your own OpenAI, Anthropic, or Google Gemini API key for AI Chatbot Contexts.</li>
          </ul>
        </section>

        <!-- 7. Retention & Deletion -->
        <section class="p-6 rounded-2xl bg-white/[0.02] border border-white/[0.06]">
          <h2 class="text-lg font-bold text-white mb-3 flex items-center gap-2">
            <RefreshCw class="h-4 w-4 text-emerald-400" />
            7. Data Retention, Portability & Permanent Deletion
          </h2>
          <p class="mb-3">
            You retain full ownership and portability of your data. You can export contacts, messages, and campaign reports or permanently delete contacts and WhatsApp accounts from your dashboard at any time.
          </p>
          <p class="mb-3">
            Upon workspace termination or verified deletion request, active data is disabled immediately and permanently purged from primary databases and encrypted backups within <strong>30 days</strong> (excluding minimal statutory tax invoices required by law).
          </p>
          <p class="text-xs text-slate-400">
            For step-by-step instructions on revoking Meta permissions and requesting full deletion, visit our
            <RouterLink to="/whatsapp/data-deletion" class="text-emerald-400 underline hover:text-emerald-300 font-medium">
              User Data Deletion Instructions
            </RouterLink>.
          </p>
        </section>

        <!-- 8. Your Rights -->
        <section class="p-6 rounded-2xl bg-white/[0.02] border border-white/[0.06]">
          <h2 class="text-lg font-bold text-white mb-3 flex items-center gap-2">
            <UserCheck class="h-4 w-4 text-emerald-400" />
            8. Your Privacy Rights
          </h2>
          <p class="mb-2">Under the DPDP Act (India) and GDPR, you have the right to:</p>
          <ul class="list-disc pl-5 space-y-1.5">
            <li>Request access to a summary of personal data processed about you.</li>
            <li>Request correction, completion, or updating of inaccurate personal data.</li>
            <li>Request permanent erasure of personal data no longer necessary for service delivery.</li>
            <li>Withdraw consent for marketing communications at any time (e.g., replying <code>STOP</code> on WhatsApp).</li>
            <li>Lodge a grievance with our Data Protection / Grievance Officer.</li>
          </ul>
        </section>

        <!-- 9. Contact & Grievance Officer -->
        <section class="p-6 rounded-2xl bg-white/[0.02] border border-white/[0.06]">
          <h2 class="text-lg font-bold text-white mb-3 flex items-center gap-2">
            <Mail class="h-4 w-4 text-emerald-400" />
            9. Grievance Officer & Privacy Contact
          </h2>
          <p class="mb-3">
            If you have questions about this Privacy Policy, security practices, or wish to exercise your data rights, please contact our Grievance & Privacy Officer:
          </p>
          <div class="p-4 rounded-xl bg-black/30 border border-white/[0.06] space-y-1 text-xs">
            <div><strong class="text-white">Organization:</strong> NexTeir Technologies (NexWhat)</div>
            <div><strong class="text-white">Privacy & Grievance Email:</strong> <a href="mailto:privacy@nexteir.in" class="text-emerald-400 hover:underline">privacy@nexteir.in</a> / <a href="mailto:support@nexteir.in" class="text-emerald-400 hover:underline">support@nexteir.in</a></div>
            <div><strong class="text-white">Website:</strong> <a href="https://nexwhat.nexteir.in" class="text-emerald-400 hover:underline">https://nexwhat.nexteir.in</a></div>
            <div><strong class="text-white">Response SLA:</strong> We acknowledge all privacy and deletion requests within 48 hours and resolve them within 15 business days.</div>
          </div>
        </section>
      </div>
    </main>

    <PublicFooter />
  </div>
</template>

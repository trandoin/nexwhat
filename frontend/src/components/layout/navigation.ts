import {
  LayoutDashboard,
  MessageSquare,
  Bot,
  FileText,
  Megaphone,
  Settings,
  Users,
  Contact,
  Workflow,
  Sparkles,
  Key,
  UserX,
  MessageSquareText,
  Webhook,
  BarChart3,
  Shield,
  ShieldCheck,
  Zap,
  LineChart,
  Tags,
  PhoneCall,
  PhoneForwarded,
  ScrollText,
  CreditCard,
  BookOpen,
  ClipboardList
} from 'lucide-vue-next'
import type { Component } from 'vue'
import type { PlanFeature } from '@/stores/auth'

export interface NavItem {
  name: string
  path: string
  icon: Component
  permission?: string
  planFeature?: PlanFeature
  childPermissions?: string[]
  children?: NavItem[]
}

export interface NavSection {
  label: string
  items: NavItem[]
  /** Permissions needed to show section — at least one must pass */
  permissions: string[]
  /** Pin to bottom of sidebar */
  pinBottom?: boolean
}

export const navigationSections: NavSection[] = [
  {
    label: 'nav.sectionMain',
    permissions: ['analytics', 'chat'],
    items: [
      {
        name: 'nav.dashboard',
        path: '/dashboard',
        icon: LayoutDashboard,
        permission: 'analytics',
        planFeature: 'core'
      },
      {
        name: 'nav.chat',
        path: '/chat',
        icon: MessageSquare,
        permission: 'chat',
        planFeature: 'core'
      },
    ]
  },
  {
    label: 'nav.sectionAIAutomation',
    permissions: ['settings.chatbot', 'chatbot.keywords', 'flows.chatbot', 'chatbot.ai', 'transfers'],
    items: [
      {
        name: 'nav.aiAgents',
        path: '/agents',
        icon: Sparkles,
        permission: 'settings.chatbot',
        planFeature: 'chatbot'
      },
      {
        name: 'nav.knowledgeBase',
        path: '/knowledge-base',
        icon: BookOpen,
        permission: 'settings.chatbot',
        planFeature: 'chatbot'
      },
      {
        name: 'nav.chatbot',
        path: '/chatbot',
        icon: Bot,
        permission: 'settings.chatbot',
        planFeature: 'chatbot',
        childPermissions: ['settings.chatbot', 'chatbot.keywords', 'flows.chatbot', 'chatbot.ai', 'transfers'],
        children: [
          { name: 'nav.overview', path: '/chatbot', icon: Bot, permission: 'settings.chatbot', planFeature: 'chatbot' },
          { name: 'nav.keywords', path: '/chatbot/keywords', icon: Key, permission: 'chatbot.keywords', planFeature: 'chatbot' },
          { name: 'nav.workflows', path: '/chatbot/flows', icon: Workflow, permission: 'flows.chatbot', planFeature: 'chatbot' },
          { name: 'nav.aiContexts', path: '/chatbot/ai', icon: Sparkles, permission: 'chatbot.ai', planFeature: 'chatbot' },
          { name: 'nav.transfers', path: '/chatbot/transfers', icon: UserX, permission: 'transfers', planFeature: 'chatbot' }
        ]
      }
    ]
  },
  {
    label: 'nav.sectionMarketing',
    permissions: ['campaigns', 'templates', 'flows.whatsapp'],
    items: [
      {
        name: 'nav.campaigns',
        path: '/campaigns',
        icon: Megaphone,
        permission: 'campaigns',
        planFeature: 'core'
      },
      {
        name: 'nav.templates',
        path: '/templates',
        icon: FileText,
        permission: 'templates',
        planFeature: 'core'
      },
      {
        name: 'nav.whatsappForms',
        path: '/flows',
        icon: ClipboardList,
        permission: 'flows.whatsapp',
        planFeature: 'core'
      }
    ]
  },
  {
    label: 'nav.sectionCalling',
    permissions: ['call_logs', 'ivr_flows', 'call_transfers'],
    items: [
      { name: 'nav.callLogs', path: '/calling/logs', icon: PhoneCall, permission: 'call_logs', planFeature: 'calling' },
      { name: 'nav.ivrFlows', path: '/calling/ivr-flows', icon: Workflow, permission: 'ivr_flows', planFeature: 'calling' },
      { name: 'nav.callTransfers', path: '/calling/transfers', icon: PhoneForwarded, permission: 'call_transfers', planFeature: 'calling' },
    ]
  },
  {
    label: 'nav.sectionAnalytics',
    permissions: ['analytics.agents', 'analytics'],
    items: [
      {
        name: 'nav.agentAnalytics',
        path: '/analytics/agents',
        icon: BarChart3,
        permission: 'analytics.agents',
        planFeature: 'core'
      },
      {
        name: 'nav.metaInsights',
        path: '/analytics/meta-insights',
        icon: LineChart,
        permission: 'analytics',
        planFeature: 'core'
      },
    ]
  },
  {
    label: '',
    permissions: ['settings.general', 'settings.chatbot', 'accounts', 'contacts', 'canned_responses', 'tags', 'teams', 'users', 'roles', 'api_keys', 'webhooks', 'custom_actions', 'settings.sso', 'audit_logs'],
    pinBottom: true,
    items: [
      {
        name: 'nav.settings',
        path: '/settings',
        icon: Settings,
        permission: 'settings.general',
        childPermissions: ['settings.general', 'settings.chatbot', 'accounts', 'contacts', 'canned_responses', 'tags', 'teams', 'users', 'roles', 'api_keys', 'webhooks', 'custom_actions', 'settings.sso', 'audit_logs'],
        children: [
          { name: 'nav.general', path: '/settings', icon: Settings, permission: 'settings.general', planFeature: 'core' },
          { name: 'nav.billing', path: '/settings/billing', icon: CreditCard, permission: 'settings.general' },
          { name: 'nav.chatbot', path: '/settings/chatbot', icon: Bot, permission: 'settings.chatbot', planFeature: 'chatbot' },
          { name: 'nav.accounts', path: '/settings/accounts', icon: Users, permission: 'accounts', planFeature: 'core' },
          { name: 'nav.contacts', path: '/settings/contacts', icon: Contact, permission: 'contacts', planFeature: 'core' },
          { name: 'nav.cannedResponses', path: '/settings/canned-responses', icon: MessageSquareText, permission: 'canned_responses', planFeature: 'core' },
          { name: 'nav.tags', path: '/settings/tags', icon: Tags, permission: 'tags', planFeature: 'core' },
          { name: 'nav.teams', path: '/settings/teams', icon: Users, permission: 'teams', planFeature: 'core' },
          { name: 'nav.users', path: '/settings/users', icon: Users, permission: 'users', planFeature: 'core' },
          { name: 'nav.roles', path: '/settings/roles', icon: Shield, permission: 'roles', planFeature: 'enterprise' },
          { name: 'nav.apiKeys', path: '/settings/api-keys', icon: Key, permission: 'api_keys', planFeature: 'enterprise' },
          { name: 'nav.webhooks', path: '/settings/webhooks', icon: Webhook, permission: 'webhooks', planFeature: 'enterprise' },
          { name: 'nav.customActions', path: '/settings/custom-actions', icon: Zap, permission: 'custom_actions', planFeature: 'enterprise' },
          { name: 'nav.sso', path: '/settings/sso', icon: ShieldCheck, permission: 'settings.sso', planFeature: 'enterprise' },
          { name: 'nav.auditLogs', path: '/settings/audit-logs', icon: ScrollText, permission: 'audit_logs', planFeature: 'core' }
        ]
      }
    ]
  }
]

// Flat list for backward compatibility (used by AppLayout computed)
export const navigationItems: NavItem[] = navigationSections.flatMap(s => s.items)

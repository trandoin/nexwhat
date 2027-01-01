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
  ClipboardList,
  Cpu,
  Flame,
  Plug,
  ShoppingBag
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
  matchPaths?: string[]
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
      {
        name: 'nav.leads',
        path: '/leads',
        icon: Flame,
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
        icon: Cpu,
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
        childPermissions: ['settings.chatbot', 'chatbot.keywords', 'flows.chatbot', 'transfers'],
        children: [
          { name: 'nav.overview', path: '/chatbot', icon: Bot, permission: 'settings.chatbot', planFeature: 'chatbot' },
          { name: 'nav.keywords', path: '/chatbot/keywords', icon: Key, permission: 'chatbot.keywords', planFeature: 'chatbot' },
          { name: 'nav.workflows', path: '/chatbot/flows', icon: Workflow, permission: 'flows.chatbot', planFeature: 'chatbot' },
          { name: 'nav.transfers', path: '/chatbot/transfers', icon: UserX, permission: 'transfers', planFeature: 'chatbot' },
          { name: 'nav.settings', path: '/chatbot/settings', icon: Settings, permission: 'settings.chatbot', planFeature: 'chatbot' }
        ]
      },
      {
        name: 'nav.integrations',
        path: '/integrations',
        icon: Plug,
        permission: 'settings.general',
        planFeature: 'core'
      },
      {
        name: 'nav.ecommerceHub',
        path: '/ecommerce',
        icon: ShoppingBag,
        permission: 'chat',
        planFeature: 'core'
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
    permissions: ['settings.general', 'accounts', 'contacts', 'canned_responses', 'tags', 'teams', 'users', 'roles', 'api_keys', 'webhooks', 'custom_actions', 'settings.sso', 'audit_logs'],
    pinBottom: true,
    items: [
      {
        name: 'nav.settings',
        path: '/settings',
        icon: Settings,
        permission: 'settings.general',
        childPermissions: ['settings.general', 'accounts', 'contacts', 'canned_responses', 'tags', 'teams', 'users', 'roles', 'api_keys', 'webhooks', 'custom_actions', 'settings.sso', 'audit_logs'],
        children: [
          { name: 'nav.general', path: '/settings', icon: Settings, permission: 'settings.general', planFeature: 'core' },
          { name: 'nav.billing', path: '/settings/billing', icon: CreditCard, permission: 'settings.general' },
          { name: 'nav.accounts', path: '/settings/accounts', icon: Users, permission: 'accounts', planFeature: 'core' },
          {
            name: 'nav.inboxCrm',
            path: '/settings/inbox-crm',
            icon: Contact,
            permission: 'contacts',
            childPermissions: ['contacts', 'tags', 'canned_responses'],
            matchPaths: ['/settings/contacts', '/settings/tags', '/settings/canned-responses'],
            planFeature: 'core'
          },
          {
            name: 'nav.teamAccess',
            path: '/settings/team-access',
            icon: Users,
            permission: 'users',
            childPermissions: ['users', 'teams', 'roles'],
            matchPaths: ['/settings/users', '/settings/teams', '/settings/roles'],
            planFeature: 'core'
          },
          {
            name: 'nav.apiWebhooks',
            path: '/settings/developers',
            icon: Key,
            permission: 'api_keys',
            childPermissions: ['api_keys', 'webhooks'],
            matchPaths: ['/settings/api-keys', '/settings/webhooks'],
            planFeature: 'enterprise'
          },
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

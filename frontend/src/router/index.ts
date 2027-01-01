import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore, type PlanFeature } from '@/stores/auth'

// Permission-based route meta type
declare module 'vue-router' {
  interface RouteMeta {
    requiresAuth?: boolean
    permission?: string // Resource permission required (e.g., 'analytics', 'chat')
    planFeature?: PlanFeature
  }
}

// Get base path from server-injected config or fallback to Vite's BASE_URL
const basePath = (window as any).__BASE_PATH__ ?? import.meta.env.BASE_URL ?? '/'
const normalizedBasePath = basePath.endsWith('/') ? basePath : basePath + '/'

const router = createRouter({
  history: createWebHistory(normalizedBasePath),
  routes: [
    {
      path: '/',
      name: 'landing',
      component: () => import('@/views/landing/LandingView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/login',
      name: 'login',
      component: () => import('@/views/auth/LoginView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/register',
      name: 'register',
      component: () => import('@/views/auth/RegisterView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/auth/sso/callback',
      name: 'sso-callback',
      component: () => import('@/views/auth/SSOCallbackView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/privacy',
      name: 'privacy-policy',
      component: () => import('@/views/pages/PrivacyPolicyView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/privacy-policy',
      redirect: '/privacy'
    },
    {
      path: '/whatsapp/privacy-policy',
      name: 'whatsapp-privacy-policy',
      component: () => import('@/views/pages/PrivacyPolicyView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/whatsapp/privacy',
      redirect: '/whatsapp/privacy-policy'
    },
    {
      path: '/terms',
      name: 'terms-conditions',
      component: () => import('@/views/pages/TermsConditionsView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/terms-of-service',
      redirect: '/terms'
    },
    {
      path: '/whatsapp/terms',
      name: 'whatsapp-terms',
      component: () => import('@/views/pages/TermsConditionsView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/whatsapp/terms-of-service',
      redirect: '/whatsapp/terms'
    },
    {
      path: '/data-deletion',
      name: 'data-deletion',
      component: () => import('@/views/pages/DataDeletionView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/whatsapp/data-deletion',
      name: 'whatsapp-data-deletion',
      component: () => import('@/views/pages/DataDeletionView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/whatsapp/data-deletion-instructions',
      redirect: '/whatsapp/data-deletion'
    },
    {
      path: '/refund',
      name: 'refund-policy',
      component: () => import('@/views/pages/RefundPolicyView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/about',
      name: 'about-us',
      component: () => import('@/views/pages/AboutUsView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/articles',
      name: 'articles',
      component: () => import('@/views/pages/ArticlesView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/articles/:slug',
      name: 'article-detail',
      component: () => import('@/views/pages/ArticleDetailView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/api-docs',
      name: 'api-docs',
      component: () => import('@/views/pages/ApiDocsView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/developers',
      redirect: '/api-docs'
    },
    {
      path: '/docs',
      redirect: '/api-docs'
    },
    {
      path: '/services/broadcast',
      name: 'service-broadcast',
      component: () => import('@/views/pages/services/BroadcastView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/services/chatbot',
      name: 'service-chatbot',
      component: () => import('@/views/pages/services/ChatbotView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/services/calling',
      name: 'service-calling',
      component: () => import('@/views/pages/services/CallingView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/services/inbox',
      name: 'service-inbox',
      component: () => import('@/views/pages/services/InboxView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/services/flows',
      name: 'service-flows',
      component: () => import('@/views/pages/services/FlowsView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/industries/ecommerce',
      name: 'industry-ecommerce',
      component: () => import('@/views/pages/industries/EcommerceView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/industries/education',
      name: 'industry-education',
      component: () => import('@/views/pages/industries/EducationView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/industries/real-estate',
      name: 'industry-real-estate',
      component: () => import('@/views/pages/industries/RealEstateView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/industries/finance',
      name: 'industry-finance',
      component: () => import('@/views/pages/industries/FinanceView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/industries/healthcare',
      name: 'industry-healthcare',
      component: () => import('@/views/pages/industries/HealthcareView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/industries/automobile',
      name: 'industry-automobile',
      component: () => import('@/views/pages/industries/AutomobileView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/industries/events',
      name: 'industry-events',
      component: () => import('@/views/pages/industries/EventsView.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/',
      component: () => import('@/components/layout/AppLayout.vue'),
      meta: { requiresAuth: true },
      children: [
        {
          path: 'dashboard',
          name: 'dashboard',
          component: () => import('@/views/dashboard/DashboardView.vue'),
          meta: { permission: 'analytics' }
        },
        {
          path: 'chat/:contactId?',
          name: 'chat-conversation',
          component: () => import('@/views/chat/ChatView.vue'),
          props: true,
          meta: { permission: 'chat', stableKey: true }
        },
        {
          path: 'leads',
          name: 'leads',
          component: () => import('@/views/leads/LeadsView.vue'),
          meta: { permission: 'chat', planFeature: 'core' }
        },
        {
          path: 'integrations',
          name: 'integrations',
          component: () => import('@/views/integrations/IntegrationsView.vue'),
          meta: { permission: 'settings.general', planFeature: 'core' }
        },
        {
          path: 'ecommerce',
          name: 'ecommerce-hub',
          component: () => import('@/views/ecommerce/EcommerceHubView.vue'),
          meta: { permission: 'chat', planFeature: 'core' }
        },
        {
          path: 'conversations/:contactId?',
          redirect: (to) => to.params.contactId ? `/chat/${to.params.contactId}` : '/chat'
        },
        {
          path: 'profile',
          name: 'profile',
          component: () => import('@/views/profile/ProfileView.vue')
          // All roles can access profile
        },
        {
          path: 'templates',
          name: 'templates',
          component: () => import('@/views/settings/TemplatesView.vue'),
          meta: { permission: 'templates' }
        },
        {
          path: 'templates/:id',
          name: 'template-detail',
          component: () => import('@/views/settings/TemplateDetailView.vue'),
          meta: { permission: 'templates' }
        },
        {
          path: 'flows',
          name: 'flows',
          component: () => import('@/views/settings/FlowsView.vue'),
          meta: { permission: 'flows.whatsapp' }
        },
        {
          path: 'campaigns',
          name: 'campaigns',
          component: () => import('@/views/settings/CampaignsView.vue'),
          meta: { permission: 'campaigns' }
        },
        {
          path: 'campaigns/:id',
          name: 'campaign-detail',
          component: () => import('@/views/settings/CampaignDetailView.vue'),
          meta: { permission: 'campaigns' }
        },
        {
          path: 'agents',
          name: 'agents',
          component: () => import('@/views/agents/AgentsView.vue'),
          meta: { permission: 'settings.chatbot', planFeature: 'chatbot' }
        },
        {
          path: 'agents/:id',
          name: 'agent-studio',
          component: () => import('@/views/agents/AgentStudioView.vue'),
          meta: { permission: 'settings.chatbot', planFeature: 'chatbot' }
        },
        {
          path: 'knowledge-base',
          name: 'knowledge-base',
          component: () => import('@/views/agents/KnowledgeBaseView.vue'),
          meta: { permission: 'settings.chatbot', planFeature: 'chatbot' }
        },
        {
          path: 'chatbot',
          name: 'chatbot',
          component: () => import('@/views/chatbot/ChatbotView.vue'),
          meta: { permission: 'settings.chatbot' }
        },
        {
          path: 'chatbot/settings',
          name: 'chatbot-settings',
          component: () => import('@/views/settings/ChatbotSettingsView.vue'),
          meta: { permission: 'settings.chatbot' }
        },
        {
          path: 'chatbot/keywords',
          name: 'chatbot-keywords',
          component: () => import('@/views/chatbot/KeywordsView.vue'),
          meta: { permission: 'chatbot.keywords' }
        },
        {
          path: 'chatbot/keywords/:id',
          name: 'keyword-detail',
          component: () => import('@/views/chatbot/KeywordDetailView.vue'),
          meta: { permission: 'chatbot.keywords' }
        },
        {
          path: 'chatbot/flows',
          name: 'chatbot-flows',
          component: () => import('@/views/chatbot/ChatbotFlowsView.vue'),
          meta: { permission: 'flows.chatbot' }
        },
        {
          path: 'chatbot/flows/new',
          name: 'chatbot-flow-new',
          component: () => import('@/views/chatbot/ChatbotFlowBuilderView.vue'),
          meta: { permission: 'flows.chatbot' }
        },
        {
          path: 'chatbot/flows/:id/edit',
          name: 'chatbot-flow-edit',
          component: () => import('@/views/chatbot/ChatbotFlowBuilderView.vue'),
          meta: { permission: 'flows.chatbot' }
        },
        {
          path: 'chatbot/ai',
          name: 'chatbot-ai',
          component: () => import('@/views/chatbot/AIContextsView.vue'),
          meta: { permission: 'chatbot.ai' }
        },
        {
          path: 'chatbot/ai/:id',
          name: 'ai-context-detail',
          component: () => import('@/views/chatbot/AIContextDetailView.vue'),
          meta: { permission: 'chatbot.ai' }
        },
        {
          path: 'chatbot/transfers',
          name: 'chatbot-transfers',
          component: () => import('@/views/chatbot/AgentTransfersView.vue'),
          meta: { permission: 'transfers' }
        },
        {
          path: 'analytics/agents',
          name: 'agent-analytics',
          component: () => import('@/views/analytics/AgentAnalyticsView.vue'),
          meta: { permission: 'analytics.agents' }
        },
        {
          path: 'analytics/meta-insights',
          name: 'meta-insights',
          component: () => import('@/views/analytics/MetaInsightsView.vue'),
          meta: { permission: 'analytics' }
        },
        {
          path: 'settings',
          name: 'settings',
          component: () => import('@/views/settings/SettingsView.vue'),
          meta: { permission: 'settings.general' }
        },
        {
          path: 'settings/billing',
          name: 'billing-settings',
          component: () => import('@/views/settings/BillingView.vue'),
          meta: { permission: 'settings.general' }
        },
        {
          path: 'settings/chatbot',
          redirect: '/chatbot/settings'
        },
        {
          path: 'settings/accounts',
          name: 'accounts',
          component: () => import('@/views/settings/AccountsView.vue'),
          meta: { permission: 'accounts' }
        },
        {
          path: 'settings/accounts/:id',
          name: 'account-detail',
          component: () => import('@/views/settings/AccountDetailView.vue'),
          meta: { permission: 'accounts' }
        },
        {
          path: 'settings/inbox-crm',
          name: 'inbox-crm',
          component: () => import('@/views/settings/InboxCRMView.vue'),
          meta: { permission: 'contacts' }
        },
        {
          path: 'settings/canned-responses',
          redirect: '/settings/inbox-crm?tab=canned-responses'
        },
        {
          path: 'settings/canned-responses/:id',
          name: 'canned-response-detail',
          component: () => import('@/views/settings/CannedResponseDetailView.vue'),
          // stableKey reuses the component instance when :id flips from "new"
          // to the new UUID after create, so the locally-set response (and the
          // resulting Save-button reactivity) survives the route change.
          meta: { permission: 'canned_responses', stableKey: true }
        },
        {
          path: 'settings/contacts',
          redirect: '/settings/inbox-crm?tab=contacts'
        },
        {
          path: 'settings/contacts/:id',
          name: 'contact-detail',
          component: () => import('@/views/settings/ContactDetailView.vue'),
          meta: { permission: 'contacts' }
        },
        {
          path: 'settings/tags',
          redirect: '/settings/inbox-crm?tab=tags'
        },
        {
          path: 'settings/team-access',
          name: 'team-access',
          component: () => import('@/views/settings/TeamAccessView.vue'),
          meta: { permission: 'users' }
        },
        {
          path: 'settings/developers',
          name: 'developer-settings',
          component: () => import('@/views/settings/DeveloperSettingsView.vue'),
          meta: { permission: 'api_keys', planFeature: 'enterprise' }
        },
        {
          path: 'settings/users',
          redirect: '/settings/team-access?tab=users'
        },
        {
          path: 'settings/users/:id',
          name: 'user-detail',
          component: () => import('@/views/settings/UserDetailView.vue'),
          meta: { permission: 'users' }
        },
        {
          path: 'settings/roles',
          redirect: '/settings/team-access?tab=roles'
        },
        {
          path: 'settings/roles/:id',
          name: 'role-detail',
          component: () => import('@/views/settings/RoleDetailView.vue'),
          meta: { permission: 'roles' }
        },
        {
          path: 'settings/teams',
          redirect: '/settings/team-access?tab=teams'
        },
        {
          path: 'settings/teams/:id',
          name: 'team-detail',
          component: () => import('@/views/settings/TeamDetailView.vue'),
          meta: { permission: 'teams' }
        },
        {
          path: 'settings/api-keys',
          redirect: '/settings/developers?tab=api-keys'
        },
        {
          path: 'settings/api-keys/:id',
          name: 'api-key-detail',
          component: () => import('@/views/settings/APIKeyDetailView.vue'),
          meta: { permission: 'api_keys' }
        },
        {
          path: 'settings/webhooks',
          redirect: '/settings/developers?tab=webhooks'
        },
        {
          path: 'settings/webhooks/:id',
          name: 'webhook-detail',
          component: () => import('@/views/settings/WebhookDetailView.vue'),
          meta: { permission: 'webhooks' }
        },
        {
          path: 'settings/sso',
          name: 'sso-settings',
          component: () => import('@/views/settings/SSOSettingsView.vue'),
          meta: { permission: 'settings.sso' }
        },
        {
          path: 'settings/custom-actions',
          name: 'custom-actions',
          component: () => import('@/views/settings/CustomActionsView.vue'),
          meta: { permission: 'custom_actions' }
        },
        {
          path: 'settings/audit-logs',
          name: 'audit-logs',
          component: () => import('@/views/settings/AuditLogsView.vue'),
          meta: { permission: 'audit_logs' }
        },
        {
          path: 'settings/audit-logs/:id',
          name: 'audit-log-detail',
          component: () => import('@/views/settings/AuditLogDetailView.vue'),
          meta: { permission: 'audit_logs' }
        },
        {
          path: 'calling',
          redirect: '/calling/logs'
        },
        {
          path: 'calling/logs',
          name: 'call-logs',
          component: () => import('@/views/calling/CallLogsView.vue'),
          meta: { permission: 'call_logs' }
        },
        {
          path: 'calling/ivr-flows',
          name: 'ivr-flows',
          component: () => import('@/views/calling/IVRFlowsView.vue'),
          meta: { permission: 'ivr_flows' }
        },
        {
          path: 'calling/ivr-flows/:id/edit',
          name: 'ivr-flow-editor',
          component: () => import('@/views/calling/IVRFlowEditorView.vue'),
          meta: { permission: 'ivr_flows' }
        },
        {
          path: 'calling/transfers',
          name: 'call-transfers',
          component: () => import('@/views/calling/CallTransfersView.vue'),
          meta: { permission: 'call_transfers' }
        }
      ]
    },
    {
      path: '/:pathMatch(.*)*',
      name: 'not-found',
      component: () => import('@/views/NotFoundView.vue')
    }
  ]
})

// Navigation items with permissions in priority order (matches AppLayout.vue)
// Used to find the first accessible route for a user
const navigationOrder = [
  { path: '/dashboard', permission: 'analytics' },
  { path: '/chat', permission: 'chat' },
  { path: '/chatbot', permission: 'settings.chatbot', childPaths: [
    { path: '/chatbot', permission: 'settings.chatbot' },
    { path: '/chatbot/keywords', permission: 'chatbot.keywords' },
    { path: '/chatbot/flows', permission: 'flows.chatbot' },
    { path: '/chatbot/ai', permission: 'chatbot.ai' }
  ]},
  { path: '/chatbot/transfers', permission: 'transfers' },
  { path: '/analytics/agents', permission: 'analytics.agents' },
  { path: '/analytics/meta-insights', permission: 'analytics' },
  { path: '/templates', permission: 'templates' },
  { path: '/flows', permission: 'flows.whatsapp' },
  { path: '/campaigns', permission: 'campaigns' },
  { path: '/calling/logs', permission: 'call_logs', childPaths: [
    { path: '/calling/logs', permission: 'call_logs' },
    { path: '/calling/ivr-flows', permission: 'ivr_flows' },
    { path: '/calling/transfers', permission: 'call_transfers' }
  ]},
  { path: '/settings', permission: 'settings.general', childPaths: [
    { path: '/settings', permission: 'settings.general' },
    { path: '/settings/chatbot', permission: 'settings.chatbot' },
    { path: '/settings/accounts', permission: 'accounts' },
    { path: '/settings/canned-responses', permission: 'canned_responses' },
    { path: '/settings/contacts', permission: 'contacts' },
    { path: '/settings/tags', permission: 'tags' },
    { path: '/settings/teams', permission: 'teams' },
    { path: '/settings/users', permission: 'users' },
    { path: '/settings/roles', permission: 'roles' },
    { path: '/settings/api-keys', permission: 'api_keys' },
    { path: '/settings/webhooks', permission: 'webhooks' },
    { path: '/settings/custom-actions', permission: 'custom_actions' },
    { path: '/settings/sso', permission: 'settings.sso' }
  ]}
]

// Determine which plan tier feature is required for a protected route path
function getRoutePlanFeature(path: string): PlanFeature | undefined {
  // Billing and Profile are always accessible so unpaid users can purchase a plan or manage their profile
  if (path === '/settings/billing' || path.startsWith('/settings/billing/') || path === '/profile') {
    return undefined
  }
  if (path.startsWith('/chatbot') || path.startsWith('/agents') || path.startsWith('/knowledge-base') || path.startsWith('/settings/chatbot')) {
    return 'chatbot'
  }
  if (path.startsWith('/calling')) {
    return 'calling'
  }
  if (
    path.startsWith('/settings/developers') ||
    path.startsWith('/settings/webhooks') ||
    path.startsWith('/settings/api-keys') ||
    path.startsWith('/settings/custom-actions') ||
    path.startsWith('/settings/roles') ||
    path.startsWith('/settings/sso')
  ) {
    return 'enterprise'
  }
  return 'core'
}

// Find the first accessible route for the user
function getFirstAccessibleRoute(authStore: ReturnType<typeof useAuthStore>): string {
  // Unpaid workspaces are routed straight to Billing to activate a plan
  if (!authStore.hasActivePlan) {
    return '/settings/billing'
  }

  // If user is super admin or admin/owner, send directly to dashboard
  const roleName = authStore.user?.role?.name?.toLowerCase() || ''
  if (authStore.user?.is_super_admin || ['admin', 'owner', 'super admin', 'superadmin'].includes(roleName)) {
    return '/dashboard'
  }

  for (const item of navigationOrder) {
    // Check if user has permission for this item
    if (authStore.hasPermission(item.permission, 'read')) {
      return item.path
    }
    // Check child paths if available
    if (item.childPaths) {
      for (const child of item.childPaths) {
        if (authStore.hasPermission(child.permission, 'read')) {
          return child.path
        }
      }
    }
  }
  // Fallback to dashboard (if authenticated) or profile
  return authStore.isAuthenticated ? '/dashboard' : '/profile'
}

// Navigation guard
router.beforeEach((to, _from, next) => {
  const authStore = useAuthStore()

  // Hydrate the store from localStorage before any route decision
  if (!authStore.isAuthenticated) {
    authStore.restoreSession()
  }

  // Check if target route is public (explicitly requiresAuth: false or landing page)
  const isPublicRoute =
    to.path === '/' ||
    to.name === 'landing' ||
    to.meta.requiresAuth === false ||
    to.matched.some(record => record.meta?.requiresAuth === false)

  // For login or register pages, if user is already authenticated, redirect to dashboard or billing
  if (authStore.isAuthenticated && (to.name === 'login' || to.name === 'register')) {
    return next({ path: getFirstAccessibleRoute(authStore) })
  }

  // Public pages (landing, about, services, industries, legal) NEVER redirect to login
  if (isPublicRoute) {
    return next()
  }

  // Protected routes: redirect to login if not authenticated
  if (!authStore.isAuthenticated) {
    return next({ name: 'login', query: { redirect: to.fullPath } })
  }

  // Plan & subscription gating for protected routes (super admins bypass automatically via authStore)
  const requiredFeature = to.meta.planFeature ?? getRoutePlanFeature(to.path)
  if (requiredFeature) {
    if (!authStore.hasActivePlan) {
      return next({ path: '/settings/billing', query: { locked: 'true' } })
    }
    if (!authStore.hasPlanFeature(requiredFeature)) {
      return next({ path: '/settings/billing', query: { upgrade: requiredFeature } })
    }
  }

  // Check permission-based access for protected routes
  const requiredPermission = to.meta.permission
  if (requiredPermission) {
    if (!authStore.hasPermission(requiredPermission, 'read')) {
      return next({ path: getFirstAccessibleRoute(authStore) })
    }
  }

  next()
})

// Auto-recover when a lazy-loaded route chunk 404s after a new deployment
// (prevents clicking a sidebar tab from silently doing nothing)
router.onError((error, to) => {
  const msg = String(error?.message || '')
  if (
    msg.includes('Failed to fetch dynamically imported module') ||
    msg.includes('Importing a module script failed') ||
    msg.includes('Loading chunk')
  ) {
    const reloadKey = `chunk_reload_${to.fullPath}`
    if (!sessionStorage.getItem(reloadKey)) {
      sessionStorage.setItem(reloadKey, '1')
      window.location.assign(to.fullPath)
    }
  }
})

export default router

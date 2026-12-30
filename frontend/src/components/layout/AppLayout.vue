<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useContactsStore } from '@/stores/contacts'
import { Button } from '@/components/ui/button'
import { ScrollArea } from '@/components/ui/scroll-area'
import {
  ChevronLeft,
  ChevronRight,
  Menu,
  X,
  Lock,
  Sparkles
} from 'lucide-vue-next'
import NexWhatLogo from '@/components/common/NexWhatLogo.vue'
import { wsService } from '@/services/websocket'
import { authService } from '@/services/api'
import OrganizationSwitcher from './OrganizationSwitcher.vue'
import UserMenu from './UserMenu.vue'
import ActiveCallPanel from '@/components/calling/ActiveCallPanel.vue'
import { ScrollToTop } from '@/components/shared'
import { navigationSections, type NavSection } from './navigation'

useI18n() // Enable $t() in template

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const contactsStore = useContactsStore()
const isCollapsed = ref(false)
const isMobileMenuOpen = ref(false)
const isRouteLoading = ref(false)

let removeBeforeHook: (() => void) | null = null
let removeAfterHook: (() => void) | null = null
let removeErrorHook: (() => void) | null = null

removeBeforeHook = router.beforeEach((to, from) => {
  if (to.path !== from.path) {
    isRouteLoading.value = true
  }
})
removeAfterHook = router.afterEach(() => {
  isRouteLoading.value = false
})
removeErrorHook = router.onError(() => {
  isRouteLoading.value = false
})

onUnmounted(() => {
  removeBeforeHook?.()
  removeAfterHook?.()
  removeErrorHook?.()
})

// Refresh user data and connect WebSocket on mount
onMounted(async () => {
  if (authStore.isAuthenticated) {
    // Fetch fresh permissions & subscription status from server
    await authStore.refreshUserData()

    // Only fetch contacts and connect WebSocket when workspace has an active plan
    if (authStore.hasActivePlan) {
      contactsStore.fetchContacts()

      wsService.connect(async () => {
        try {
          const resp = await authService.getWSToken()
          return resp.data.data.token
        } catch {
          return null
        }
      })
    } else if (route.path !== '/settings/billing' && route.path !== '/profile') {
      router.replace('/settings/billing?locked=true')
    }
  }
})

function filterItems(items: NavSection['items']) {
  return items
    .filter(item => {
      if (item.childPermissions) {
        return item.childPermissions.some(p => authStore.hasPermission(p, 'read'))
      }
      return !item.permission || authStore.hasPermission(item.permission, 'read')
    })
    .map(item => {
      const filteredChildren = item.children?.filter(
        child => !child.permission || authStore.hasPermission(child.permission, 'read')
      )

      const originalPath = item.path
      const isActive = (originalPath === '/dashboard' || originalPath === '/')
        ? route.name === 'dashboard'
        : originalPath === '/chat'
          ? route.name === 'chat' || route.name === 'chat-conversation'
          : route.path.startsWith(originalPath)

      const isLocked = !!item.planFeature && !authStore.hasPlanFeature(item.planFeature)

      return {
        ...item,
        active: isActive,
        locked: isLocked,
        children: filteredChildren && filteredChildren.length > 0
          ? filteredChildren.map(c => ({
              ...c,
              locked: !!c.planFeature && !authStore.hasPlanFeature(c.planFeature)
            }))
          : undefined
      }
    })
}

const visibleSections = computed(() => {
  return navigationSections
    .map(section => ({
      ...section,
      items: filterItems(section.items)
    }))
    .filter(section => section.items.length > 0)
})

const mainSections = computed(() => visibleSections.value.filter(s => !s.pinBottom))
const bottomSections = computed(() => visibleSections.value.filter(s => s.pinBottom))
const settingsNavTabs = computed(() => {
  if (!route.path.startsWith('/settings')) return []
  const settingsItem = bottomSections.value.flatMap(s => s.items).find(i => i.path === '/settings')
  return settingsItem?.children || []
})

function isChildActive(childPaths: string[] | undefined): boolean {
  if (!childPaths) return false
  return childPaths.some(p => route.path === p || route.path.startsWith(p + '/'))
}

const toggleSidebar = () => {
  isCollapsed.value = !isCollapsed.value
}

const handleLogout = async () => {
  await authStore.logout()
  router.push('/')
}
</script>

<template>
  <div class="flex h-screen bg-[#0a0a0b] light:bg-gray-50">
    <!-- Skip link for accessibility -->
    <a href="#main-content" class="skip-link">{{ $t('nav.skipToMain') }}</a>

    <!-- Mobile header -->
    <header class="fixed top-0 left-0 right-0 z-50 flex h-12 items-center justify-between border-b border-white/[0.08] light:border-gray-200 bg-[#0a0a0b]/95 light:bg-white/95 backdrop-blur-sm px-3 md:hidden">
      <RouterLink to="/dashboard" class="flex items-center gap-2">
        <NexWhatLogo size="xs" :showBadge="false" />
      </RouterLink>
      <Button
        variant="ghost"
        size="icon"
        class="h-8 w-8 text-white/70 hover:text-white hover:bg-white/[0.08] light:text-gray-600 light:hover:text-gray-900 light:hover:bg-gray-100"
        aria-label="Toggle menu"
        :aria-expanded="isMobileMenuOpen"
        @click="isMobileMenuOpen = !isMobileMenuOpen"
      >
        <X v-if="isMobileMenuOpen" class="h-5 w-5" />
        <Menu v-else class="h-5 w-5" />
      </Button>
    </header>

    <!-- Mobile menu overlay -->
    <div
      v-if="isMobileMenuOpen"
      class="fixed inset-0 z-40 bg-black/60 light:bg-black/30 backdrop-blur-sm md:hidden"
      @click="isMobileMenuOpen = false"
    />

    <!-- Sidebar -->
    <aside
      :class="[
        'flex flex-col border-r border-white/[0.08] light:border-gray-200 bg-[#0a0a0b] light:bg-white transition-all duration-300',
        'fixed inset-y-0 left-0 z-40 md:relative',
        'transform md:transform-none',
        isMobileMenuOpen ? 'translate-x-0' : '-translate-x-full md:translate-x-0',
        isCollapsed ? 'w-64 md:w-16' : 'w-64'
      ]"
      role="navigation"
      aria-label="Main navigation"
    >
      <!-- Logo (hidden on mobile, shown in header instead) -->
      <div class="hidden md:flex h-12 items-center justify-between px-3 border-b border-white/[0.08] light:border-gray-200">
        <RouterLink to="/dashboard" class="flex items-center gap-2">
          <NexWhatLogo size="xs" :showText="!isCollapsed" :showBadge="false" />
        </RouterLink>
        <Button
          variant="ghost"
          size="icon"
          class="h-7 w-7 text-white/50 hover:text-white hover:bg-white/[0.08] light:text-gray-400 light:hover:text-gray-900 light:hover:bg-gray-100"
          :aria-label="isCollapsed ? $t('nav.expandSidebar') : $t('nav.collapseSidebar')"
          :aria-expanded="!isCollapsed"
          @click="toggleSidebar"
        >
          <ChevronLeft v-if="!isCollapsed" class="h-3.5 w-3.5" />
          <ChevronRight v-else class="h-3.5 w-3.5" />
        </Button>
      </div>
      <!-- Mobile logo spacer -->
      <div class="h-12 md:hidden" />

      <!-- Organization Switcher (Super Admin only) -->
      <OrganizationSwitcher :collapsed="isCollapsed" />

      <!-- Navigation -->
      <ScrollArea class="flex-1 py-2">
        <nav class="px-2" role="menubar">
          <template v-for="(section, sIdx) in mainSections" :key="section.label">
            <!-- Section header -->
            <div
              v-if="section.label && !isCollapsed"
              :class="['px-2.5 pt-4 pb-1 text-[10px] font-semibold uppercase tracking-wider text-white/30 light:text-gray-400', sIdx === 0 && 'pt-1']"
            >
              {{ $t(section.label) }}
            </div>
            <div v-else-if="sIdx > 0" :class="['my-2 mx-2.5 border-t border-white/[0.06] light:border-gray-200', isCollapsed && 'mx-1']" />

            <!-- Section items -->
            <div class="space-y-1">
              <template v-for="item in section.items" :key="item.path">
                <RouterLink
                  :to="item.locked ? (authStore.hasActivePlan ? `/settings/billing?upgrade=${item.planFeature}` : '/settings/billing?locked=true') : item.path"
                  :class="[
                    'nav-active-indicator btn-press flex items-center gap-2.5 rounded-xl px-3 py-2.5 text-[13px] font-medium transition-all duration-200',
                    item.locked
                      ? 'text-slate-500/70 hover:text-amber-300 hover:bg-amber-500/5 light:text-gray-400 light:hover:text-amber-600'
                      : item.active
                        ? 'bg-gradient-to-r from-emerald-500/15 via-emerald-500/10 to-transparent text-emerald-300 font-semibold border-l-2 border-emerald-400 shadow-sm shadow-emerald-950/30 light:bg-emerald-50 light:text-emerald-700 light:border-emerald-600'
                        : 'text-slate-400 hover:text-white hover:bg-white/[0.05] light:text-gray-600 light:hover:text-gray-900 light:hover:bg-gray-100',
                    isCollapsed && 'md:justify-center md:px-2'
                  ]"
                  :data-active="item.active && !item.locked"
                  role="menuitem"
                  :aria-current="item.active && !item.locked ? 'page' : undefined"
                  @click="isMobileMenuOpen = false"
                >
                  <div class="relative shrink-0 flex items-center justify-center">
                    <component :is="item.icon" :class="['h-4 w-4', item.locked ? 'text-slate-500/70' : (item.active ? 'text-emerald-400' : 'text-slate-400')]" aria-hidden="true" />
                    <!-- Green unread dot indicator on Chat icon -->
                    <span
                      v-if="!item.locked && item.path === '/chat' && contactsStore.hasUnread"
                      class="absolute -top-1 -right-1 flex h-2.5 w-2.5"
                      title="Unread messages"
                    >
                      <span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-emerald-400 opacity-75" />
                      <span class="relative inline-flex rounded-full h-2.5 w-2.5 bg-emerald-500 ring-2 ring-[#0a0a0b] light:ring-white" />
                    </span>
                  </div>
                  <span :class="isCollapsed && 'md:sr-only'">{{ $t(item.name) }}</span>
                  <!-- Lock indicator for features not on current plan -->
                  <Lock
                    v-if="item.locked && !isCollapsed"
                    class="ml-auto h-3.5 w-3.5 text-amber-500/80 shrink-0"
                    :title="authStore.hasActivePlan ? 'Upgrade plan to unlock' : 'Purchase a plan to unlock'"
                  />
                  <!-- Unread count badge on the right when expanded -->
                  <span
                    v-else-if="item.path === '/chat' && contactsStore.hasUnread && !isCollapsed"
                    class="ml-auto inline-flex items-center justify-center rounded-full bg-emerald-500/20 px-2 py-0.5 text-[11px] font-semibold text-emerald-400 light:bg-emerald-100 light:text-emerald-700"
                  >
                    {{ contactsStore.totalUnreadCount }}
                  </span>
                </RouterLink>

                <!-- Submenu items -->
                <template v-if="item.children && item.active && !isCollapsed">
                  <RouterLink
                    v-for="child in item.children"
                    :key="child.path"
                    :to="child.path"
                    :class="[
                      'flex items-center gap-2.5 rounded-lg px-2.5 py-1.5 text-[12px] transition-all duration-200 ml-4',
                      route.path === child.path
                        ? 'bg-emerald-500/10 text-emerald-300 font-semibold light:bg-emerald-50 light:text-emerald-700'
                        : 'text-slate-400 hover:text-white hover:bg-white/[0.03] light:text-gray-500 light:hover:text-gray-800'
                    ]"
                    role="menuitem"
                    :aria-current="route.path === child.path ? 'page' : undefined"
                    @click="isMobileMenuOpen = false"
                  >
                    <component :is="child.icon" class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
                    <span>{{ $t(child.name) }}</span>
                  </RouterLink>
                </template>
              </template>
            </div>
          </template>
        </nav>
      </ScrollArea>

      <!-- Bottom-pinned navigation (Settings) -->
      <div v-if="bottomSections.length > 0" class="border-t border-white/[0.06] light:border-gray-200 px-2 py-2">
        <template v-for="section in bottomSections" :key="section.label">
          <template v-for="item in section.items" :key="item.path">
            <RouterLink
              :to="!authStore.hasActivePlan && item.path === '/settings' ? '/settings/billing' : item.path"
              :class="[
                'nav-active-indicator btn-press flex items-center gap-2.5 rounded-lg px-2.5 py-2 text-[13px] font-medium transition-all duration-200',
                item.active
                  ? 'bg-white/[0.08] text-white light:bg-gray-100 light:text-gray-900'
                  : 'text-white/50 hover:text-white hover:bg-white/[0.06] light:text-gray-500 light:hover:text-gray-900 light:hover:bg-gray-50',
                isCollapsed && 'md:justify-center md:px-2'
              ]"
              :data-active="item.active"
              role="menuitem"
              :aria-current="item.active ? 'page' : undefined"
              @click="isMobileMenuOpen = false"
            >
              <component :is="item.icon" class="h-4 w-4 shrink-0" aria-hidden="true" />
              <span :class="isCollapsed && 'md:sr-only'">{{ $t(item.name) }}</span>
            </RouterLink>
          </template>
        </template>
      </div>

      <!-- User Menu -->
      <UserMenu :collapsed="isCollapsed" @logout="handleLogout" />
    </aside>

    <!-- Main content -->
    <main id="main-content" class="flex-1 flex flex-col overflow-hidden pt-12 md:pt-0 bg-[#0a0a0b] light:bg-gray-50 relative" role="main">
      <!-- Instant top navigation loading indicator so tab clicks always give immediate feedback -->
      <div
        v-if="isRouteLoading"
        class="absolute top-0 left-0 right-0 z-50 h-[2px] bg-emerald-500/20 overflow-hidden pointer-events-none"
      >
        <div class="h-full w-1/3 bg-gradient-to-r from-emerald-400 via-teal-300 to-emerald-500 animate-pulse rounded-full" />
      </div>

      <!-- Unpaid / Plan Required Top Banner -->
      <div
        v-if="!authStore.hasActivePlan"
        class="shrink-0 bg-gradient-to-r from-amber-500/15 via-orange-500/10 to-amber-500/15 border-b border-amber-500/25 px-4 py-2.5 flex items-center justify-between gap-3 text-xs"
      >
        <div class="flex items-center gap-2 text-amber-200 light:text-amber-800">
          <Lock class="h-3.5 w-3.5 text-amber-400 shrink-0" />
          <span>
            <strong>Plan Activation Required:</strong> Purchase a subscription plan to unlock WhatsApp messaging, campaigns, chatbots, and all workspace features.
          </span>
        </div>
        <RouterLink
          to="/settings/billing"
          class="shrink-0 inline-flex items-center gap-1.5 rounded-lg bg-amber-500 hover:bg-amber-400 text-black font-semibold px-3 py-1 text-xs transition-colors"
        >
          <Sparkles class="h-3 w-3" />
          Choose Plan
        </RouterLink>
      </div>

      <!-- Horizontal Settings Navigation Bar (replaces cluttered vertical sidebar dropdown) -->
      <div
        v-if="settingsNavTabs.length > 0"
        class="shrink-0 border-b border-white/[0.08] light:border-gray-200 bg-[#0d1017]/95 light:bg-white/95 backdrop-blur-sm px-4 py-2 overflow-x-auto"
      >
        <div class="flex items-center gap-1.5 min-w-max">
          <RouterLink
            v-for="tab in settingsNavTabs"
            :key="tab.path"
            :to="tab.locked ? (authStore.hasActivePlan ? `/settings/billing?upgrade=${tab.planFeature}` : '/settings/billing?locked=true') : tab.path"
            :class="[
              'inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-medium whitespace-nowrap transition-all duration-150',
              tab.locked
                ? 'text-slate-500 hover:text-amber-300 hover:bg-amber-500/10 light:text-gray-400'
                : (route.path === tab.path || (tab.path !== '/settings' && route.path.startsWith(tab.path + '/')))
                  ? 'bg-emerald-500/15 text-emerald-300 border border-emerald-500/30 font-semibold shadow-sm light:bg-emerald-50 light:text-emerald-700 light:border-emerald-200'
                  : 'text-slate-400 hover:text-white hover:bg-white/[0.06] border border-transparent light:text-gray-600 light:hover:text-gray-900 light:hover:bg-gray-100'
            ]"
            :aria-current="route.path === tab.path ? 'page' : undefined"
          >
            <component :is="tab.icon" class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
            <span>{{ $t(tab.name) }}</span>
            <Lock v-if="tab.locked" class="h-3 w-3 text-amber-500/80 shrink-0" />
          </RouterLink>
        </div>
      </div>

      <div class="flex-1 overflow-y-auto">
        <RouterView v-slot="{ Component, route: viewRoute }">
          <component :is="Component" :key="viewRoute.meta.stableKey ? String(viewRoute.name) : viewRoute.path" />
        </RouterView>
      </div>
      <ActiveCallPanel />
      <ScrollToTop />
    </main>
  </div>
</template>

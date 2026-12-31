<script setup lang="ts">
import { computed, defineAsyncComponent } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { Users, Shield, UserCheck } from 'lucide-vue-next'

const UsersView = defineAsyncComponent(() => import('./UsersView.vue'))
const TeamsView = defineAsyncComponent(() => import('./TeamsView.vue'))
const RolesView = defineAsyncComponent(() => import('./RolesView.vue'))

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

type SubTab = 'users' | 'teams' | 'roles'

const tabs = computed(() => {
  const list: Array<{ id: SubTab; label: string; icon: any; locked?: boolean }> = []
  if (authStore.hasPermission('users', 'read')) {
    list.push({ id: 'users', label: 'Users', icon: UserCheck })
  }
  if (authStore.hasPermission('teams', 'read')) {
    list.push({ id: 'teams', label: 'Teams', icon: Users })
  }
  if (authStore.hasPermission('roles', 'read')) {
    list.push({
      id: 'roles',
      label: 'Roles & Permissions',
      icon: Shield,
      locked: !authStore.hasPlanFeature('enterprise')
    })
  }
  return list
})

const activeTab = computed<SubTab>(() => {
  const q = String(route.query.tab || '').toLowerCase()
  if (q === 'teams' || q === 'roles' || q === 'users') {
    return q
  }
  if (route.path === '/settings/teams') return 'teams'
  if (route.path === '/settings/roles') return 'roles'
  return tabs.value[0]?.id || 'users'
})

function selectTab(tab: { id: SubTab; locked?: boolean }) {
  if (tab.locked) {
    router.push('/settings/billing?upgrade=enterprise')
    return
  }
  router.replace({ path: '/settings/team-access', query: { tab: tab.id } })
}
</script>

<template>
  <div class="flex flex-col h-full">
    <!-- Unified Sub-Tab Switcher -->
    <div class="shrink-0 px-6 pt-4 pb-2 bg-[#080c14] light:bg-gray-50">
      <div class="inline-flex items-center gap-1 rounded-xl border border-white/10 light:border-slate-200 bg-white/[0.03] light:bg-white p-1 shadow-xs">
        <button
          v-for="tab in tabs"
          :key="tab.id"
          type="button"
          @click="selectTab(tab)"
          :class="[
            'inline-flex items-center gap-2 rounded-lg px-4 py-2 text-xs font-semibold transition-all',
            activeTab === tab.id
              ? 'bg-[#0A4740] text-white shadow-xs'
              : 'text-slate-400 hover:text-white light:text-slate-600 light:hover:text-slate-900 light:hover:bg-slate-100'
          ]"
        >
          <component :is="tab.icon" class="h-3.5 w-3.5" />
          <span>{{ tab.label }}</span>
        </button>
      </div>
    </div>

    <!-- Active Panel -->
    <div class="flex-1 min-h-0 overflow-hidden">
      <UsersView v-if="activeTab === 'users'" />
      <TeamsView v-else-if="activeTab === 'teams'" />
      <RolesView v-else-if="activeTab === 'roles'" />
    </div>
  </div>
</template>

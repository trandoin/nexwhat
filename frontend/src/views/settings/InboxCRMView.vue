<script setup lang="ts">
import { computed, defineAsyncComponent } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { Contact, Tags, MessageSquareText } from 'lucide-vue-next'

const ContactsView = defineAsyncComponent(() => import('./ContactsView.vue'))
const TagsView = defineAsyncComponent(() => import('./TagsView.vue'))
const CannedResponsesView = defineAsyncComponent(() => import('./CannedResponsesView.vue'))

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

type SubTab = 'contacts' | 'tags' | 'canned-responses'

const tabs = computed(() => {
  const list: Array<{ id: SubTab; label: string; icon: any }> = []
  if (authStore.hasPermission('contacts', 'read')) {
    list.push({ id: 'contacts', label: 'Contacts', icon: Contact })
  }
  if (authStore.hasPermission('tags', 'read')) {
    list.push({ id: 'tags', label: 'Tags', icon: Tags })
  }
  if (authStore.hasPermission('canned_responses', 'read')) {
    list.push({ id: 'canned-responses', label: 'Canned Responses', icon: MessageSquareText })
  }
  return list
})

const activeTab = computed<SubTab>(() => {
  const q = String(route.query.tab || '').toLowerCase()
  if (q === 'contacts' || q === 'tags' || q === 'canned-responses') {
    return q
  }
  if (route.path === '/settings/tags') return 'tags'
  if (route.path === '/settings/canned-responses') return 'canned-responses'
  return tabs.value[0]?.id || 'contacts'
})

function selectTab(id: SubTab) {
  router.replace({ path: '/settings/inbox-crm', query: { tab: id } })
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
          @click="selectTab(tab.id)"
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
      <ContactsView v-if="activeTab === 'contacts'" />
      <TagsView v-else-if="activeTab === 'tags'" />
      <CannedResponsesView v-else-if="activeTab === 'canned-responses'" />
    </div>
  </div>
</template>

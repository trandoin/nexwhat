<script setup lang="ts">
import { ref, computed } from 'vue'
import { RouterLink } from 'vue-router'
import PublicNavbar from '@/components/layout/PublicNavbar.vue'
import PublicFooter from '@/components/layout/PublicFooter.vue'
import { whatsappArticles } from '@/data/whatsappArticles'
import { BookOpen, Search, Clock, ArrowRight, Sparkles, Tag } from 'lucide-vue-next'

const searchQuery = ref('')
const selectedCategory = ref<string>('All')

const categories = ['All', 'Cloud API', 'Deliverability', 'Pricing & Billing', 'Automation', 'Compliance & Security']

const filteredArticles = computed(() => {
  return whatsappArticles.filter((article) => {
    const matchesCategory = selectedCategory.value === 'All' || article.category === selectedCategory.value
    const q = searchQuery.value.trim().toLowerCase()
    const matchesQuery =
      !q ||
      article.title.toLowerCase().includes(q) ||
      article.excerpt.toLowerCase().includes(q) ||
      article.category.toLowerCase().includes(q)
    return matchesCategory && matchesQuery
  })
})
</script>

<template>
  <div class="min-h-screen bg-[#07090e] text-slate-100 selection:bg-emerald-500 selection:text-white flex flex-col font-sans">
    <PublicNavbar />

    <main class="flex-1 max-w-6xl mx-auto w-full px-4 sm:px-6 lg:px-8 py-12 lg:py-16">
      <!-- Hero -->
      <div class="text-center max-w-3xl mx-auto mb-12">
        <div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-emerald-500/10 border border-emerald-500/20 text-emerald-400 text-xs font-semibold mb-4">
          <BookOpen class="h-3.5 w-3.5" />
          <span>WhatsApp Business API Knowledge Hub</span>
        </div>
        <h1 class="text-3xl sm:text-5xl font-extrabold text-white tracking-tight mb-4">
          WhatsApp Guides, Articles & Best Practices
        </h1>
        <p class="text-slate-400 text-sm sm:text-base">
          Actionable playbooks on Meta WhatsApp Cloud API, broadcast deliverability, zero-markup billing, chatbot automation, and enterprise compliance.
        </p>
      </div>

      <!-- Search & Category Filter -->
      <div class="flex flex-col md:flex-row items-center justify-between gap-4 mb-10">
        <div class="flex flex-wrap items-center justify-center md:justify-start gap-2">
          <button
            v-for="cat in categories"
            :key="cat"
            @click="selectedCategory = cat"
            :class="[
              'px-3.5 py-1.5 rounded-full text-xs font-semibold transition-all border',
              selectedCategory === cat
                ? 'bg-emerald-500 text-black border-emerald-400 shadow-lg shadow-emerald-500/20'
                : 'bg-white/[0.03] text-slate-300 border-white/[0.08] hover:border-white/20 hover:text-white'
            ]"
          >
            {{ cat }}
          </button>
        </div>

        <div class="relative w-full md:w-72">
          <Search class="h-4 w-4 absolute left-3.5 top-1/2 -translate-y-1/2 text-slate-500" />
          <input
            v-model="searchQuery"
            type="text"
            placeholder="Search WhatsApp articles..."
            class="w-full pl-10 pr-4 py-2 rounded-xl bg-white/[0.04] border border-white/[0.08] text-xs text-white placeholder:text-slate-500 focus:outline-none focus:border-emerald-500/50"
          />
        </div>
      </div>

      <!-- Articles Grid -->
      <div v-if="filteredArticles.length > 0" class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <RouterLink
          v-for="article in filteredArticles"
          :key="article.slug"
          :to="`/articles/${article.slug}`"
          class="group rounded-2xl bg-white/[0.02] border border-white/[0.08] hover:border-emerald-500/40 p-6 flex flex-col justify-between transition-all hover:-translate-y-1 hover:shadow-2xl hover:shadow-emerald-950/30"
        >
          <div>
            <div class="flex items-center justify-between gap-2 mb-3">
              <span class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-emerald-500/10 border border-emerald-500/20 text-emerald-400 text-[11px] font-semibold">
                <Tag class="h-3 w-3" />
                {{ article.category }}
              </span>
              <span class="inline-flex items-center gap-1 text-[11px] text-slate-500">
                <Clock class="h-3 w-3" />
                {{ article.readTime }}
              </span>
            </div>

            <h2 class="text-lg font-bold text-white group-hover:text-emerald-300 transition-colors leading-snug mb-2.5">
              {{ article.title }}
            </h2>

            <p class="text-xs text-slate-400 leading-relaxed line-clamp-3">
              {{ article.excerpt }}
            </p>
          </div>

          <div class="mt-6 pt-4 border-t border-white/[0.06] flex items-center justify-between text-xs">
            <span class="text-slate-500">{{ article.publishedAt }}</span>
            <span class="text-emerald-400 font-semibold inline-flex items-center gap-1 group-hover:gap-2 transition-all">
              Read Article
              <ArrowRight class="h-3.5 w-3.5" />
            </span>
          </div>
        </RouterLink>
      </div>

      <div v-else class="text-center py-16 rounded-2xl border border-white/[0.06] bg-white/[0.02]">
        <p class="text-sm text-slate-400">No articles matched your search. Try another keyword or category.</p>
      </div>

      <!-- Bottom CTA -->
      <div class="mt-16 rounded-3xl border border-emerald-500/20 bg-gradient-to-r from-emerald-500/10 via-teal-500/5 to-transparent p-8 flex flex-col md:flex-row items-center justify-between gap-6">
        <div>
          <h3 class="text-xl font-bold text-white flex items-center gap-2">
            <Sparkles class="h-5 w-5 text-emerald-400" />
            Ready to launch Official WhatsApp Cloud API with 0% Markup?
          </h3>
          <p class="text-xs sm:text-sm text-slate-400 mt-1">
            Connect your WhatsApp Business number in minutes with scheduled broadcasts, smart pacing delays, and automated chatbots.
          </p>
        </div>
        <RouterLink
          to="/register"
          class="shrink-0 px-6 py-3 rounded-xl bg-gradient-to-r from-emerald-500 to-teal-400 text-black font-bold text-xs hover:brightness-110 transition-all shadow-lg shadow-emerald-500/20 inline-flex items-center gap-2"
        >
          Get Started with NexWhat
          <ArrowRight class="h-4 w-4" />
        </RouterLink>
      </div>
    </main>

    <PublicFooter />
  </div>
</template>

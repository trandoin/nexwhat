<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, RouterLink } from 'vue-router'
import PublicNavbar from '@/components/layout/PublicNavbar.vue'
import PublicFooter from '@/components/layout/PublicFooter.vue'
import { getArticleBySlug, whatsappArticles } from '@/data/whatsappArticles'
import { ArrowLeft, Clock, CheckCircle2, Tag, ArrowRight, BookOpen } from 'lucide-vue-next'

const route = useRoute()

const article = computed(() => getArticleBySlug(String(route.params.slug || '')))

const relatedArticles = computed(() => {
  if (!article.value) return whatsappArticles.slice(0, 3)
  return whatsappArticles.filter((a) => a.slug !== article.value?.slug).slice(0, 3)
})
</script>

<template>
  <div class="min-h-screen bg-[#07090e] text-slate-100 selection:bg-emerald-500 selection:text-white flex flex-col font-sans">
    <PublicNavbar />

    <main class="flex-1 max-w-4xl mx-auto w-full px-4 sm:px-6 lg:px-8 py-12 lg:py-16">
      <RouterLink
        to="/articles"
        class="inline-flex items-center gap-1.5 text-xs font-medium text-slate-400 hover:text-emerald-400 transition-colors mb-8"
      >
        <ArrowLeft class="h-3.5 w-3.5" />
        Back to All WhatsApp Articles
      </RouterLink>

      <article v-if="article" class="space-y-8">
        <header class="space-y-4 border-b border-white/[0.08] pb-8">
          <div class="flex flex-wrap items-center gap-3 text-xs">
            <span class="inline-flex items-center gap-1 px-3 py-1 rounded-full bg-emerald-500/10 border border-emerald-500/20 text-emerald-400 font-semibold">
              <Tag class="h-3 w-3" />
              {{ article.category }}
            </span>
            <span class="inline-flex items-center gap-1 text-slate-400">
              <Clock class="h-3.5 w-3.5" />
              {{ article.readTime }}
            </span>
            <span class="text-slate-500">•</span>
            <span class="text-slate-400">{{ article.publishedAt }}</span>
            <span class="text-slate-500">•</span>
            <span class="text-slate-400">By {{ article.author }}</span>
          </div>

          <h1 class="text-3xl sm:text-4xl font-extrabold text-white tracking-tight leading-tight">
            {{ article.title }}
          </h1>

          <p class="text-base text-slate-300 leading-relaxed">
            {{ article.excerpt }}
          </p>
        </header>

        <!-- Key Takeaways -->
        <div class="p-6 rounded-2xl bg-emerald-500/[0.06] border border-emerald-500/20">
          <h2 class="text-sm font-bold text-emerald-300 uppercase tracking-wider mb-3 flex items-center gap-2">
            <BookOpen class="h-4 w-4" />
            Key Takeaways
          </h2>
          <ul class="space-y-2">
            <li
              v-for="(item, idx) in article.keyTakeaways"
              :key="idx"
              class="flex items-start gap-2.5 text-sm text-slate-200"
            >
              <CheckCircle2 class="h-4 w-4 text-emerald-400 shrink-0 mt-0.5" />
              <span>{{ item }}</span>
            </li>
          </ul>
        </div>

        <!-- Article Sections -->
        <div class="space-y-8">
          <section
            v-for="(section, idx) in article.sections"
            :key="idx"
            class="space-y-4"
          >
            <h2 class="text-xl font-bold text-white tracking-tight">
              {{ section.heading }}
            </h2>
            <p
              v-for="(para, pIdx) in section.paragraphs"
              :key="pIdx"
              class="text-sm sm:text-[15px] text-slate-300 leading-relaxed"
            >
              {{ para }}
            </p>
            <ul v-if="section.bullets && section.bullets.length" class="space-y-2.5 pl-1 pt-1">
              <li
                v-for="(bullet, bIdx) in section.bullets"
                :key="bIdx"
                class="flex items-start gap-2.5 text-sm text-slate-300 leading-relaxed"
              >
                <span class="h-1.5 w-1.5 rounded-full bg-emerald-400 shrink-0 mt-2" />
                <span>{{ bullet }}</span>
              </li>
            </ul>
          </section>
        </div>

        <!-- Related Articles -->
        <div class="pt-10 border-t border-white/[0.08]">
          <h3 class="text-lg font-bold text-white mb-5">More WhatsApp Guides</h3>
          <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
            <RouterLink
              v-for="rel in relatedArticles"
              :key="rel.slug"
              :to="`/articles/${rel.slug}`"
              class="p-4 rounded-xl bg-white/[0.02] border border-white/[0.08] hover:border-emerald-500/40 transition-all flex flex-col justify-between group"
            >
              <div>
                <div class="text-[10px] font-semibold uppercase tracking-wider text-emerald-400 mb-1.5">
                  {{ rel.category }}
                </div>
                <div class="text-xs font-bold text-white group-hover:text-emerald-300 line-clamp-3">
                  {{ rel.title }}
                </div>
              </div>
              <div class="mt-3 text-[11px] text-emerald-400 inline-flex items-center gap-1 font-medium">
                Read <ArrowRight class="h-3 w-3" />
              </div>
            </RouterLink>
          </div>
        </div>
      </article>

      <div v-else class="text-center py-20 rounded-2xl border border-white/[0.08] bg-white/[0.02]">
        <h2 class="text-xl font-bold text-white mb-2">Article Not Found</h2>
        <p class="text-sm text-slate-400 mb-6">The WhatsApp guide you are looking for does not exist or has moved.</p>
        <RouterLink
          to="/articles"
          class="inline-flex items-center gap-2 px-5 py-2.5 rounded-xl bg-emerald-500 text-black font-bold text-xs"
        >
          Browse All Articles
        </RouterLink>
      </div>
    </main>

    <PublicFooter />
  </div>
</template>

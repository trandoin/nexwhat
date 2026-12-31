<script setup lang="ts">
import { computed } from 'vue'
import { cn } from '@/lib/utils'

const props = defineProps<{
  modelValue?: string | number
  type?: string
  placeholder?: string
  disabled?: boolean
  class?: string
}>()

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const modelValue = computed({
  get: () => props.modelValue?.toString() ?? '',
  set: (value) => emit('update:modelValue', value)
})
</script>

<template>
  <input
    v-model="modelValue"
    :type="type ?? 'text'"
    :placeholder="placeholder"
    :disabled="disabled"
    :class="cn(
      'flex h-10 w-full rounded-xl border border-white/[0.12] bg-white/[0.04] px-3.5 py-2 text-sm text-white transition-all duration-150 placeholder:text-white/40 hover:border-white/25 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-500/30 focus-visible:border-emerald-500/60 disabled:cursor-not-allowed disabled:opacity-50 light:bg-white light:border-slate-300 light:text-slate-900 light:placeholder:text-slate-400 light:hover:border-slate-400 light:focus-visible:ring-emerald-500/25 light:focus-visible:border-emerald-600',
      props.class
    )"
  />
</template>

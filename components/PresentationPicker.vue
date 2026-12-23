<template>
  <fieldset class="rounded-xl border border-emerald-200 bg-emerald-50 p-3 text-sm text-emerald-900">
    <legend class="px-1 font-bold">簡報</legend>
    <div class="grid gap-2 sm:grid-cols-3">
      <label v-for="option in options" :key="option.value" class="flex cursor-pointer gap-2 rounded-lg border bg-white p-2.5" :class="mode === option.value ? 'border-emerald-500 ring-1 ring-emerald-500' : 'border-gray-200'">
        <input v-model="mode" type="radio" :name="groupName" :value="option.value" class="mt-0.5 h-4 w-4 shrink-0">
        <span><strong>{{ option.label }}</strong><br><span class="text-xs">{{ option.hint }}</span></span>
      </label>
    </div>
    <div v-if="mode === 'google'" class="mt-3 space-y-2">
      <a :href="NEW_GOOGLE_PRESENTATION_URL" target="_blank" rel="noopener noreferrer" class="inline-block rounded-lg bg-emerald-600 px-3 py-2 font-bold text-white hover:bg-emerald-700">＋ 開新 Google 簡報 ↗</a>
      <ol class="list-decimal space-y-1 pl-5">
        <li>開新簡報，或開啟既有的 Google 簡報。</li>
        <li>在「共用」中設為「知道連結的任何人」可檢視（要一起編輯則選編輯者）。</li>
        <li>複製網址，貼到「主要網址」後發布。</li>
      </ol>
    </div>
  </fieldset>
</template>

<script setup lang="ts">
import { useId } from 'vue'
import { NEW_GOOGLE_PRESENTATION_URL, type PresentationMode } from '@/utils/googlePresentation'

const mode = defineModel<PresentationMode>({ required: true })
const groupName = useId()
const options: { value: PresentationMode; label: string; hint: string }[] = [
  { value: 'local', label: '站內簡報', hint: '發布時自動建立，存在本站' },
  { value: 'google', label: 'Google 簡報', hint: '貼上網址，存在自己的 Google 帳號' },
  { value: 'none', label: '不使用簡報', hint: '自行填寫主要網址' }
]
</script>

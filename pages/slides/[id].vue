<template>
  <main class="mx-auto max-w-[1600px] px-3 py-5 md:px-6">
    <div v-if="loadError" class="rounded-xl bg-red-50 p-6 text-red-700">無法開啟簡報：{{ loadError.statusMessage || loadError.message }}</div>
    <div v-else-if="slides.length" class="space-y-4">
      <header class="flex flex-wrap items-center gap-3 rounded-xl border bg-white p-3 shadow-sm">
        <NuxtLink to="/" class="rounded-lg px-3 py-2 text-gray-600 hover:bg-gray-100">← 返回公告</NuxtLink>
        <h1 class="min-w-0 flex-1 truncate text-lg font-bold text-gray-900">{{ title }}</h1>
        <span v-if="editing" class="text-xs" :class="saveError ? 'text-red-600' : 'text-gray-500'">{{ saveError || saveLabel }}</span>
        <div class="relative">
          <button type="button" class="rounded-lg border px-3 py-2 text-sm font-bold text-gray-700 disabled:opacity-50" :disabled="!!exporting" @click="showExportMenu = !showExportMenu">{{ exporting || '匯出 ▾' }}</button>
          <div v-if="showExportMenu" class="absolute right-0 z-30 mt-1 w-52 rounded-xl border bg-white p-1 shadow-xl">
            <button type="button" class="block w-full rounded-lg px-3 py-2 text-left text-sm hover:bg-gray-100" @click="exportPresentation('pdf')">下載 PDF</button>
            <button type="button" class="block w-full rounded-lg px-3 py-2 text-left text-sm hover:bg-gray-100" @click="exportPresentation('pptx')">下載 PowerPoint (.pptx)</button>
            <button type="button" class="block w-full rounded-lg px-3 py-2 text-left text-sm hover:bg-gray-100" @click="showExportMenu = false; showGoogleHelp = true">匯入 Google 簡報…</button>
            <p class="border-t px-3 py-2 text-[11px] leading-relaxed text-gray-500">本站播放轉場不包含在匯出檔中。</p>
          </div>
        </div>
        <button v-if="!editing" type="button" class="rounded-lg border px-3 py-2 text-sm font-bold text-gray-700" @click="showPassword = true">編輯簡報</button>
        <button v-else type="button" class="rounded-lg border px-3 py-2 text-sm font-bold text-gray-700" @click="saveSlides">儲存</button>
        <button type="button" class="rounded-lg bg-indigo-600 px-4 py-2 text-sm font-bold text-white" @click="startPresenting">▶ 播放</button>
      </header>

      <div v-if="showPassword" class="rounded-xl border border-indigo-200 bg-indigo-50 p-4">
        <label class="block text-sm font-bold text-indigo-900">輸入管理員密碼以編輯
          <input v-model="passwordInput" type="password" class="mt-2 w-full max-w-xs rounded-lg border p-2" @keyup.enter="unlockEditor">
        </label>
        <p v-if="passwordError" class="mt-2 text-sm text-red-600">{{ passwordError }}</p>
        <button type="button" class="mt-3 rounded-lg bg-indigo-600 px-4 py-2 text-sm font-bold text-white" @click="unlockEditor">確認</button>
      </div>
      <div v-if="exportError" class="rounded-xl border border-red-200 bg-red-50 p-3 text-sm text-red-700" role="alert">{{ exportError }}</div>
      <div v-if="imageError" class="rounded-xl border border-red-200 bg-red-50 p-3 text-sm text-red-700" role="alert">{{ imageError }}</div>
      <div v-if="showGoogleHelp" class="rounded-xl border border-indigo-200 bg-indigo-50 p-4 text-sm text-indigo-950">
        <div class="flex items-start justify-between gap-3"><h2 class="font-bold">在 Google 簡報中編輯</h2><button type="button" aria-label="關閉說明" @click="showGoogleHelp = false">✕</button></div>
        <p class="mt-2">先下載可編輯的 PPTX，再上傳到 Google 雲端硬碟，使用 Google 簡報開啟。若需原生 Google 簡報格式，可在 Google 簡報內選「檔案 → 另存為 Google 簡報」。</p>
        <button type="button" class="mt-3 rounded-lg bg-indigo-600 px-3 py-2 font-bold text-white disabled:opacity-50" :disabled="!!exporting" @click="downloadForGoogle">下載 PPTX 並開啟雲端硬碟 ↗</button>
      </div>

      <div class="grid gap-4 lg:grid-cols-[190px_minmax(0,1fr)_240px]">
        <aside class="max-h-[75vh] space-y-2 overflow-y-auto rounded-xl border bg-white p-3">
          <h2 class="px-1 text-xs font-bold uppercase tracking-wide text-gray-500">投影片</h2>
          <button v-for="(slide, index) in slides" :key="slide.id" type="button" class="w-full rounded-lg border p-2 text-left" :class="activeIndex === index ? 'border-indigo-500 bg-indigo-50' : 'border-gray-200'" @click="activeIndex = index; selectedId = null">
            <span class="mb-1 block text-xs font-bold text-gray-500">{{ index + 1 }}</span>
            <span class="block aspect-video overflow-hidden rounded border text-[8px]" :style="slideStyle(slide)">
              <span v-for="element in slide.elements.filter(e => e.type === 'text').slice(0, 2)" :key="element.id" class="block truncate px-1" :style="{ color: element.color }">{{ element.text || '文字' }}</span>
              <span v-if="slide.elements.some(e => e.type === 'image')" class="block px-1">▧ 圖片</span>
            </span>
          </button>
        </aside>

        <section class="min-w-0 space-y-3">
          <div v-if="editing" class="flex flex-wrap gap-2 rounded-xl border bg-white p-3 text-sm">
            <button type="button" class="rounded-lg bg-indigo-100 px-3 py-2 font-bold text-indigo-800" @click="addSlide">＋ 投影片</button>
            <button type="button" class="rounded-lg border px-3 py-2" @click="duplicateSlide">複製</button>
            <button type="button" class="rounded-lg border px-3 py-2" :disabled="activeIndex === 0" @click="moveSlide(-1)">上移</button>
            <button type="button" class="rounded-lg border px-3 py-2" :disabled="activeIndex === slides.length - 1" @click="moveSlide(1)">下移</button>
            <button type="button" class="rounded-lg border px-3 py-2 text-red-600" :disabled="slides.length === 1" @click="deleteSlide">刪除</button>
            <span class="mx-1 border-l"></span>
            <button type="button" class="rounded-lg border px-3 py-2" @click="addText()">＋ 文字</button>
            <button type="button" class="rounded-lg border px-3 py-2" title="將目前文字行設為項目符號清單" @mousedown.prevent @click="applyList('bullet')">• 項目符號</button>
            <button type="button" class="rounded-lg border px-3 py-2" title="將目前文字行設為編號清單" @mousedown.prevent @click="applyList('number')">1. 編號清單</button>
            <button type="button" class="rounded-lg border px-3 py-2" @click="imageInput?.click()">＋ 圖片</button>
            <select v-model="newShape" class="rounded-lg border px-2 py-2" aria-label="圖形種類"><option value="rectangle">矩形</option><option value="ellipse">橢圓</option><option value="triangle">三角形</option><option value="line">直線</option></select>
            <button type="button" class="rounded-lg border px-3 py-2" @click="addShape">＋ 圖形</button>
            <span class="mx-1 border-l"></span>
            <button type="button" class="rounded-lg border px-3 py-2" :disabled="historyIndex === 0" @click="undo">↶ 復原</button>
            <button type="button" class="rounded-lg border px-3 py-2" :disabled="historyIndex >= history.length - 1" @click="redo">↷ 重做</button>
            <input ref="imageInput" type="file" class="hidden" accept="image/png,image/jpeg,image/webp" @change="addImage">
          </div>
          <div ref="canvas" class="slide-canvas relative aspect-video w-full overflow-hidden rounded-xl border bg-white shadow-lg" :style="slideStyle(currentSlide)" @click.self="selectedId = null">
            <div v-for="element in currentSlide?.elements || []" :key="element.id" class="absolute" :class="editing && selectedId === element.id ? 'outline outline-2 outline-indigo-500' : ''" :style="elementStyle(element)" @pointerdown.stop="beginDrag($event, element)">
              <textarea v-if="editing && element.type === 'text'" :value="element.text" :data-element-id="element.id" class="slide-textarea block h-full w-full whitespace-pre-wrap break-words" :style="textStyle(element)" :aria-label="`投影片文字：${element.text || '空白'}`" placeholder="點此輸入文字" maxlength="5000" spellcheck="false" @focus="selectedId = element.id; lastTextInput = $event.target" @pointerdown.stop @keydown="onTextKeydown(element, $event)" @input="updateInlineText(element, $event)"></textarea>
              <span v-else-if="element.type === 'text'" class="block h-full w-full whitespace-pre-wrap break-words overflow-hidden" :style="textStyle(element)">{{ element.text }}</span>
              <img v-else-if="element.type === 'image'" :src="element.src" alt="投影片圖片" class="h-full w-full object-contain">
              <span v-else class="block h-full w-full" :style="shapeStyle(element)"></span>
              <button v-if="editing && selectedId === element.id && element.type === 'text'" type="button" class="drag-handle" aria-label="拖曳移動文字框" title="拖曳移動文字框" @pointerdown.stop.prevent="beginDrag($event, element)">⠿</button>
              <span v-if="editing && selectedId === element.id" class="resize-handle" aria-label="拖曳調整大小" @pointerdown.stop="beginResize($event, element)"></span>
            </div>
          </div>
          <p class="text-center text-xs text-gray-500">{{ activeIndex + 1 }} / {{ slides.length }} · {{ editing ? '直接輸入文字或貼上圖片；按 Enter 接續清單，拖曳文字框左上角可移動' : '按「編輯簡報」可修改內容' }}</p>
          <label v-if="editing" class="block rounded-xl border bg-white p-3 text-sm font-medium text-gray-700">講者備註
            <textarea v-model="currentSlide.notes" rows="3" maxlength="5000" class="mt-2 w-full rounded-lg border p-2 font-normal" placeholder="播放時只有編輯者在此查看；不會顯示在投影片上" @input="markDirty" />
          </label>
        </section>

        <aside class="max-h-[75vh] space-y-4 overflow-y-auto rounded-xl border bg-white p-4" :class="editing ? '' : 'opacity-70'">
          <h2 class="font-bold text-gray-800">投影片設定</h2>
          <label class="block text-sm">版型
            <select class="mt-1 w-full rounded-lg border p-2" :disabled="!editing" @change="applyLayout($event.target.value); $event.target.value = ''"><option value="">選擇版型…</option><option v-for="layout in layoutOptions" :key="layout.id" :value="layout.id">{{ layout.name }}</option></select>
          </label>
          <label class="block text-sm">轉場效果（{{ transitions.length }} 種）
            <select v-model="currentSlide.transition" class="mt-1 w-full rounded-lg border p-2" :disabled="!editing" @change="markDirty"><option v-for="[key, name] in transitions" :key="key" :value="key">{{ name }}</option></select>
          </label>
          <div>
            <div class="mb-2 flex items-center justify-between"><h3 class="text-sm font-bold">佈景主題（{{ themes.length }} 種）</h3><label v-if="editing" class="text-xs"><input v-model="applyAllThemes" type="checkbox"> 套用全部</label></div>
            <div class="mb-2 grid grid-cols-2 rounded-lg bg-gray-100 p-1 text-xs font-bold"><button type="button" class="rounded-md px-2 py-1.5" :class="themeCategory === 'professional' ? 'bg-white text-indigo-700 shadow-sm' : 'text-gray-600'" @click="themeCategory = 'professional'">專業設計 50</button><button type="button" class="rounded-md px-2 py-1.5" :class="themeCategory === 'classic' ? 'bg-white text-indigo-700 shadow-sm' : 'text-gray-600'" @click="themeCategory = 'classic'">經典主題 50</button></div>
            <div class="grid max-h-64 grid-cols-2 gap-2 overflow-y-auto pr-1">
              <button v-for="theme in visibleThemes" :key="theme.id" type="button" class="rounded-lg border p-1 text-left text-[11px]" :class="currentSlide.themeId === theme.id ? 'border-indigo-500 ring-1 ring-indigo-500' : 'border-gray-200'" :disabled="!editing" :aria-label="`套用${theme.name}佈景`" @click="applyTheme(theme)">
                <span class="mb-1 block aspect-video rounded border" :style="themePreviewStyle(theme)"><span class="ml-2 mt-2 inline-block h-1 w-1/2 rounded" :style="{ backgroundColor: theme.foreground }"></span><span class="ml-2 mt-1 block h-1 w-2/3 rounded" :style="{ backgroundColor: theme.accent }"></span></span>{{ theme.name }}
              </button>
            </div>
          </div>
          <label class="block text-sm">背景顏色
            <input v-model="currentSlide.background" type="color" class="mt-1 block h-9 w-full" :disabled="!editing" @input="markDirty">
          </label>
          <template v-if="editing && selectedElement">
            <hr>
            <h3 class="font-bold">{{ selectedElement.type === 'text' ? '文字' : selectedElement.type === 'shape' ? '圖形' : '圖片' }}設定</h3>
            <label v-if="selectedElement.type === 'text'" class="block text-sm">內容
              <textarea v-model="selectedElement.text" :data-element-id="selectedElement.id" rows="5" class="mt-1 w-full rounded-lg border p-2" @focus="lastTextInput = $event.target" @keydown="onTextKeydown(selectedElement, $event)" @input="markDirty" />
            </label>
            <div v-if="selectedElement.type === 'text'" class="grid grid-cols-2 gap-2 text-sm">
              <label>字級<input v-model.number="selectedElement.fontSize" type="number" min="12" max="80" class="mt-1 w-full rounded border p-1" @input="markDirty"></label>
              <label>顏色<input v-model="selectedElement.color" type="color" class="mt-1 h-8 w-full" @input="markDirty"></label>
              <label class="flex items-center gap-2"><input v-model="selectedElement.bold" type="checkbox" @change="markDirty">粗體</label>
              <label class="flex items-center gap-2"><input v-model="selectedElement.italic" type="checkbox" @change="markDirty">斜體</label>
              <label class="flex items-center gap-2"><input v-model="selectedElement.underline" type="checkbox" @change="markDirty">底線</label>
              <select v-model="selectedElement.align" class="rounded border p-1" @change="markDirty"><option value="left">靠左</option><option value="center">置中</option><option value="right">靠右</option></select>
              <select v-model="selectedElement.fontFamily" class="rounded border p-1" aria-label="字型" @change="markDirty"><option value="sans-serif">無襯線</option><option value="serif">襯線</option><option value="monospace">等寬</option></select>
            </div>
            <label v-if="selectedElement.type === 'shape'" class="block text-sm">填色<input v-model="selectedElement.fill" type="color" class="mt-1 h-9 w-full" @input="markDirty"></label>
            <label v-if="selectedElement.type === 'shape'" class="block text-sm">旋轉角度<input v-model.number="selectedElement.rotation" type="number" min="-180" max="180" class="mt-1 w-full rounded border p-1" @input="markDirty"></label>
            <div class="grid grid-cols-2 gap-2 text-xs">
              <label v-for="field in ['x', 'y', 'w', 'h']" :key="field">{{ { x: '左', y: '上', w: '寬', h: '高' }[field] }} %
                <input v-model.number="selectedElement[field]" type="number" min="0" max="100" class="mt-1 w-full rounded border p-1" @input="markDirty">
              </label>
            </div>
            <div class="flex flex-wrap gap-2 text-sm"><button type="button" class="rounded-lg border px-2 py-1" @click="duplicateElement">複製</button><button type="button" class="rounded-lg border px-2 py-1" @click="moveElement(-1)">下移一層</button><button type="button" class="rounded-lg border px-2 py-1" @click="moveElement(1)">上移一層</button><button type="button" class="rounded-lg border border-red-200 px-2 py-1 text-red-600" @click="deleteElement">刪除</button></div>
          </template>
        </aside>
      </div>
    </div>

    <div v-if="presenting && currentSlide" class="fixed inset-0 z-[200] flex flex-col bg-black" role="dialog" aria-modal="true" aria-label="簡報播放">
      <div :key="`${currentSlide.id}-${playbackSequence}`" class="slide-canvas relative m-auto aspect-video w-full max-w-[min(100vw,177.78vh)] overflow-hidden" :class="`transition-${currentSlide.transition || 'none'}`" :style="slideStyle(currentSlide)">
        <div v-for="element in currentSlide.elements" :key="element.id" class="absolute overflow-hidden" :style="elementStyle(element)">
          <span v-if="element.type === 'text'" class="block h-full w-full whitespace-pre-wrap break-words" :style="textStyle(element)">{{ element.text }}</span>
          <img v-else-if="element.type === 'image'" :src="element.src" alt="投影片圖片" class="h-full w-full object-contain">
          <span v-else class="block h-full w-full" :style="shapeStyle(element)"></span>
        </div>
      </div>
      <div class="flex items-center justify-center gap-4 bg-black/80 p-3 text-white">
        <button type="button" :disabled="activeIndex === 0" @click="changeSlide(-1)">← 上一張</button>
        <span>{{ activeIndex + 1 }} / {{ slides.length }}</span>
        <button type="button" :disabled="activeIndex === slides.length - 1" @click="changeSlide(1)">下一張 →</button>
        <button type="button" class="ml-6" @click="presenting = false">結束 ✕</button>
      </div>
    </div>
  </main>
</template>

<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { getTodayPassword } from '@/utils/auth'
import { newSlide } from '@/utils/localPresentation'
import { getTheme, getThemeStyle, layoutOptions, themes, transitions } from '@/utils/presentationDesign'
import { applyListToText, continueListOnEnter } from '@/utils/presentationLists'

const route = useRoute()
const id = String(route.params.id || '')
const { data, error: loadError } = await useAsyncData(`presentation-${id}`, () => $fetch(`/api/slides/${encodeURIComponent(id)}`))
const title = computed(() => data.value?.title || '簡報')
const slides = ref(data.value?.slides || [])
const activeIndex = ref(0)
const selectedId = ref(null)
const currentSlide = computed(() => slides.value[activeIndex.value])
const selectedElement = computed(() => currentSlide.value?.elements.find(element => element.id === selectedId.value) || null)
const canvas = ref(null)
const imageInput = ref(null)
const editing = ref(false)
const showPassword = ref(false)
const passwordInput = ref('')
const passwordError = ref('')
const adminPassword = ref('')
const presenting = ref(false)
const saving = ref(false)
const dirty = ref(false)
const saveError = ref('')
const saveLabel = ref('已儲存於資料庫')
const showExportMenu = ref(false)
const showGoogleHelp = ref(false)
const exporting = ref('')
const exportError = ref('')
const imageError = ref('')
const lastTextInput = ref(null)
const newShape = ref('rectangle')
const applyAllThemes = ref(false)
const themeCategory = ref('professional')
const visibleThemes = computed(() => themeCategory.value === 'professional' ? themes.slice(50) : themes.slice(0, 50))
const playbackSequence = ref(0)
const history = ref([JSON.stringify(slides.value)])
const historyIndex = ref(0)
let saveTimer

const exportPresentation = async format => {
  showExportMenu.value = false
  if (exporting.value) return
  exportError.value = ''
  exporting.value = '準備匯出…'
  try {
    const { exportPdf, exportPptx } = await import('@/utils/presentationExport')
    const deck = JSON.parse(JSON.stringify(slides.value))
    const onProgress = done => { exporting.value = `匯出中 ${done}/${deck.length}` }
    if (format === 'pdf') await exportPdf(title.value, deck, onProgress)
    else await exportPptx(title.value, deck, onProgress)
  } catch (error) {
    exportError.value = error?.message || '匯出失敗，請重試。'
  } finally {
    exporting.value = ''
  }
}

const downloadForGoogle = async () => {
  window.open('https://drive.google.com/drive/my-drive', '_blank', 'noopener,noreferrer')
  await exportPresentation('pptx')
}

const markDirty = (record = true) => {
  if (record) {
    const snapshot = JSON.stringify(slides.value)
    if (snapshot !== history.value[historyIndex.value]) {
      history.value = history.value.slice(0, historyIndex.value + 1)
      history.value.push(snapshot)
      if (history.value.length > 80) history.value.shift()
      historyIndex.value = history.value.length - 1
    }
  }
  dirty.value = true
  saveError.value = ''
  saveLabel.value = '尚未儲存'
  clearTimeout(saveTimer)
  saveTimer = setTimeout(saveSlides, 1200)
}

const restoreHistory = index => {
  if (index < 0 || index >= history.value.length) return
  historyIndex.value = index
  slides.value = JSON.parse(history.value[index])
  activeIndex.value = Math.min(activeIndex.value, slides.value.length - 1)
  selectedId.value = null
  markDirty(false)
}
const undo = () => restoreHistory(historyIndex.value - 1)
const redo = () => restoreHistory(historyIndex.value + 1)

const saveSlides = async () => {
  if (!editing.value || !dirty.value || saving.value) return
  clearTimeout(saveTimer)
  saving.value = true
  dirty.value = false
  saveLabel.value = '儲存中…'
  try {
    await $fetch(`/api/slides/${encodeURIComponent(id)}`, { method: 'PUT', headers: { 'x-admin-password': adminPassword.value }, body: { slides: slides.value } })
    saveLabel.value = '已儲存於資料庫'
  } catch (error) {
    dirty.value = true
    saveError.value = error?.data?.message || error?.message || '儲存失敗，請重試。'
    if (error?.status === 401 || error?.statusCode === 401) {
      editing.value = false
      showPassword.value = true
      passwordError.value = '管理員密碼已失效，請重新輸入後儲存。'
    }
  } finally {
    saving.value = false
    if (dirty.value && !saveError.value) markDirty()
  }
}

const unlockEditor = () => {
  if (passwordInput.value !== getTodayPassword()) {
    passwordError.value = '密碼錯誤'
    return
  }
  adminPassword.value = passwordInput.value
  passwordInput.value = ''
  passwordError.value = ''
  editing.value = true
  showPassword.value = false
  if (dirty.value) markDirty()
}

const addSlide = () => {
  const slide = newSlide()
  const theme = getTheme(currentSlide.value?.themeId)
  slide.themeId = theme.id
  slide.background = theme.background
  slide.transition = currentSlide.value?.transition || 'none'
  slides.value.splice(activeIndex.value + 1, 0, slide); activeIndex.value++; selectedId.value = null; markDirty()
}
const duplicateSlide = () => {
  const copy = JSON.parse(JSON.stringify(currentSlide.value))
  copy.id = crypto.randomUUID()
  copy.elements.forEach(element => { element.id = crypto.randomUUID() })
  slides.value.splice(activeIndex.value + 1, 0, copy)
  activeIndex.value++
  selectedId.value = null
  markDirty()
}
const deleteSlide = () => { if (slides.value.length > 1) { slides.value.splice(activeIndex.value, 1); activeIndex.value = Math.min(activeIndex.value, slides.value.length - 1); selectedId.value = null; markDirty() } }
const moveSlide = (direction) => {
  const target = activeIndex.value + direction
  if (target < 0 || target >= slides.value.length) return
  const [slide] = slides.value.splice(activeIndex.value, 1)
  slides.value.splice(target, 0, slide)
  activeIndex.value = target
  markDirty()
}
const addText = (initialText = '點此輸入文字', selectAll = true) => {
  const element = { id: crypto.randomUUID(), type: 'text', x: 10, y: 10, w: 80, h: 25, text: initialText, fontSize: 32, color: getTheme(currentSlide.value.themeId).foreground, bold: false, italic: false, underline: false, fontFamily: 'sans-serif', align: 'left' }
  currentSlide.value.elements.push(element)
  selectedId.value = element.id
  markDirty()
  nextTick(() => {
    const input = canvas.value?.querySelector(`textarea[data-element-id="${element.id}"]`)
    input?.focus()
    if (selectAll) input?.select()
    else input?.setSelectionRange(input.value.length, input.value.length)
  })
}
const updateInlineText = (element, event) => {
  element.text = event.target.value
  markDirty()
}
const applyList = kind => {
  const activeInput = document.activeElement?.dataset?.elementId ? document.activeElement : null
  const targetId = activeInput?.dataset.elementId || selectedId.value
  const element = currentSlide.value.elements.find(item => item.id === targetId && item.type === 'text')
  if (!element) {
    addText(kind === 'bullet' ? '• ' : '1. ', false)
    return
  }
  selectedId.value = element.id
  const input = activeInput?.dataset.elementId === element.id
    ? activeInput
    : lastTextInput.value?.dataset?.elementId === element.id
      ? lastTextInput.value
    : canvas.value?.querySelector(`textarea[data-element-id="${element.id}"]`)
  const start = input?.selectionStart ?? 0
  const end = input?.selectionEnd ?? start
  const result = applyListToText(element.text || '', start, end, kind)
  element.text = result.text
  markDirty()
  nextTick(() => { input?.focus(); input?.setSelectionRange(result.caret, result.caret) })
}
const onTextKeydown = (element, event) => {
  if (event.key !== 'Enter' || event.shiftKey || event.isComposing || event.keyCode === 229 || event.target.selectionStart !== event.target.selectionEnd) return
  const result = continueListOnEnter(element.text || '', event.target.selectionStart)
  if (!result) return
  event.preventDefault()
  element.text = result.text
  markDirty()
  nextTick(() => event.target.setSelectionRange(result.caret, result.caret))
}
const addShape = () => {
  const element = { id: crypto.randomUUID(), type: 'shape', shape: newShape.value, x: 25, y: 25, w: 40, h: newShape.value === 'line' ? 5 : 40, fill: getTheme(currentSlide.value.themeId).accent, rotation: 0 }
  currentSlide.value.elements.push(element)
  selectedId.value = element.id
  markDirty()
}
const applyTheme = theme => {
  const targets = applyAllThemes.value ? slides.value : [currentSlide.value]
  for (const slide of targets) {
    const oldForeground = getTheme(slide.themeId).foreground
    slide.themeId = theme.id
    slide.background = theme.background
    for (const element of slide.elements) if (element.type === 'text' && (element.color === oldForeground || element.color === '#1f2937')) element.color = theme.foreground
  }
  markDirty()
}
const themePreviewStyle = theme => ({ ...getThemeStyle(theme.id), color: theme.foreground })
const slideStyle = slide => ({ ...getThemeStyle(slide?.themeId), backgroundColor: slide?.background || '#ffffff' })
const applyLayout = layout => {
  if (!layout) return
  const theme = getTheme(currentSlide.value.themeId)
  const makeText = (text, x, y, w, h, fontSize, bold = false, align = 'left') => ({ id: crypto.randomUUID(), type: 'text', text, x, y, w, h, fontSize, bold, align, color: theme.foreground, fontFamily: 'sans-serif' })
  const layouts = {
    blank: [],
    title: [makeText('簡報標題', 10, 27, 80, 20, 52, true, 'center'), makeText('副標題', 15, 54, 70, 12, 26, false, 'center')],
    'title-body': [makeText('投影片標題', 8, 8, 84, 16, 40, true), makeText('在這裡輸入內容', 9, 32, 82, 55, 26)],
    'two-columns': [makeText('投影片標題', 8, 8, 84, 16, 40, true), makeText('左欄內容', 8, 32, 39, 54, 25), makeText('右欄內容', 53, 32, 39, 54, 25)],
    section: [makeText('章節標題', 10, 39, 80, 22, 48, true, 'center')],
    quote: [makeText('「在這裡輸入引言」', 12, 28, 76, 34, 35, false, 'center'), makeText('— 出處', 25, 70, 50, 10, 22, false, 'right')]
  }
  if (!(layout in layouts)) return
  if (currentSlide.value.elements.length && !window.confirm('套用版型會取代這張投影片的所有元素，確定繼續嗎？')) return
  currentSlide.value.elements = layouts[layout]
  selectedId.value = null
  markDirty()
}
const readImage = file => new Promise((resolve, reject) => {
  const reader = new FileReader()
  reader.onload = () => resolve(reader.result)
  reader.onerror = () => reject(new Error('圖片讀取失敗，請重試。'))
  reader.readAsDataURL(file)
})
const compressImage = async file => {
  if (file.size <= 1_000_000) return readImage(file)
  const url = URL.createObjectURL(file)
  try {
    const image = await new Promise((resolve, reject) => {
      const item = new Image()
      item.onload = () => resolve(item)
      item.onerror = () => reject(new Error('圖片無法解碼，請使用 PNG、JPEG 或 WebP。'))
      item.src = url
    })
    const canvas = document.createElement('canvas')
    const context = canvas.getContext('2d')
    if (!context) throw new Error('瀏覽器無法壓縮圖片。')
    for (const maxSide of [1600, 1280, 960, 720]) {
      const scale = Math.min(1, maxSide / Math.max(image.width, image.height))
      canvas.width = Math.max(1, Math.round(image.width * scale))
      canvas.height = Math.max(1, Math.round(image.height * scale))
      context.clearRect(0, 0, canvas.width, canvas.height)
      context.drawImage(image, 0, 0, canvas.width, canvas.height)
      for (const quality of [0.85, 0.7, 0.55]) {
        const src = canvas.toDataURL('image/webp', quality)
        if (src.length <= 1_400_000) return src
      }
    }
    throw new Error('圖片壓縮後仍超過 1 MB，請裁切圖片後再貼上。')
  } finally { URL.revokeObjectURL(url) }
}
const addImageFile = async file => {
  imageError.value = ''
  if (!['image/png', 'image/jpeg', 'image/webp'].includes(file.type)) { imageError.value = '請貼上 PNG、JPEG 或 WebP 圖片。'; return }
  const targetSlide = currentSlide.value
  if (targetSlide.elements.length >= 40) { imageError.value = '每張投影片最多 40 個元素。'; return }
  try {
    const src = await compressImage(file)
    if (new TextEncoder().encode(JSON.stringify(slides.value)).byteLength + src.length + 300 > 2_500_000) {
      imageError.value = '簡報總容量會超過 2.5 MB，請先移除部分圖片。'
      return
    }
    const element = { id: crypto.randomUUID(), type: 'image', x: 20, y: 20, w: 60, h: 60, src }
    targetSlide.elements.push(element)
    if (targetSlide === currentSlide.value) selectedId.value = element.id
    markDirty()
  } catch (error) { imageError.value = error?.message || '圖片貼上失敗。' }
}
const addImage = async event => {
  const file = event.target.files?.[0]
  event.target.value = ''
  if (file) await addImageFile(file)
}
const onPaste = event => {
  if (!editing.value || presenting.value) return
  const file = [...(event.clipboardData?.items || [])].find(item => item.type.startsWith('image/'))?.getAsFile()
    || [...(event.clipboardData?.files || [])].find(item => item.type.startsWith('image/'))
  if (!file) return
  event.preventDefault()
  void addImageFile(file)
}
const deleteElement = () => { currentSlide.value.elements = currentSlide.value.elements.filter(element => element.id !== selectedId.value); selectedId.value = null; markDirty() }
const duplicateElement = () => {
  if (!selectedElement.value) return
  const copy = JSON.parse(JSON.stringify(selectedElement.value))
  copy.id = crypto.randomUUID(); copy.x = Math.min(copy.x + 4, 95); copy.y = Math.min(copy.y + 4, 90)
  currentSlide.value.elements.push(copy); selectedId.value = copy.id; markDirty()
}
const moveElement = direction => {
  const elements = currentSlide.value.elements
  const index = elements.findIndex(element => element.id === selectedId.value)
  const target = index + direction
  if (index < 0 || target < 0 || target >= elements.length) return
  const [element] = elements.splice(index, 1)
  elements.splice(target, 0, element)
  markDirty()
}
const elementStyle = element => ({ left: `${element.x}%`, top: `${element.y}%`, width: `${element.w}%`, height: `${element.h}%`, cursor: editing.value && !presenting.value && element.type !== 'text' ? 'move' : 'default' })
const textStyle = element => ({ color: element.color, fontSize: `${element.fontSize / 9.6}cqw`, fontWeight: element.bold ? '700' : '400', fontStyle: element.italic ? 'italic' : 'normal', textDecoration: element.underline ? 'underline' : 'none', fontFamily: element.fontFamily || 'sans-serif', textAlign: element.align, lineHeight: 1.2 })
const shapeStyle = element => ({ backgroundColor: element.fill, borderRadius: element.shape === 'ellipse' ? '50%' : '0', clipPath: element.shape === 'triangle' ? 'polygon(50% 0, 100% 100%, 0 100%)' : undefined, height: element.shape === 'line' ? '8%' : '100%', marginTop: element.shape === 'line' ? '45%' : undefined, transform: `rotate(${element.rotation || 0}deg)` })
const beginDrag = (event, element) => {
  if (!editing.value || presenting.value) return
  selectedId.value = element.id
  const rect = canvas.value.getBoundingClientRect()
  const startX = event.clientX
  const startY = event.clientY
  const x = element.x
  const y = element.y
  const move = e => { element.x = Math.max(0, Math.min(100 - element.w, x + (e.clientX - startX) / rect.width * 100)); element.y = Math.max(0, Math.min(100 - element.h, y + (e.clientY - startY) / rect.height * 100)) }
  const stop = () => { window.removeEventListener('pointermove', move); window.removeEventListener('pointerup', stop); markDirty() }
  window.addEventListener('pointermove', move)
  window.addEventListener('pointerup', stop, { once: true })
}
const beginResize = (event, element) => {
  if (!editing.value) return
  event.preventDefault()
  const rect = canvas.value.getBoundingClientRect()
  const startX = event.clientX; const startY = event.clientY; const w = element.w; const h = element.h
  const move = e => { element.w = Math.max(5, Math.min(100 - element.x, w + (e.clientX - startX) / rect.width * 100)); element.h = Math.max(5, Math.min(100 - element.y, h + (e.clientY - startY) / rect.height * 100)) }
  const stop = () => { window.removeEventListener('pointermove', move); window.removeEventListener('pointerup', stop); markDirty() }
  window.addEventListener('pointermove', move); window.addEventListener('pointerup', stop, { once: true })
}
const startPresenting = () => { presenting.value = true; playbackSequence.value++ }
const changeSlide = direction => { const next = activeIndex.value + direction; if (next < 0 || next >= slides.value.length) return; activeIndex.value = next; playbackSequence.value++ }
const onKeydown = event => {
  if (presenting.value) {
    if (event.key === 'Escape') presenting.value = false
    if (event.key === 'ArrowRight' || event.key === ' ') { event.preventDefault(); changeSlide(1) }
    if (event.key === 'ArrowLeft') { event.preventDefault(); changeSlide(-1) }
    return
  }
  if (!editing.value || ['INPUT', 'TEXTAREA', 'SELECT'].includes(document.activeElement?.tagName) || document.activeElement?.isContentEditable) return
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'z') { event.preventDefault(); event.shiftKey ? redo() : undo() }
  if ((event.key === 'Delete' || event.key === 'Backspace') && selectedElement.value) { event.preventDefault(); deleteElement() }
}
const warnUnsaved = event => { if (dirty.value || saving.value) { event.preventDefault(); event.returnValue = '' } }
onMounted(() => { window.addEventListener('keydown', onKeydown); window.addEventListener('paste', onPaste); window.addEventListener('beforeunload', warnUnsaved) })
onBeforeUnmount(() => { clearTimeout(saveTimer); window.removeEventListener('keydown', onKeydown); window.removeEventListener('paste', onPaste); window.removeEventListener('beforeunload', warnUnsaved) })
onBeforeRouteLeave(() => {
  if (dirty.value || saving.value) return window.confirm('簡報仍在儲存中，確定要離開嗎？')
})
</script>

<style scoped>
.slide-canvas { container-type: inline-size; }
.slide-textarea { background: transparent; border: 0; outline: 0; padding: 0; margin: 0; resize: none; overflow: auto; caret-color: currentColor; }
.slide-textarea::placeholder { color: currentColor; opacity: .5; }
.drag-handle { position: absolute; left: -9px; top: -25px; z-index: 3; width: 27px; height: 25px; border: 1px solid #c7d2fe; border-radius: 5px; background: #fff; color: #4338ca; cursor: move; font-size: 18px; line-height: 1; }
.resize-handle { position: absolute; right: -6px; bottom: -6px; width: 14px; height: 14px; border: 2px solid white; border-radius: 3px; background: #4f46e5; cursor: nwse-resize; z-index: 2; }
.transition-fade { animation: fade .55s ease both; }
.transition-fade-out { animation: fadeOutIn .75s ease both; }
.transition-slide-left { animation: slideLeft .6s ease both; }
.transition-slide-right { animation: slideRight .6s ease both; }
.transition-slide-up { animation: slideUp .6s ease both; }
.transition-slide-down { animation: slideDown .6s ease both; }
.transition-zoom-in { animation: zoomIn .6s ease both; }
.transition-zoom-out { animation: zoomOut .6s ease both; }
.transition-rotate-left { animation: rotateLeft .65s ease both; }
.transition-rotate-right { animation: rotateRight .65s ease both; }
.transition-flip-x { animation: flipX .7s ease both; backface-visibility: hidden; }
.transition-flip-y { animation: flipY .7s ease both; backface-visibility: hidden; }
.transition-wipe-left { animation: wipeLeft .65s ease both; }
.transition-wipe-right { animation: wipeRight .65s ease both; }
.transition-wipe-up { animation: wipeUp .65s ease both; }
.transition-wipe-down { animation: wipeDown .65s ease both; }
.transition-iris { animation: iris .7s ease both; }
.transition-blur { animation: focusIn .7s ease both; }
.transition-bounce { animation: bounceIn .75s both; }
@keyframes fade { from { opacity: 0 } to { opacity: 1 } }
@keyframes fadeOutIn { 0% { opacity: 0; filter: brightness(2) } 65% { opacity: .65 } 100% { opacity: 1; filter: brightness(1) } }
@keyframes slideLeft { from { opacity: 0; transform: translateX(35%) } to { opacity: 1; transform: none } }
@keyframes slideRight { from { opacity: 0; transform: translateX(-35%) } to { opacity: 1; transform: none } }
@keyframes slideUp { from { opacity: 0; transform: translateY(35%) } to { opacity: 1; transform: none } }
@keyframes slideDown { from { opacity: 0; transform: translateY(-35%) } to { opacity: 1; transform: none } }
@keyframes zoomIn { from { opacity: 0; transform: scale(.65) } to { opacity: 1; transform: scale(1) } }
@keyframes zoomOut { from { opacity: 0; transform: scale(1.4) } to { opacity: 1; transform: scale(1) } }
@keyframes rotateLeft { from { opacity: 0; transform: rotate(12deg) scale(.85) } to { opacity: 1; transform: none } }
@keyframes rotateRight { from { opacity: 0; transform: rotate(-12deg) scale(.85) } to { opacity: 1; transform: none } }
@keyframes flipX { from { opacity: 0; transform: perspective(900px) rotateY(85deg) } to { opacity: 1; transform: perspective(900px) rotateY(0) } }
@keyframes flipY { from { opacity: 0; transform: perspective(900px) rotateX(85deg) } to { opacity: 1; transform: perspective(900px) rotateX(0) } }
@keyframes wipeLeft { from { clip-path: inset(0 100% 0 0) } to { clip-path: inset(0) } }
@keyframes wipeRight { from { clip-path: inset(0 0 0 100%) } to { clip-path: inset(0) } }
@keyframes wipeUp { from { clip-path: inset(100% 0 0 0) } to { clip-path: inset(0) } }
@keyframes wipeDown { from { clip-path: inset(0 0 100% 0) } to { clip-path: inset(0) } }
@keyframes iris { from { clip-path: circle(0 at 50% 50%) } to { clip-path: circle(80% at 50% 50%) } }
@keyframes focusIn { from { opacity: 0; filter: blur(20px) } to { opacity: 1; filter: blur(0) } }
@keyframes bounceIn { 0% { opacity: 0; transform: scale(.5) } 60% { opacity: 1; transform: scale(1.08) } 80% { transform: scale(.97) } 100% { transform: scale(1) } }
@media (prefers-reduced-motion: reduce) { [class*="transition-"] { animation: none !important; } }
</style>

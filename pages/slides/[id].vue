<template>
  <main class="mx-auto max-w-[1600px] px-3 py-5 md:px-6">
    <div v-if="loadError" class="rounded-xl bg-red-50 p-6 text-red-700">無法開啟簡報：{{ loadError.statusMessage || loadError.message }}</div>
    <div v-else-if="slides.length" class="space-y-4">
      <header class="flex flex-wrap items-center gap-3 rounded-xl border bg-white p-3 shadow-sm">
        <NuxtLink to="/" class="rounded-lg px-3 py-2 text-gray-600 hover:bg-gray-100">← 返回公告</NuxtLink>
        <h1 class="min-w-0 flex-1 truncate text-lg font-bold text-gray-900">{{ title }}</h1>
        <span v-if="editing" class="text-xs" :class="saveError ? 'text-red-600' : 'text-gray-500'">{{ saveError || saveLabel }}</span>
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

      <div class="grid gap-4 lg:grid-cols-[190px_minmax(0,1fr)_240px]">
        <aside class="max-h-[75vh] space-y-2 overflow-y-auto rounded-xl border bg-white p-3">
          <button v-for="(slide, index) in slides" :key="slide.id" type="button" class="w-full rounded-lg border p-2 text-left" :class="activeIndex === index ? 'border-indigo-500 bg-indigo-50' : 'border-gray-200'" @click="activeIndex = index; selectedId = null">
            <span class="mb-1 block text-xs font-bold text-gray-500">{{ index + 1 }}</span>
            <span class="block aspect-video overflow-hidden rounded border text-[8px]" :style="{ background: slide.background }">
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
            <button type="button" class="rounded-lg border px-3 py-2" @click="addText">＋ 文字</button>
            <button type="button" class="rounded-lg border px-3 py-2" @click="imageInput?.click()">＋ 圖片</button>
            <input ref="imageInput" type="file" class="hidden" accept="image/png,image/jpeg,image/webp" @change="addImage">
          </div>
          <div ref="canvas" class="slide-canvas relative aspect-video w-full overflow-hidden rounded-xl border bg-white shadow-lg" :style="{ background: currentSlide?.background }" @click.self="selectedId = null">
            <div v-for="element in currentSlide?.elements || []" :key="element.id" class="absolute overflow-hidden" :class="editing && selectedId === element.id ? 'outline outline-2 outline-indigo-500' : ''" :style="elementStyle(element)" @pointerdown.stop="beginDrag($event, element)">
              <span v-if="element.type === 'text'" class="block h-full w-full whitespace-pre-wrap break-words" :style="{ color: element.color, fontSize: `${element.fontSize / 9.6}cqw`, fontWeight: element.bold ? '700' : '400', textAlign: element.align }">{{ element.text || (editing ? '選取後在右側輸入文字' : '') }}</span>
              <img v-else :src="element.src" alt="投影片圖片" class="h-full w-full object-contain">
            </div>
          </div>
          <p class="text-center text-xs text-gray-500">{{ activeIndex + 1 }} / {{ slides.length }} · {{ editing ? '點選並拖曳元素；在右側調整內容與尺寸' : '按「編輯簡報」可修改內容' }}</p>
        </section>

        <aside class="space-y-4 rounded-xl border bg-white p-4" :class="editing ? '' : 'opacity-70'">
          <h2 class="font-bold text-gray-800">投影片設定</h2>
          <label class="block text-sm">背景顏色
            <input v-model="currentSlide.background" type="color" class="mt-1 block h-9 w-full" :disabled="!editing" @input="markDirty">
          </label>
          <template v-if="editing && selectedElement">
            <hr>
            <h3 class="font-bold">{{ selectedElement.type === 'text' ? '文字' : '圖片' }}設定</h3>
            <label v-if="selectedElement.type === 'text'" class="block text-sm">內容
              <textarea v-model="selectedElement.text" rows="5" class="mt-1 w-full rounded-lg border p-2" @input="markDirty" />
            </label>
            <div v-if="selectedElement.type === 'text'" class="grid grid-cols-2 gap-2 text-sm">
              <label>字級<input v-model.number="selectedElement.fontSize" type="number" min="12" max="80" class="mt-1 w-full rounded border p-1" @input="markDirty"></label>
              <label>顏色<input v-model="selectedElement.color" type="color" class="mt-1 h-8 w-full" @input="markDirty"></label>
              <label class="flex items-center gap-2"><input v-model="selectedElement.bold" type="checkbox" @change="markDirty">粗體</label>
              <select v-model="selectedElement.align" class="rounded border p-1" @change="markDirty"><option value="left">靠左</option><option value="center">置中</option><option value="right">靠右</option></select>
            </div>
            <div class="grid grid-cols-2 gap-2 text-xs">
              <label v-for="field in ['x', 'y', 'w', 'h']" :key="field">{{ { x: '左', y: '上', w: '寬', h: '高' }[field] }} %
                <input v-model.number="selectedElement[field]" type="number" min="0" max="100" class="mt-1 w-full rounded border p-1" @input="markDirty">
              </label>
            </div>
            <button type="button" class="rounded-lg border border-red-200 px-3 py-2 text-sm text-red-600" @click="deleteElement">刪除元素</button>
          </template>
        </aside>
      </div>
    </div>

    <div v-if="presenting && currentSlide" class="fixed inset-0 z-[200] flex flex-col bg-black" role="dialog" aria-modal="true" aria-label="簡報播放">
      <div class="slide-canvas relative m-auto aspect-video w-full max-w-[min(100vw,177.78vh)] overflow-hidden" :style="{ background: currentSlide.background }">
        <div v-for="element in currentSlide.elements" :key="element.id" class="absolute overflow-hidden" :style="elementStyle(element)">
          <span v-if="element.type === 'text'" class="block h-full w-full whitespace-pre-wrap break-words" :style="{ color: element.color, fontSize: `${element.fontSize / 9.6}cqw`, fontWeight: element.bold ? '700' : '400', textAlign: element.align }">{{ element.text }}</span>
          <img v-else :src="element.src" alt="投影片圖片" class="h-full w-full object-contain">
        </div>
      </div>
      <div class="flex items-center justify-center gap-4 bg-black/80 p-3 text-white">
        <button type="button" :disabled="activeIndex === 0" @click="activeIndex--">← 上一張</button>
        <span>{{ activeIndex + 1 }} / {{ slides.length }}</span>
        <button type="button" :disabled="activeIndex === slides.length - 1" @click="activeIndex++">下一張 →</button>
        <button type="button" class="ml-6" @click="presenting = false">結束 ✕</button>
      </div>
    </div>
  </main>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { getTodayPassword } from '@/utils/auth'
import { newSlide } from '@/utils/localPresentation'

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
let saveTimer

const markDirty = () => {
  dirty.value = true
  saveError.value = ''
  saveLabel.value = '尚未儲存'
  clearTimeout(saveTimer)
  saveTimer = setTimeout(saveSlides, 1200)
}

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

const addSlide = () => { slides.value.splice(activeIndex.value + 1, 0, newSlide()); activeIndex.value++; selectedId.value = null; markDirty() }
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
const addText = () => {
  const element = { id: crypto.randomUUID(), type: 'text', x: 10, y: 10, w: 80, h: 25, text: '點此輸入文字', fontSize: 32, color: '#1f2937', bold: false, align: 'left' }
  currentSlide.value.elements.push(element)
  selectedId.value = element.id
  markDirty()
}
const addImage = async (event) => {
  const file = event.target.files?.[0]
  event.target.value = ''
  if (!file) return
  if (!['image/png', 'image/jpeg', 'image/webp'].includes(file.type) || file.size > 1_000_000) return alert('請選擇 1 MB 以下的 PNG、JPEG 或 WebP 圖片。')
  const src = await new Promise((resolve, reject) => { const reader = new FileReader(); reader.onload = () => resolve(reader.result); reader.onerror = reject; reader.readAsDataURL(file) })
  const element = { id: crypto.randomUUID(), type: 'image', x: 20, y: 20, w: 60, h: 60, src }
  currentSlide.value.elements.push(element)
  selectedId.value = element.id
  markDirty()
}
const deleteElement = () => { currentSlide.value.elements = currentSlide.value.elements.filter(element => element.id !== selectedId.value); selectedId.value = null; markDirty() }
const elementStyle = element => ({ left: `${element.x}%`, top: `${element.y}%`, width: `${element.w}%`, height: `${element.h}%`, cursor: editing.value && !presenting.value ? 'move' : 'default' })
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
const startPresenting = () => { presenting.value = true }
const onKeydown = event => {
  if (!presenting.value) return
  if (event.key === 'Escape') presenting.value = false
  if ((event.key === 'ArrowRight' || event.key === ' ') && activeIndex.value < slides.value.length - 1) { event.preventDefault(); activeIndex.value++ }
  if (event.key === 'ArrowLeft' && activeIndex.value > 0) { event.preventDefault(); activeIndex.value-- }
}
const warnUnsaved = event => { if (dirty.value || saving.value) { event.preventDefault(); event.returnValue = '' } }
onMounted(() => { window.addEventListener('keydown', onKeydown); window.addEventListener('beforeunload', warnUnsaved) })
onBeforeUnmount(() => { clearTimeout(saveTimer); window.removeEventListener('keydown', onKeydown); window.removeEventListener('beforeunload', warnUnsaved) })
onBeforeRouteLeave(() => {
  if (dirty.value || saving.value) return window.confirm('簡報仍在儲存中，確定要離開嗎？')
})
</script>

<style scoped>
.slide-canvas { container-type: inline-size; }
</style>

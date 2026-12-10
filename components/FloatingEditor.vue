<template>
  <div class="fixed bottom-6 right-6 z-[100] flex flex-col items-end">
    <button 
      v-show="!isFullscreen"
      @click="toggleTrigger"
      class="w-14 h-14 bg-indigo-600 text-white rounded-full shadow-2xl flex items-center justify-center hover:scale-110 active:scale-95 transition-transform duration-200 z-10"
    >
      <span v-if="!isOpen" class="text-2xl">📝</span>
      <span v-else class="text-2xl">✖</span>
    </button>

    <div v-if="isOpen && !isVerified" class="mb-4 bg-white p-5 rounded-2xl shadow-2xl border border-gray-200 w-72 animate-fade-in relative z-10">
      <h4 class="font-bold text-gray-800 mb-3">請輸入編輯器密碼</h4>
      <input 
        v-model="inputPass" 
        type="password" 
        @keyup.enter="verifyPassword"
        placeholder="密碼..."
        class="w-full border border-gray-300 rounded-lg px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500 mb-3"
      >
      <button @click="verifyPassword" class="w-full bg-gray-800 text-white py-2 rounded-lg text-sm font-bold">確認進入</button>
    </div>

    <div 
      v-if="isOpen && isVerified" 
      :class="[
        'bg-white shadow-2xl border border-gray-200 flex flex-col animate-fade-in overflow-hidden transition-all duration-300',
        isFullscreen ? 'fixed inset-0 w-full h-full z-[120] rounded-none' : 'mb-4 rounded-2xl w-[90vw] md:w-[600px] max-h-[80vh] relative z-10'
      ]"
    >
      <div class="bg-indigo-50 p-2 border-b border-indigo-100 flex flex-wrap items-center gap-2">
        <span class="text-indigo-800 font-bold ml-2 text-sm">📁 存檔：</span>
        <select v-model="currentNoteId" @change="switchNote" class="border border-indigo-200 rounded p-1 text-sm bg-white font-bold text-gray-700 w-[220px] sm:w-[300px] max-w-[65vw] truncate focus:outline-none">
          <option v-for="note in notesList" :key="note.id" :value="note.id">{{ note.title }}</option>
        </select>
        
        <button @click="createNewNote()" class="text-xs bg-white border border-indigo-200 text-indigo-700 px-2 py-1 rounded hover:bg-indigo-100 shadow-sm font-bold transition">➕</button>
        <button @click="renameNote" class="text-xs bg-white border border-indigo-200 text-indigo-700 px-2 py-1 rounded hover:bg-indigo-100 shadow-sm font-bold transition">✏️ 改名</button>
        <button @click="deleteNote" class="text-xs bg-white border border-red-200 text-red-600 px-2 py-1 rounded hover:bg-red-50 shadow-sm font-bold transition">🗑️</button>

        <div class="flex-1"></div>
        
        <button @click="toggleFullscreen" class="bg-gray-800 text-white px-3 py-1 rounded text-xs font-bold hover:bg-gray-700 transition flex items-center gap-1 shadow-sm mr-1">
          <span v-if="isFullscreen">🗗 縮小</span>
          <span v-else>🗖 全螢幕放大</span>
        </button>
        <button v-if="isFullscreen" @click="toggleTrigger" class="bg-red-500 text-white px-3 py-1 rounded text-xs font-bold hover:bg-red-600 transition shadow-sm">✖ 關閉</button>
      </div>

      <div class="bg-gray-50 p-2 border-b border-gray-200 flex flex-wrap items-center gap-1">
        <button 
          @mousedown.prevent @click="exec('bold')" 
          :class="[activeStates.bold ? 'bg-gray-300 shadow-inner' : 'bg-white', 'p-1.5 rounded font-bold w-8 text-black border border-gray-200 shadow-sm']" 
          title="粗體">B</button>
          
        <button 
          @mousedown.prevent @click="exec('italic')" 
          :class="[activeStates.italic ? 'bg-gray-300 shadow-inner' : 'bg-white', 'p-1.5 rounded italic w-8 font-serif text-black border border-gray-200 shadow-sm']" 
          title="斜體">I</button>

        <span class="text-gray-300 mx-1">|</span>

        <button v-for="count in [10, 20, 25, 50]" :key="count" @mousedown.prevent @click="insertNumberedColumns(count)" class="bg-white border border-gray-200 rounded px-2 py-1 text-xs font-bold text-indigo-700 shadow-sm" :title="`雙欄編號 1–${count}；內容自動縮放至一頁`">雙欄 1–{{ count }}</button>

        <button @mousedown.prevent @click="clearAll" class="bg-white border border-red-200 rounded px-2 py-1 text-xs font-bold text-red-700 shadow-sm" title="清除目前存檔的編輯內容，可按回到上一步復原">全部清除</button>
        <button @mousedown.prevent @click="undoEdit" :disabled="!canUndo" class="bg-white border border-gray-200 rounded px-2 py-1 text-xs font-bold text-gray-700 shadow-sm disabled:opacity-40" title="回到上一步（Ctrl+Z）">↶ 回到上一步</button>
        <button @mousedown.prevent @click="redoEdit" :disabled="!canRedo" class="bg-white border border-gray-200 rounded px-2 py-1 text-xs font-bold text-gray-700 shadow-sm disabled:opacity-40" title="取消回到上一步（Ctrl+Y）">↷ 取消回到上一步</button>

        <span class="text-gray-300 mx-1">|</span>

        <button @mousedown.prevent @click="exec('justifyLeft')" :class="[activeStates.alignLeft ? 'bg-gray-300 shadow-inner' : 'bg-white', 'p-1.5 rounded border border-gray-200 shadow-sm']" title="靠左">⬅️</button>
        <button @mousedown.prevent @click="exec('justifyCenter')" :class="[activeStates.alignCenter ? 'bg-gray-300 shadow-inner' : 'bg-white', 'p-1.5 rounded border border-gray-200 shadow-sm']" title="置中">↔️</button>
        <button @mousedown.prevent @click="exec('justifyRight')" :class="[activeStates.alignRight ? 'bg-gray-300 shadow-inner' : 'bg-white', 'p-1.5 rounded border border-gray-200 shadow-sm']" title="靠右">➡️</button>

        <span class="text-gray-300 mx-1">|</span>

        <div class="flex items-center gap-1 bg-white border border-gray-200 rounded px-1.5 py-1 shadow-sm">
          <span class="text-[10px] font-bold text-gray-500">行距</span>
          <select @change="applyLineHeight($event.target.value)" class="text-xs focus:outline-none bg-transparent font-bold">
            <option value="1.5">1.5</option>
            <option value="1.0">1.0</option>
            <option value="1.2">1.2</option>
            <option value="2.0">2.0</option>
            <option value="2.5">2.5</option>
          </select>
        </div>

        <select v-model="selectedFontSize" @change="exec('fontSize', selectedFontSize)" class="text-xs border border-gray-300 rounded p-1.5 bg-white shadow-sm focus:outline-none text-black">
          <option value="3">中字體</option>
          <option value="1">小字體</option>
          <option value="5">大字體</option>
          <option value="7">特大字體</option>
        </select>
        
        <div class="flex items-center gap-1 ml-2 border border-gray-200 bg-white px-1 py-0.5 rounded shadow-sm">
          <input type="color" @input="exec('foreColor', $event.target.value)" class="w-6 h-6 p-0 border-0 bg-transparent cursor-pointer" title="文字顏色">
        </div>
        
        <div class="flex-1"></div>
        
        <button @click="saveContent()" :disabled="isSaving" class="bg-green-600 text-white px-3 py-1.5 rounded-lg text-xs font-bold hover:bg-green-700 disabled:opacity-50 transition shadow-sm flex items-center gap-1">
          <span v-if="isSaving" class="animate-spin w-3 h-3 border-2 border-white border-t-transparent rounded-full"></span>
          {{ isSaving ? '儲存同步' : '💾 儲存' }}
        </button>
      </div>

      <div ref="viewportRef" :class="['flex-1 min-h-0 overflow-hidden', isFullscreen ? '' : 'min-h-[300px]']">
        <div
          ref="editorRef"
          contenteditable="true"
          :class="[
            'min-h-full p-4 focus:outline-none text-gray-800 editor-content',
            isFullscreen ? 'text-xl lg:text-2xl' : 'text-sm'
          ]"
          @input="onInput"
          @keydown="handleHistoryKeydown"
          @keyup="checkFormatting"
          @mouseup="checkFormatting"
        ></div>
      </div>
      
      <div class="bg-gray-50 px-4 py-2 text-[10px] text-gray-400 flex justify-between border-t border-gray-200 mt-auto">
        <span>此內容與雲端同步。</span>
        <span>上次更新：{{ lastUpdated }}</span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, nextTick, onBeforeUnmount, onMounted, watch } from 'vue'

const supabase = useSupabaseClient()

const isOpen = ref(false)
const isVerified = ref(false)
const isFullscreen = ref(false)
const inputPass = ref('')
const editorRef = ref(null)
const viewportRef = ref(null)
const isSaving = ref(false)
const lastUpdated = ref('--')

const notesList = ref([])
const currentNoteId = ref(null)
const displayedNoteId = ref(null)
const hasUnsavedChanges = ref(false)
const selectedFontSize = ref('3')
const canUndo = ref(false)
const canRedo = ref(false)
let historyEntries = ['']
let historyIndex = 0
let resizeObserver
let fitFrame = 0

const updateHistoryButtons = () => {
  canUndo.value = historyIndex > 0
  canRedo.value = historyIndex < historyEntries.length - 1
}

const resetHistory = (html = '') => {
  historyEntries = [html]
  historyIndex = 0
  updateHistoryButtons()
}

const recordHistory = () => {
  const html = editorRef.value?.innerHTML ?? ''
  if (html === historyEntries[historyIndex]) return
  historyEntries = historyEntries.slice(0, historyIndex + 1)
  historyEntries.push(html)
  if (historyEntries.length > 100) historyEntries.shift()
  historyIndex = historyEntries.length - 1
  updateHistoryButtons()
  hasUnsavedChanges.value = true
  scheduleFit()
}

const restoreHistory = (index) => {
  if (!editorRef.value || index < 0 || index >= historyEntries.length) return
  historyIndex = index
  editorRef.value.innerHTML = historyEntries[index]
  hasUnsavedChanges.value = true
  updateHistoryButtons()
  editorRef.value.focus()
  scheduleFit()
}

const undoEdit = () => restoreHistory(historyIndex - 1)
const redoEdit = () => restoreHistory(historyIndex + 1)

const clearAll = () => {
  if (!editorRef.value || !editorRef.value.innerHTML) return
  editorRef.value.innerHTML = ''
  recordHistory()
  editorRef.value.focus()
}

const handleHistoryKeydown = (event) => {
  if (!(event.ctrlKey || event.metaKey) || event.altKey) return
  const key = event.key.toLowerCase()
  if (key === 'z') {
    event.preventDefault()
    if (event.shiftKey) redoEdit()
    else undoEdit()
  } else if (key === 'y') {
    event.preventDefault()
    redoEdit()
  }
}

const twoDigits = (value) => String(value).padStart(2, '0')
const timestampName = (date = new Date()) => `${date.getFullYear()}-${twoDigits(date.getMonth() + 1)}-${twoDigits(date.getDate())}_${twoDigits(date.getHours())}-${twoDigits(date.getMinutes())}-${twoDigits(date.getSeconds())}`
const noteLabel = (title = '') => String(title).replace(/^\d{4}-\d{2}-\d{2}_\d{2}-\d{2}-\d{2}_/, '').trim() || '紀錄'

const fitEditorContent = () => {
  const editor = editorRef.value
  const viewport = viewportRef.value
  if (!editor || !viewport || !viewport.clientHeight || !viewport.clientWidth) return
  const fits = (scale) => {
    editor.style.width = `${(viewport.clientWidth - 2) / scale}px`
    editor.style.transform = `scale(${scale})`
    const editorBounds = editor.getBoundingClientRect()
    const layoutBounds = editor.querySelector('[data-numbered-columns]')?.getBoundingClientRect()
    const viewportBounds = viewport.getBoundingClientRect()
    return editor.scrollHeight * scale <= viewport.clientHeight + 1
      && editor.scrollWidth * scale <= viewport.clientWidth + 1
      && editorBounds.bottom <= viewportBounds.bottom + 1
      && (!layoutBounds || (layoutBounds.bottom <= viewportBounds.bottom + 1 && layoutBounds.right <= viewportBounds.right + 1))
  }
  if (fits(1)) return
  let smallest = 0.03
  let largest = 1
  for (let attempt = 0; attempt < 14; attempt += 1) {
    const midpoint = (smallest + largest) / 2
    if (fits(midpoint)) smallest = midpoint
    else largest = midpoint
  }
  fits(smallest * 0.995)
}

const scheduleFit = () => {
  if (typeof window === 'undefined') return
  window.cancelAnimationFrame(fitFrame)
  fitFrame = window.requestAnimationFrame(fitEditorContent)
}

onMounted(() => {
  resizeObserver = new ResizeObserver(scheduleFit)
  if (viewportRef.value) resizeObserver.observe(viewportRef.value)
})
watch(viewportRef, (viewport, previous) => {
  if (previous) resizeObserver?.unobserve(previous)
  if (viewport) {
    resizeObserver?.observe(viewport)
    scheduleFit()
  }
})
onBeforeUnmount(() => {
  resizeObserver?.disconnect()
  if (typeof window !== 'undefined') window.cancelAnimationFrame(fitFrame)
})

const activeStates = ref({
  bold: false,
  italic: false,
  alignLeft: false,
  alignCenter: false,
  alignRight: false
})

const checkFormatting = () => {
  if (!editorRef.value) return
  activeStates.value.bold = document.queryCommandState('bold')
  activeStates.value.italic = document.queryCommandState('italic')
  activeStates.value.alignLeft = document.queryCommandState('justifyLeft')
  activeStates.value.alignCenter = document.queryCommandState('justifyCenter')
  activeStates.value.alignRight = document.queryCommandState('justifyRight')
}

const exec = (command, value = null) => {
  editorRef.value.focus()
  document.execCommand(command, false, value)
  checkFormatting()
  recordHistory()
}

const insertNumberedColumns = async (count) => {
  if (!editorRef.value) return
  isFullscreen.value = true
  await nextTick()
  const leftCount = Math.ceil(count / 2)
  const fontSize = count <= 20 ? '3rem' : count <= 25 ? '2.4rem' : '1.8rem'
  selectedFontSize.value = count <= 20 ? '7' : count <= 25 ? '5' : '3'
  const cell = number => `<td style="width:50%;vertical-align:middle;text-align:left;border:1px solid #d1d5db;padding:1px 6px;overflow-wrap:anywhere"><strong>${number}.</strong>&nbsp;</td>`
  const rows = Array.from({ length: leftCount }, (_, index) => `<tr>${cell(index + 1)}${index + leftCount + 1 <= count ? cell(index + leftCount + 1) : '<td style="width:50%;border:1px solid #d1d5db"></td>'}</tr>`).join('')
  editorRef.value.focus()
  editorRef.value.innerHTML = `<table data-numbered-columns="${count}" style="width:100%;border-collapse:collapse;table-layout:fixed;font-size:${fontSize};line-height:1.08;margin:0;text-align:left"><colgroup><col style="width:50%"><col style="width:50%"></colgroup><tbody>${rows}</tbody></table>`
  const firstCell = editorRef.value.querySelector('td')
  if (firstCell) {
    const range = document.createRange()
    range.selectNodeContents(firstCell)
    range.collapse(false)
    const selection = window.getSelection()
    selection.removeAllRanges()
    selection.addRange(range)
  }
  recordHistory()
  checkFormatting()
}

// 🌟 行距處理邏輯
const applyLineHeight = (value) => {
  editorRef.value.focus()
  // 取得目前選取的節點
  const selection = window.getSelection()
  if (selection.rangeCount > 0) {
    const range = selection.getRangeAt(0)
    let container = range.commonAncestorContainer
    if (container.nodeType === 3) container = container.parentNode
    
    // 尋找最近的區塊元素 (如 div, p) 或直接套用在編輯器容器上
    const block = container.closest('div, p') || editorRef.value
    block.style.lineHeight = value
    recordHistory()
  }
}

const toggleTrigger = async () => {
  if (isOpen.value && isVerified.value && hasUnsavedChanges.value && !(await saveContent(displayedNoteId.value))) return
  isOpen.value = !isOpen.value
  if (!isOpen.value) {
    isVerified.value = false
    isFullscreen.value = false
    inputPass.value = ''
  }
}

const toggleFullscreen = async () => {
  isFullscreen.value = !isFullscreen.value
  await nextTick()
  scheduleFit()
}

const verifyPassword = async () => {
  const { data } = await supabase.from('site_settings').select('editor_password').eq('id', 1).single()
  const correctPass = data?.editor_password || '590doc'
  
  if (inputPass.value === correctPass) {
    isVerified.value = true
    await loadNotes()
  } else {
    alert('密碼錯誤！')
  }
}

const loadNotes = async () => {
  const { data } = await supabase.from('system_scratchpad').select('*').order('updated_at', { ascending: false })
  
  if (data && data.length > 0) {
    notesList.value = data
    if (!currentNoteId.value || !notesList.value.find(n => n.id === currentNoteId.value)) {
      currentNoteId.value = data[0].id
    }
  } else {
    await createNewNote(true, '預設便籤')
    return 
  }
  await renderCurrentNote()
}

const switchNote = async () => {
  if (hasUnsavedChanges.value && displayedNoteId.value && !(await saveContent(displayedNoteId.value))) {
    currentNoteId.value = displayedNoteId.value
    return
  }
  await renderCurrentNote()
}

const renderCurrentNote = async () => {
  const currentNote = notesList.value.find(n => n.id === currentNoteId.value)
  if (currentNote) {
    lastUpdated.value = new Date(currentNote.updated_at).toLocaleString()
    await nextTick()
    if (editorRef.value) {
      editorRef.value.innerHTML = currentNote.content || ''
      displayedNoteId.value = currentNote.id
      hasUnsavedChanges.value = false
      resetHistory(editorRef.value.innerHTML)
      checkFormatting()
      scheduleFit()
    }
  }
}

const createNewNote = async (isAutoInit = false, autoTitle = '') => {
  if (hasUnsavedChanges.value && !(await saveContent(displayedNoteId.value))) return
  const title = `${timestampName()}_${isAutoInit ? autoTitle : '新紀錄'}`

  const { data, error } = await supabase.from('system_scratchpad').insert([
    { title: title, content: '' }
  ]).select()

  if (error) return alert(`新增失敗：${error.message}`)

  if (data && data[0]) {
    currentNoteId.value = data[0].id
    await loadNotes()
  }
}

const renameNote = async () => {
  const note = notesList.value.find(n => n.id === currentNoteId.value)
  if (!note) return
  const title = prompt('修改紀錄名稱：', note.title)?.trim()
  if (!title || title === note.title) return
  const { error } = await supabase.from('system_scratchpad').update({ title, updated_at: new Date().toISOString() }).eq('id', note.id)
  if (error) return alert(`改名失敗：${error.message}`)
  note.title = title
  scheduleFit()
}

const deleteNote = async () => {
  if (notesList.value.length <= 1) return alert('需保留至少一份紀錄。')
  if (confirm('確定刪除？')) {
    const { error } = await supabase.from('system_scratchpad').delete().eq('id', currentNoteId.value)
    if (error) return alert(`刪除失敗：${error.message}`)
    currentNoteId.value = null
    await loadNotes()
  }
}

const saveContent = async (noteId = currentNoteId.value) => {
  if (!noteId) return false
  isSaving.value = true
  const html = editorRef.value?.innerHTML || ''
  const savedAt = new Date()
  const title = `${timestampName(savedAt)}_${noteLabel(notesList.value.find(n => n.id === noteId)?.title)}`
  const { error } = await supabase.from('system_scratchpad').update({ 
    content: html,
    title,
    updated_at: savedAt.toISOString()
  }).eq('id', noteId)
  
  if (!error) {
    lastUpdated.value = savedAt.toLocaleString()
    const noteIndex = notesList.value.findIndex(n => n.id === noteId)
    if (noteIndex !== -1) {
      notesList.value[noteIndex].content = html
      notesList.value[noteIndex].title = title
      notesList.value[noteIndex].updated_at = savedAt.toISOString()
      notesList.value.sort((first, second) => new Date(second.updated_at) - new Date(first.updated_at))
    }
    hasUnsavedChanges.value = false
  } else {
    alert(`儲存失敗：${error.message}`)
  }
  isSaving.value = false
  return !error
}

const onInput = () => {
  recordHistory()
  checkFormatting()
}
</script>

<style scoped>
.animate-fade-in { animation: fadeIn 0.2s ease-out; }
@keyframes fadeIn { from { opacity: 0; transform: scale(0.95) translateY(10px); } to { opacity: 1; transform: scale(1) translateY(0); } }

/* 🌟 核心樣式強化：確保行距與對齊生效 */
.editor-content {
  line-height: 1.5; /* 預設行距 */
}
.editor-content b, .editor-content strong {
  font-weight: 900 !important;
}
.editor-content i, .editor-content em {
  font-style: italic !important;
}
.editor-content div, .editor-content p {
  margin-bottom: 0.5rem;
}
</style>

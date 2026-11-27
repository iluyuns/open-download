<template>
  <div class="flex flex-col h-screen bg-zinc-900/95 text-zinc-100 font-sans">
    <header
      style="--wails-draggable: drag"
      class="h-12 flex items-center justify-between px-4 border-b border-zinc-800 bg-zinc-950/60 shrink-0"
    >
      <div class="flex items-center gap-3" :class="os === 'darwin' ? 'pl-16' : ''">
        <div class="w-6 h-6 rounded-lg bg-blue-600 flex items-center justify-center font-bold text-[10px] shadow">
          OD
        </div>
        <span class="font-semibold text-sm tracking-wide text-zinc-200">
          {{ t('brand') }} · {{ t('brandSub') }}
        </span>
      </div>

      <div style="--wails-draggable: no-drag" class="flex items-center gap-2">
        <button
          @click="openNewModal"
          class="px-3 py-1.5 bg-blue-600 hover:bg-blue-500 active:bg-blue-700 text-white text-xs font-medium rounded-md transition shadow-sm"
        >
          {{ t('newDownload') }}
        </button>
        <div v-if="os === 'windows'" class="flex items-center ml-1">
          <button @click="winMinimise" class="w-10 h-8 flex items-center justify-center text-zinc-400 hover:bg-zinc-700/80 hover:text-zinc-100 transition" :title="t('minimise')">─</button>
          <button @click="winToggleMaximise" class="w-10 h-8 flex items-center justify-center text-zinc-400 hover:bg-zinc-700/80 hover:text-zinc-100 transition" :title="t('maximise')">□</button>
          <button @click="winClose" class="w-10 h-8 flex items-center justify-center text-zinc-400 hover:bg-rose-600 hover:text-white transition" :title="t('close')">✕</button>
        </div>
      </div>
    </header>

    <div class="flex flex-1 overflow-hidden">
      <aside class="w-48 border-r border-zinc-800 bg-zinc-950/40 p-3 flex flex-col justify-between shrink-0">
        <nav class="space-y-1">
          <button
            v-for="tab in tabs"
            :key="tab.key"
            @click="currentTab = tab.key"
            :class="[
              'w-full flex items-center justify-between px-3 py-2 rounded-lg text-xs font-medium transition',
              currentTab === tab.key
                ? 'bg-blue-600/20 text-blue-400 border border-blue-500/30'
                : 'text-zinc-400 hover:bg-zinc-800/60 hover:text-zinc-200'
            ]"
          >
            <span>{{ t(tab.labelKey) }}</span>
            <span class="px-1.5 py-0.5 text-[10px] rounded-full bg-zinc-800 text-zinc-300">
              {{ getCount(tab.key) }}
            </span>
          </button>
        </nav>

        <div class="space-y-2">
          <div class="p-2.5 rounded-lg bg-zinc-800/40 border border-zinc-800 text-[11px] text-zinc-400 space-y-1">
            <div class="font-medium text-zinc-300">{{ t('tipTitle') }}</div>
            <p class="leading-relaxed">{{ t('tipBody') }}</p>
          </div>
          <label class="block px-1 space-y-1">
            <span class="text-[10px] text-zinc-500">{{ t('language') }}</span>
            <select
              v-model="currentLocale"
              @change="changeLocale"
              class="w-full bg-zinc-800/80 border border-zinc-700/80 rounded-md px-2 py-1.5 text-[11px] text-zinc-200 focus:outline-none focus:border-blue-500"
            >
              <option v-for="item in localeOptions" :key="item.code" :value="item.code">
                {{ item.label }}
              </option>
            </select>
          </label>
          <label class="flex items-start gap-2 px-1 cursor-pointer">
            <input
              type="checkbox"
              v-model="notifyOnComplete"
              @change="toggleNotify"
              class="mt-0.5 rounded bg-zinc-800 border-zinc-600"
            />
            <span class="text-[10px] text-zinc-400 leading-relaxed">{{ t('notifyOnComplete') }}</span>
          </label>
          <p v-if="notifyHint" class="px-1 text-[10px] text-amber-400/90">{{ notifyHint }}</p>
          <p class="px-1 text-[10px] text-zinc-500 leading-relaxed">{{ t('trayHint') }}</p>
        </div>
      </aside>

      <main class="flex-1 flex flex-col overflow-hidden">
        <div class="p-3 border-b border-zinc-800/80 flex items-center justify-between bg-zinc-900/50">
          <input
            v-model="searchQuery"
            type="text"
            :placeholder="t('searchPlaceholder')"
            class="w-72 bg-zinc-800/80 border border-zinc-700/80 rounded-md px-3 py-1.5 text-xs text-zinc-200 placeholder-zinc-500 focus:outline-none focus:border-blue-500"
          />
          <span class="text-xs text-zinc-500">{{ t('recordCount', { n: filteredTasks.length }) }}</span>
        </div>

        <div class="flex-1 overflow-y-auto p-4 space-y-3">
          <div v-if="filteredTasks.length === 0" class="h-full flex flex-col items-center justify-center text-zinc-500 text-sm">
            <p>{{ t('empty') }}</p>
          </div>

          <div
            v-for="task in filteredTasks"
            :key="task.id"
            class="p-4 rounded-xl bg-zinc-800/50 border border-zinc-700/60 hover:border-zinc-600 transition"
          >
            <div class="flex items-start justify-between gap-4">
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-2">
                  <span
                    :class="[
                      'px-2 py-0.5 text-[10px] font-semibold rounded',
                      task.status === 'downloading' ? 'bg-blue-500/20 text-blue-400' :
                      task.status === 'completed' ? 'bg-emerald-500/20 text-emerald-400' :
                      task.status === 'error' ? 'bg-rose-500/20 text-rose-400' :
                      'bg-amber-500/20 text-amber-400'
                    ]"
                  >
                    {{ statusText(task.status) }}
                  </span>
                  <h3 class="text-sm font-medium text-zinc-100 truncate" :title="task.file_name">
                    {{ task.file_name }}
                  </h3>
                </div>
                <p class="text-[11px] text-zinc-500 truncate mt-1" :title="task.current_url">
                  {{ t('source') }}: {{ task.current_url }}
                  <span v-if="task.url_history && task.url_history.length > 1" class="text-blue-400 ml-1">
                    ({{ t('changedSource', { n: task.url_history.length - 1 }) }})
                  </span>
                </p>
              </div>

              <div class="text-right shrink-0">
                <div class="text-xs font-medium text-zinc-200">
                  {{ formatBytes(task.downloaded_size) }} / {{ formatBytes(task.total_size) }}
                </div>
                <div class="text-[11px] text-zinc-400 mt-0.5">
                  <span v-if="task.status === 'downloading'" class="text-blue-400 font-medium">
                    ↓ {{ formatBytes(task.speed_bytes_per_sec) }}/s · {{ task.active_threads }} {{ t('threads') }}
                    · {{ formatEta(task) }}
                  </span>
                  <span v-else>{{ calcPercent(task) }}%</span>
                </div>
              </div>
            </div>

            <div class="w-full h-2 bg-zinc-900 rounded-full overflow-hidden my-3">
              <div
                class="h-full transition-all duration-300 rounded-full"
                :class="
                  task.status === 'completed' ? 'bg-emerald-500' :
                  task.status === 'error' ? 'bg-rose-500' :
                  task.status === 'paused' ? 'bg-amber-500' : 'bg-blue-500'
                "
                :style="{ width: calcPercent(task) + '%' }"
              ></div>
            </div>

            <div v-if="task.error_message" class="mb-3 px-3 py-1.5 rounded bg-rose-950/60 border border-rose-800/60 text-xs text-rose-300">
              {{ task.error_message }}
            </div>

            <div class="flex items-center justify-between pt-1">
              <span class="text-[11px] text-zinc-500 truncate max-w-xs">{{ task.save_path }}</span>
              <div class="flex items-center gap-2">
                <button v-if="task.status === 'downloading'" @click="pauseTask(task.id)" class="px-2.5 py-1 rounded bg-zinc-700 hover:bg-zinc-600 text-xs text-zinc-200 transition">{{ t('pause') }}</button>
                <button v-if="task.status === 'paused' || task.status === 'error'" @click="resumeTask(task.id)" class="px-2.5 py-1 rounded bg-blue-600/80 hover:bg-blue-600 text-xs text-white transition">{{ t('resume') }}</button>
                <button v-if="task.status !== 'completed'" @click="openReplaceModal(task)" class="px-2.5 py-1 rounded bg-amber-600/20 hover:bg-amber-600/30 border border-amber-500/40 text-xs text-amber-300 transition">{{ t('updateURL') }}</button>
                <button @click="revealFile(task.id)" class="px-2.5 py-1 rounded bg-zinc-700/70 hover:bg-zinc-700 text-xs text-zinc-300 transition">{{ os === 'darwin' ? t('revealMac') : t('reveal') }}</button>
                <button @click="deleteTask(task)" class="px-2.5 py-1 rounded bg-rose-600/10 hover:bg-rose-600/30 text-xs text-rose-400 transition">{{ t('delete') }}</button>
              </div>
            </div>
          </div>
        </div>
      </main>
    </div>

    <footer class="h-7 px-4 border-t border-zinc-800 bg-zinc-950 text-[11px] text-zinc-400 flex items-center justify-between shrink-0">
      <div>{{ t('engineReady') }}</div>
      <div>{{ t('totalSpeed') }}: <span class="text-blue-400 font-medium">{{ formatBytes(totalSpeed) }}/s</span></div>
    </footer>

    <!-- 首次安装引导 -->
    <div v-if="showSetup" class="fixed inset-0 bg-black/70 backdrop-blur-sm flex items-center justify-center z-[60] p-4">
      <div class="w-full max-w-md bg-zinc-900 border border-zinc-700 rounded-2xl p-5 shadow-2xl space-y-4">
        <div>
          <h2 class="text-base font-semibold">{{ t('setupTitle') }}</h2>
          <p class="text-xs text-zinc-400 mt-1">{{ t('setupDesc') }}</p>
        </div>
        <label class="flex items-center gap-2 text-xs text-zinc-300 cursor-pointer">
          <input type="checkbox" v-model="setupForm.desktop" class="rounded bg-zinc-800 border-zinc-600" />
          <span>{{ t('setupDesktop') }}</span>
        </label>
        <label class="flex items-center gap-2 text-xs text-zinc-300 cursor-pointer">
          <input type="checkbox" v-model="setupForm.startMenu" class="rounded bg-zinc-800 border-zinc-600" />
          <span>{{ t('setupStartMenu') }}</span>
        </label>
        <div v-if="setupError" class="text-xs text-rose-400">{{ setupError }}</div>
        <div class="flex justify-end gap-2 pt-2">
          <button @click="finishSetup(false)" class="px-4 py-2 rounded-lg bg-zinc-800 hover:bg-zinc-700 text-xs">{{ t('setupSkip') }}</button>
          <button @click="finishSetup(true)" class="px-4 py-2 rounded-lg bg-blue-600 hover:bg-blue-500 text-xs font-medium text-white">{{ t('setupDone') }}</button>
        </div>
      </div>
    </div>

    <!-- 新建下载 -->
    <div v-if="showNewModal" class="fixed inset-0 bg-black/70 backdrop-blur-sm flex items-center justify-center z-50 p-4">
      <div class="w-full max-w-lg bg-zinc-900 border border-zinc-700 rounded-2xl p-5 shadow-2xl space-y-4">
        <div class="flex items-center justify-between">
          <h2 class="text-base font-semibold">{{ t('newTitle') }}</h2>
          <button @click="showNewModal = false" class="text-zinc-400 hover:text-white">✕</button>
        </div>
        <div class="space-y-3 text-xs">
          <div>
            <label class="block text-zinc-400 mb-1">{{ t('urlLabel') }}</label>
            <div class="flex gap-2">
              <input v-model="newForm.url" @paste="onPasteNewURL" @blur="handleProbeNew" placeholder="https://example.com/file.zip" class="flex-1 bg-zinc-800 border border-zinc-700 rounded-lg px-3 py-2 text-zinc-100 focus:outline-none focus:border-blue-500" />
              <button @click="handleProbeNew" class="px-3 py-2 bg-zinc-700 hover:bg-zinc-600 rounded-lg">{{ t('parse') }}</button>
            </div>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-zinc-400 mb-1">{{ t('fileName') }}</label>
              <input v-model="newForm.fileName" class="w-full bg-zinc-800 border border-zinc-700 rounded-lg px-3 py-2" />
            </div>
            <div>
              <label class="block text-zinc-400 mb-1">{{ t('threadCount') }}</label>
              <input v-model.number="newForm.threads" type="number" min="1" max="32" class="w-full bg-zinc-800 border border-zinc-700 rounded-lg px-3 py-2" />
            </div>
          </div>
          <div>
            <label class="block text-zinc-400 mb-1">{{ t('saveDir') }}</label>
            <div class="flex gap-2">
              <input v-model="newForm.saveDir" readonly class="flex-1 bg-zinc-800/60 border border-zinc-700 rounded-lg px-3 py-2 text-zinc-400" />
              <button @click="chooseDir" class="px-3 py-2 bg-zinc-700 hover:bg-zinc-600 rounded-lg">{{ t('browse') }}</button>
            </div>
          </div>
          <div v-if="newProbeInfo" class="p-3 rounded-lg bg-zinc-800/80 border border-zinc-700 text-zinc-300 flex justify-between">
            <span>{{ t('fileSize') }}: <b>{{ formatBytes(newProbeInfo.total_size) }}</b></span>
            <span>{{ t('resumeSupport') }}: <b :class="newProbeInfo.accept_ranges ? 'text-emerald-400' : 'text-amber-400'">{{ newProbeInfo.accept_ranges ? t('support206') : t('singleThread') }}</b></span>
          </div>
          <div v-if="newError" class="text-rose-400">{{ newError }}</div>
        </div>
        <div class="flex justify-end gap-2 pt-2">
          <button @click="showNewModal = false" class="px-4 py-2 rounded-lg bg-zinc-800 hover:bg-zinc-700 text-xs">{{ t('cancel') }}</button>
          <button @click="submitNewTask" class="px-4 py-2 rounded-lg bg-blue-600 hover:bg-blue-500 text-xs font-medium text-white">{{ t('startDownload') }}</button>
        </div>
      </div>
    </div>

    <!-- 换源续传 -->
    <div v-if="replaceModal.show" class="fixed inset-0 bg-black/70 backdrop-blur-sm flex items-center justify-center z-50 p-4">
      <div class="w-full max-w-xl bg-zinc-900 border border-zinc-700 rounded-2xl p-5 shadow-2xl space-y-4">
        <div class="flex items-center justify-between">
          <h2 class="text-base font-semibold text-amber-300">{{ t('replaceTitle') }}</h2>
          <button @click="replaceModal.show = false" class="text-zinc-400 hover:text-white">✕</button>
        </div>
        <div class="space-y-3 text-xs">
          <div class="p-3 rounded-lg bg-zinc-800/60 border border-zinc-800 space-y-1">
            <div class="text-zinc-300 font-medium">{{ t('taskFile') }}: {{ replaceModal.task.file_name }}</div>
            <div class="text-zinc-400">{{ t('progress') }}: {{ formatBytes(replaceModal.task.downloaded_size) }} / {{ formatBytes(replaceModal.task.total_size) }} ({{ calcPercent(replaceModal.task) }}%)</div>
            <div class="text-zinc-500 truncate">{{ t('oldURL') }}: {{ replaceModal.task.current_url }}</div>
          </div>
          <div>
            <label class="block text-zinc-300 mb-1 font-medium">{{ t('newURLLabel') }}</label>
            <div class="flex gap-2">
              <input v-model="replaceModal.newURL" @paste="onPasteReplaceURL" :placeholder="t('newURLPlaceholder')" class="flex-1 bg-zinc-800 border border-zinc-600 rounded-lg px-3 py-2 text-zinc-100 focus:outline-none focus:border-amber-500" />
              <button @click="probeReplaceURL" :disabled="replaceModal.probing" class="px-3 py-2 bg-zinc-700 hover:bg-zinc-600 rounded-lg font-medium">
                {{ replaceModal.probing ? t('probing') : t('compare') }}
              </button>
            </div>
          </div>
          <div v-if="replaceModal.probeResult" class="rounded-lg border border-zinc-700 overflow-hidden">
            <table class="w-full text-left border-collapse">
              <thead class="bg-zinc-800 text-zinc-400">
                <tr>
                  <th class="p-2">{{ t('dim') }}</th>
                  <th class="p-2">{{ t('oldRecord') }}</th>
                  <th class="p-2">{{ t('newProbe') }}</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-zinc-800 bg-zinc-900/50">
                <tr>
                  <td class="p-2 text-zinc-400">{{ t('totalSize') }}</td>
                  <td class="p-2">{{ formatBytes(replaceModal.task.total_size) }}</td>
                  <td class="p-2 font-medium" :class="replaceModal.task.total_size === replaceModal.probeResult.total_size ? 'text-emerald-400' : 'text-rose-400'">
                    {{ formatBytes(replaceModal.probeResult.total_size) }}
                    {{ replaceModal.task.total_size === replaceModal.probeResult.total_size ? '✔ ' + t('match') : '✘ ' + t('mismatch') }}
                  </td>
                </tr>
                <tr>
                  <td class="p-2 text-zinc-400">{{ t('rangeSupport') }}</td>
                  <td class="p-2">{{ t('support206') }}</td>
                  <td class="p-2" :class="replaceModal.probeResult.accept_ranges ? 'text-emerald-400' : 'text-rose-400'">
                    {{ replaceModal.probeResult.accept_ranges ? '✔ ' + t('supportPartial') : '✘ ' + t('noRange') }}
                  </td>
                </tr>
                <tr>
                  <td class="p-2 text-zinc-400">{{ t('etag') }}</td>
                  <td class="p-2 truncate max-w-[140px]">{{ replaceModal.task.etag || t('none') }}</td>
                  <td class="p-2 truncate max-w-[140px] text-amber-300">{{ replaceModal.probeResult.etag || t('none') }}</td>
                </tr>
              </tbody>
            </table>
          </div>
          <label class="flex items-center gap-2 text-zinc-300 pt-1 cursor-pointer">
            <input type="checkbox" v-model="replaceModal.verifyOverlap" class="rounded bg-zinc-800 border-zinc-600" />
            <span>{{ t('overlapCheck') }}</span>
          </label>
          <div v-if="replaceModal.error" class="p-2.5 rounded bg-rose-950/70 border border-rose-700 text-rose-300">{{ replaceModal.error }}</div>
        </div>
        <div class="flex justify-end gap-2 pt-2">
          <button @click="replaceModal.show = false" class="px-4 py-2 rounded-lg bg-zinc-800 hover:bg-zinc-700 text-xs">{{ t('cancel') }}</button>
          <button @click="submitReplaceURL" :disabled="!replaceModal.newURL" class="px-4 py-2 rounded-lg bg-amber-600 hover:bg-amber-500 disabled:opacity-40 text-xs font-medium text-white">{{ t('confirmReplace') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, nextTick } from 'vue'
import { Events, Window } from '@wailsio/runtime'
import { t, setLocale, localeOptions } from './i18n'
import {
  GetTasks,
  GetDefaultDownloadDir,
  SelectFolder,
  ProbeURL,
  CreateTask,
  PauseTask,
  ResumeTask,
  UpdateURLAndResume,
  DeleteTask,
  RevealInFileManager,
  GetPlatform,
  GetLocale,
  SetLocale,
  GetNotifyOnComplete,
  SetNotifyOnComplete,
  IsSetupDone,
  FinishSetup,
  HideToTray
} from '../bindings/od/app'

const os = ref('darwin')
const tasks = ref([])
const currentTab = ref('all')
const searchQuery = ref('')
const showSetup = ref(false)
const setupForm = ref({ desktop: true, startMenu: true })
const setupError = ref('')
const localeTick = ref(0)
const currentLocale = ref('en')
const notifyOnComplete = ref(false)
const notifyHint = ref('')

const tabs = [
  { key: 'all', labelKey: 'tabAll' },
  { key: 'downloading', labelKey: 'tabDownloading' },
  { key: 'unfinished', labelKey: 'tabUnfinished' },
  { key: 'completed', labelKey: 'tabCompleted' }
]

onMounted(async () => {
  const lang = await GetLocale()
  currentLocale.value = setLocale(lang)
  localeTick.value++
  document.title = 'OpenDownload'

  os.value = await GetPlatform()
  notifyOnComplete.value = !!(await GetNotifyOnComplete())
  tasks.value = (await GetTasks()) || []
  Events.On('tasks:update', (e) => {
    const payload = e && Object.prototype.hasOwnProperty.call(e, 'data') ? e.data : e
    tasks.value = payload || []
  })
  Events.On('task:completed', (e) => {
    const payload = e && Object.prototype.hasOwnProperty.call(e, 'data') ? e.data : e
    if (!notifyOnComplete.value || !payload) return
    showCompleteNotify(payload.file_name || '')
  })

  if (!(await IsSetupDone())) {
    showSetup.value = true
  }
})

async function changeLocale() {
  try {
    const next = await SetLocale(currentLocale.value)
    currentLocale.value = setLocale(next || currentLocale.value)
  } catch {
    currentLocale.value = setLocale(currentLocale.value)
  }
  localeTick.value++
}

async function toggleNotify() {
  notifyHint.value = ''
  const enabled = !!notifyOnComplete.value
  if (enabled && typeof Notification !== 'undefined') {
    if (Notification.permission === 'denied') {
      notifyOnComplete.value = false
      await SetNotifyOnComplete(false)
      notifyHint.value = t('notifyDenied')
      return
    }
    if (Notification.permission !== 'granted') {
      const perm = await Notification.requestPermission()
      if (perm !== 'granted') {
        notifyOnComplete.value = false
        await SetNotifyOnComplete(false)
        notifyHint.value = t('notifyDenied')
        return
      }
    }
  }
  notifyOnComplete.value = await SetNotifyOnComplete(enabled)
}

function showCompleteNotify(fileName) {
  if (typeof Notification === 'undefined' || Notification.permission !== 'granted') return
  try {
    new Notification(t('notifyTitle'), {
      body: t('notifyBody', { name: fileName || 'file' }),
      tag: 'od-download-complete'
    })
  } catch {
    // WebView 不支持时忽略
  }
}

const filteredTasks = computed(() => {
  localeTick.value
  return tasks.value.filter((item) => {
    if (currentTab.value === 'downloading' && item.status !== 'downloading') return false
    if (currentTab.value === 'completed' && item.status !== 'completed') return false
    if (currentTab.value === 'unfinished' && item.status === 'completed') return false
    if (searchQuery.value) {
      const q = searchQuery.value.toLowerCase()
      return item.file_name.toLowerCase().includes(q) || item.current_url.toLowerCase().includes(q)
    }
    return true
  })
})

const totalSpeed = computed(() => {
  return tasks.value.reduce((acc, item) => acc + (item.status === 'downloading' ? item.speed_bytes_per_sec : 0), 0)
})

function getCount(key) {
  if (key === 'all') return tasks.value.length
  if (key === 'downloading') return tasks.value.filter((item) => item.status === 'downloading').length
  if (key === 'completed') return tasks.value.filter((item) => item.status === 'completed').length
  return tasks.value.filter((item) => item.status !== 'completed').length
}

function statusText(s) {
  localeTick.value
  const map = {
    downloading: t('statusDownloading'),
    paused: t('statusPaused'),
    error: t('statusError'),
    completed: t('statusCompleted')
  }
  return map[s] || s
}

function calcPercent(item) {
  if (!item.total_size || item.total_size <= 0) return 0
  return Math.min(100, ((item.downloaded_size / item.total_size) * 100)).toFixed(1)
}

function formatBytes(bytes) {
  if (!bytes || bytes <= 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

function formatEta(task) {
  localeTick.value
  const sec = Number(task && task.eta_seconds)
  if (!sec || sec <= 0 || !task.speed_bytes_per_sec) {
    return t('etaUnknown')
  }
  return t('eta', { t: formatDuration(sec) })
}

function formatDuration(sec) {
  const s = Math.max(0, Math.floor(sec))
  const h = Math.floor(s / 3600)
  const m = Math.floor((s % 3600) / 60)
  const r = s % 60
  if (h > 0) return `${h}h ${m}m`
  if (m > 0) return `${m}m ${r}s`
  return `${r}s`
}

async function finishSetup(applyShortcuts) {
  setupError.value = ''
  try {
    await FinishSetup(
      applyShortcuts ? setupForm.value.desktop : false,
      applyShortcuts ? setupForm.value.startMenu : false
    )
    showSetup.value = false
  } catch (e) {
    setupError.value = String(e)
  }
}

const showNewModal = ref(false)
const newForm = ref({ url: '', saveDir: '', fileName: '', threads: 8 })
const newProbeInfo = ref(null)
const newError = ref('')

async function openNewModal() {
  newError.value = ''
  newProbeInfo.value = null
  newForm.value = {
    url: '',
    saveDir: await GetDefaultDownloadDir(),
    fileName: '',
    threads: 8
  }
  showNewModal.value = true
}

async function chooseDir() {
  const dir = await SelectFolder()
  if (dir) newForm.value.saveDir = dir
}

function onPasteNewURL() {
  nextTick(() => handleProbeNew())
}

async function handleProbeNew() {
  const url = (newForm.value.url || '').trim()
  if (!url) return
  newForm.value.url = url
  newError.value = ''
  try {
    const res = await ProbeURL(url)
    newProbeInfo.value = res
    if (!newForm.value.fileName) newForm.value.fileName = res.file_name
  } catch (e) {
    newError.value = String(e)
  }
}

async function submitNewTask() {
  if (!newForm.value.url) return
  try {
    await CreateTask(newForm.value.url, newForm.value.saveDir, newForm.value.fileName, newForm.value.threads)
    showNewModal.value = false
  } catch (e) {
    newError.value = String(e)
  }
}

const replaceModal = ref({
  show: false,
  task: null,
  newURL: '',
  probing: false,
  probeResult: null,
  verifyOverlap: true,
  error: ''
})

function openReplaceModal(task) {
  replaceModal.value = {
    show: true,
    task,
    newURL: '',
    probing: false,
    probeResult: null,
    verifyOverlap: true,
    error: ''
  }
}

function onPasteReplaceURL() {
  nextTick(() => probeReplaceURL())
}

async function probeReplaceURL() {
  const url = (replaceModal.value.newURL || '').trim()
  if (!url) return
  replaceModal.value.newURL = url
  replaceModal.value.probing = true
  replaceModal.value.error = ''
  try {
    replaceModal.value.probeResult = await ProbeURL(url)
  } catch (e) {
    replaceModal.value.error = String(e)
  } finally {
    replaceModal.value.probing = false
  }
}

async function submitReplaceURL() {
  replaceModal.value.error = ''
  try {
    await UpdateURLAndResume(
      replaceModal.value.task.id,
      replaceModal.value.newURL,
      replaceModal.value.verifyOverlap
    )
    replaceModal.value.show = false
  } catch (e) {
    replaceModal.value.error = String(e)
  }
}

const pauseTask = (id) => PauseTask(id)
const resumeTask = (id) => ResumeTask(id)
const revealFile = (id) => RevealInFileManager(id)
const deleteTask = (task) => DeleteTask(task.id, task.status !== 'completed')

const winMinimise = () => HideToTray()
const winToggleMaximise = () => Window.ToggleMaximise()
const winClose = () => HideToTray()
</script>

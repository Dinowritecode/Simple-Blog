<script setup>
// ============================================================
// AlbumsView.vue —— 相册主页（/albums）
//
// 两种顶部可切换的极简布局形态：
//   ① 日期式布局（默认）：中央极简日期主轴，按「一组上传的照片」左右交叉排布；
//      组描述按组显示在照片上方（类似说说），超出 4 张以 +N 省略，
//      照片下方小字标明所属相册来源，支持整组点赞与直接展开评论。
//   ② 相册式布局：极简平铺展示全部相册，点进任意相册后按大字号日期分组排列。
// ============================================================
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api'
import { useAuth } from '../composables/useAuth'
import { useToast } from '../composables/useToast'
import CommentSection from '../components/comment/CommentSection.vue'
import AlbumLightbox from '../components/album/AlbumLightbox.vue'
import AlbumPhotoModal from '../components/album/AlbumPhotoModal.vue'

const router = useRouter()
const { isAdmin } = useAuth()
const { toast } = useToast()

// 顶部布局形态：'date'（日期式布局） | 'albums'（相册式布局）
const layoutMode = ref('date')

// ---------- 相册列表 ----------
const albumsLoading = ref(true)
const albumsError = ref('')
const albums = ref([])

// ---------- 日期主轴（后端已按照片组分批返回，支持局部窗口跳转） ----------
const PAGE_SIZE = 6
const ADJ_STEP = 4
const MAX_GROUP_SHOW = 4 // 每组最多直接露出 4 张，多余以 +N 省略
const batches = ref([])
const batchTotal = ref(0)
const windowStartOffset = ref(0)
const windowEndOffset = ref(0)
const batchHasNewer = ref(false)
const batchHasMore = ref(false)
const activeDate = ref('') // 通过日历索引跳转定位的目标日期 YYYY-MM-DD
const timelineLoading = ref(true)
const timelineNewerLoading = ref(false)
const timelineMoreLoading = ref(false)
const timelineError = ref('')

const newerCount = computed(() => Math.max(0, windowStartOffset.value))
const remainingCount = computed(() => Math.max(0, batchTotal.value - windowEndOffset.value))
const canRestore = computed(() => !!activeDate.value || windowStartOffset.value > 0 || batches.value.length > PAGE_SIZE)

// ---------- 日历索引 ----------
const calOpen = ref(false)
const calWrap = ref(null)
const calDays = ref([])       // [{ date, batches, photos }]
const calMaxPhotos = ref(0)
const now = new Date()
const calYear = ref(now.getFullYear())
const calMonth = ref(now.getMonth() + 1) // 1..12

const calDayMap = computed(() => {
  const m = Object.create(null)
  for (const d of calDays.value) m[d.date] = d
  return m
})

const calCells = computed(() => {
  const y = calYear.value
  const m = calMonth.value
  const firstDow = new Date(y, m - 1, 1).getDay() // 0=周日
  const daysInMonth = new Date(y, m, 0).getDate()
  const p = (n) => String(n).padStart(2, '0')
  const todayStr = `${now.getFullYear()}-${p(now.getMonth() + 1)}-${p(now.getDate())}`
  const cells = []
  for (let i = 0; i < firstDow; i++) cells.push({ empty: true, key: `e-${i}` })
  for (let day = 1; day <= daysInMonth; day++) {
    const dateStr = `${y}-${p(m)}-${p(day)}`
    const info = calDayMap.value[dateStr] || null
    const photos = info ? info.photos : 0
    cells.push({
      empty: false,
      key: dateStr,
      day,
      date: dateStr,
      info,
      photos,
      batches: info ? info.batches : 0,
      level: calPhotoLevel(photos),
      isToday: dateStr === todayStr,
      isActive: activeDate.value === dateStr
    })
  }
  return cells
})

// 按当日照片数划分 1~4 档蓝色圆形透明度：内容越多颜色透明度（不透明浓度）越高
function calPhotoLevel(photos) {
  if (!photos) return 0
  const max = Math.max(calMaxPhotos.value, 4)
  if (photos === 1) return 1
  const ratio = photos / max
  if (ratio <= 0.35) return 1
  if (ratio <= 0.6) return 2
  if (ratio <= 0.82) return 3
  return 4
}

function shiftCalMonth(delta) {
  let y = calYear.value
  let m = calMonth.value + delta
  if (m < 1) { m = 12; y -= 1 }
  else if (m > 12) { m = 1; y += 1 }
  calYear.value = y
  calMonth.value = m
}

function toggleCalendar() {
  calOpen.value = !calOpen.value
  if (calOpen.value) {
    // 优先定位到当前锚点日期或最近有照片的月份
    const refDate = activeDate.value || (calDays.value.length ? calDays.value[calDays.value.length - 1].date : '')
    if (refDate) {
      const [yy, mm] = refDate.split('-').map(Number)
      if (yy && mm) {
        calYear.value = yy
        calMonth.value = mm
      }
    }
  }
}

function onDocClick(e) {
  if (calOpen.value && calWrap.value && !calWrap.value.contains(e.target)) {
    calOpen.value = false
  }
  if (albumSearchOpen.value && albumSearchWrap.value && !albumSearchWrap.value.contains(e.target)) {
    if (!albumSearchKw.value.trim()) albumSearchOpen.value = false
    albumSearchPanelOpen.value = false
  }
}

// ---------- 相册页专属搜索（日历旁圆形按钮，向左展开椭圆搜索框，直接在当前相册时间轴跳转锚点） ----------
const albumSearchWrap = ref(null)
const albumSearchInput = ref(null)
const albumSearchOpen = ref(false)
const albumSearchPanelOpen = ref(false)
const albumSearchKw = ref('')
const albumSearchLoading = ref(false)
const albumSearchItems = ref([])
const albumSearchTotal = ref(0)
const albumSearchSearched = ref(false)
const highlightedBatchId = ref(0)
let albumSearchTimer = null
let hlTimer = null

function highlightBatch(batchId) {
  highlightedBatchId.value = batchId
  clearTimeout(hlTimer)
  hlTimer = setTimeout(() => {
    highlightedBatchId.value = 0
  }, 3000)
}

async function fetchAlbumSearch(kw) {
  albumSearchLoading.value = true
  try {
    const d = await api.search(kw, { limit: 30 })
    albumSearchItems.value = d.albums || []
    albumSearchTotal.value = Number(d.totals?.albums) || albumSearchItems.value.length
    albumSearchSearched.value = true
  } catch {
    albumSearchItems.value = []
    albumSearchTotal.value = 0
  } finally {
    albumSearchLoading.value = false
  }
}

async function toggleAlbumSearch() {
  if (albumSearchOpen.value) {
    if (albumSearchKw.value.trim()) {
      await submitAlbumSearch()
      return
    }
    albumSearchOpen.value = false
    albumSearchPanelOpen.value = false
    return
  }
  calOpen.value = false
  albumSearchOpen.value = true
  await nextTick()
  albumSearchInput.value?.focus()
}

function onAlbumSearchInput() {
  clearTimeout(albumSearchTimer)
  const kw = albumSearchKw.value.trim()
  if (!kw) {
    albumSearchItems.value = []
    albumSearchTotal.value = 0
    albumSearchSearched.value = false
    albumSearchPanelOpen.value = false
    return
  }
  albumSearchPanelOpen.value = true
  albumSearchTimer = setTimeout(() => fetchAlbumSearch(kw), 260)
}

// 回车：立即检索；若已有结果则直接跳转到第一条匹配锚点
async function submitAlbumSearch() {
  clearTimeout(albumSearchTimer)
  const kw = albumSearchKw.value.trim()
  if (!kw) return
  albumSearchPanelOpen.value = true
  if (!albumSearchSearched.value || albumSearchLoading.value) {
    await fetchAlbumSearch(kw)
  }
  if (albumSearchItems.value.length === 1) {
    await jumpToSearchBatch(albumSearchItems.value[0])
  }
}

function clearAlbumSearch() {
  clearTimeout(albumSearchTimer)
  albumSearchKw.value = ''
  albumSearchItems.value = []
  albumSearchTotal.value = 0
  albumSearchSearched.value = false
  albumSearchPanelOpen.value = false
  albumSearchInput.value?.focus()
}

function onAlbumSearchEsc() {
  if (albumSearchKw.value) clearAlbumSearch()
  else {
    albumSearchOpen.value = false
    albumSearchPanelOpen.value = false
  }
}

// 直接在当前相册时间轴定位到对应照片组锚点（若不在当前窗口则按日期局部加载并滚至锚点）
async function jumpToSearchBatch(item) {
  if (!item) return
  albumSearchPanelOpen.value = false
  layoutMode.value = 'date'
  const exists = batches.value.some((b) => b.id === item.batchId)
  if (exists) {
    await nextTick()
    const el = document.getElementById(`batch-${item.batchId}`)
    if (el) el.scrollIntoView({ behavior: 'smooth', block: 'center' })
    highlightBatch(item.batchId)
    return
  }
  const dateStr = fmtDateParts(item.takenAt).iso
  if (dateStr) {
    await jumpToDate(dateStr, item.batchId)
  }
}

async function loadCalendar() {
  try {
    const d = await api.getAlbumCalendar()
    calDays.value = Array.isArray(d.days) ? d.days : []
    calMaxPhotos.value = Number(d.maxPhotos) || 0
  } catch { /* 静默 */ }
}

// 扁平照片列表（供灯箱跨组左右切换）
const allTimelinePhotos = computed(() => {
  const out = []
  for (const b of batches.value) {
    for (const p of b.photos || []) out.push(p)
  }
  return out
})

function globalPhotoIndex(photoId) {
  return allTimelinePhotos.value.findIndex((p) => p.id === photoId)
}

async function loadAlbums() {
  albumsLoading.value = true
  albumsError.value = ''
  try {
    const d = await api.listAlbums()
    const list = []
    if (d.pinned) list.push(d.pinned)
    if (Array.isArray(d.items)) list.push(...d.items)
    albums.value = list
  } catch (e) {
    albumsError.value = e.message || '加载相册失败'
  } finally {
    albumsLoading.value = false
  }
}

async function loadTimeline(reset = true) {
  if (reset) {
    timelineLoading.value = true
    timelineError.value = ''
    activeDate.value = ''
  } else {
    timelineMoreLoading.value = true
  }
  try {
    const offset = reset ? 0 : windowEndOffset.value
    const d = await api.listAlbumTimeline({ limit: PAGE_SIZE, offset })
    const batch = d.items || []
    batches.value = reset ? batch : batches.value.concat(batch)
    batch.forEach(recordBatchView)
    batchTotal.value = Number(d.total) || batches.value.length
    if (reset) windowStartOffset.value = Number(d.startOffset) || 0
    windowEndOffset.value = Number(d.endOffset) ?? (offset + batch.length)
    batchHasNewer.value = windowStartOffset.value > 0
    batchHasMore.value = !!d.hasOlder || !!d.hasMore
  } catch (e) {
    if (reset) timelineError.value = e.message || '加载时间轴失败'
    else toast.error(e.message || '加载更多失败')
  } finally {
    timelineLoading.value = false
    timelineMoreLoading.value = false
  }
}

// 点击日历上的高亮日期或搜索结果：仅加载该节点附近的局部时间轴窗口并滚到目标锚点
async function jumpToDate(dateStr, targetBatchId = 0) {
  if (!dateStr) return
  calOpen.value = false
  layoutMode.value = 'date'
  timelineLoading.value = true
  timelineError.value = ''
  activeDate.value = dateStr
  try {
    const d = await api.listAlbumTimeline({ date: dateStr, limit: PAGE_SIZE })
    batches.value = d.items || []
    batches.value.forEach(recordBatchView)
    batchTotal.value = Number(d.total) || batches.value.length
    windowStartOffset.value = Number(d.startOffset) || 0
    windowEndOffset.value = Number(d.endOffset) ?? (windowStartOffset.value + batches.value.length)
    batchHasNewer.value = !!d.hasNewer && windowStartOffset.value > 0
    batchHasMore.value = !!d.hasOlder
    await nextTick()
    const targetEl = targetBatchId ? document.getElementById(`batch-${targetBatchId}`) : null
    if (targetEl) {
      targetEl.scrollIntoView({ behavior: 'smooth', block: 'center' })
      highlightBatch(targetBatchId)
    } else {
      const el = document.querySelector('.axis-anchor-bar') || document.querySelector('.date-view')
      if (el) el.scrollIntoView({ behavior: 'smooth', block: 'start' })
    }
  } catch (e) {
    timelineError.value = e.message || '跳转失败'
  } finally {
    timelineLoading.value = false
  }
}

// 向上加载更近（更新）的临近时间段内容
async function loadAdjacentNewer() {
  if (timelineNewerLoading.value || windowStartOffset.value <= 0) return
  timelineNewerLoading.value = true
  try {
    const nextStart = Math.max(0, windowStartOffset.value - ADJ_STEP)
    const count = windowStartOffset.value - nextStart
    const d = await api.listAlbumTimeline({ limit: count, offset: nextStart })
    const newer = d.items || []
    batches.value = newer.concat(batches.value)
    windowStartOffset.value = nextStart
    batchTotal.value = Number(d.total) || batchTotal.value
    batchHasNewer.value = windowStartOffset.value > 0
  } catch (e) {
    toast.error(e.message || '加载临近内容失败')
  } finally {
    timelineNewerLoading.value = false
  }
}

// 恢复默认最新时间轴并平滑回到顶部
async function restoreTimelineTop() {
  calOpen.value = false
  layoutMode.value = 'date'
  if (activeDate.value || windowStartOffset.value > 0 || batches.value.length > PAGE_SIZE) {
    await loadTimeline(true)
  }
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

async function loadAll() {
  await Promise.all([loadAlbums(), loadTimeline(true), loadCalendar()])
}

onMounted(() => {
  loadAll()
  document.addEventListener('click', onDocClick)
})
onBeforeUnmount(() => {
  clearTimeout(albumSearchTimer)
  clearTimeout(hlTimer)
  document.removeEventListener('click', onDocClick)
})

// ---------- 时间格式 ----------
function fmtDateParts(s) {
  if (!s) return { date: '', iso: '', ym: '', day: '', hm: '' }
  const d = new Date(s)
  if (Number.isNaN(d.getTime())) return { date: '', iso: '', ym: '', day: '', hm: '' }
  const p = (n) => String(n).padStart(2, '0')
  return {
    date: `${d.getFullYear()}.${p(d.getMonth() + 1)}.${p(d.getDate())}`,
    iso: `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`,
    ym: `${d.getFullYear()}.${p(d.getMonth() + 1)}`,
    day: p(d.getDate()),
    hm: `${p(d.getHours())}:${p(d.getMinutes())}`
  }
}

// ---------- 点赞 ----------
const likingBatch = ref({})
async function toggleBatchLike(batch) {
  if (!batch || likingBatch.value[batch.id]) return
  likingBatch.value[batch.id] = true
  try {
    const r = await api.likeAlbumBatch(batch.id)
    batch.liked = !!r.liked
    batch.likes = r.likes
  } catch (e) {
    toast.error(e.message || '点赞失败')
  } finally {
    likingBatch.value[batch.id] = false
  }
}

const likingPhoto = ref({})
async function togglePhotoLike(photo) {
  if (!photo || likingPhoto.value[photo.id]) return
  likingPhoto.value[photo.id] = true
  try {
    const r = await api.likeAlbumPhoto(photo.id)
    photo.liked = !!r.liked
    photo.likes = r.likes
  } catch (e) {
    toast.error(e.message || '点赞失败')
  } finally {
    likingPhoto.value[photo.id] = false
  }
}

const likingAlbum = ref({})
async function toggleAlbumLike(album) {
  if (!album || likingAlbum.value[album.id]) return
  likingAlbum.value[album.id] = true
  try {
    const r = await api.likeAlbum(album.id)
    album.liked = !!r.liked
    album.likes = r.likes
  } catch (e) {
    toast.error(e.message || '点赞失败')
  } finally {
    likingAlbum.value[album.id] = false
  }
}

// ---------- 照片组描述展开/收起 + 溢出检测 ----------
const expandedDesc = ref({})
function toggleDesc(batchId) {
  expandedDesc.value = { ...expandedDesc.value, [batchId]: !expandedDesc.value[batchId] }
}
const vClamp = {
  mounted(el) {
    const check = () => {
      if (el.classList.contains('is-expanded')) return
      el.classList.toggle('is-overflowing', el.scrollHeight > el.clientHeight + 1)
    }
    el._ro = new ResizeObserver(check)
    el._ro.observe(el)
    requestAnimationFrame(check)
  },
  updated(el) {
    if (!el.classList.contains('is-expanded')) {
      el.classList.toggle('is-overflowing', el.scrollHeight > el.clientHeight + 1)
    }
  },
  unmounted(el) {
    el._ro?.disconnect()
  }
}

// ---------- 照片组浏览量记录（同会话去重，后端再按访客 Cookie 去重） ----------
const viewedBatches = new Set()
function recordBatchView(batch) {
  if (!batch || !batch.id || viewedBatches.has(batch.id)) return
  viewedBatches.add(batch.id)
  api.viewAlbumBatch(batch.id)
    .then((r) => {
      if (r && typeof r.views === 'number') batch.views = r.views
    })
    .catch(() => {})
}

// ---------- 照片组评论展开/收起 ----------
const openComments = ref({})
function toggleComments(batchId) {
  openComments.value = { ...openComments.value, [batchId]: !openComments.value[batchId] }
}

// ---------- 灯箱 ----------
const lbIndex = ref(-1)
function openLightboxByPhoto(photo, batch) {
  if (batch) recordBatchView(batch)
  const idx = globalPhotoIndex(photo.id)
  if (idx >= 0) lbIndex.value = idx
}

// ---------- 站长：新建 / 编辑 / 删除相册 ----------
const formOpen = ref(false)
const editingId = ref(0)
const form = ref({ title: '', description: '' })
const savingForm = ref(false)

function openCreate() {
  editingId.value = 0
  form.value = { title: '', description: '' }
  formOpen.value = true
}
function openEdit(a) {
  editingId.value = a.id
  form.value = { title: a.title || '', description: a.description || '' }
  formOpen.value = true
}
async function submitForm() {
  if (!form.value.title.trim()) return toast.error('请填写相册名称')
  savingForm.value = true
  try {
    if (editingId.value) {
      await api.adminUpdateAlbum(editingId.value, form.value)
      toast.success('相册已更新')
    } else {
      await api.adminCreateAlbum(form.value)
      toast.success('相册已创建')
    }
    formOpen.value = false
    await loadAll()
  } catch (e) {
    toast.error(e.message || '保存失败')
  } finally {
    savingForm.value = false
  }
}

async function deleteAlbum(a) {
  if (!confirm(`确定删除相册「${a.title}」及其全部照片吗？此操作无法撤销。`)) return
  try {
    await api.adminDeleteAlbum(a.id)
    toast.success('相册已删除')
    await loadAll()
  } catch (e) {
    toast.error(e.message || '删除失败')
  }
}

// ---------- 站长：上传照片（可指定目标相册） ----------
const uploadPickerOpen = ref(false)
const selectedUploadAlbumId = ref(0)
const uploadTarget = ref(null)

function openUploadFor(a) {
  uploadTarget.value = a
}
function openQuickUpload() {
  if (!albums.value.length) {
    toast.info('请先创建一个相册')
    openCreate()
    return
  }
  if (albums.value.length === 1) {
    uploadTarget.value = albums.value[0]
    return
  }
  selectedUploadAlbumId.value = albums.value[0].id
  uploadPickerOpen.value = true
}
function confirmPickUploadAlbum() {
  const hit = albums.value.find((a) => a.id === selectedUploadAlbumId.value)
  if (!hit) return
  uploadPickerOpen.value = false
  uploadTarget.value = hit
}

function goAlbum(id) {
  router.push(`/albums/${id}`)
}
</script>

<template>
  <section class="section albums-page">
    <div class="albums-wrap">
      <!-- 顶部栏：标题 + 布局切换（日期式 / 相册式） + 站长操作 -->
      <header class="albums-head">
        <div class="head-left">
          <h2 class="section-title"><span class="title-bar"></span> 相册 <span class="page-sub">Albums</span></h2>
          <p class="page-desc">
            {{ layoutMode === 'date' ? '按日期主轴记录来自不同相册的每一组瞬间，可点赞与评论互动。' : '按相册浏览完整主题，点进相册按日期查看全部照片。' }}
          </p>
        </div>

        <div class="head-right">
          <!-- 恢复顶部按钮（跳转到历史节点或展开较多内容后显示） -->
          <button
            v-if="layoutMode === 'date' && canRestore"
            type="button"
            class="restore-btn"
            title="恢复默认时间轴并回到顶部"
            @click="restoreTimelineTop"
          >
            <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 12a9 9 0 1 0 3-6.7L3 8" /><path d="M3 3v5h5" /></svg>
            恢复
          </button>

          <!-- 相册专属搜索：圆形按钮，点击向左展开椭圆搜索框，检索照片描述 -->
          <div ref="albumSearchWrap" class="album-search-wrap">
            <div class="album-search-pill" :class="{ open: albumSearchOpen }">
              <input
                ref="albumSearchInput"
                v-model="albumSearchKw"
                class="album-search-input"
                type="text"
                placeholder="搜索照片描述…"
                aria-label="搜索相册照片描述"
                @focus="albumSearchKw.trim() && (albumSearchPanelOpen = true)"
                @input="onAlbumSearchInput"
                @keydown.enter.prevent="submitAlbumSearch"
                @keydown.esc.prevent="onAlbumSearchEsc"
              />
              <button
                v-if="albumSearchOpen && albumSearchKw"
                type="button"
                class="album-search-clear"
                aria-label="清空"
                @click="clearAlbumSearch"
              >×</button>
              <button
                type="button"
                class="album-search-btn"
                :class="{ active: albumSearchOpen }"
                title="搜索相册描述"
                aria-label="搜索相册"
                @click.stop="toggleAlbumSearch"
              >
                <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="11" cy="11" r="7" /><path d="m20 20-3.5-3.5" /></svg>
              </button>
            </div>

            <!-- 即时搜索结果面板（点击直接在当前相册时间轴跳转至对应锚点） -->
            <transition name="pop">
              <div v-if="albumSearchOpen && albumSearchPanelOpen" class="album-search-pop" @click.stop>
                <div v-if="albumSearchLoading" class="as-state">搜索中…</div>
                <div v-else-if="albumSearchSearched && !albumSearchItems.length" class="as-state">
                  没有找到与「{{ albumSearchKw.trim() }}」相关的照片描述
                </div>
                <template v-else-if="albumSearchItems.length">
                  <div class="as-head">匹配到 {{ albumSearchTotal }} 组照片 · 点击跳转</div>
                  <div class="as-list">
                    <button
                      v-for="item in albumSearchItems"
                      :key="item.batchId"
                      type="button"
                      class="as-item"
                      @click="jumpToSearchBatch(item)"
                    >
                      <span class="as-thumb">
                        <img v-if="item.cover" :src="item.cover" :alt="item.albumTitle" loading="lazy" />
                        <span v-if="item.photoCount > 1" class="as-cnt">{{ item.photoCount }}P</span>
                      </span>
                      <span class="as-body">
                        <span class="as-desc">{{ item.description }}</span>
                        <span class="as-meta">{{ item.albumTitle }} · {{ fmtDateParts(item.takenAt).date }}</span>
                      </span>
                    </button>
                  </div>
                </template>
              </div>
            </transition>
          </div>

          <!-- 日历索引圆形按钮（位于布局切换开关左侧） -->
          <div ref="calWrap" class="cal-wrap">
            <button
              type="button"
              class="cal-trigger"
              :class="{ active: calOpen || !!activeDate }"
              title="按日期索引跳转"
              aria-label="日历索引"
              :aria-expanded="calOpen"
              @click.stop="toggleCalendar"
            >
              <span class="cal-trigger-ico" aria-hidden="true"></span>
            </button>

            <transition name="pop">
              <div v-if="calOpen" class="cal-popover" @click.stop>
                <div class="cal-head">
                  <button type="button" class="cal-nav" aria-label="上个月" @click="shiftCalMonth(-1)">‹</button>
                  <span class="cal-ym">{{ calYear }} 年 {{ String(calMonth).padStart(2, '0') }} 月</span>
                  <button type="button" class="cal-nav" aria-label="下个月" @click="shiftCalMonth(1)">›</button>
                </div>

                <div class="cal-weekdays">
                  <span>日</span><span>一</span><span>二</span><span>三</span><span>四</span><span>五</span><span>六</span>
                </div>

                <div class="cal-grid">
                  <template v-for="cell in calCells" :key="cell.key">
                    <span v-if="cell.empty" class="cal-cell is-empty"></span>
                    <button
                      v-else
                      type="button"
                      class="cal-cell"
                      :class="[
                        cell.level ? `has-photos lv${cell.level}` : '',
                        { 'is-today': cell.isToday, 'is-active': cell.isActive }
                      ]"
                      :disabled="!cell.photos"
                      :title="cell.photos ? `${cell.date} · ${cell.photos} 张照片（${cell.batches} 组）` : cell.date"
                      @click="jumpToDate(cell.date)"
                    >
                      {{ cell.day }}
                    </button>
                  </template>
                </div>

                <div v-if="activeDate" class="cal-foot">
                  <button type="button" class="cal-reset" @click="restoreTimelineTop">
                    恢复顶部
                  </button>
                </div>
              </div>
            </transition>
          </div>

          <div
            class="layout-switch"
            :class="{ 'is-albums': layoutMode === 'albums' }"
            role="tablist"
            aria-label="相册布局切换"
          >
            <span class="layout-thumb" aria-hidden="true"></span>
            <button
              type="button"
              role="tab"
              title="日期式布局"
              aria-label="日期式布局"
              :aria-selected="layoutMode === 'date'"
              :class="{ on: layoutMode === 'date' }"
              @click="layoutMode = 'date'"
            >
              <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><line x1="12" y1="3" x2="12" y2="21" /><circle cx="12" cy="7" r="2" /><circle cx="12" cy="17" r="2" /><line x1="4" y1="7" x2="8" y2="7" /><line x1="16" y1="17" x2="20" y2="17" /></svg>
            </button>
            <button
              type="button"
              role="tab"
              title="相册式布局"
              aria-label="相册式布局"
              :aria-selected="layoutMode === 'albums'"
              :class="{ on: layoutMode === 'albums' }"
              @click="layoutMode = 'albums'"
            >
              <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="8" height="7" rx="1.5" /><rect x="13" y="4" width="8" height="7" rx="1.5" /><rect x="3" y="13" width="8" height="7" rx="1.5" /><rect x="13" y="13" width="8" height="7" rx="1.5" /></svg>
            </button>
          </div>

          <div v-if="isAdmin" class="admin-btns">
            <button class="btn-sm ghost" type="button" @click="openQuickUpload">＋ 上传照片</button>
            <button class="btn-sm" type="button" @click="openCreate">＋ 新建相册</button>
          </div>
        </div>
      </header>

      <!-- ================= 模式 A：日期主轴式布局（按组左右交叉，极简无卡片） ================= -->
      <div v-if="layoutMode === 'date'" class="date-view">
        <div v-if="timelineLoading" class="albums-state">加载中…</div>
        <div v-else-if="timelineError" class="albums-state is-error">{{ timelineError }}</div>
        <div v-else-if="!batches.length" class="albums-empty">
          <p>时间轴上还没有照片记录～</p>
          <div v-if="isAdmin" class="empty-acts">
            <button class="btn-sm" type="button" @click="openQuickUpload">上传第一组照片</button>
          </div>
        </div>

        <template v-else>
          <!-- 已定位日期提示条 + 恢复顶部按钮 -->
          <div v-if="activeDate" class="axis-anchor-bar">
            <span class="anchor-label">当前定位：<b>{{ activeDate }}</b></span>
            <button type="button" class="anchor-restore" @click="restoreTimelineTop">
              <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 19V5" /><path d="m5 12 7-7 7 7" /></svg>
              恢复至顶部
            </button>
          </div>

          <!-- 顶部临近内容展开按钮（向上加载更新的时间段） -->
          <div v-if="batchHasNewer" class="axis-more-wrap is-top">
            <button
              class="axis-more-btn"
              type="button"
              :disabled="timelineNewerLoading"
              @click="loadAdjacentNewer"
            >
              <svg v-if="!timelineNewerLoading" viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="m18 15-6-6-6 6" /></svg>
              <span>{{ timelineNewerLoading ? '加载中…' : `显示更新的临近内容（上方还有 ${newerCount} 组）` }}</span>
            </button>
            <div class="axis-ellipsis" aria-hidden="true">
              <span></span><span></span><span></span>
            </div>
          </div>

          <div class="axis-wrap" :class="{ 'has-more': batchHasMore }">
            <article
              v-for="(g, idx) in batches"
              :id="'batch-' + g.id"
              :key="g.id"
              class="axis-row"
              :class="[
                (windowStartOffset + idx) % 2 === 0 ? 'is-left' : 'is-right',
                {
                  'is-anchored': activeDate && fmtDateParts(g.takenAt).iso === activeDate,
                  'is-target': highlightedBatchId === g.id
                }
              ]"
            >
              <!-- 照片侧：拼图（超过 4 张以 +N 省略） + 相册来源与浏览量 -->
              <div class="axis-content">
                <div
                  class="axis-collage"
                  :class="'c-' + Math.min((g.photos || []).length, MAX_GROUP_SHOW)"
                >
                  <div
                    v-for="(p, pi) in (g.photos || []).slice(0, MAX_GROUP_SHOW)"
                    :key="p.id"
                    class="axis-tile"
                    :title="p.name || ''"
                    @click="openLightboxByPhoto(p, g)"
                  >
                    <img :src="p.url" :alt="p.name || g.description || g.albumTitle" loading="lazy" />
                    <span v-if="p.name && !(pi === MAX_GROUP_SHOW - 1 && g.photos.length > MAX_GROUP_SHOW)" class="axis-photo-name">
                      {{ p.name }}
                    </span>
                    <div
                      v-if="pi === MAX_GROUP_SHOW - 1 && g.photos.length > MAX_GROUP_SHOW"
                      class="axis-more-overlay"
                    >
                      +{{ g.photos.length - MAX_GROUP_SHOW }}
                    </div>
                  </div>
                </div>

                <div class="axis-meta">
                  <router-link :to="`/albums/${g.albumId}`" class="axis-source">
                    来自 · {{ g.albumTitle }}<span v-if="g.photos.length > 1" class="axis-batch-cnt">（{{ g.photos.length }} 张）</span>
                  </router-link>

                  <span class="axis-views" title="浏览量">
                    <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7-10-7-10-7Z" /><circle cx="12" cy="12" r="3" /></svg>
                    {{ g.views || 0 }}
                  </span>
                </div>
              </div>

              <!-- 中央时间轴节点 -->
              <div class="axis-node" aria-hidden="true">
                <span class="axis-dot"></span>
              </div>

              <!-- 对侧：放大宋体锐利日期 + 偏小时间 + 照片文字描述（可展开） + 略微放大的点赞评论 -->
              <div class="axis-date">
                <div class="axis-time-head">
                  <span class="axis-date-main">{{ fmtDateParts(g.takenAt).date }}</span>
                  <span class="axis-date-hm">{{ fmtDateParts(g.takenAt).hm }}</span>
                </div>

                <div v-if="g.description" class="axis-desc-wrap">
                  <p
                    v-clamp
                    class="axis-cap"
                    :class="{ 'is-expanded': !!expandedDesc[g.id] }"
                  >{{ g.description }}</p>
                  <button
                    type="button"
                    class="axis-expand-btn"
                    :class="{ 'is-expanded': !!expandedDesc[g.id] }"
                    @click="toggleDesc(g.id)"
                  >
                    {{ expandedDesc[g.id] ? '收起' : '展开全文' }}
                  </button>
                </div>

                <div class="axis-acts">
                  <button
                    class="axis-act"
                    :class="{ on: g.liked }"
                    type="button"
                    :title="g.liked ? '取消点赞' : '点赞'"
                    @click="toggleBatchLike(g)"
                  >
                    <svg viewBox="0 0 24 24" width="16" height="16" :fill="g.liked ? 'currentColor' : 'none'" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1-1.1a5.5 5.5 0 0 0-7.8 7.8l1 1.1L12 21.3l7.8-7.8 1-1.1a5.5 5.5 0 0 0 0-7.8z" /></svg>
                    <span>{{ g.likes || 0 }}</span>
                  </button>
                  <button
                    class="axis-act"
                    :class="{ active: openComments[g.id] }"
                    type="button"
                    title="评论"
                    @click="toggleComments(g.id)"
                  >
                    <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z" /></svg>
                    <span>{{ g.comments || 0 }}</span>
                  </button>
                </div>

                <!-- 展开的这组照片评论区（极简紧凑形态） -->
                <div v-if="openComments[g.id]" class="batch-comments">
                  <CommentSection :batch-id="g.id" compact />
                </div>
              </div>
            </article>
          </div>

          <!-- 日期轴过长时的简约省略与下拉展开按钮（向下加载更早的临近内容） -->
          <div v-if="batchHasMore" class="axis-more-wrap">
            <div class="axis-ellipsis" aria-hidden="true">
              <span></span><span></span><span></span>
            </div>
            <button
              class="axis-more-btn"
              type="button"
              :disabled="timelineMoreLoading"
              @click="loadTimeline(false)"
            >
              <span>{{ timelineMoreLoading ? '加载中…' : (activeDate ? `显示更早的临近内容（下方还有 ${remainingCount} 组）` : `展开更多内容（还有 ${remainingCount} 组）`) }}</span>
              <svg v-if="!timelineMoreLoading" viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6" /></svg>
            </button>
          </div>
          <div v-else class="axis-end">
            <span class="axis-end-dot"></span>
            <span>{{ windowStartOffset > 0 ? '已到底部，可点击上方按钮查看更新内容或恢复顶部' : `已展示全部 ${batchTotal} 组记录` }}</span>
          </div>
        </template>
      </div>

      <!-- ================= 模式 B：相册式布局（极简展示所有相册） ================= -->
      <div v-else class="albums-view">
        <div v-if="albumsLoading" class="albums-state">加载中…</div>
        <div v-else-if="albumsError" class="albums-state is-error">{{ albumsError }}</div>
        <div v-else-if="!albums.length" class="albums-empty">
          <p>还没有创建任何相册～</p>
          <button v-if="isAdmin" class="btn-sm" type="button" @click="openCreate">创建第一个相册</button>
        </div>

        <div v-else class="album-grid">
          <article
            v-for="a in albums"
            :key="a.id"
            class="album-tile"
            @click="goAlbum(a.id)"
          >
            <div class="album-cover">
              <img v-if="a.cover" :src="a.cover" :alt="a.title" loading="lazy" />
              <div v-else class="album-cover-empty">
                <svg viewBox="0 0 24 24" width="26" height="26" fill="none" stroke="currentColor" stroke-width="1.6"><rect x="3" y="4" width="18" height="16" rx="3" /><circle cx="8.5" cy="9.5" r="1.5" /><path d="M21 16l-5-5-6 6" /></svg>
                <span>暂无照片</span>
              </div>
              <span class="album-count">{{ a.photoCount }}P</span>
            </div>

            <div class="album-info">
              <div class="album-title-row">
                <h4>{{ a.title }}</h4>
                <span class="album-date">{{ fmtDateParts(a.updatedAt || a.createdAt).ym }}</span>
              </div>
              <p v-if="a.description" class="album-desc">{{ a.description }}</p>

              <div class="album-foot" @click.stop>
                <button class="meta-act" :class="{ on: a.liked }" type="button" @click="toggleAlbumLike(a)">
                  <svg viewBox="0 0 24 24" width="13" height="13" :fill="a.liked ? 'currentColor' : 'none'" stroke="currentColor" stroke-width="2"><path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1-1.1a5.5 5.5 0 0 0-7.8 7.8l1 1.1L12 21.3l7.8-7.8 1-1.1a5.5 5.5 0 0 0 0-7.8z" /></svg>
                  {{ a.likes || 0 }}
                </button>
                <span class="meta-act static">
                  <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z" /></svg>
                  {{ a.comments || 0 }}
                </span>

                <span class="meta-spacer"></span>

                <template v-if="isAdmin">
                  <button class="mini-link" type="button" @click="openUploadFor(a)">上传</button>
                  <button class="mini-link" type="button" @click="openEdit(a)">编辑</button>
                  <button class="mini-link danger" type="button" @click="deleteAlbum(a)">删除</button>
                </template>
              </div>
            </div>
          </article>
        </div>
      </div>
    </div>

    <!-- 新建 / 编辑相册弹窗（仅站长） -->
    <transition name="fade">
      <div v-if="formOpen" class="modal-mask" @click.self="formOpen = false">
        <div class="modal-card">
          <button class="modal-close" type="button" @click="formOpen = false">✕</button>
          <h3>{{ editingId ? '编辑相册' : '新建相册' }}</h3>

          <label class="m-field">
            <span>相册名称</span>
            <input v-model="form.title" type="text" maxlength="80" placeholder="例如：冬日晴空与街道" />
          </label>
          <label class="m-field">
            <span>相册简介（可选）</span>
            <textarea v-model="form.description" rows="3" maxlength="600" placeholder="记录这个相册的主题或心情…" />
          </label>

          <div class="modal-foot">
            <button class="btn-sm ghost" type="button" @click="formOpen = false">取消</button>
            <button class="btn-sm" type="button" :disabled="savingForm" @click="submitForm">
              {{ savingForm ? '保存中…' : '保存' }}
            </button>
          </div>
        </div>
      </div>
    </transition>

    <!-- 选择上传目标相册弹窗（有多个相册时） -->
    <transition name="fade">
      <div v-if="uploadPickerOpen" class="modal-mask" @click.self="uploadPickerOpen = false">
        <div class="modal-card">
          <button class="modal-close" type="button" @click="uploadPickerOpen = false">✕</button>
          <h3>选择要上传到的相册</h3>
          <div class="pick-list">
            <label
              v-for="a in albums"
              :key="a.id"
              class="pick-opt"
              :class="{ on: selectedUploadAlbumId === a.id }"
            >
              <input v-model="selectedUploadAlbumId" type="radio" :value="a.id" />
              <span class="pick-name">{{ a.title }}</span>
              <span class="pick-cnt">{{ a.photoCount }}P</span>
            </label>
          </div>
          <div class="modal-foot">
            <button class="btn-sm ghost" type="button" @click="uploadPickerOpen = false">取消</button>
            <button class="btn-sm" type="button" @click="confirmPickUploadAlbum">下一步</button>
          </div>
        </div>
      </div>
    </transition>

    <!-- 上传照片弹窗（仅站长） -->
    <AlbumPhotoModal
      :open="!!uploadTarget"
      :album-id="uploadTarget?.id || 0"
      :album-title="uploadTarget?.title || ''"
      @close="uploadTarget = null"
      @uploaded="loadAll"
    />

    <!-- 大图灯箱 -->
    <AlbumLightbox
      :photos="allTimelinePhotos"
      :index="lbIndex"
      @close="lbIndex = -1"
      @change="lbIndex = $event"
      @like="togglePhotoLike"
    />
  </section>
</template>

<style scoped>
.albums-page { min-height: 78vh; }
.albums-wrap { max-width: 1080px; margin: 0 auto; }

/* ---------- 顶栏 ---------- */
.albums-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
  padding-bottom: 22px;
  margin-bottom: 34px;
  border-bottom: 1px solid var(--border);
}
.albums-head .section-title { margin-bottom: 6px; }
.page-sub {
  font-size: 0.55em;
  letter-spacing: 1.2px;
  color: var(--accent-ink);
  margin-left: 6px;
}
.page-desc { color: var(--text-dim); font-size: 13.5px; }

.head-right {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.admin-btns { display: flex; align-items: center; gap: 8px; }

/* 恢复按钮 */
.restore-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 36px;
  padding: 0 12px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--card);
  color: var(--text-dim);
  font: inherit;
  font-size: 12.5px;
  font-weight: 600;
  cursor: pointer;
  transition: border-color 0.16s ease, color 0.16s ease, background 0.16s ease;
}
.restore-btn:hover {
  border-color: var(--accent);
  color: var(--accent-ink);
  background: var(--accent-soft);
}

/* 相册专属搜索（圆形按钮向左展开为椭圆输入框） */
.album-search-wrap {
  position: relative;
  display: inline-flex;
  align-items: center;
}
.album-search-pill {
  display: inline-flex;
  align-items: center;
  justify-content: flex-end;
  height: 36px;
  width: 36px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: color-mix(in srgb, var(--text) 5%, var(--card));
  overflow: hidden;
  transition: width 0.24s cubic-bezier(0.22, 1, 0.36, 1), border-color 0.16s ease, background 0.16s ease;
}
.album-search-pill.open {
  width: 248px;
  border-color: var(--accent);
  background: var(--card);
}
.album-search-input {
  flex: 1;
  min-width: 0;
  width: 0;
  opacity: 0;
  border: none;
  background: transparent;
  color: var(--text);
  font: inherit;
  font-size: 13px;
  padding: 0;
  outline: none;
  pointer-events: none;
  transition: opacity 0.18s ease, padding 0.18s ease;
}
.album-search-pill.open .album-search-input {
  width: auto;
  opacity: 1;
  padding: 0 6px 0 14px;
  pointer-events: auto;
}
.album-search-input::placeholder { color: var(--text-dim); }
.album-search-clear {
  width: 20px;
  height: 20px;
  border: none;
  border-radius: 50%;
  background: transparent;
  color: var(--text-dim);
  font-size: 15px;
  line-height: 1;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  flex-shrink: 0;
  padding: 0;
}
.album-search-clear:hover { color: var(--text); background: var(--bg-alt); }
.album-search-btn {
  width: 34px;
  height: 34px;
  border-radius: 50%;
  border: none;
  background: transparent;
  color: var(--text-dim);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  flex-shrink: 0;
  padding: 0;
  transition: color 0.16s ease, background 0.16s ease;
}
.album-search-btn:hover { color: var(--accent-ink); }
.album-search-btn.active { color: var(--accent-ink); }

.album-search-pop {
  position: absolute;
  top: calc(100% + 10px);
  right: 0;
  width: 336px;
  background: var(--card);
  border: 1px solid var(--border);
  border-radius: 14px;
  padding: 8px;
  box-shadow: var(--shadow);
  z-index: 130;
}
.as-state {
  padding: 20px 12px;
  text-align: center;
  font-size: 13px;
  color: var(--text-dim);
}
.as-head {
  padding: 4px 8px 8px;
  font-size: 11.5px;
  color: var(--text-dim);
  border-bottom: 1px solid var(--border);
  margin-bottom: 4px;
}
.as-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
  max-height: 320px;
  overflow-y: auto;
}
.as-item {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  padding: 7px 8px;
  border: none;
  border-radius: 10px;
  background: transparent;
  text-align: left;
  cursor: pointer;
  font: inherit;
  color: inherit;
  transition: background 0.14s ease;
}
.as-item:hover { background: var(--bg-alt); }
.as-thumb {
  position: relative;
  width: 52px;
  height: 40px;
  border-radius: 7px;
  overflow: hidden;
  background: var(--bg-alt);
  flex-shrink: 0;
}
.as-thumb img { width: 100%; height: 100%; object-fit: cover; display: block; }
.as-cnt {
  position: absolute;
  right: 3px;
  bottom: 2px;
  padding: 0 4px;
  border-radius: 999px;
  background: rgba(12, 18, 28, 0.65);
  color: #fff;
  font-family: var(--font-mono);
  font-size: 9.5px;
  line-height: 1.4;
}
.as-body {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 3px;
}
.as-desc {
  font-size: 13px;
  color: var(--text);
  line-height: 1.4;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.as-meta {
  font-size: 11px;
  color: var(--text-dim);
  font-family: var(--font-mono);
}
.as-all-btn {
  display: block;
  width: 100%;
  margin-top: 6px;
  padding: 8px 10px;
  border: none;
  border-top: 1px solid var(--border);
  background: transparent;
  color: var(--accent-ink);
  font: inherit;
  font-size: 12.5px;
  font-weight: 600;
  text-align: center;
  cursor: pointer;
  border-radius: 0 0 8px 8px;
}
.as-all-btn:hover { background: var(--accent-soft); }

/* 日历索引按钮与下拉卡片 */
.cal-wrap {
  position: relative;
  display: inline-flex;
  align-items: center;
}
.cal-trigger {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  border: 1px solid var(--border);
  background: color-mix(in srgb, var(--text) 5%, var(--card));
  color: var(--text-dim);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  padding: 0;
  transition: border-color 0.16s ease, color 0.16s ease, background 0.16s ease;
}
.cal-trigger:hover {
  border-color: var(--accent);
  color: var(--accent-ink);
  background: var(--accent-soft);
}
.cal-trigger.active {
  border-color: var(--accent);
  background: var(--accent);
  color: #fff;
}
.cal-trigger-ico {
  width: 17px;
  height: 17px;
  display: block;
  background-color: currentColor;
  -webkit-mask: url('../others/calendar.svg') center / contain no-repeat;
  mask: url('../others/calendar.svg') center / contain no-repeat;
}

.cal-popover {
  position: absolute;
  top: calc(100% + 10px);
  right: 0;
  width: 286px;
  background: var(--card);
  border: 1px solid var(--border);
  border-radius: 14px;
  padding: 14px;
  box-shadow: var(--shadow);
  z-index: 120;
}
.cal-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}
.cal-ym {
  font-size: 13.5px;
  font-weight: 700;
  color: var(--text);
  font-family: var(--font-mono);
}
.cal-nav {
  width: 28px;
  height: 28px;
  border-radius: 50%;
  border: 1px solid transparent;
  background: transparent;
  color: var(--text-dim);
  font-size: 16px;
  line-height: 1;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: background 0.15s ease, color 0.15s ease;
}
.cal-nav:hover {
  background: var(--bg-alt);
  color: var(--accent-ink);
}
.cal-weekdays {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  text-align: center;
  font-size: 11px;
  color: var(--text-dim);
  margin-bottom: 6px;
}
.cal-grid {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  gap: 4px;
}
.cal-cell {
  width: 32px;
  height: 32px;
  margin: 0 auto;
  border-radius: 50%;
  border: 1.5px solid transparent;
  background: transparent;
  color: var(--text-dim);
  font-family: var(--font-mono);
  font-size: 12px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: default;
  padding: 0;
  transition: transform 0.14s ease, border-color 0.14s ease, background 0.14s ease;
}
.cal-cell.is-empty { pointer-events: none; }
.cal-cell.is-today:not(.has-photos) {
  border-color: color-mix(in srgb, var(--accent) 45%, transparent);
  color: var(--accent-ink);
}
.cal-cell.has-photos {
  cursor: pointer;
  font-weight: 700;
}
.cal-cell.has-photos:hover {
  transform: scale(1.08);
  border-color: var(--accent);
}
.cal-cell.lv1 {
  background: color-mix(in srgb, var(--accent) 24%, transparent);
  color: var(--accent-ink);
}
.cal-cell.lv2 {
  background: color-mix(in srgb, var(--accent) 48%, transparent);
  color: var(--text);
}
.cal-cell.lv3 {
  background: color-mix(in srgb, var(--accent) 74%, transparent);
  color: #fff;
}
.cal-cell.lv4 {
  background: var(--accent);
  color: #fff;
}
.cal-cell.is-active {
  border-color: var(--text);
}

.cal-foot {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  margin-top: 10px;
  padding-top: 10px;
  border-top: 1px solid var(--border);
  font-size: 11px;
  color: var(--text-dim);
}
.cal-reset {
  border: none;
  background: transparent;
  color: var(--accent-ink);
  font-size: 11.5px;
  font-weight: 600;
  cursor: pointer;
  padding: 2px 6px;
  border-radius: 6px;
}
.cal-reset:hover { background: var(--accent-soft); }

/* 锚点定位条 & 高亮节点 */
.axis-anchor-bar {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
  margin-bottom: 18px;
  padding: 8px 14px;
  border-radius: 999px;
  border: 1px solid color-mix(in srgb, var(--accent) 32%, var(--border));
  background: var(--accent-soft);
  width: fit-content;
  margin-left: auto;
  margin-right: auto;
  font-size: 12.5px;
  color: var(--text-dim);
}
.anchor-label b {
  font-family: var(--font-mono);
  color: var(--accent-ink);
}
.anchor-restore {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border: none;
  background: var(--card);
  color: var(--accent-ink);
  font: inherit;
  font-size: 12px;
  font-weight: 600;
  padding: 4px 10px;
  border-radius: 999px;
  cursor: pointer;
  border: 1px solid var(--border);
  transition: border-color 0.16s ease, background 0.16s ease;
}
.anchor-restore:hover {
  border-color: var(--accent);
}
.axis-more-wrap.is-top {
  margin-top: 0;
  margin-bottom: 18px;
}
.axis-row.is-anchored .axis-dot {
  background: var(--accent);
  transform: scale(1.2);
}
.axis-row.is-anchored .axis-date-main {
  color: var(--accent-ink);
}

.layout-switch {
  position: relative;
  display: inline-grid;
  grid-template-columns: 32px 32px;
  align-items: center;
  padding: 3px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: color-mix(in srgb, var(--text) 5%, var(--card));
}
.layout-thumb {
  position: absolute;
  top: 3px;
  left: 3px;
  width: 32px;
  height: 28px;
  border-radius: 999px;
  background: var(--accent);
  transition: transform 0.22s cubic-bezier(0.22, 1, 0.36, 1);
  pointer-events: none;
}
.layout-switch.is-albums .layout-thumb {
  transform: translateX(32px);
}
.layout-switch button {
  position: relative;
  z-index: 1;
  width: 32px;
  height: 28px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: none;
  background: transparent;
  color: var(--text-dim);
  padding: 0;
  border-radius: 999px;
  cursor: pointer;
  transition: color 0.18s ease;
}
.layout-switch button:hover:not(.on) { color: var(--accent-ink); }
.layout-switch button.on { color: #fff; }

.albums-state,
.albums-empty {
  text-align: center;
  color: var(--text-dim);
  padding: 72px 16px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 14px;
  font-size: 14px;
}
.albums-state.is-error { color: #e5484d; }

/* ============================================================
   模式 A：中央日期主轴（左右交叉，极简无卡片）
   ============================================================ */
.axis-wrap {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 44px;
  padding: 6px 0 16px;
}
.axis-wrap::before {
  content: "";
  position: absolute;
  left: 50%;
  top: 14px;
  bottom: 0;
  width: 1.5px;
  transform: translateX(-50%);
  background: linear-gradient(
    180deg,
    color-mix(in srgb, var(--accent) 45%, var(--border)) 0%,
    var(--border) 88%,
    transparent 100%
  );
  pointer-events: none;
}

.axis-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 48px minmax(0, 1fr);
  align-items: start;
  scroll-margin-top: 90px;
  border-radius: 14px;
  transition: background 0.35s ease;
}
.axis-row.is-target {
  background: color-mix(in srgb, var(--accent) 8%, transparent);
}

.axis-row.is-left .axis-content {
  grid-column: 1;
  grid-row: 1;
  align-items: flex-end;
  text-align: right;
}
.axis-row.is-left .axis-node { grid-column: 2; grid-row: 1; }
.axis-row.is-left .axis-date {
  grid-column: 3;
  grid-row: 1;
  align-items: flex-start;
  text-align: left;
  padding-left: 4px;
}

.axis-row.is-right .axis-date {
  grid-column: 1;
  grid-row: 1;
  align-items: flex-end;
  text-align: right;
  padding-right: 4px;
}
.axis-row.is-right .axis-node { grid-column: 2; grid-row: 1; }
.axis-row.is-right .axis-content {
  grid-column: 3;
  grid-row: 1;
  align-items: flex-start;
  text-align: left;
}

.axis-node {
  display: flex;
  justify-content: center;
  padding-top: 8px;
}
.axis-dot {
  position: relative;
  z-index: 1;
  width: 9px;
  height: 9px;
  border-radius: 50%;
  background: var(--bg);
  border: 2px solid var(--accent);
  transition: transform 0.2s ease, background 0.2s ease;
}
.axis-row:hover .axis-dot {
  background: var(--accent);
  transform: scale(1.25);
}

.axis-date {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding-top: 0;
  min-width: 0;
}
.axis-time-head {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.axis-row.is-right .axis-time-head {
  align-items: flex-end;
}
.axis-date-main {
  font-family: "Songti SC", "STSong", "SimSun", "Noto Serif SC", Georgia, "Times New Roman", serif;
  font-size: 48px;
  font-weight: 600;
  line-height: 1.04;
  color: var(--text);
  letter-spacing: 0.04em;
  font-variant-numeric: lining-nums tabular-nums;
}
.axis-date-hm {
  font-family: var(--font-mono);
  font-size: 17px;
  line-height: 1.25;
  color: var(--text-dim);
  opacity: 0.78;
  margin-top: 4px;
}

.axis-desc-wrap {
  width: min(440px, 100%);
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.axis-row.is-right .axis-desc-wrap {
  align-items: flex-end;
}

.axis-content {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-width: 0;
}
.axis-cap {
  margin: 0;
  font-size: 14.5px;
  line-height: 1.72;
  color: var(--text);
  max-width: 440px;
  white-space: pre-wrap;
  word-break: break-word;
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 3;
  overflow: hidden;
}
.axis-cap.is-expanded {
  display: block;
  -webkit-line-clamp: unset;
  overflow: visible;
}
.axis-expand-btn {
  display: none;
  border: none;
  background: transparent;
  color: var(--accent-ink);
  font: inherit;
  font-size: 12.5px;
  font-weight: 600;
  padding: 2px 0;
  cursor: pointer;
}
.axis-expand-btn:hover { text-decoration: underline; }
.axis-cap.is-overflowing + .axis-expand-btn,
.axis-expand-btn.is-expanded {
  display: inline-block;
}

/* 同批照片拼图：1 张大图，2 张双列，3 张三列，4+ 张 2×2 并在末格叠加 +N */
.axis-collage {
  width: min(440px, 100%);
  display: grid;
  gap: 5px;
  border-radius: 10px;
  overflow: hidden;
}
.axis-collage.c-1 { grid-template-columns: 1fr; }
.axis-collage.c-2 { grid-template-columns: repeat(2, minmax(0, 1fr)); }
.axis-collage.c-3 { grid-template-columns: repeat(3, minmax(0, 1fr)); }
.axis-collage.c-4 { grid-template-columns: repeat(2, minmax(0, 1fr)); }

.axis-tile {
  position: relative;
  overflow: hidden;
  background: var(--bg-alt);
  cursor: zoom-in;
}
.axis-collage.c-1 .axis-tile img {
  width: 100%;
  max-height: 360px;
  object-fit: cover;
  display: block;
  transition: transform 0.42s cubic-bezier(0.22, 1, 0.36, 1);
}
.axis-collage:not(.c-1) .axis-tile { aspect-ratio: 4 / 3; }
.axis-collage.c-3 .axis-tile { aspect-ratio: 1 / 1; }
.axis-collage:not(.c-1) .axis-tile img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
  transition: transform 0.42s cubic-bezier(0.22, 1, 0.36, 1);
}
.axis-tile:hover img { transform: scale(1.04); }

/* 单张图片名称：底部极淡渐变小标签（有命名时显示） */
.axis-photo-name {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  padding: 14px 8px 5px;
  background: linear-gradient(180deg, transparent, rgba(10, 14, 22, 0.62));
  color: #fff;
  font-size: 11.5px;
  line-height: 1.3;
  text-align: left;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  pointer-events: none;
}

.axis-more-overlay {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(12, 18, 28, 0.56);
  backdrop-filter: blur(2px);
  color: #fff;
  font-family: var(--font-mono);
  font-size: 1.45rem;
  font-weight: 700;
  letter-spacing: 0.02em;
  transition: background 0.18s ease;
}
.axis-tile:hover .axis-more-overlay { background: rgba(12, 18, 28, 0.68); }

.axis-batch-cnt { opacity: 0.8; }

.axis-meta {
  width: min(440px, 100%);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding-top: 2px;
}
.axis-row.is-left .axis-meta { flex-direction: row-reverse; }
.axis-source {
  font-size: 12px;
  color: var(--text-dim);
  transition: color 0.16s ease;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.axis-source:hover { color: var(--accent-ink); text-decoration: none; }

.axis-views {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--text-dim);
  font-family: var(--font-mono);
  font-size: 12px;
  flex-shrink: 0;
  opacity: 0.85;
}

.axis-acts {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  flex-shrink: 0;
  margin-top: 2px;
}
.axis-act {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border: none;
  background: transparent;
  color: var(--text-dim);
  font-family: var(--font-mono);
  font-size: 13px;
  padding: 4px 8px;
  border-radius: 999px;
  cursor: pointer;
  transition: color 0.16s ease, background 0.16s ease;
}
.axis-act:hover,
.axis-act.active { color: var(--accent-ink); background: var(--accent-soft); }
.axis-act.on { color: #e5484d; }

/* 展开的照片组评论区（无厚重卡片框，强制左对齐） */
.batch-comments {
  width: min(440px, 100%);
  text-align: left;
  margin-top: 6px;
  padding-top: 12px;
  border-top: 1px solid var(--border);
}

.axis-more-wrap {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  margin-top: 6px;
}
.axis-ellipsis {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 5px;
}
.axis-ellipsis span {
  width: 3px;
  height: 3px;
  border-radius: 50%;
  background: color-mix(in srgb, var(--accent) 55%, var(--border));
}
.axis-more-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 8px 20px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: transparent;
  color: var(--text-dim);
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: border-color 0.18s ease, color 0.18s ease, background 0.18s ease;
}
.axis-more-btn:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent-ink);
  background: var(--accent-soft);
}
.axis-more-btn:disabled { opacity: 0.55; cursor: default; }

.axis-end {
  margin-top: 18px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  color: var(--text-dim);
  opacity: 0.75;
}
.axis-end-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--border);
}

/* ============================================================
   模式 B：相册式布局
   ============================================================ */
.album-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 28px 22px;
}
.album-tile {
  display: flex;
  flex-direction: column;
  gap: 10px;
  cursor: pointer;
}
.album-cover {
  position: relative;
  aspect-ratio: 16 / 10;
  border-radius: 12px;
  overflow: hidden;
  background: var(--bg-alt);
}
.album-cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
  transition: transform 0.42s cubic-bezier(0.22, 1, 0.36, 1);
}
.album-tile:hover .album-cover img { transform: scale(1.04); }
.album-cover-empty {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 6px;
  color: var(--text-dim);
  font-size: 12px;
}
.album-count {
  position: absolute;
  right: 10px;
  bottom: 10px;
  padding: 2px 8px;
  border-radius: 999px;
  background: rgba(12, 18, 28, 0.6);
  backdrop-filter: blur(6px);
  color: #fff;
  font-family: var(--font-mono);
  font-size: 11.5px;
}

.album-info { display: flex; flex-direction: column; gap: 4px; padding: 0 2px; }
.album-title-row {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 10px;
}
.album-title-row h4 {
  font-size: 15.5px;
  font-weight: 700;
  color: var(--text);
  transition: color 0.16s ease;
}
.album-tile:hover .album-title-row h4 { color: var(--accent-ink); }
.album-date { font-family: var(--font-mono); font-size: 11.5px; color: var(--text-dim); flex-shrink: 0; }
.album-desc {
  font-size: 13px;
  color: var(--text-dim);
  line-height: 1.6;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.album-foot {
  display: flex;
  align-items: center;
  gap: 8px;
  padding-top: 4px;
}
.meta-act {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border: none;
  background: transparent;
  color: var(--text-dim);
  font-family: var(--font-mono);
  font-size: 12px;
  padding: 2px 4px;
  cursor: pointer;
}
.meta-act:hover:not(.static) { color: var(--accent-ink); }
.meta-act.static { cursor: default; }
.meta-act.on { color: #e5484d; }
.meta-spacer { flex: 1; }
.mini-link {
  border: none;
  background: transparent;
  color: var(--text-dim);
  font-size: 12px;
  padding: 2px 6px;
  border-radius: 6px;
  cursor: pointer;
}
.mini-link:hover { color: var(--accent-ink); background: var(--accent-soft); }
.mini-link.danger:hover { color: #e5484d; background: rgba(229, 72, 77, 0.08); }

.modal-foot { display: flex; justify-content: flex-end; gap: 10px; margin-top: 16px; }
.pick-list { display: flex; flex-direction: column; gap: 8px; max-height: 46vh; overflow-y: auto; }
.pick-opt {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border: 1px solid var(--border);
  border-radius: 10px;
  cursor: pointer;
}
.pick-opt.on { border-color: var(--accent); background: var(--accent-soft); }
.pick-opt input { accent-color: var(--accent); }
.pick-name { flex: 1; font-size: 14px; font-weight: 600; color: var(--text); }
.pick-cnt { font-family: var(--font-mono); font-size: 12px; color: var(--text-dim); }

@media (max-width: 760px) {
  .albums-page { padding: 20px 14px 40px; }
  .albums-head { margin-bottom: 24px; padding-bottom: 16px; }
  .albums-head .section-title { font-size: 1.3rem; }
  .head-right { width: 100%; justify-content: flex-start; }
  .album-search-pill.open { width: min(220px, calc(100vw - 140px)); }
  .album-search-pop { left: 0; right: auto; width: min(336px, calc(100vw - 28px)); }
  .cal-popover { left: 0; right: auto; width: min(286px, calc(100vw - 28px)); }

  .axis-wrap { gap: 30px; }
  .axis-wrap::before { left: 9px; transform: none; }
  .axis-row {
    grid-template-columns: 20px minmax(0, 1fr);
    gap: 4px 12px;
  }
  .axis-row.is-left .axis-node,
  .axis-row.is-right .axis-node {
    grid-column: 1;
    grid-row: 1 / span 2;
    padding-top: 4px;
  }
  .axis-row.is-left .axis-date,
  .axis-row.is-right .axis-date {
    grid-column: 2;
    grid-row: 1;
    flex-direction: column;
    align-items: flex-start;
    gap: 8px;
    text-align: left;
    padding: 0;
  }
  .axis-row.is-right .axis-time-head,
  .axis-row.is-right .axis-desc-wrap {
    align-items: flex-start;
  }
  .axis-date-main { font-size: 34px; }
  .axis-date-hm { font-size: 15px; }
  .axis-row.is-left .axis-content,
  .axis-row.is-right .axis-content {
    grid-column: 2;
    grid-row: 2;
    align-items: flex-start;
    text-align: left;
  }
  .axis-row.is-left .axis-meta { flex-direction: row; }
  .axis-collage.c-1 .axis-tile img { max-height: 280px; }

  .album-grid { grid-template-columns: 1fr; gap: 22px; }
}
</style>

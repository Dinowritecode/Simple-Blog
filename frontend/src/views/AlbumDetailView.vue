<script setup>
// ============================================================
// AlbumDetailView.vue —— 完整相册详情页（/albums/:id）
//
// 风格以简洁为主：
//   · 顶部极简信息头 + 居中展示的 GitHub 风格相册活跃度热力图；
//   · 按「大字号日期」分组，当天上传的每组照片以说说模式呈现：
//     组描述在上方 → 平铺排列该组照片（每张可显示单独命名） → 下方支持整组点赞与评论。
// ============================================================
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { useAuth } from '../composables/useAuth'
import { useToast } from '../composables/useToast'
import CommentSection from '../components/comment/CommentSection.vue'
import AlbumLightbox from '../components/album/AlbumLightbox.vue'
import AlbumPhotoModal from '../components/album/AlbumPhotoModal.vue'

const route = useRoute()
const router = useRouter()
const { isAdmin } = useAuth()
const { toast } = useToast()

const loading = ref(true)
const error = ref('')
const album = ref(null)
const batches = ref([])
const photos = ref([])
const activity = ref([])
const highlightedBatchId = ref(0)
let hlTimer = null

async function scrollToTargetBatch() {
  const raw = route.query.batch
  const bid = Number(Array.isArray(raw) ? raw[0] : raw)
  if (!bid) return
  await nextTick()
  const el = document.getElementById(`batch-${bid}`)
  if (!el) return
  el.scrollIntoView({ behavior: 'smooth', block: 'center' })
  highlightedBatchId.value = bid
  clearTimeout(hlTimer)
  hlTimer = setTimeout(() => {
    highlightedBatchId.value = 0
  }, 3200)
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const d = await api.getAlbum(route.params.id)
    album.value = d.album
    batches.value = d.batches || []
    photos.value = d.photos || []
    activity.value = d.activity || []
  } catch (e) {
    error.value = e.message || '加载相册失败'
  } finally {
    loading.value = false
    scrollToTargetBatch()
  }
}

onMounted(load)
watch(
  () => route.params.id,
  (id) => {
    if (id && route.name === 'album-detail') load()
  }
)
watch(
  () => route.query.batch,
  () => {
    if (!loading.value) scrollToTargetBatch()
  }
)

// ---------- 按大字号日期分组（每组包含当天上传的一个或多个照片组） ----------
const WEEKDAYS_CN = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']

function fmtHM(s) {
  const d = new Date(s)
  if (Number.isNaN(d.getTime())) return ''
  const p = (n) => String(n).padStart(2, '0')
  return `${p(d.getHours())}:${p(d.getMinutes())}`
}

const dateGroups = computed(() => {
  const map = new Map()
  for (const b of batches.value) {
    const d = new Date(b.takenAt || b.createdAt)
    const valid = !Number.isNaN(d.getTime())
    const pad = (n) => String(n).padStart(2, '0')
    const key = valid ? `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}` : '未知日期'
    if (!map.has(key)) {
      map.set(key, {
        key,
        year: valid ? String(d.getFullYear()) : '',
        monthDay: valid ? `${pad(d.getMonth() + 1)}.${pad(d.getDate())}` : '未知日期',
        weekday: valid ? WEEKDAYS_CN[d.getDay()] : '',
        photoTotal: 0,
        batches: []
      })
    }
    const g = map.get(key)
    g.batches.push(b)
    g.photoTotal += (b.photos || []).length
  }
  return [...map.values()]
})

// ---------- GitHub 风格活跃度热力图 ----------
const heatWeeks = computed(() => {
  const days = activity.value
  if (!days.length) return []
  const weeks = []
  let week = []
  const firstDow = new Date(days[0].date + 'T00:00:00').getDay()
  for (let i = 0; i < firstDow; i++) week.push(null)
  for (const d of days) {
    week.push(d)
    if (week.length === 7) {
      weeks.push(week)
      week = []
    }
  }
  if (week.length) {
    while (week.length < 7) week.push(null)
    weeks.push(week)
  }
  return weeks
})

const heatMonths = computed(() =>
  heatWeeks.value.map((week, i) => {
    const hit = week.find((d) => d && d.date.endsWith('-01'))
    if (!hit) return ''
    const m = Number(hit.date.slice(5, 7))
    return m === 1 || i === 0 || m % 2 === 1 ? `${m}月` : ''
  })
)

const totalYearPhotos = computed(() => activity.value.reduce((s, d) => s + (d.count || 0), 0))

function heatLevel(n) {
  if (!n) return 0
  if (n === 1) return 1
  if (n <= 3) return 2
  if (n <= 6) return 3
  return 4
}

// ---------- 点赞 ----------
const likingAlbum = ref(false)
async function toggleAlbumLike() {
  if (!album.value || likingAlbum.value) return
  likingAlbum.value = true
  try {
    const r = await api.likeAlbum(album.value.id)
    album.value.liked = !!r.liked
    album.value.likes = r.likes
  } catch (e) {
    toast.error(e.message || '点赞失败')
  } finally {
    likingAlbum.value = false
  }
}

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

// ---------- 每组照片的评论展开/收起 ----------
const openComments = ref({})
function toggleComments(batchId) {
  openComments.value = { ...openComments.value, [batchId]: !openComments.value[batchId] }
}

// ---------- 站长操作 ----------
const uploadOpen = ref(false)
const editOpen = ref(false)
const editForm = ref({ title: '', description: '' })
const savingEdit = ref(false)

function openEdit() {
  if (!album.value) return
  editForm.value = {
    title: album.value.title || '',
    description: album.value.description || ''
  }
  editOpen.value = true
}

async function saveEdit() {
  if (!editForm.value.title.trim()) return toast.error('请填写相册名称')
  savingEdit.value = true
  try {
    await api.adminUpdateAlbum(album.value.id, editForm.value)
    toast.success('相册已更新')
    editOpen.value = false
    await load()
  } catch (e) {
    toast.error(e.message || '更新失败')
  } finally {
    savingEdit.value = false
  }
}

async function deleteAlbum() {
  if (!album.value) return
  if (!confirm(`确定删除相册「${album.value.title}」及其全部照片吗？`)) return
  try {
    await api.adminDeleteAlbum(album.value.id)
    toast.success('相册已删除')
    router.push('/albums')
  } catch (e) {
    toast.error(e.message || '删除失败')
  }
}

async function deleteBatch(batch) {
  if (!confirm(`确定删除这组 ${batch.photos.length} 张照片吗？`)) return
  try {
    await api.adminDeleteAlbumBatch(batch.id)
    toast.success('已删除该组照片')
    await load()
  } catch (e) {
    toast.error(e.message || '删除失败')
  }
}

async function deletePhoto(photo) {
  if (!confirm('删除这张照片？')) return
  try {
    await api.adminDeleteAlbumPhoto(photo.id)
    toast.success('照片已删除')
    await load()
  } catch (e) {
    toast.error(e.message || '删除失败')
  }
}

// ---------- 灯箱 ----------
const lbIndex = ref(-1)
function openLightboxByPhoto(photo) {
  const idx = photos.value.findIndex((p) => p.id === photo.id)
  if (idx >= 0) lbIndex.value = idx
}
</script>

<template>
  <section class="section album-detail-page">
    <div class="ad-wrap">
      <div class="ad-back-row">
        <router-link to="/albums" class="ad-back">← 返回相册</router-link>
      </div>

      <div v-if="loading" class="ad-state">加载中…</div>
      <div v-else-if="error" class="ad-state is-error">{{ error }}</div>

      <template v-else-if="album">
        <!-- 极简相册信息头 -->
        <header class="ad-head">
          <div class="ad-head-main">
            <h1><span class="title-bar"></span>{{ album.title }}</h1>
            <p v-if="album.description" class="ad-desc">{{ album.description }}</p>
            <div class="ad-sub-meta">
              <span>共 {{ photos.length }} 张照片</span>
              <span>·</span>
              <span>{{ batches.length }} 组记录</span>
            </div>
          </div>

          <div class="ad-head-actions">
            <button class="like-pill" :class="{ on: album.liked }" type="button" @click="toggleAlbumLike">
              <svg viewBox="0 0 24 24" width="15" height="15" :fill="album.liked ? 'currentColor' : 'none'" stroke="currentColor" stroke-width="2"><path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1-1.1a5.5 5.5 0 0 0-7.8 7.8l1 1.1L12 21.3l7.8-7.8 1-1.1a5.5 5.5 0 0 0 0-7.8z" /></svg>
              <span>{{ album.liked ? '已赞' : '点赞' }} · {{ album.likes || 0 }}</span>
            </button>

            <template v-if="isAdmin">
              <button class="btn-sm" type="button" @click="uploadOpen = true">＋ 上传照片</button>
              <button class="btn-sm ghost" type="button" @click="openEdit">编辑</button>
              <button class="btn-sm danger" type="button" @click="deleteAlbum">删除</button>
            </template>
          </div>
        </header>

        <!-- GitHub 风格相册活跃度热力图（整体居中） -->
        <section class="heat-strip">
          <div class="heat-inner">
            <div class="heat-head">
              <div class="heat-title">
                <span>相册活跃度</span>
                <em>近一年记录 {{ totalYearPhotos }} 张</em>
              </div>
              <div class="heat-legend" aria-hidden="true">
                <span>少</span>
                <i class="cell lv-0"></i>
                <i class="cell lv-1"></i>
                <i class="cell lv-2"></i>
                <i class="cell lv-3"></i>
                <i class="cell lv-4"></i>
                <span>多</span>
              </div>
            </div>

            <div class="heat-scroll">
              <div class="heat-box">
                <div class="heat-months">
                  <span v-for="(m, i) in heatMonths" :key="i" class="heat-month">{{ m }}</span>
                </div>
                <div class="heat-grid">
                  <div v-for="(week, wi) in heatWeeks" :key="wi" class="heat-col">
                    <span
                      v-for="(d, di) in week"
                      :key="di"
                      class="cell"
                      :class="d ? `lv-${heatLevel(d.count)}` : 'is-null'"
                      :title="d ? `${d.date} · ${d.count} 张照片` : ''"
                    ></span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </section>

        <!-- 空态 -->
        <div v-if="!batches.length" class="ad-empty">
          <p>相册里还没有照片～</p>
          <button v-if="isAdmin" class="btn-sm" type="button" @click="uploadOpen = true">上传第一组照片</button>
        </div>

        <!-- 按大字号日期分组；当天每组照片类似说说（组描述 + 平铺照片与单张命名 + 点赞评论） -->
        <div v-else class="day-groups">
          <section v-for="group in dateGroups" :key="group.key" class="day-group">
            <div class="day-heading">
              <span class="day-big">{{ group.monthDay }}</span>
              <span v-if="group.year" class="day-year">{{ group.year }}</span>
              <span v-if="group.weekday" class="day-week">{{ group.weekday }}</span>
              <span class="day-rule" aria-hidden="true"></span>
              <span class="day-count">{{ group.photoTotal }} 张</span>
            </div>

            <div class="day-batches">
              <article
                v-for="b in group.batches"
                :id="'batch-' + b.id"
                :key="b.id"
                class="batch-block"
                :class="{ 'is-target': highlightedBatchId === b.id }"
              >
                <!-- 整组描述（按组显示） -->
                <p v-if="b.description" class="batch-desc">{{ b.description }}</p>

                <!-- 该组照片平铺排列，每张可显示单独命名 -->
                <div class="day-grid">
                  <figure v-for="p in b.photos" :key="p.id" class="p-item">
                    <div class="p-img-box" @click="openLightboxByPhoto(p)">
                      <img :src="p.url" :alt="p.name || b.description || album.title" loading="lazy" />
                      <button
                        v-if="isAdmin"
                        class="p-del-x"
                        type="button"
                        title="删除这张照片"
                        @click.stop="deletePhoto(p)"
                      >×</button>
                    </div>
                    <figcaption v-if="p.name" class="p-name">{{ p.name }}</figcaption>
                  </figure>
                </div>

                <!-- 照片组互动栏：时间 + 点赞 + 评论 + 站长删除整组 -->
                <div class="batch-foot">
                  <span class="batch-time">{{ fmtHM(b.takenAt) }}</span>
                  <button class="batch-act" :class="{ on: b.liked }" type="button" @click="toggleBatchLike(b)">
                    <svg viewBox="0 0 24 24" width="14" height="14" :fill="b.liked ? 'currentColor' : 'none'" stroke="currentColor" stroke-width="2"><path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1-1.1a5.5 5.5 0 0 0-7.8 7.8l1 1.1L12 21.3l7.8-7.8 1-1.1a5.5 5.5 0 0 0 0-7.8z" /></svg>
                    {{ b.likes || 0 }}
                  </button>
                  <button
                    class="batch-act"
                    :class="{ active: openComments[b.id] }"
                    type="button"
                    @click="toggleComments(b.id)"
                  >
                    <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z" /></svg>
                    评论 {{ b.comments || 0 }}
                  </button>

                  <span class="batch-spacer"></span>

                  <button v-if="isAdmin" class="batch-del" type="button" @click="deleteBatch(b)">删除这组</button>
                </div>

                <!-- 这组照片的评论区（点击「评论」展开） -->
                <div v-if="openComments[b.id]" class="batch-comments">
                  <CommentSection :batch-id="b.id" />
                </div>
              </article>
            </div>
          </section>
        </div>

        <!-- 相册总评论区 -->
        <div class="ad-comments">
          <CommentSection :album-id="album.id" />
        </div>
      </template>
    </div>

    <!-- 编辑相册弹窗 -->
    <transition name="fade">
      <div v-if="editOpen" class="modal-mask" @click.self="editOpen = false">
        <div class="modal-card">
          <button class="modal-close" type="button" @click="editOpen = false">✕</button>
          <h3>编辑相册</h3>
          <label class="m-field">
            <span>相册名称</span>
            <input v-model="editForm.title" type="text" maxlength="80" />
          </label>
          <label class="m-field">
            <span>相册简介</span>
            <textarea v-model="editForm.description" rows="3" maxlength="600" />
          </label>
          <div class="modal-foot">
            <button class="btn-sm ghost" type="button" @click="editOpen = false">取消</button>
            <button class="btn-sm" type="button" :disabled="savingEdit" @click="saveEdit">
              {{ savingEdit ? '保存中…' : '保存' }}
            </button>
          </div>
        </div>
      </div>
    </transition>

    <!-- 上传照片弹窗 -->
    <AlbumPhotoModal
      :open="uploadOpen"
      :album-id="album?.id || 0"
      :album-title="album?.title || ''"
      @close="uploadOpen = false"
      @uploaded="load"
    />

    <!-- 大图灯箱 -->
    <AlbumLightbox
      :photos="photos"
      :index="lbIndex"
      @close="lbIndex = -1"
      @change="lbIndex = $event"
      @like="togglePhotoLike"
    />
  </section>
</template>

<style scoped>
.album-detail-page { min-height: 78vh; }
.ad-wrap { max-width: 1020px; margin: 0 auto; }

.ad-back-row { margin-bottom: 14px; }
.ad-back {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 13.5px;
  color: var(--text-dim);
  transition: color 0.16s ease;
}
.ad-back:hover { color: var(--accent-ink); text-decoration: none; }

.ad-state,
.ad-empty {
  text-align: center;
  color: var(--text-dim);
  padding: 72px 16px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 14px;
}
.ad-state.is-error { color: #e5484d; }

/* ---------- 极简头部 ---------- */
.ad-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 18px;
  flex-wrap: wrap;
  padding-bottom: 20px;
  border-bottom: 1px solid var(--border);
  margin-bottom: 22px;
}
.ad-head-main { min-width: 0; flex: 1; }
.ad-head-main h1 {
  display: flex;
  align-items: center;
  font-size: 1.65rem;
  line-height: 1.3;
  margin: 0;
}
.ad-desc { margin-top: 8px; color: var(--text-dim); font-size: 14px; line-height: 1.75; }
.ad-sub-meta {
  margin-top: 8px;
  display: flex;
  align-items: center;
  gap: 8px;
  font-family: var(--font-mono);
  font-size: 12px;
  color: var(--text-dim);
}

.ad-head-actions { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.like-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 7px 14px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: transparent;
  color: var(--text);
  font-family: var(--font-mono);
  font-size: 12.5px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.18s ease;
}
.like-pill:hover { border-color: #e5484d; color: #e5484d; }
.like-pill.on { border-color: #e5484d; color: #e5484d; background: rgba(229, 72, 77, 0.08); }

/* ---------- 简约热力图（整体居中对齐） ---------- */
.heat-strip {
  padding: 16px 0 24px;
  margin-bottom: 28px;
  border-bottom: 1px solid var(--border);
  display: flex;
  justify-content: center;
}
.heat-inner {
  width: 100%;
  max-width: 810px;
  margin: 0 auto;
}
.heat-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 12px;
}
.heat-title {
  display: flex;
  align-items: baseline;
  gap: 10px;
  font-size: 13.5px;
  font-weight: 700;
  color: var(--text);
}
.heat-title em {
  font-style: normal;
  font-weight: 400;
  font-size: 12px;
  color: var(--text-dim);
}
.heat-legend {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 11px;
  color: var(--text-dim);
}
.heat-scroll { overflow-x: auto; padding-bottom: 4px; }
.heat-box { width: max-content; margin: 0 auto; }
.heat-months {
  display: grid;
  grid-auto-flow: column;
  grid-auto-columns: 12px;
  gap: 3px;
  margin-bottom: 5px;
  min-width: max-content;
}
.heat-month {
  font-size: 10.5px;
  color: var(--text-dim);
  font-family: var(--font-mono);
  white-space: nowrap;
}
.heat-grid {
  display: grid;
  grid-auto-flow: column;
  grid-auto-columns: 12px;
  gap: 3px;
  min-width: max-content;
}
.heat-col { display: grid; grid-template-rows: repeat(7, 12px); gap: 3px; }
.cell {
  width: 12px;
  height: 12px;
  border-radius: 3px;
  display: inline-block;
}
.cell.is-null { background: transparent; }
.cell.lv-0 { background: color-mix(in srgb, var(--text) 7%, transparent); }
.cell.lv-1 { background: color-mix(in srgb, var(--accent) 28%, transparent); }
.cell.lv-2 { background: color-mix(in srgb, var(--accent) 52%, transparent); }
.cell.lv-3 { background: color-mix(in srgb, var(--accent) 78%, transparent); }
.cell.lv-4 { background: var(--accent); }

/* ---------- 大字号日期分组 + 照片组（组描述 + 平铺照片与单独命名 + 评论） ---------- */
.day-groups {
  display: flex;
  flex-direction: column;
  gap: 44px;
}
.day-heading {
  display: flex;
  align-items: baseline;
  gap: 10px;
  margin-bottom: 20px;
}
.day-big {
  font-family: var(--font-mono);
  font-size: clamp(1.75rem, 3.6vw, 2.3rem);
  font-weight: 700;
  line-height: 1;
  color: var(--text);
  letter-spacing: -0.02em;
}
.day-year {
  font-family: var(--font-mono);
  font-size: 13.5px;
  color: var(--accent-ink);
  font-weight: 600;
}
.day-week { font-size: 12.5px; color: var(--text-dim); }
.day-rule {
  flex: 1;
  height: 1px;
  background: var(--border);
  margin: 0 4px;
  align-self: center;
}
.day-count { font-family: var(--font-mono); font-size: 12px; color: var(--text-dim); }

.day-batches {
  display: flex;
  flex-direction: column;
  gap: 32px;
}
.batch-block {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.batch-block + .batch-block {
  padding-top: 24px;
  border-top: 1px dashed var(--border);
}

.batch-desc {
  margin: 0;
  font-size: 15px;
  line-height: 1.75;
  color: var(--text);
  white-space: pre-wrap;
  word-break: break-word;
}

.day-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(230px, 1fr));
  gap: 16px 14px;
}
.p-item {
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.p-img-box {
  position: relative;
  aspect-ratio: 4 / 3;
  border-radius: 10px;
  overflow: hidden;
  background: var(--bg-alt);
  cursor: zoom-in;
}
.p-img-box img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
  transition: transform 0.4s cubic-bezier(0.22, 1, 0.36, 1);
}
.p-img-box:hover img { transform: scale(1.04); }

.p-del-x {
  position: absolute;
  top: 6px;
  right: 6px;
  width: 24px;
  height: 24px;
  border: none;
  border-radius: 50%;
  background: rgba(12, 18, 28, 0.56);
  color: #fff;
  font-size: 14px;
  line-height: 1;
  cursor: pointer;
  opacity: 0;
  transition: opacity 0.16s ease, background 0.16s ease;
}
.p-img-box:hover .p-del-x { opacity: 1; }
.p-del-x:hover { background: rgba(229, 72, 77, 0.9); }

.p-name {
  font-size: 12.5px;
  color: var(--text-dim);
  line-height: 1.45;
  padding: 0 2px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.batch-foot {
  display: flex;
  align-items: center;
  gap: 10px;
  padding-top: 2px;
}
.batch-time {
  font-family: var(--font-mono);
  font-size: 12px;
  color: var(--text-dim);
}
.batch-act {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border: none;
  background: transparent;
  color: var(--text-dim);
  font-family: var(--font-mono);
  font-size: 12.5px;
  padding: 4px 10px;
  border-radius: 999px;
  cursor: pointer;
  transition: color 0.16s ease, background 0.16s ease;
}
.batch-act:hover,
.batch-act.active { color: var(--accent-ink); background: var(--accent-soft); }
.batch-act.on { color: #e5484d; }
.batch-spacer { flex: 1; }
.batch-del {
  border: none;
  background: transparent;
  color: var(--text-dim);
  font-size: 12px;
  padding: 4px 8px;
  border-radius: 6px;
  cursor: pointer;
}
.batch-del:hover { color: #e5484d; background: rgba(229, 72, 77, 0.08); }

.batch-block {
  scroll-margin-top: 84px;
  border-radius: 14px;
  transition: background 0.35s ease, outline-color 0.35s ease;
}
.batch-block.is-target {
  background: color-mix(in srgb, var(--accent) 7%, transparent);
  outline: 1.5px solid color-mix(in srgb, var(--accent) 55%, transparent);
  outline-offset: 8px;
}

.batch-comments {
  padding: 14px 18px;
  border-radius: 12px;
  border: 1px solid var(--border);
  background: var(--card);
}
.batch-comments :deep(.comments) { margin-top: 0; padding-top: 0; border-top: none; }
.batch-comments :deep(.comments-title) { font-size: 1.02rem; }

/* ---------- 相册总评论区 ---------- */
.ad-comments {
  margin-top: 44px;
  padding-top: 28px;
  border-top: 1px solid var(--border);
}
.ad-comments :deep(.comments) { margin-top: 0; padding-top: 0; border-top: none; }

.modal-foot { display: flex; justify-content: flex-end; gap: 10px; margin-top: 16px; }

@media (max-width: 640px) {
  .album-detail-page { padding: 18px 14px 40px; }
  .ad-head-main h1 { font-size: 1.35rem; }
  .day-groups { gap: 32px; }
  .day-big { font-size: 1.55rem; }
  .day-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px 10px; }
  .p-del-x { opacity: 1; }
  .batch-block {
  scroll-margin-top: 84px;
  border-radius: 14px;
  transition: background 0.35s ease, outline-color 0.35s ease;
}
.batch-block.is-target {
  background: color-mix(in srgb, var(--accent) 7%, transparent);
  outline: 1.5px solid color-mix(in srgb, var(--accent) 55%, transparent);
  outline-offset: 8px;
}

.batch-comments { padding: 12px; }
}
</style>

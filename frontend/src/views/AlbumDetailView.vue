<script setup>
// ============================================================
// AlbumDetailView.vue —— 完整相册详情页（/albums/:id）
//
// 功能：
//   · 相册信息头 + 点赞 + 站长管理（上传照片 / 置顶 / 编辑 / 删除）
//   · GitHub 风格相册活跃度热力图（近 53 周 × 7 天）
//   · 布局切换：「时间轴视图（侧面时间戳 + 描述在照片上方）」⇄「网格排列（隐藏时间戳，平铺照片）」
//   · 照片大图灯箱 + 单张点赞 + 站长删除
//   · 底部评论区（复用 CommentSection 组件，所有登录用户可评论回复）
// ============================================================
import { computed, onMounted, ref, watch } from 'vue'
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
const photos = ref([])
const activity = ref([])

// 布局模式：'timeline'（侧面时间戳） | 'grid'（取消时间戳，排列显示照片）
const viewMode = ref('timeline')

async function load() {
  loading.value = true
  error.value = ''
  try {
    const d = await api.getAlbum(route.params.id)
    album.value = d.album
    photos.value = d.photos || []
    activity.value = d.activity || []
  } catch (e) {
    error.value = e.message || '加载相册失败'
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(
  () => route.params.id,
  (id) => {
    if (id && route.name === 'album-detail') load()
  }
)

// ---------- GitHub 风格热力图 ----------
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

// ---------- 时间戳格式 ----------
function splitTime(s) {
  if (!s) return { day: '', ym: '', hm: '' }
  const d = new Date(s)
  if (Number.isNaN(d.getTime())) return { day: '', ym: '', hm: '' }
  const p = (n) => String(n).padStart(2, '0')
  return {
    day: p(d.getDate()),
    ym: `${d.getFullYear()}.${p(d.getMonth() + 1)}`,
    hm: `${p(d.getHours())}:${p(d.getMinutes())}`
  }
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

// ---------- 站长操作 ----------
const uploadOpen = ref(false)
const editOpen = ref(false)
const editForm = ref({ title: '', description: '', pinned: false })
const savingEdit = ref(false)

function openEdit() {
  if (!album.value) return
  editForm.value = {
    title: album.value.title || '',
    description: album.value.description || '',
    pinned: !!album.value.pinned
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

async function togglePin() {
  if (!album.value) return
  const next = !album.value.pinned
  try {
    await api.adminUpdateAlbum(album.value.id, { pinned: next })
    toast.success(next ? '已设为置顶相册' : '已取消置顶')
    await load()
  } catch (e) {
    toast.error(e.message || '操作失败')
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
function openLightbox(i) {
  lbIndex.value = i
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
        <!-- 相册头部信息卡 -->
        <header class="ad-hero">
          <div class="ad-hero-main">
            <div class="ad-title-row">
              <span v-if="album.pinned" class="pin-badge">置顶</span>
              <h1><span class="title-bar"></span>{{ album.title }}</h1>
            </div>
            <p v-if="album.description" class="ad-desc">{{ album.description }}</p>
          </div>

          <div class="ad-hero-actions">
            <button class="like-pill" :class="{ on: album.liked }" type="button" @click="toggleAlbumLike">
              <svg viewBox="0 0 24 24" width="16" height="16" :fill="album.liked ? 'currentColor' : 'none'" stroke="currentColor" stroke-width="2"><path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1-1.1a5.5 5.5 0 0 0-7.8 7.8l1 1.1L12 21.3l7.8-7.8 1-1.1a5.5 5.5 0 0 0 0-7.8z" /></svg>
              <span>{{ album.liked ? '已赞' : '点赞' }} · {{ album.likes || 0 }}</span>
            </button>

            <template v-if="isAdmin">
              <button class="btn-sm" type="button" @click="uploadOpen = true">＋ 上传照片</button>
              <button class="btn-sm ghost" type="button" @click="togglePin">{{ album.pinned ? '取消置顶' : '置顶' }}</button>
              <button class="btn-sm ghost" type="button" @click="openEdit">编辑</button>
              <button class="btn-sm danger" type="button" @click="deleteAlbum">删除</button>
            </template>
          </div>
        </header>

        <!-- GitHub 风格相册活跃度热力图 -->
        <section class="heat-card">
          <div class="heat-head">
            <div class="heat-title">
              <span class="title-bar"></span>
              <span>相册活跃度</span>
              <em>近一年共记录 {{ totalYearPhotos }} 张照片</em>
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
        </section>

        <!-- 布局切换栏 -->
        <div class="ad-toolbar">
          <span class="ad-count">共 <b>{{ photos.length }}</b> 张照片</span>
          <div class="mode-switch" role="tablist" aria-label="照片布局切换">
            <button
              type="button"
              role="tab"
              :aria-selected="viewMode === 'timeline'"
              :class="{ on: viewMode === 'timeline' }"
              @click="viewMode = 'timeline'"
            >
              <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="6" cy="6" r="2" /><circle cx="6" cy="18" r="2" /><path d="M6 8v8M12 6h8M12 18h8M12 12h8" /></svg>
              时间轴
            </button>
            <button
              type="button"
              role="tab"
              :aria-selected="viewMode === 'grid'"
              :class="{ on: viewMode === 'grid' }"
              @click="viewMode = 'grid'"
            >
              <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="7" height="7" rx="1.5" /><rect x="14" y="3" width="7" height="7" rx="1.5" /><rect x="3" y="14" width="7" height="7" rx="1.5" /><rect x="14" y="14" width="7" height="7" rx="1.5" /></svg>
              网格排列
            </button>
          </div>
        </div>

        <!-- 空态 -->
        <div v-if="!photos.length" class="ad-empty">
          <p>相册里还没有照片～</p>
          <button v-if="isAdmin" class="btn-sm" type="button" @click="uploadOpen = true">上传第一张照片</button>
        </div>

        <!-- 视图 A：时间轴布局（侧面时间戳 + 描述在照片上方 + 照片主体） -->
        <div v-else-if="viewMode === 'timeline'" class="tl-wrap">
          <div v-for="(p, idx) in photos" :key="p.id" class="tl-item">
            <div class="tl-time">
              <span class="tl-day">{{ splitTime(p.takenAt).day }}</span>
              <span class="tl-ym">{{ splitTime(p.takenAt).ym }}</span>
              <span class="tl-hm">{{ splitTime(p.takenAt).hm }}</span>
            </div>
            <div class="tl-rail" aria-hidden="true">
              <span class="tl-dot"></span>
            </div>
            <div class="tl-card">
              <p v-if="p.caption" class="tl-cap">{{ p.caption }}</p>
              <div class="tl-photo" @click="openLightbox(idx)">
                <img :src="p.url" :alt="p.caption || album.title" loading="lazy" />
              </div>
              <div class="tl-foot">
                <button class="photo-like" :class="{ on: p.liked }" type="button" @click="togglePhotoLike(p)">
                  <svg viewBox="0 0 24 24" width="14" height="14" :fill="p.liked ? 'currentColor' : 'none'" stroke="currentColor" stroke-width="2"><path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1-1.1a5.5 5.5 0 0 0-7.8 7.8l1 1.1L12 21.3l7.8-7.8 1-1.1a5.5 5.5 0 0 0 0-7.8z" /></svg>
                  {{ p.likes || 0 }}
                </button>
                <button v-if="isAdmin" class="photo-del" type="button" @click="deletePhoto(p)">删除</button>
              </div>
            </div>
          </div>
        </div>

        <!-- 视图 B：网格排列布局（取消时间戳显示，简洁平铺照片） -->
        <div v-else class="grid-wrap">
          <article v-for="(p, idx) in photos" :key="p.id" class="g-card">
            <p v-if="p.caption" class="g-cap">{{ p.caption }}</p>
            <div class="g-photo" @click="openLightbox(idx)">
              <img :src="p.url" :alt="p.caption || album.title" loading="lazy" />
            </div>
            <div class="g-foot">
              <button class="photo-like" :class="{ on: p.liked }" type="button" @click="togglePhotoLike(p)">
                <svg viewBox="0 0 24 24" width="14" height="14" :fill="p.liked ? 'currentColor' : 'none'" stroke="currentColor" stroke-width="2"><path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1-1.1a5.5 5.5 0 0 0-7.8 7.8l1 1.1L12 21.3l7.8-7.8 1-1.1a5.5 5.5 0 0 0 0-7.8z" /></svg>
                {{ p.likes || 0 }}
              </button>
              <button v-if="isAdmin" class="photo-del" type="button" @click="deletePhoto(p)">删除</button>
            </div>
          </article>
        </div>

        <!-- 相册评论区 -->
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
          <label class="pin-check">
            <input v-model="editForm.pinned" type="checkbox" />
            <span>设为置顶相册</span>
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
.album-detail-page { min-height: 76vh; }
.ad-wrap { max-width: 960px; margin: 0 auto; }

.ad-back-row { margin-bottom: 16px; }
.ad-back {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 13.5px;
  color: var(--text-dim);
  padding: 5px 12px;
  border-radius: 999px;
  background: var(--card);
  border: 1px solid var(--glass-border);
  transition: color 0.16s ease, border-color 0.16s ease;
}
.ad-back:hover { color: var(--accent-ink); border-color: var(--accent); text-decoration: none; }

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

/* ---------- 相册头部 ---------- */
.ad-hero {
  background: var(--card);
  border: 1px solid var(--glass-border);
  border-radius: 16px;
  box-shadow: var(--shadow);
  padding: 24px 26px;
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 18px;
  flex-wrap: wrap;
  margin-bottom: 18px;
}
.ad-hero-main { min-width: 0; flex: 1; }
.ad-title-row { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
.ad-title-row h1 {
  display: flex;
  align-items: center;
  font-size: 1.55rem;
  line-height: 1.3;
  margin: 0;
}
.pin-badge {
  padding: 3px 9px;
  border-radius: 999px;
  background: var(--accent-fill);
  color: var(--on-accent);
  font-size: 11.5px;
  font-weight: 700;
}
.ad-desc { margin-top: 8px; color: var(--text-dim); font-size: 14.5px; line-height: 1.75; }

.ad-hero-actions { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.like-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 8px 16px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: transparent;
  color: var(--text);
  font-family: var(--font-mono);
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.18s ease;
}
.like-pill:hover { border-color: #e5484d; color: #e5484d; background: rgba(229, 72, 77, 0.06); }
.like-pill.on { border-color: #e5484d; color: #e5484d; background: rgba(229, 72, 77, 0.1); }

/* ---------- GitHub 风格活跃度热力图 ---------- */
.heat-card {
  background: var(--card);
  border: 1px solid var(--glass-border);
  border-radius: 16px;
  box-shadow: var(--shadow);
  padding: 18px 22px 20px;
  margin-bottom: 20px;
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
  align-items: center;
  font-size: 14.5px;
  font-weight: 700;
}
.heat-title em {
  font-style: normal;
  font-weight: 400;
  font-size: 12.5px;
  color: var(--text-dim);
  margin-left: 10px;
}
.heat-legend {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 11.5px;
  color: var(--text-dim);
}
.heat-scroll { overflow-x: auto; padding-bottom: 4px; }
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

/* ---------- 工具栏：计数 + 布局切换 ---------- */
.ad-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 18px;
}
.ad-count { font-size: 13.5px; color: var(--text-dim); }
.ad-count b { font-family: var(--font-mono); color: var(--accent-ink); }

.mode-switch {
  display: inline-flex;
  padding: 4px;
  border-radius: 11px;
  background: var(--card);
  border: 1px solid var(--glass-border);
  box-shadow: var(--shadow);
  gap: 4px;
}
.mode-switch button {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  border: none;
  background: transparent;
  color: var(--text-dim);
  font-size: 13px;
  font-weight: 600;
  padding: 6px 13px;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.18s ease;
}
.mode-switch button:hover { color: var(--accent-ink); background: var(--accent-soft); }
.mode-switch button.on {
  background: var(--accent-fill);
  color: var(--on-accent);
}

/* ---------- 视图 A：时间轴布局 ---------- */
.tl-wrap {
  display: flex;
  flex-direction: column;
}
.tl-item {
  display: grid;
  grid-template-columns: 92px 24px minmax(0, 1fr);
  gap: 0 14px;
  padding-bottom: 28px;
}
.tl-item:last-child { padding-bottom: 0; }

.tl-time {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  text-align: right;
  padding-top: 12px;
  font-family: var(--font-mono);
  line-height: 1.25;
}
.tl-day { font-size: 1.5rem; font-weight: 700; color: var(--accent-ink); }
.tl-ym { font-size: 12px; color: var(--text-dim); margin-top: 2px; }
.tl-hm { font-size: 11.5px; color: var(--text-dim); opacity: 0.78; margin-top: 2px; }

.tl-rail { position: relative; display: flex; justify-content: center; }
.tl-rail::before {
  content: "";
  position: absolute;
  top: 20px;
  bottom: -28px;
  width: 2px;
  background: color-mix(in srgb, var(--accent) 24%, var(--border));
}
.tl-item:last-child .tl-rail::before { bottom: 0; }
.tl-dot {
  position: relative;
  z-index: 1;
  width: 11px;
  height: 11px;
  margin-top: 18px;
  border-radius: 50%;
  background: var(--accent);
  box-shadow: 0 0 0 4px var(--accent-soft);
}

.tl-card {
  background: var(--card);
  border: 1px solid var(--glass-border);
  border-radius: 15px;
  box-shadow: var(--shadow);
  padding: 16px 18px 12px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  transition: border-color 0.2s ease, box-shadow 0.2s ease;
}
.tl-card:hover {
  border-color: color-mix(in srgb, var(--accent) 40%, var(--glass-border));
  box-shadow: var(--shadow-hover);
}
.tl-cap { font-size: 15px; line-height: 1.75; color: var(--text); margin: 0; white-space: pre-wrap; }
.tl-photo {
  border-radius: 11px;
  overflow: hidden;
  background: var(--bg-alt);
  cursor: zoom-in;
}
.tl-photo img {
  width: 100%;
  max-height: 540px;
  object-fit: cover;
  display: block;
  transition: transform 0.4s cubic-bezier(0.22, 1, 0.36, 1);
}
.tl-photo:hover img { transform: scale(1.02); }
.tl-foot { display: flex; align-items: center; justify-content: flex-end; gap: 8px; }

/* ---------- 视图 B：网格排列布局（无时间戳） ---------- */
.grid-wrap {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 18px;
}
.g-card {
  background: var(--card);
  border: 1px solid var(--glass-border);
  border-radius: var(--radius);
  box-shadow: var(--shadow);
  padding: 12px 12px 10px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  transition: transform 0.22s ease, border-color 0.22s ease, box-shadow 0.22s ease;
}
.g-card:hover {
  transform: translateY(-4px);
  border-color: color-mix(in srgb, var(--accent) 48%, var(--glass-border));
  box-shadow: var(--shadow-hover);
}
.g-cap {
  font-size: 13.5px;
  line-height: 1.55;
  color: var(--text);
  margin: 0;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.g-photo {
  aspect-ratio: 4 / 3;
  border-radius: 10px;
  overflow: hidden;
  background: var(--bg-alt);
  cursor: zoom-in;
}
.g-photo img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
  transition: transform 0.4s cubic-bezier(0.22, 1, 0.36, 1);
}
.g-card:hover .g-photo img { transform: scale(1.05); }
.g-foot { margin-top: auto; display: flex; align-items: center; justify-content: space-between; }

.photo-like {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border: none;
  background: transparent;
  color: var(--text-dim);
  font-family: var(--font-mono);
  font-size: 12px;
  padding: 4px 10px;
  border-radius: 999px;
  cursor: pointer;
  transition: background 0.16s ease, color 0.16s ease;
}
.photo-like:hover { background: var(--accent-soft); color: var(--accent-ink); }
.photo-like.on { color: #e5484d; background: rgba(229, 72, 77, 0.08); }

.photo-del {
  border: none;
  background: transparent;
  color: var(--text-dim);
  font-size: 12px;
  padding: 4px 8px;
  border-radius: 6px;
  cursor: pointer;
}
.photo-del:hover { color: #e5484d; background: rgba(229, 72, 77, 0.1); }

/* ---------- 评论区 ---------- */
.ad-comments {
  margin-top: 32px;
  background: var(--card);
  border: 1px solid var(--glass-border);
  border-radius: 16px;
  box-shadow: var(--shadow);
  padding: 24px 26px;
}
.ad-comments :deep(.comments) { margin-top: 0; padding-top: 0; border-top: none; }

.pin-check {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13.5px;
  color: var(--text);
  margin: 6px 0 18px;
  cursor: pointer;
}
.pin-check input { accent-color: var(--accent); width: 16px; height: 16px; }
.modal-foot { display: flex; justify-content: flex-end; gap: 10px; }

@media (max-width: 640px) {
  .album-detail-page { padding: 18px 14px 36px; }
  .ad-hero { padding: 16px; border-radius: 14px; gap: 12px; }
  .ad-title-row h1 { font-size: 1.25rem; }
  .ad-desc { font-size: 13.5px; }
  .heat-card { padding: 14px 14px 16px; border-radius: 14px; }
  .heat-title { font-size: 13.5px; }
  .heat-title em { margin-left: 6px; font-size: 11.5px; }
  .ad-toolbar { margin-bottom: 14px; }
  .mode-switch button { padding: 5px 10px; font-size: 12.5px; }
  .tl-item { grid-template-columns: 54px 14px minmax(0, 1fr); gap: 0 8px; padding-bottom: 20px; }
  .tl-day { font-size: 1.1rem; }
  .tl-ym { font-size: 10.5px; }
  .tl-hm { font-size: 10px; }
  .tl-card { padding: 12px 12px 10px; border-radius: 13px; }
  .tl-cap { font-size: 14px; }
  .tl-photo img { max-height: 320px; }
  .grid-wrap { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; }
  .g-card { padding: 8px 8px 6px; border-radius: 12px; }
  .g-cap { font-size: 12px; }
  .ad-comments { padding: 16px 14px; border-radius: 14px; margin-top: 24px; }
}
</style>

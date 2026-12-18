<script setup>
// ============================================================
// AlbumsView.vue —— 相册主页（/albums）
//
// 布局：
//   · 左侧（主区）：置顶相册的部分内容预览（最多 4 张），采用「侧面时间戳 + 照片上方描述 + 照片主体」；
//     底部提供「查看完整相册 →」跳转至 /albums/:id 查看全部照片、热力图与完整评论。
//   · 右侧（空余区域）：展示其他相册卡片；若暂无置顶相册，则所有相册以自适应网格平铺。
//   · 权限：仅站长可见「新建相册 / 编辑 / 置顶 / 上传照片 / 删除」；所有访客均可浏览与点赞。
// ============================================================
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api'
import { useAuth } from '../composables/useAuth'
import { useToast } from '../composables/useToast'
import AlbumLightbox from '../components/album/AlbumLightbox.vue'
import AlbumPhotoModal from '../components/album/AlbumPhotoModal.vue'

const router = useRouter()
const { isAdmin } = useAuth()
const { toast } = useToast()

const loading = ref(true)
const error = ref('')
const pinned = ref(null)
const others = ref([])

async function load() {
  loading.value = true
  error.value = ''
  try {
    const d = await api.listAlbums()
    pinned.value = d.pinned || null
    others.value = d.items || []
  } catch (e) {
    error.value = e.message || '加载相册失败'
  } finally {
    loading.value = false
  }
}

onMounted(load)

// ---------- 时间戳拆分（日期 + 时分） ----------
function splitTime(s) {
  if (!s) return { date: '', ym: '', day: '', hm: '' }
  const d = new Date(s)
  if (Number.isNaN(d.getTime())) return { date: '', ym: '', day: '', hm: '' }
  const p = (n) => String(n).padStart(2, '0')
  return {
    date: `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`,
    ym: `${d.getFullYear()}.${p(d.getMonth() + 1)}`,
    day: p(d.getDate()),
    hm: `${p(d.getHours())}:${p(d.getMinutes())}`
  }
}

const pinnedMoreCount = computed(() => {
  if (!pinned.value) return 0
  const shown = (pinned.value.previewPhotos || []).length
  return Math.max(0, (pinned.value.photoCount || 0) - shown)
})

// ---------- 点赞（相册 / 照片） ----------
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

// ---------- 灯箱预览 ----------
const lbIndex = ref(-1)
const pinnedPhotos = computed(() => pinned.value?.previewPhotos || [])
function openLightbox(i) {
  lbIndex.value = i
}

// ---------- 站长：新建 / 编辑相册 ----------
const formOpen = ref(false)
const editingId = ref(0)
const form = ref({ title: '', description: '', pinned: false })
const savingForm = ref(false)

function openCreate() {
  editingId.value = 0
  form.value = { title: '', description: '', pinned: !pinned.value }
  formOpen.value = true
}
function openEdit(a) {
  editingId.value = a.id
  form.value = { title: a.title || '', description: a.description || '', pinned: !!a.pinned }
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
    await load()
  } catch (e) {
    toast.error(e.message || '保存失败')
  } finally {
    savingForm.value = false
  }
}

async function pinAlbum(a, pin) {
  try {
    await api.adminUpdateAlbum(a.id, { pinned: pin })
    toast.success(pin ? `已置顶「${a.title}」` : '已取消置顶')
    await load()
  } catch (e) {
    toast.error(e.message || '操作失败')
  }
}

async function deleteAlbum(a) {
  if (!confirm(`确定删除相册「${a.title}」及其中的全部照片吗？此操作无法撤销。`)) return
  try {
    await api.adminDeleteAlbum(a.id)
    toast.success('相册已删除')
    await load()
  } catch (e) {
    toast.error(e.message || '删除失败')
  }
}

// ---------- 站长：上传照片 ----------
const uploadTarget = ref(null)
function openUpload(a) {
  uploadTarget.value = a
}

function goAlbum(id) {
  router.push(`/albums/${id}`)
}
</script>

<template>
  <section class="section albums-page">
    <div class="albums-wrap">
      <!-- 页头 -->
      <header class="albums-head">
        <div>
          <h2 class="section-title"><span class="title-bar"></span> 相册 <span class="page-sub">Albums</span></h2>
          <p class="page-desc">用时间轴定格光影与日常片段；点进相册可查看完整照片、活跃度热力图与评论互动。</p>
        </div>
        <button v-if="isAdmin" class="btn-sm" type="button" @click="openCreate">
          ＋ 新建相册
        </button>
      </header>

      <div v-if="loading" class="albums-state">加载中…</div>
      <div v-else-if="error" class="albums-state is-error">{{ error }}</div>

      <div v-else-if="!pinned && !others.length" class="albums-empty">
        <p>还没有创建任何相册～</p>
        <button v-if="isAdmin" class="btn-sm" type="button" @click="openCreate">创建第一个相册</button>
      </div>

      <!-- 主体：有置顶相册时采用「左置顶时间轴预览 + 右空余区域其他相册」；无置顶时平铺全部相册 -->
      <div v-else class="albums-layout" :class="{ 'has-pinned': !!pinned }">
        <!-- ① 置顶相册（部分内容预览，时间轴布局） -->
        <article v-if="pinned" class="pinned-col">
          <div class="pinned-card">
            <div class="pinned-top">
              <div class="pinned-title-row">
                <span class="pin-badge">置顶相册</span>
                <router-link :to="`/albums/${pinned.id}`" class="pinned-title">{{ pinned.title }}</router-link>
              </div>
              <p v-if="pinned.description" class="pinned-desc">{{ pinned.description }}</p>

              <div class="pinned-meta">
                <span class="meta-chip">{{ pinned.photoCount }} 张照片</span>
                <button class="meta-act" :class="{ on: pinned.liked }" type="button" @click="toggleAlbumLike(pinned)">
                  <svg viewBox="0 0 24 24" width="14" height="14" :fill="pinned.liked ? 'currentColor' : 'none'" stroke="currentColor" stroke-width="2"><path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1-1.1a5.5 5.5 0 0 0-7.8 7.8l1 1.1L12 21.3l7.8-7.8 1-1.1a5.5 5.5 0 0 0 0-7.8z" /></svg>
                  {{ pinned.likes || 0 }}
                </button>
                <router-link :to="`/albums/${pinned.id}#comments`" class="meta-act">
                  <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z" /></svg>
                  {{ pinned.comments || 0 }}
                </router-link>

                <span class="meta-spacer"></span>

                <template v-if="isAdmin">
                  <button class="mini-btn" type="button" @click="openUpload(pinned)">上传照片</button>
                  <button class="mini-btn" type="button" @click="openEdit(pinned)">编辑</button>
                  <button class="mini-btn" type="button" @click="pinAlbum(pinned, false)">取消置顶</button>
                </template>
                <router-link :to="`/albums/${pinned.id}`" class="open-full-btn">
                  查看完整相册 →
                </router-link>
              </div>
            </div>

            <!-- 侧面时间戳 + 照片上方描述 + 照片主体 -->
            <div v-if="pinnedPhotos.length" class="tl-list">
              <div v-for="(p, idx) in pinnedPhotos" :key="p.id" class="tl-item">
                <div class="tl-time">
                  <span class="tl-day">{{ splitTime(p.takenAt).day }}</span>
                  <span class="tl-ym">{{ splitTime(p.takenAt).ym }}</span>
                  <span class="tl-hm">{{ splitTime(p.takenAt).hm }}</span>
                </div>
                <div class="tl-rail" aria-hidden="true">
                  <span class="tl-dot"></span>
                </div>
                <div class="tl-body">
                  <p v-if="p.caption" class="tl-cap">{{ p.caption }}</p>
                  <div class="tl-photo-box" @click="openLightbox(idx)">
                    <img :src="p.url" :alt="p.caption || pinned.title" loading="lazy" />
                  </div>
                  <div class="tl-photo-foot">
                    <button
                      class="photo-like"
                      :class="{ on: p.liked }"
                      type="button"
                      @click.stop="togglePhotoLike(p)"
                    >
                      <svg viewBox="0 0 24 24" width="14" height="14" :fill="p.liked ? 'currentColor' : 'none'" stroke="currentColor" stroke-width="2"><path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1-1.1a5.5 5.5 0 0 0-7.8 7.8l1 1.1L12 21.3l7.8-7.8 1-1.1a5.5 5.5 0 0 0 0-7.8z" /></svg>
                      {{ p.likes || 0 }}
                    </button>
                  </div>
                </div>
              </div>
            </div>

            <div v-else class="pinned-no-photo">
              <span>这个置顶相册还没有照片</span>
              <button v-if="isAdmin" class="btn-sm" type="button" @click="openUpload(pinned)">立即上传照片</button>
            </div>

            <!-- 底部跳转完整相册入口 -->
            <router-link :to="`/albums/${pinned.id}`" class="pinned-more">
              <span v-if="pinnedMoreCount > 0">还有 {{ pinnedMoreCount }} 张照片未展开 · 查看完整相册与活跃度热力图 →</span>
              <span v-else>进入完整相册 · 查看活跃度热力图、切换网格视图与评论 →</span>
            </router-link>
          </div>
        </article>

        <!-- ② 空余区域：其他相册 -->
        <aside class="others-col">
          <div v-if="pinned" class="others-head">
            <h3><span class="title-bar"></span>其他相册</h3>
            <span class="others-count">{{ others.length }}</span>
          </div>

          <div v-if="!others.length && pinned" class="others-empty">
            暂无其他相册
          </div>

          <div v-else class="others-grid">
            <article
              v-for="a in others"
              :key="a.id"
              class="album-card"
              @click="goAlbum(a.id)"
            >
              <div class="album-cover">
                <img v-if="a.cover" :src="a.cover" :alt="a.title" loading="lazy" />
                <div v-else class="album-cover-empty">
                  <svg viewBox="0 0 24 24" width="28" height="28" fill="none" stroke="currentColor" stroke-width="1.6"><rect x="3" y="4" width="18" height="16" rx="3" /><circle cx="8.5" cy="9.5" r="1.5" /><path d="M21 16l-5-5-6 6" /></svg>
                  <span>暂无封面</span>
                </div>
                <span class="album-count-badge">{{ a.photoCount }}P</span>
              </div>

              <div class="album-card-body">
                <h4 class="album-card-title">{{ a.title }}</h4>
                <p v-if="a.description" class="album-card-desc">{{ a.description }}</p>

                <div class="album-card-foot" @click.stop>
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
                    <button class="mini-btn" type="button" title="设为置顶相册" @click="pinAlbum(a, true)">置顶</button>
                    <button class="mini-btn danger" type="button" title="删除相册" @click="deleteAlbum(a)">删除</button>
                  </template>
                </div>
              </div>
            </article>
          </div>
        </aside>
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
          <label class="pin-check">
            <input v-model="form.pinned" type="checkbox" />
            <span>设为置顶相册（在相册首页主区域展示部分内容）</span>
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

    <!-- 上传照片弹窗（仅站长） -->
    <AlbumPhotoModal
      :open="!!uploadTarget"
      :album-id="uploadTarget?.id || 0"
      :album-title="uploadTarget?.title || ''"
      @close="uploadTarget = null"
      @uploaded="load"
    />

    <!-- 大图灯箱 -->
    <AlbumLightbox
      :photos="pinnedPhotos"
      :index="lbIndex"
      @close="lbIndex = -1"
      @change="lbIndex = $event"
      @like="togglePhotoLike"
    />
  </section>
</template>

<style scoped>
.albums-page { min-height: 76vh; }
.albums-wrap { max-width: 1200px; margin: 0 auto; }

.albums-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
  margin-bottom: 24px;
}
.albums-head .section-title { margin-bottom: 6px; }
.page-sub {
  font-size: 0.55em;
  letter-spacing: 1.2px;
  color: var(--accent-ink);
  margin-left: 6px;
}
.page-desc { color: var(--text-dim); font-size: 14px; }

.albums-state,
.albums-empty {
  text-align: center;
  color: var(--text-dim);
  padding: 72px 16px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 14px;
}
.albums-state.is-error { color: #e5484d; }

/* ---------- 主体双栏布局：有置顶时左主右辅；无置顶时全宽平铺 ---------- */
.albums-layout.has-pinned {
  display: grid;
  grid-template-columns: minmax(0, 1.7fr) minmax(290px, 1fr);
  gap: 24px;
  align-items: start;
}

/* ---------- 置顶相册卡片 ---------- */
.pinned-card {
  background: var(--card);
  border: 1px solid var(--glass-border);
  border-radius: 16px;
  box-shadow: var(--shadow);
  overflow: hidden;
}
.pinned-top {
  padding: 22px 24px 18px;
  border-bottom: 1px solid var(--border);
  background: radial-gradient(
    ellipse 70% 90% at 10% 0%,
    color-mix(in srgb, var(--accent) 10%, transparent),
    transparent 70%
  );
}
.pinned-title-row {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  margin-bottom: 8px;
}
.pin-badge {
  display: inline-flex;
  align-items: center;
  padding: 3px 10px;
  border-radius: 999px;
  background: var(--accent-fill);
  color: var(--on-accent);
  font-size: 11.5px;
  font-weight: 700;
  letter-spacing: 0.04em;
}
.pinned-title {
  font-size: 1.35rem;
  font-weight: 700;
  color: var(--text);
  line-height: 1.35;
}
.pinned-title:hover { color: var(--accent-ink); text-decoration: none; }
.pinned-desc {
  color: var(--text-dim);
  font-size: 14px;
  line-height: 1.75;
  margin-bottom: 14px;
}

.pinned-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.meta-chip {
  font-family: var(--font-mono);
  font-size: 12px;
  color: var(--accent-ink);
  background: var(--accent-soft);
  padding: 3px 10px;
  border-radius: 999px;
}
.meta-act {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border: none;
  background: transparent;
  color: var(--text-dim);
  font-family: var(--font-mono);
  font-size: 12.5px;
  padding: 4px 8px;
  border-radius: 8px;
  cursor: pointer;
  transition: background 0.16s ease, color 0.16s ease;
}
.meta-act:hover:not(.static) { background: var(--accent-soft); color: var(--accent-ink); text-decoration: none; }
.meta-act.static { cursor: default; }
.meta-act.on { color: #e5484d; }
.meta-spacer { flex: 1; }

.mini-btn {
  border: 1px solid var(--border);
  background: transparent;
  color: var(--text-dim);
  font-size: 12px;
  padding: 4px 10px;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.16s ease;
}
.mini-btn:hover { border-color: var(--accent); color: var(--accent-ink); background: var(--accent-soft); }
.mini-btn.danger:hover { border-color: #e5484d; color: #e5484d; background: rgba(229, 72, 77, 0.08); }

.open-full-btn {
  display: inline-flex;
  align-items: center;
  padding: 5px 12px;
  border-radius: 999px;
  background: var(--accent-soft);
  color: var(--accent-ink);
  font-size: 12.5px;
  font-weight: 600;
  transition: background 0.18s ease, color 0.18s ease;
}
.open-full-btn:hover { background: var(--accent-fill); color: var(--on-accent); text-decoration: none; }

/* ---------- 侧面时间戳 + 描述在上 + 照片主体 ---------- */
.tl-list {
  padding: 24px 24px 12px;
  display: flex;
  flex-direction: column;
}
.tl-item {
  display: grid;
  grid-template-columns: 84px 20px minmax(0, 1fr);
  gap: 0 12px;
  padding-bottom: 28px;
}
.tl-item:last-child { padding-bottom: 8px; }

.tl-time {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  text-align: right;
  padding-top: 2px;
  font-family: var(--font-mono);
  line-height: 1.25;
}
.tl-day { font-size: 1.4rem; font-weight: 700; color: var(--accent-ink); }
.tl-ym { font-size: 11.5px; color: var(--text-dim); margin-top: 2px; }
.tl-hm { font-size: 11px; color: var(--text-dim); opacity: 0.78; margin-top: 2px; }

.tl-rail {
  position: relative;
  display: flex;
  justify-content: center;
}
.tl-rail::before {
  content: "";
  position: absolute;
  top: 10px;
  bottom: -28px;
  width: 2px;
  background: color-mix(in srgb, var(--accent) 22%, var(--border));
}
.tl-item:last-child .tl-rail::before { bottom: 0; }
.tl-dot {
  position: relative;
  z-index: 1;
  width: 10px;
  height: 10px;
  margin-top: 7px;
  border-radius: 50%;
  background: var(--accent);
  box-shadow: 0 0 0 4px var(--accent-soft);
}

.tl-body { min-width: 0; display: flex; flex-direction: column; gap: 10px; }
.tl-cap {
  font-size: 14.5px;
  line-height: 1.7;
  color: var(--text);
  margin: 0;
  white-space: pre-wrap;
}
.tl-photo-box {
  border-radius: 12px;
  overflow: hidden;
  border: 1px solid var(--glass-border);
  background: var(--bg-alt);
  cursor: zoom-in;
}
.tl-photo-box img {
  width: 100%;
  max-height: 440px;
  object-fit: cover;
  display: block;
  transition: transform 0.4s cubic-bezier(0.22, 1, 0.36, 1);
}
.tl-photo-box:hover img { transform: scale(1.025); }

.tl-photo-foot { display: flex; align-items: center; justify-content: flex-end; }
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

.pinned-no-photo {
  padding: 44px 20px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  color: var(--text-dim);
  font-size: 13.5px;
}

.pinned-more {
  display: block;
  text-align: center;
  padding: 14px 20px;
  border-top: 1px dashed var(--border);
  background: color-mix(in srgb, var(--accent) 5%, transparent);
  color: var(--accent-ink);
  font-size: 13.5px;
  font-weight: 600;
  transition: background 0.18s ease;
}
.pinned-more:hover {
  background: var(--accent-soft);
  text-decoration: none;
}

/* ---------- 右侧空余区域：其他相册 ---------- */
.others-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 14px;
}
.others-head h3 {
  display: flex;
  align-items: center;
  font-size: 1.05rem;
  font-weight: 700;
}
.others-count {
  font-family: var(--font-mono);
  font-size: 12px;
  color: var(--accent-ink);
  background: var(--accent-soft);
  padding: 2px 9px;
  border-radius: 999px;
}
.others-empty {
  padding: 28px 16px;
  text-align: center;
  color: var(--text-dim);
  font-size: 13px;
  border: 1px dashed var(--border);
  border-radius: var(--radius);
}

.others-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 18px;
}
.albums-layout.has-pinned .others-grid {
  grid-template-columns: 1fr;
}

.album-card {
  background: var(--card);
  border: 1px solid var(--glass-border);
  border-radius: var(--radius);
  box-shadow: var(--shadow);
  overflow: hidden;
  cursor: pointer;
  display: flex;
  flex-direction: column;
  transition: transform 0.22s ease, border-color 0.22s ease, box-shadow 0.22s ease;
}
.album-card:hover {
  transform: translateY(-4px);
  border-color: color-mix(in srgb, var(--accent) 55%, var(--glass-border));
  box-shadow: var(--shadow-hover);
}
.album-cover {
  position: relative;
  aspect-ratio: 16 / 10;
  background: var(--bg-alt);
  overflow: hidden;
}
.album-cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
  transition: transform 0.42s cubic-bezier(0.22, 1, 0.36, 1);
}
.album-card:hover .album-cover img { transform: scale(1.05); }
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
.album-count-badge {
  position: absolute;
  right: 10px;
  bottom: 10px;
  padding: 2px 8px;
  border-radius: 999px;
  background: rgba(12, 18, 28, 0.65);
  backdrop-filter: blur(6px);
  color: #fff;
  font-family: var(--font-mono);
  font-size: 11.5px;
  font-weight: 600;
}

.album-card-body {
  padding: 14px 16px 14px;
  display: flex;
  flex-direction: column;
  gap: 6px;
  flex: 1;
}
.album-card-title { font-size: 15px; font-weight: 700; color: var(--text); }
.album-card:hover .album-card-title { color: var(--accent-ink); }
.album-card-desc {
  font-size: 13px;
  color: var(--text-dim);
  line-height: 1.6;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.album-card-foot {
  margin-top: auto;
  padding-top: 8px;
  display: flex;
  align-items: center;
  gap: 6px;
}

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

@media (max-width: 1020px) {
  .albums-layout.has-pinned { grid-template-columns: 1fr; }
  .albums-layout.has-pinned .others-grid { grid-template-columns: repeat(auto-fill, minmax(240px, 1fr)); }
}
@media (max-width: 640px) {
  .albums-page { padding: 20px 14px 36px; }
  .albums-head { margin-bottom: 16px; gap: 10px; }
  .albums-head .section-title { font-size: 1.3rem; }
  .page-desc { font-size: 13px; }
  .pinned-card { border-radius: 14px; }
  .pinned-top { padding: 16px 14px 14px; }
  .pinned-title { font-size: 1.15rem; }
  .pinned-meta { gap: 6px; }
  .meta-spacer { display: none; }
  .open-full-btn { margin-left: auto; font-size: 12px; padding: 4px 10px; }
  .tl-list { padding: 16px 12px 8px; }
  .tl-item { grid-template-columns: 54px 14px minmax(0, 1fr); gap: 0 8px; padding-bottom: 22px; }
  .tl-day { font-size: 1.1rem; }
  .tl-ym { font-size: 10.5px; }
  .tl-hm { font-size: 10px; }
  .tl-cap { font-size: 14px; }
  .tl-photo-box img { max-height: 300px; }
  .pinned-more { font-size: 12.5px; padding: 12px 14px; }
  .others-grid,
  .albums-layout.has-pinned .others-grid { grid-template-columns: 1fr; gap: 14px; }
}
</style>

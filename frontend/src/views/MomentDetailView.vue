<script setup>
// ============================================================
// MomentDetailView.vue —— 单条说说详情页（/moments/:id）
//
// 首页「近期说说」的缩略卡片点进来后，这里完整显示正文和全部图片。
// 布局沿用推特式时间线：头像在左，正文在右；图片点击可打开全站图片查看器。
// ============================================================
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { openImageViewer } from '../composables/useImageViewer'
import { useAuth } from '../composables/useAuth'
import { useToast } from '../composables/useToast'
import { formatDateTime } from '../utils/format'
import { cleanName } from '../utils/splitName'
import CommentSection from '../components/comment/CommentSection.vue'
import photoUrl from '../others/photo.jpg'

const route = useRoute()
const router = useRouter()
const { isLoggedIn, isAdmin } = useAuth()
const { toast } = useToast()

const m = ref(null)
const loading = ref(true)
const error = ref('')
const liking = ref(false)

function goBack() {
  // 站内跳转进来的就回到上一页（通常是首页当前位置），否则回说说列表
  const back = window.history.state && window.history.state.back
  if (back) router.back()
  else router.push('/moments')
}

function authorAvatar() {
  return m.value?.author?.avatar || (m.value?.author?.id === 1 ? photoUrl : '')
}
function authorLetter() {
  return (cleanName(m.value?.author?.nickname) || '?').slice(0, 1)
}

function viewImage(i) {
  openImageViewer(m.value.images || [], i)
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    m.value = await api.getMoment(route.params.id)
    // 记一次浏览（后端按访客 Cookie 去重；失败不影响查看）
    try {
      const r = await api.viewMoment(route.params.id)
      if (m.value && typeof r.views === 'number') m.value.views = r.views
    } catch {
      /* 附属信息，忽略 */
    }
  } catch (e) {
    error.value = e.message || '加载失败'
  } finally {
    loading.value = false
  }
}

async function toggleLike() {
  if (!m.value || liking.value) return
  liking.value = true
  try {
    const r = await api.likeMoment(m.value.id)
    m.value.liked = !!r.liked
    m.value.likes = r.likes
  } catch (e) {
    toast.error(e.message || '操作失败')
  } finally {
    liking.value = false
  }
}

function canDelete() {
  if (!m.value || !isLoggedIn.value) return false
  return isAdmin.value || m.value.author?.id === currentUserId()
}
function currentUserId() {
  try {
    return Number(JSON.parse(localStorage.getItem('user') || '{}').id || 0)
  } catch {
    return 0
  }
}
async function remove() {
  if (!m.value || !confirm('删除这条说说？')) return
  try {
    await api.deleteMoment(m.value.id)
    toast.success('已删除')
    router.push('/moments')
  } catch (e) {
    toast.error(e.message || '删除失败')
  }
}

onMounted(load)
</script>

<template>
  <section class="section moment-detail-page">
    <div class="section-inner">
      <button class="md-back" type="button" @click="goBack">
        <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m15 18-6-6 6-6"/></svg>
        返回
      </button>

      <div v-if="loading" class="md-state">加载中…</div>
      <div v-else-if="error" class="md-state is-error">{{ error }}</div>

      <template v-else-if="m">
        <article class="moment-detail">
          <header class="md-head">
            <router-link v-if="m.author?.id" class="avatar" style="--avatar-size: 44px" :to="`/u/${m.author.id}`">
              <img v-if="authorAvatar()" :src="authorAvatar()" alt="" />
              <span v-else class="avatar-letter">{{ authorLetter() }}</span>
            </router-link>
            <span v-else class="avatar" style="--avatar-size: 44px">
              <img v-if="authorAvatar()" :src="authorAvatar()" alt="" />
              <span v-else class="avatar-letter">{{ authorLetter() }}</span>
            </span>

            <div class="md-who">
              <router-link v-if="m.author?.id" class="md-name" :to="`/u/${m.author.id}`">
                {{ cleanName(m.author?.nickname) || '匿名' }}
                <i v-if="m.author?.role === 'admin'" class="badge-admin">站长</i>
              </router-link>
              <span v-else class="md-name">
                {{ cleanName(m.author?.nickname) || '匿名' }}
                <i v-if="m.author?.role === 'admin'" class="badge-admin">站长</i>
              </span>
              <span class="md-time">{{ formatDateTime(m.createdAt) }}</span>
            </div>

            <button v-if="canDelete()" class="md-del" type="button" title="删除这条说说" @click="remove">删除</button>
          </header>

          <p v-if="m.content" class="md-text">{{ m.content }}</p>

          <div v-if="m.images && m.images.length" class="md-media" :class="'n' + Math.min(m.images.length, 5)">
            <img
              v-for="(src, i) in m.images"
              :key="i"
              :src="src"
              alt=""
              loading="lazy"
              @click="viewImage(i)"
            />
          </div>

          <footer class="md-actions">
            <span class="md-stat" title="浏览量">
              <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M2 12s3.5-6 10-6 10 6 10 6-3.5 6-10 6-10-6-10-6z"/><circle cx="12" cy="12" r="2.5"/></svg>
              {{ m.views }}
            </span>
            <button class="md-act md-like" :class="{ on: m.liked }" type="button" :disabled="liking" @click="toggleLike">
              <svg viewBox="0 0 24 24" width="15" height="15" :fill="m.liked ? 'currentColor' : 'none'" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1-1.1a5.5 5.5 0 0 0-7.8 7.8l8.8 8.8 8.8-8.8a5.5 5.5 0 0 0 0-7.8z"/></svg>
              {{ m.likes }}
            </button>
            <span class="md-stat" title="评论数">
              <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 11.5a8.4 8.4 0 0 1-9 8.4 9 9 0 0 1-3.8-.9L3 21l1.9-5a8.4 8.4 0 0 1-.9-3.5 8.5 8.5 0 0 1 8.5-8.5h.5a8.4 8.4 0 0 1 8 8z"/></svg>
              {{ m.comments || 0 }}
            </span>
          </footer>
        </article>

        <div class="md-comments">
          <CommentSection :moment-id="m.id" />
        </div>
      </template>
    </div>
  </section>
</template>

<style scoped>
.moment-detail-page { min-height: 70vh; }
.moment-detail-page .section-inner { max-width: 680px; }

.md-back {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border: none;
  background: transparent;
  color: var(--text-dim);
  font-size: 13.5px;
  padding: 6px 8px;
  margin-left: -8px;
  border-radius: 9px;
  cursor: pointer;
  transition: background 0.18s ease, color 0.18s ease;
}
.md-back:hover { background: var(--accent-soft); color: var(--accent-ink); }

.md-state {
  text-align: center;
  color: var(--text-dim);
  font-size: 14px;
  padding: 48px 12px;
}
.md-state.is-error { color: #e5484d; }

/* 详情：完整显示，不缩略、不截断 */
.moment-detail {
  border-top: 1px solid var(--border);
  border-bottom: 1px solid var(--border);
  padding: 18px 0 12px;
}
.md-head { display: flex; align-items: flex-start; gap: 12px; }
.md-who { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 3px; }
.md-name {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 15.5px;
  font-weight: 700;
  color: var(--text);
  text-decoration: none;
}
a.md-name:hover { color: var(--accent-ink); text-decoration: none; }
.md-time {
  font-size: 12px;
  color: var(--text-dim);
  font-family: var(--font-mono);
}
.md-del {
  flex-shrink: 0;
  border: none;
  background: transparent;
  color: var(--text-dim);
  font-size: 12.5px;
  padding: 4px 8px;
  border-radius: 8px;
  cursor: pointer;
  transition: background 0.18s ease, color 0.18s ease;
}
.md-del:hover { background: rgba(229, 72, 77, 0.1); color: #e5484d; }

.md-text {
  margin: 12px 0 0;
  font-size: 16px;
  line-height: 1.85;
  color: var(--text);
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.md-media { display: grid; gap: 6px; margin-top: 12px; }
.md-media img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  border-radius: 10px;
  background: var(--bg-alt);
  display: block;
  cursor: zoom-in;
}
.md-media.n1 { grid-template-columns: minmax(0, 1fr); max-width: 460px; }
.md-media.n1 img { max-height: 420px; }
.md-media.n2,
.md-media.n4 { grid-template-columns: repeat(2, minmax(0, 1fr)); max-width: 540px; }
.md-media.n2 img,
.md-media.n4 img { aspect-ratio: 1; }
.md-media.n3,
.md-media.n5 { grid-template-columns: repeat(3, minmax(0, 1fr)); }
.md-media.n3 img,
.md-media.n5 img { aspect-ratio: 1; }

.md-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 14px;
  padding-top: 10px;
  border-top: 1px solid var(--border);
}
.md-stat,
.md-act {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border: none;
  background: transparent;
  color: var(--text-dim);
  font-size: 12.5px;
  font-family: var(--font-mono);
  padding: 6px 10px;
  border-radius: 9px;
}
.md-act { cursor: pointer; transition: background 0.18s ease, color 0.18s ease; }
.md-act:hover:not(:disabled) { background: var(--accent-soft); color: var(--accent-ink); }
.md-like.on { color: #e5484d; }
.md-like.on:hover { background: rgba(229, 72, 77, 0.1); color: #e5484d; }

.md-comments { margin-top: 8px; }

@media (max-width: 600px) {
  .md-media.n3,
  .md-media.n5 { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
</style>

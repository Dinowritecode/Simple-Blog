<script setup>
// ============================================================
// MomentsSection.vue —— 首页「近期说说」
//
// 推特式时间线（不是卡片）：头像在左，正文/图片在右，条目之间细线分隔。
//   · 正文太长 → 4 行缩略
//   · 图片太多 → 最多露 4 格，最后一格显示 +n（剩余图片数）
//   · 点条目任意空白 / 文字 / 图片，或「显示完整图片和文字信息」→ 进 /moments/:id 详情页
//   · 图片点击直接打开全站图片查看器（可缩放 / 下载）
// ============================================================
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api'
import { openImageViewer } from '../composables/useImageViewer'

// 首页只露最近 3 条，多了会把首页拉得很长
const LIMIT = 3
// 预览最多 4 格图片；超过时前 3 张 + 第 4 格「+n」
const PREVIEW_IMAGES = 4
// 正文超过这个字数就视为需要缩略（4 行大约 140 字，具体由 CSS 兜底）
const PREVIEW_CHARS = 140

const router = useRouter()
const items = ref([])
const loading = ref(true)
const error = ref('')

// 与 MomentsView 保持同一种时间说法：刚刚 / X 分钟前 / 今天 HH:mm / MM-DD HH:mm
function timeAgo(s) {
  if (!s) return ''
  const t = new Date(s)
  const now = new Date()
  const diff = now - t
  if (diff < 60 * 1000) return '刚刚'
  if (diff < 60 * 60 * 1000) return `${Math.floor(diff / 60000)} 分钟前`
  const hm = `${String(t.getHours()).padStart(2, '0')}:${String(t.getMinutes()).padStart(2, '0')}`
  if (t.toDateString() === now.toDateString()) return `今天 ${hm}`
  const md = `${String(t.getMonth() + 1).padStart(2, '0')}-${String(t.getDate()).padStart(2, '0')}`
  return `${md} ${hm}`
}

function authorAvatar(m) {
  return m.author?.avatar || ''
}
function authorLetter(m) {
  return (m.author?.nickname || '?').slice(0, 1)
}

function goDetail(m) {
  router.push(`/moments/${m.id}`)
}

function showImage(m, i) {
  openImageViewer(m.images || [], i)
}

// 预览图片：<=4 张全部显示；>4 张时只露前 3 张，第 4 格交给「+n」
function visibleImages(m) {
  const imgs = m.images || []
  return imgs.length > PREVIEW_IMAGES ? imgs.slice(0, PREVIEW_IMAGES - 1) : imgs
}
function extraImages(m) {
  const n = (m.images || []).length
  return n > PREVIEW_IMAGES ? n - (PREVIEW_IMAGES - 1) : 0
}

// 是否需要出现「显示完整图片和文字信息」入口（有缩略才显示）
function isTruncated(m) {
  const text = m.content || ''
  const lines = text.split('\n').length
  return (
    text.length > PREVIEW_CHARS ||
    lines > 4 ||
    (m.images || []).length > PREVIEW_IMAGES
  )
}

onMounted(async () => {
  try {
    // pageSize 上限 30：多拉一些再筛站长自己的，避免过滤后不够 3 条
    const d = await api.listMoments({ page: 1, pageSize: 30 })
    items.value = (d.items || [])
      .filter((m) => m.author?.role === 'admin')
      .slice(0, LIMIT)
  } catch (e) {
    error.value = e.message || '加载失败'
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <section class="section moments-home" id="moments">
    <div class="section-inner">
      <!-- 标题 + 更多入口 -->
      <div class="ms-head">
        <h2 class="section-title" v-reveal><span class="title-bar"></span> 近期说说</h2>
        <router-link class="ms-more" to="/moments">更多 →</router-link>
      </div>

      <div v-if="loading" class="ms-state">加载中…</div>
      <div v-else-if="error" class="ms-state is-error">{{ error }}</div>
      <div v-else-if="!items.length" class="ms-state">这里空空如也~</div>

      <div v-else class="ms-feed">
        <article
          v-for="m in items"
          :key="m.id"
          class="ms-item"
          role="link"
          tabindex="0"
          @click="goDetail(m)"
          @keydown.enter="goDetail(m)"
        >
          <span class="avatar ms-avatar">
            <img v-if="authorAvatar(m)" :src="authorAvatar(m)" alt="" />
            <span v-else class="avatar-letter">{{ authorLetter(m) }}</span>
          </span>

          <div class="ms-body">
            <header class="ms-meta">
              <span class="ms-name">
                {{ m.author?.nickname || '站长' }}
                <i v-if="m.author?.role === 'admin'" class="badge-admin">站长</i>
              </span>
              <span class="ms-time">{{ timeAgo(m.createdAt) }}</span>
            </header>

            <p v-if="m.content" class="ms-text">{{ m.content }}</p>

            <div
              v-if="m.images && m.images.length"
              class="ms-media"
              :class="'n' + Math.min(m.images.length, PREVIEW_IMAGES)"
            >
              <img
                v-for="(src, i) in visibleImages(m)"
                :key="i"
                :src="src"
                alt=""
                loading="lazy"
                @click.stop="showImage(m, i)"
              />
              <button
                v-if="extraImages(m) > 0"
                class="ms-plus"
                type="button"
                @click.stop="goDetail(m)"
              >
                +{{ extraImages(m) }}
              </button>
            </div>

            <div v-if="isTruncated(m)" class="ms-full-row">
              <router-link class="ms-full-link" :to="`/moments/${m.id}`" @click.stop>
                显示完整图片和文字信息 →
              </router-link>
            </div>

            <footer class="ms-foot">
              <span class="ms-stat">♡ {{ m.likes || 0 }}</span>
              <span class="ms-stat">💬 {{ m.comments || 0 }}</span>
              <span class="ms-stat">👁 {{ m.views || 0 }}</span>
            </footer>
          </div>
        </article>
      </div>
    </div>
  </section>
</template>

<style scoped>
.ms-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 20px;
}
.ms-head .section-title { margin-bottom: 0; }

.ms-more {
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 13px;
  color: var(--accent-ink);
  text-decoration: none;
  padding: 6px 10px;
  border-radius: 9px;
  transition: background 0.18s ease;
}
.ms-more:hover { background: var(--accent-soft); text-decoration: none; }

.ms-state {
  text-align: center;
  color: var(--text-dim);
  font-size: 14px;
  padding: 36px 12px;
}
.ms-state.is-error { color: #e5484d; }

/* ---------- 推特式时间线 ---------- */
.ms-feed {
  display: flex;
  flex-direction: column;
  border-top: 1px solid var(--border);
}
.ms-item {
  display: flex;
  gap: 12px;
  padding: 16px 0;
  border-bottom: 1px solid var(--border);
  cursor: pointer;
  outline: none;
  transition: background 0.18s ease;
}
.ms-item:hover { background: color-mix(in srgb, var(--accent) 4%, transparent); }
.ms-item:focus-visible { background: color-mix(in srgb, var(--accent) 7%, transparent); }
.ms-item:last-child { border-bottom: none; }

.ms-avatar { flex-shrink: 0; --avatar-size: 40px; }
.ms-body { flex: 1; min-width: 0; }

.ms-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.ms-name {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  min-width: 0;
  font-size: 14.5px;
  font-weight: 700;
  color: var(--text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.ms-time {
  flex-shrink: 0;
  font-size: 12px;
  color: var(--text-dim);
  font-family: var(--font-mono);
}

.ms-text {
  margin: 6px 0 0;
  font-size: 14.5px;
  line-height: 1.72;
  color: var(--text);
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  display: -webkit-box;
  -webkit-line-clamp: 4;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.ms-media {
  display: grid;
  gap: 6px;
  margin-top: 10px;
  max-width: 520px;
}
.ms-media img,
.ms-plus {
  width: 100%;
  aspect-ratio: 1;
  object-fit: cover;
  border-radius: 10px;
  background: var(--bg-alt);
  display: block;
}
.ms-media img {
  border: 1px solid var(--border);
  cursor: zoom-in;
  transition: filter 0.18s ease;
}
.ms-media img:hover { filter: brightness(0.94); }

.ms-plus {
  border: 1px solid color-mix(in srgb, var(--accent) 32%, var(--border));
  display: grid;
  place-items: center;
  color: var(--accent-ink);
  background: color-mix(in srgb, var(--accent) 9%, var(--bg-alt));
  font-family: var(--font-mono);
  font-size: 20px;
  font-weight: 700;
  cursor: pointer;
  transition: background 0.18s ease;
}
.ms-plus:hover { background: var(--accent-soft); }

.ms-media.n1 { grid-template-columns: minmax(0, 1fr); max-width: 420px; }
.ms-media.n1 img { aspect-ratio: 16 / 10; max-height: 340px; }
.ms-media.n2 { grid-template-columns: repeat(2, minmax(0, 1fr)); max-width: 440px; }
.ms-media.n3 { grid-template-columns: repeat(3, minmax(0, 1fr)); max-width: 520px; }
.ms-media.n4 { grid-template-columns: repeat(2, minmax(0, 1fr)); max-width: 440px; }

.ms-full-row { margin-top: 8px; }
.ms-full-link {
  display: inline-flex;
  align-items: center;
  font-size: 13px;
  color: var(--accent-ink);
  text-decoration: none;
}
.ms-full-link:hover { text-decoration: underline; }

.ms-foot {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-top: 10px;
  font-size: 12px;
  color: var(--text-dim);
  font-family: var(--font-mono);
}
.ms-stat { display: inline-flex; align-items: center; gap: 4px; }

@media (max-width: 600px) {
  .ms-item { gap: 10px; }
  .ms-media.n3 { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
</style>

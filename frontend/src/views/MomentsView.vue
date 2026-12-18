<script setup>
// ============================================================
// MomentsView.vue —— 说说（类似 Twitter 的短动态）
//
// 和博客文章完全分开：独立路由 /moments，不混进文章列表和搜索的「文章」结果。
//   · 发布：登录后可用，一段文字 + 最多 9 张图（先上传拿 URL，再随正文一起提交）
//   · 浏览数：进页面时按条上报，后端按访客 Cookie 去重，刷新不会把数字刷上去
//   · 点赞：匿名也能点，同一访客一次，再点取消
//   · 分享：优先调系统分享面板，不支持就复制链接
// ============================================================

import { computed, nextTick, onMounted, ref } from 'vue'
import { api } from '../api'
import { useAuth } from '../composables/useAuth'
import { useToast } from '../composables/useToast'
import MomentFeed from '../components/MomentFeed.vue'
import photoUrl from '../others/photo.jpg'

const { isLoggedIn, isAdmin, avatarUrl } = useAuth()
const { toast } = useToast()

const PAGE_SIZE = 10
const MAX_IMAGES = 9
const MAX_CHARS = 2000

const items = ref([])
const loading = ref(true)
const loadingMore = ref(false)
const page = ref(1)
const hasMore = ref(false)
const error = ref('')

// ---------- 浏览数：同一浏览器只上报一次，避免每次刷新都发请求 ----------
const VIEWED_KEY = 'moments_viewed'
function viewedSet() {
  try {
    return new Set(JSON.parse(localStorage.getItem(VIEWED_KEY) || '[]'))
  } catch {
    return new Set()
  }
}
function markViewed(id) {
  const set = viewedSet()
  set.add(id)
  // 只留最近 300 条，别让 localStorage 无限膨胀
  const arr = [...set].slice(-300)
  try {
    localStorage.setItem(VIEWED_KEY, JSON.stringify(arr))
  } catch {
    /* 存不下就下次再报，不影响功能 */
  }
}
async function reportViews(list) {
  const seen = viewedSet()
  for (const m of list) {
    if (seen.has(m.id)) continue
    markViewed(m.id)
    try {
      const r = await api.viewMoment(m.id)
      if (typeof r.views === 'number') m.views = r.views
    } catch {
      /* 浏览数算附属信息，失败就忽略 */
    }
  }
}

// ---------- 列表 ----------
async function load(reset = true) {
  if (reset) {
    loading.value = true
    page.value = 1
    error.value = ''
  } else {
    loadingMore.value = true
  }
  try {
    const d = await api.listMoments({ page: page.value, pageSize: PAGE_SIZE })
    const list = d.items || []
    if (reset) items.value = list
    else items.value = items.value.concat(list)
    hasMore.value = !!d.hasMore
    // 注意传 items.value 而不是 list：前者是 Vue 的响应式代理，
    // 改它上面的 views 才会触发重新渲染（直接改原始对象不会）。
    reportViews(items.value.slice(reset ? 0 : items.value.length - list.length))
  } catch (e) {
    if (reset) error.value = e.message || '加载失败'
    else toast.error(e.message || '加载失败')
  } finally {
    loading.value = false
    loadingMore.value = false
  }
}

function loadMore() {
  if (loadingMore.value || !hasMore.value) return
  page.value += 1
  load(false)
}

onMounted(() => load(true))

// ---------- 发布 ----------
const draft = ref('')
const picked = ref([]) // [{ url, uploading }]
const posting = ref(false)
const fileInput = ref(null)

const canPost = computed(() => {
  if (posting.value) return false
  if (picked.value.some((p) => p.uploading)) return false
  return draft.value.trim().length > 0 || picked.value.length > 0
})
const leftChars = computed(() => MAX_CHARS - draft.value.length)

function pickImages() {
  if (picked.value.length >= MAX_IMAGES) {
    toast.error(`最多 ${MAX_IMAGES} 张图片`)
    return
  }
  fileInput.value && fileInput.value.click()
}

async function onFiles(e) {
  const files = [...(e.target.files || [])]
  e.target.value = '' // 允许连续选同一张
  for (const file of files) {
    if (picked.value.length >= MAX_IMAGES) {
      toast.error(`最多 ${MAX_IMAGES} 张图片`)
      break
    }
    if (!file.type.startsWith('image/')) {
      toast.error('只能选图片')
      continue
    }
    picked.value.push({ url: '', uploading: true })
    const slot = picked.value.at(-1)
    try {
      const r = await api.uploadMomentImage(file)
      slot.url = r.url
      slot.uploading = false
    } catch (err) {
      picked.value = picked.value.filter((p) => p !== slot)
      toast.error(err.message || '图片上传失败')
    }
  }
}

function removeImage(i) {
  picked.value.splice(i, 1)
}

async function publish() {
  if (!canPost.value) return
  posting.value = true
  try {
    const m = await api.createMoment({
      content: draft.value.trim(),
      images: picked.value.map((p) => p.url)
    })
    items.value = [m, ...items.value]
    draft.value = ''
    picked.value = []
    toast.success('发布成功')
    nextTick(() => window.scrollTo({ top: 0, behavior: 'smooth' }))
  } catch (e) {
    toast.error(e.message || '发布失败')
  } finally {
    posting.value = false
  }
}

// ---------- 删除 ----------
function canDelete(m) {
  return isLoggedIn.value && (isAdmin.value || m.author?.id === currentUserId())
}
function currentUserId() {
  try {
    return Number(JSON.parse(localStorage.getItem('user') || '{}').id || 0)
  } catch {
    return 0
  }
}
async function remove(m) {
  if (!confirm('删除这条说说？')) return
  try {
    await api.deleteMoment(m.id)
    items.value = items.value.filter((x) => x.id !== m.id)
    toast.success('已删除')
  } catch (e) {
    toast.error(e.message || '删除失败')
  }
}

function myAvatar() {
  return avatarUrl.value || photoUrl
}
</script>

<template>
  <section class="section moments-page">
    <div class="section-inner">
      <h2 class="section-title" v-reveal><span class="title-bar"></span> 说说 <span class="page-sub">Moments</span></h2>
      <div class="stream">
        <!-- 发布框：登录后可见 -->
        <div v-if="isLoggedIn" class="composer" v-reveal>
          <div class="composer-head">
            <span class="avatar" style="--avatar-size: 40px">
              <img :src="myAvatar()" alt="" />
            </span>
            <textarea
              v-model="draft"
              class="composer-input"
              rows="2" aria-label="说说内容"
              :maxlength="MAX_CHARS"
              placeholder="现在在想什么？"
            ></textarea>
          </div>

          <div v-if="picked.length" class="composer-thumbs">
            <div v-for="(p, i) in picked" :key="i" class="thumb">
              <img v-if="p.url" :src="p.url" alt="" />
              <span v-else class="thumb-loading">上传中…</span>
              <button class="thumb-del" title="移除" @click="removeImage(i)">×</button>
            </div>
          </div>

          <div class="composer-foot">
            <button class="composer-pick" :disabled="picked.length >= MAX_IMAGES" @click="pickImages">
              <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="16" rx="3"/><circle cx="8.5" cy="9.5" r="1.5"/><path d="M21 16l-5-5-6 6"/></svg>
              图片<span v-if="picked.length" class="pick-n">{{ picked.length }}/{{ MAX_IMAGES }}</span>
            </button>
            <input ref="fileInput" type="file" accept="image/*" multiple hidden @change="onFiles" />
            <span class="composer-count" :class="{ warn: leftChars < 50 }">{{ draft.length }}/{{ MAX_CHARS }}</span>
            <button class="composer-send" :disabled="!canPost" @click="publish">
              {{ posting ? '发布中…' : '发布' }}
            </button>
          </div>
        </div>

        <!-- 列表 -->
        <div v-if="loading" class="moments-state">加载中…</div>
        <div v-else-if="error" class="moments-state is-error">{{ error }}</div>
        <div v-else-if="!items.length" class="moments-state">这里空空如也~</div>

        <MomentFeed v-else :items="items">
          <template #manage="{ moment }">
            <button v-if="canDelete(moment)" class="m-del" @click="remove(moment)">删除</button>
          </template>
        </MomentFeed>
      </div>

      <div v-if="hasMore && !loading" class="moments-more">
        <button class="post-more-btn" :disabled="loadingMore" @click="loadMore">
          {{ loadingMore ? '加载中…' : '加载更多' }}
        </button>
      </div>
    </div>
  </section>
</template>

<style scoped>
.moments-page { min-height: 70vh; }

/* 说说正文比文章短，列再窄一点：744px 下每行约 47 个汉字偏长，
   收到 660px 后大约 40 字，读起来更顺 */
.moments-page .section-inner { max-width: 660px; }

.page-sub {
  font-size: 0.55em;
  letter-spacing: 1px;
  color: var(--accent-ink);
  margin-left: 6px;
}
.stream {
  background: var(--card);
  border: 1px solid var(--border);
  border-radius: 18px;
  overflow: hidden;
}
.composer { padding: 18px; border-bottom: 1px solid var(--border); }
.composer:focus-within { border-color: var(--accent); }
.m-del {
  margin-left: auto;
  font-size: 12px;
  color: var(--text-dim);
  background: none;
  border: none;
  cursor: pointer;
}
.m-del:hover { color: #e5484d; }
.composer-head { display: flex; gap: 12px; align-items: flex-start; }
.composer-input {
  flex: 1;
  min-width: 0;
  border: none;
  outline: none;
  resize: vertical;
  font-family: inherit;
  font-size: 15px;
  line-height: 1.7;
  color: var(--text);
  background: transparent;
  padding: 6px 0;
}
.composer-input::placeholder { color: var(--text-dim); }

.composer-thumbs {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(86px, 1fr));
  gap: 8px;
  margin: 8px 0 4px;
}
.thumb {
  position: relative;
  aspect-ratio: 1;
  border-radius: 10px;
  overflow: hidden;
  background: var(--bg-alt);
  border: 1px solid var(--border);
  display: flex;
  align-items: center;
  justify-content: center;
}
.thumb img { width: 100%; height: 100%; object-fit: cover; }
.thumb-loading { font-size: 11.5px; color: var(--text-dim); }
.thumb-del {
  position: absolute;
  top: 4px;
  right: 4px;
  width: 20px;
  height: 20px;
  border: none;
  border-radius: 50%;
  background: rgba(8, 12, 20, 0.55);
  color: #fff;
  font-size: 14px;
  line-height: 1;
  cursor: pointer;
}
.thumb-del:hover { background: rgba(229, 72, 77, 0.9); }

.composer-foot {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-top: 10px;
  padding-top: 10px;
  border-top: 1px solid var(--border);
}
.composer-pick {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  border: none;
  background: transparent;
  color: var(--text-dim);
  font-size: 13.5px;
  padding: 6px 10px;
  border-radius: 9px;
  cursor: pointer;
  transition: background 0.18s ease, color 0.18s ease;
}
.composer-pick:hover:not(:disabled) { background: var(--accent-soft); color: var(--accent-ink); }
.composer-pick:disabled { opacity: 0.45; cursor: not-allowed; }
.pick-n { font-family: var(--font-mono); font-size: 11.5px; }
.composer-count {
  margin-left: auto;
  font-family: var(--font-mono);
  font-size: 12px;
  color: var(--text-dim);
}
.composer-count.warn { color: #e5484d; }
.composer-send {
  border: none;
  border-radius: 99px;
  background: var(--accent-fill);
  color: var(--on-accent);
  font-size: 14px;
  font-weight: 600;
  padding: 9px 22px;
  cursor: pointer;
  transition: filter 0.18s ease;
}
.composer-send:hover:not(:disabled) { filter: brightness(1.1); }
.composer-send:disabled { background: var(--bg-alt); color: var(--text-dim); cursor: not-allowed; }

/* ---------- 列表 ---------- */
.moments-state {
  text-align: center;
  color: var(--text-dim);
  font-size: 14px;
  padding: 48px 12px;
}
.moments-state.is-error { color: #e5484d; }

.moments-more { display: flex; justify-content: center; margin-top: 20px; }
.post-more-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  border: none;
  background: transparent;
  color: var(--accent-ink);
  padding: 10px 20px;
  border-radius: 10px;
  font-size: 14px;
  cursor: pointer;
  transition: background 0.18s ease;
}
.post-more-btn:hover:not(:disabled) { background: var(--accent-soft); }
.post-more-btn:disabled { opacity: 0.5; cursor: default; }

@media (max-width: 760px) {
  .moments-page { padding: 20px 12px 36px; }
  .moments-page .section-title { font-size: 1.3rem; margin-bottom: 14px; }
  .stream { border-radius: 14px; }
  .composer { padding: 14px 12px; }
  .composer-head { gap: 10px; }
  .composer-head .avatar { --avatar-size: 36px !important; }
  .composer-foot { gap: 8px; flex-wrap: nowrap; }
  .composer-pick { padding: 6px 8px; font-size: 13px; }
  .composer-send { padding: 7px 16px; font-size: 13.5px; }
}
</style>

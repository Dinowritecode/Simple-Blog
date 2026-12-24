<script setup>
import { defineAsyncComponent, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api'
import { useToast } from '../composables/useToast'
import { openImageViewer } from '../composables/useImageViewer'
import { cleanName } from '../utils/splitName'
import photoUrl from '../others/photo.jpg'

// 字体或列宽变化也可能让短文本超过四行。
const vClamp = {
  mounted(el) {
    el.observer = new ResizeObserver(() => {
      el.classList.toggle('overflowing', el.scrollHeight > el.clientHeight)
    })
    el.observer.observe(el)
  },
  unmounted(el) { el.observer.disconnect() }
}

const CommentSection = defineAsyncComponent(() => import('./comment/CommentSection.vue'))
defineProps({
  items: { type: Array, required: true },
  preview: Boolean
})
const router = useRouter()
const { toast } = useToast()

function openDetail(event, m) {
  if (event.target.closest('a, button') || window.getSelection()?.toString()) return
  router.push('/moments/' + m.id)
}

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

// ---------- 点赞 ----------
const liking = ref({})
async function toggleLike(m) {
  if (liking.value[m.id]) return
  liking.value[m.id] = true
  try {
    const r = await api.likeMoment(m.id)
    m.liked = !!r.liked
    m.likes = r.likes
  } catch (e) {
    toast.error(e.message || '操作失败')
  } finally {
    liking.value[m.id] = false
  }
}

// ---------- 评论：默认收起，点一下才展开并加载（避免一次拉 N 个评论列表） ----------
const openComments = ref({})
function toggleComments(m) {
  openComments.value = { ...openComments.value, [m.id]: !openComments.value[m.id] }
}

// ---------- 分享 ----------
async function share(m) {
  const url = `${location.origin}/moments/${m.id}`
  const title = (m.content || '一条说说').slice(0, 40)
  if (navigator.share) {
    try {
      await navigator.share({ title, url })
      return
    } catch (e) {
      if (e.name === 'AbortError') return
    }
  }
  try {
    await navigator.clipboard.writeText(url)
    toast.success('链接已复制')
  } catch {
    toast.error('复制失败，请打开说说详情后复制链接')
  }
}

function authorAvatar(m) {
  return m.author?.avatar || (m.author?.id === 1 ? photoUrl : '')
}
function authorLetter(m) {
  return (cleanName(m.author?.nickname) || '?').slice(0, 1)
}

</script>

<template>
  <div class="timeline">
    <article v-for="m in items" :id="'m-' + m.id" :key="m.id">
      <div class="entry" @click="openDetail($event, m)">
        <component :is="m.author?.id ? 'router-link' : 'span'" class="avatar"
          :to="m.author?.id ? '/u/' + m.author.id : undefined" :aria-label="cleanName(m.author?.nickname)">
          <img v-if="authorAvatar(m)" :src="authorAvatar(m)" alt="" />
          <span v-else>{{ authorLetter(m) }}</span>
        </component>
        <div class="body">
          <header>
            <component :is="m.author?.id ? 'router-link' : 'span'" class="name"
              :to="m.author?.id ? '/u/' + m.author.id : undefined">
              {{ cleanName(m.author?.nickname) || '匿名' }}
            </component>
            <svg v-if="m.author?.role === 'admin'" class="verified" viewBox="0 0 20 20" role="img" aria-label="站长">
              <title>站长</title>
              <circle cx="10" cy="10" r="9" fill="currentColor"/>
              <path d="m6 10 2.7 2.7L14 7.4" fill="none" stroke="white" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
            </svg>
            <router-link class="time" :to="'/moments/' + m.id" :title="new Date(m.createdAt).toLocaleString()">
              · {{ timeAgo(m.createdAt) }}
            </router-link>
            <slot name="manage" :moment="m" />
          </header>
          <p v-if="preview && m.content" v-clamp class="clipped">{{ m.content }}</p>
          <router-link v-if="preview && m.content" class="more" :to="'/moments/' + m.id">查看全文</router-link>
          <p v-if="!preview && m.content">{{ m.content }}</p>
          <div v-if="m.images?.length" class="media" :class="'n' + (preview ? Math.min(m.images.length, 4) : m.images.length)">
            <button v-for="(src, i) in (preview ? m.images.slice(0, 4) : m.images)" :key="i"
              :aria-label="'查看图片 ' + (i + 1)" @click="openImageViewer(m.images, i)">
              <img :src="src" alt="" loading="lazy" />
              <span v-if="preview && i === 3 && m.images.length > 4">+{{ m.images.length - 4 }}</span>
            </button>
          </div>
          <footer>
            <button title="评论" :aria-expanded="!!openComments[m.id]" @click="toggleComments(m)">
              <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 11.5a8.4 8.4 0 0 1-9 8.4 9 9 0 0 1-3.8-.9L3 21l1.9-5a8.4 8.4 0 0 1-.9-3.5 8.5 8.5 0 0 1 8.5-8.5h.5a8.4 8.4 0 0 1 8 8z"/></svg>
              {{ m.comments || 0 }}
            </button>
            <button class="like" :title="m.liked ? '取消点赞' : '点赞'" :aria-pressed="!!m.liked" :disabled="liking[m.id]" @click="toggleLike(m)">
              <svg viewBox="0 0 24 24" width="15" height="15" :fill="m.liked ? 'currentColor' : 'none'" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1-1.1a5.5 5.5 0 0 0-7.8 7.8l8.8 8.8 8.8-8.8a5.5 5.5 0 0 0 0-7.8z"/></svg>
              {{ m.likes || 0 }}
            </button>
            <span title="浏览量">
              <svg viewBox="0 0 24 24"><path d="M4 20V10m5 10V4m5 16v-7m5 7V7"/></svg>
              {{ m.views || 0 }}
            </span>
            <button title="分享" aria-label="分享" @click="share(m)">
              <svg viewBox="0 0 24 24"><path d="M12 15V3m-5 5 5-5 5 5M4 14v5q0 2 2 2h12q2 0 2-2v-5"/></svg>
            </button>
          </footer>
        </div>
      </div>
      <div v-if="openComments[m.id]" class="m-comments">
        <CommentSection :moment-id="m.id" />
      </div>
    </article>
  </div>
</template>

<style scoped>
.m-comments {
  border-top: 1px solid var(--border);
  padding: 0 16px 12px;
}
.m-comments :deep(.comments) {
  margin-top: 8px;
  padding-top: 0;
  border-top: none;
}
.m-comments :deep(.comments-title) { font-size: 1.05rem; }

.timeline {
  --blue: #168bd2;
  --muted: var(--text-dim);
  color: var(--text);
}
article + article { border-top: 1px solid var(--border); }
.entry {
  display: flex;
  gap: 12px;
  padding: 16px 18px 8px;
  cursor: pointer;
  transition: background .16s;
}
@media (hover: hover) {
  .entry:hover { background: color-mix(in srgb, var(--text) 3%, transparent); }
}
.avatar { --avatar-size: 44px; }
.body { flex: 1; min-width: 0; }
header { display: flex; gap: 5px; align-items: center; line-height: 22px; }
.name { color: inherit; font-weight: 700; font-size: 15px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.verified { width: 17px; flex: none; color: #1d9bf0; }
.time { font-size: 13px; color: var(--muted); white-space: nowrap; }
p { margin: 3px 0 0; white-space: pre-wrap; overflow-wrap: anywhere; font-size: 15px; line-height: 1.65; }
.clipped { display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 4; overflow: hidden; }
.clipped:not(.overflowing) + .more { display: none; }
.more { color: var(--blue); font-size: 14px; }
button { font: inherit; border: none; padding: 0; background: none; cursor: pointer; color: inherit; }
.media {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 3px;
  margin-top: 10px;
  border-radius: 16px;
  border: 1px solid var(--border);
  overflow: hidden;
  background: var(--bg-alt);
}
.media button { position: relative; aspect-ratio: 1; overflow: hidden; cursor: zoom-in; }
.media button:focus-visible { outline: 3px solid var(--blue); outline-offset: -3px; }
.media img { display: block; width: 100%; height: 100%; object-fit: cover; }
.media span { position: absolute; inset: 0; display: grid; place-items: center; color: white; font-size: 24px; background: #0007; }
.n1 { grid-template-columns: 1fr; width: fit-content; max-width: 100%; }
.n1 button { aspect-ratio: auto; min-width: 0; }
.n1 img { height: auto; max-width: 100%; max-height: 520px; object-fit: contain; }
.n2, .n3, .n4 { grid-template-columns: repeat(2, minmax(0, 1fr)); }
.n3, .n4 { aspect-ratio: 16/10; grid-template-rows: repeat(2, minmax(0, 1fr)); }
.n3 button, .n4 button { aspect-ratio: auto; }
.n3 button:first-child { grid-row: span 2; }
.n5, .n7, .n8 { grid-template-columns: repeat(6, minmax(0, 1fr)); }
:is(.n5,.n7,.n8) button { grid-column: span 2; }
:is(.n5,.n8) button:nth-child(-n+2), .n7 button:nth-child(-n+4) { grid-column: span 3; aspect-ratio: 1.5; }
footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  color: var(--muted);
  font-size: 13px;
  margin: 5px -7px 0;
  font-variant-numeric: tabular-nums;
}
footer > * { display: inline-flex; align-items: center; gap: 6px; min-height: 36px; padding: 0 8px; border-radius: 24px; }
footer svg { width: 18px; height: 18px; fill: none; stroke: currentColor; stroke-width: 1.8; stroke-linecap: round; stroke-linejoin: round; }
footer button:hover, footer [aria-expanded=true] { color: var(--blue); background: #1d9bf015; }
footer .like:hover, footer [aria-pressed=true] { color: #ef2871; background: #ef287112; }
footer [aria-pressed=true] svg { fill: currentColor; }

@media (max-width: 540px) {
  .entry { padding: 13px 12px 6px; gap: 9px; }
  .avatar { --avatar-size: 36px; }
  .time { font-size: 12px; }
  footer > * { gap: 4px; padding: 0 6px; min-height: 40px; }
  .media { border-radius: 12px; }
}
</style>
